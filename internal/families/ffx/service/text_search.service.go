package services

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ffresources/internal/families/ffx/builders"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

// TextSearchMinQueryRunes é o tamanho mínimo do termo para consultar o
// índice de conteúdo: abaixo disso quase tudo casa e o custo não compensa.
const TextSearchMinQueryRunes = 2

// textSearchAttempts são as passadas da busca por um slot corrente: a 2ª
// só roda depois de descartar um índice obsoleto (arquivos mudaram entre
// a montagem e a consulta); persistindo obsoleto, a busca falha pedindo
// nova tentativa em vez de loopar.
const textSearchAttempts = 2

type indexedSourceStamps struct {
	data    common.FileStamp
	hasData bool
	mods    common.FileStamp
	hasMods bool
}

type textSearchIndexSlot struct {
	once  sync.Once
	index textSearchIndex
	err   error

	// Última verificação de frescor, com o resultado cacheado até o
	// próximo intervalo (protegido por próprio mutex: o slot é lido por
	// várias goroutines de IPC sem ordem definida).
	freshMu        sync.Mutex
	freshCheckedAt time.Time
	fresh          bool
}

// indexFresh aplica o throttle sobre o isFresh (stat de cada arquivo).
func (slot *textSearchIndexSlot) indexFresh(env *common.Env, interval time.Duration) bool {
	slot.freshMu.Lock()
	defer slot.freshMu.Unlock()
	if time.Since(slot.freshCheckedAt) < interval {
		return slot.fresh
	}
	slot.fresh = slot.index.isFresh(env)
	slot.freshCheckedAt = time.Now()
	return slot.fresh
}

// SearchText procura em data/ (Original) e mods/ (Traduzido), somente no
// idioma us. O índice de cada versão é criado na primeira consulta e mantido
// até que seus arquivos mudem ou os caches da árvore sejam invalidados.
func (s *MetadataService) SearchText(version common.GameVersion, query string) (response TextSearchResponse, retErr error) {
	env := s.env()
	s = s.forEnv(env)
	op := logging.StartLongOperation("text.search", textOperationFields(version, "text", "search", nil))
	defer func() {
		op.Finish(retErr, logging.Counts{Total: response.TotalRows, Processed: response.TotalRows})
	}()
	if len([]rune(strings.TrimSpace(query))) < TextSearchMinQueryRunes {
		return TextSearchResponse{}, nil
	}

	for range textSearchAttempts {
		slot, err := s.textSearchSlot(env, version)
		if err != nil {
			return TextSearchResponse{}, err
		}
		if !textSearchSlotIsCurrent(env, version, slot) {
			continue
		}
		if slot.indexFresh(env, s.freshCheckInterval) {
			return slot.index.search(query, s.maxSearchFiles), nil
		}
		textSearchDropSlot(env, version, slot)
	}
	return TextSearchResponse{}, fmt.Errorf("gamefiles mudaram durante a indexação da busca; tente novamente")
}

// WarmTextSearch pré-constrói o índice da versão sem consulta (o slot é o
// mesmo do SearchText): a primeira busca da aba não paga a construção.
func (s *MetadataService) WarmTextSearch(version common.GameVersion) {
	env := s.env()
	_, _ = s.forEnv(env).textSearchSlot(env, version)
}

// textSearchSlot devolve o slot da versão com o índice pronto. Um build que
// FALHOU não fica em cache para sempre: o slot é removido para a próxima
// consulta tentar de novo (a chamada atual ainda recebe o erro).
func (s *MetadataService) textSearchSlot(env *common.Env, version common.GameVersion) (*textSearchIndexSlot, error) {
	slot := textSearchSlotFor(env, version)
	var buildErr error
	slot.once.Do(func() {
		slot.index, buildErr = s.buildTextSearchIndex(env, version)
		slot.err = buildErr
	})
	if slot.err != nil {
		textSearchDropSlot(env, version, slot)
		return nil, slot.err
	}
	return slot, nil
}

func textSearchSlotFor(env *common.Env, version common.GameVersion) *textSearchIndexSlot {
	st := stateFor(env)
	st.textSearchMu.Lock()
	defer st.textSearchMu.Unlock()
	slot := st.textSearchByVersion[version]
	if slot == nil {
		slot = &textSearchIndexSlot{}
		st.textSearchByVersion[version] = slot
	}
	return slot
}

func textSearchSlotIsCurrent(env *common.Env, version common.GameVersion, slot *textSearchIndexSlot) bool {
	st := stateFor(env)
	st.textSearchMu.Lock()
	defer st.textSearchMu.Unlock()
	return st.textSearchByVersion[version] == slot
}

// textSearchDropSlot remove o slot SÓ se ainda for o corrente — descarte
// idempotente para o retry de build/consulta falhada.
func textSearchDropSlot(env *common.Env, version common.GameVersion, slot *textSearchIndexSlot) {
	st := stateFor(env)
	st.textSearchMu.Lock()
	if st.textSearchByVersion[version] == slot {
		delete(st.textSearchByVersion, version)
	}
	st.textSearchMu.Unlock()
}

func clearTextSearchCache(env *common.Env) {
	st := stateFor(env)
	st.textSearchMu.Lock()
	st.textSearchByVersion = make(map[common.GameVersion]*textSearchIndexSlot)
	st.textSearchMu.Unlock()
}

func searchKindsFor(version common.GameVersion) []string {
	switch version {
	case common.GameVersionFFX:
		return []string{KindEvents, KindObjects, KindMacro, KindLockit, KindHelp, KindBattleText, KindCloud, KindMenuMain}
	case common.GameVersionFFX2:
		return []string{KindEvents, KindObjects, KindMacro, KindLockit, KindBattleText, KindCloud, KindTutorial}
	case common.GameVersionLastMiss:
		return []string{KindEvents, KindObjects}
	case common.GameVersionEternalCalm:
		return []string{KindEvents}
	default:
		return nil
	}
}

func (s *MetadataService) buildTextSearchIndex(env *common.Env, version common.GameVersion) (textSearchIndex, error) {
	index := textSearchIndex{stamps: make(map[string]indexedSourceStamps)}
	for _, kind := range searchKindsFor(version) {
		if kind == KindMacro {
			s.indexMacroSearch(env, version, &index)
			continue
		}

		entries, err := s.ListEntries(kind, version)
		if err != nil {
			common.LogVerbose("busca de texto: sem índice de %s/%s: %v", version, kind, err)
			continue
		}
		for _, summary := range entries {
			var dataEntry, modsEntry *dto.FileEntry
			for _, source := range []common.FileSource{common.SourceData, common.SourceMods} {
				entry, exists, loadErr := s.loadOriginalFrom(env, kind, summary.ID, version, source)
				if loadErr != nil || !exists {
					continue
				}
				copy := entry
				if source == common.SourceData {
					dataEntry = &copy
				} else {
					modsEntry = &copy
				}
			}
			index.addFile(env, version, kind, summary.ID, summary.Key, dataEntry, modsEntry)
		}
	}
	return index, nil
}

func (s *MetadataService) indexMacroSearch(env *common.Env, version common.GameVersion, index *textSearchIndex) {
	data, err := builders.BuildMacroDTOFromSource(env, version, common.SourceData, nil)
	if err != nil {
		common.LogVerbose("busca de texto: sem índice de macro/%s em data/: %v", version, err)
		return
	}
	mods, _ := builders.BuildMacroDTOFromSource(env, version, common.SourceMods, nil)
	for _, id := range data.SortedKeys() {
		dataEntry := data[id]
		if !macroChunkHasText(dataEntry) {
			continue
		}
		var modsEntry *dto.FileEntry
		if entry, ok := mods[id]; ok {
			copy := entry
			modsEntry = &copy
		}
		copy := dataEntry
		index.addFile(env, version, KindMacro, id, dataEntry.Metadata.Key, &copy, modsEntry)
	}
}

func (index *textSearchIndex) addFile(
	env *common.Env,
	version common.GameVersion,
	kind, id, key string,
	data, mods *dto.FileEntry,
) {
	index.files = append(index.files, indexedFileFromEntries(kind, id, data, mods))
	rel := textSearchPathForKey(version, key)
	if rel == "" {
		return
	}
	dataStamp, hasData := env.StampFileFrom(rel, common.SourceData)
	modsStamp, hasMods := env.StampFileFrom(rel, common.SourceMods)
	index.stamps[rel] = indexedSourceStamps{
		data: dataStamp, hasData: hasData,
		mods: modsStamp, hasMods: hasMods,
	}
}

func textSearchPathForKey(version common.GameVersion, key string) string {
	parsed, ok := dto.ParseKey(key)
	if !ok {
		return ""
	}
	return filepath.Join(
		common.GetLocalizationRootForVersion(version, common.DefaultLocalization),
		filepath.FromSlash(parsed.LocalizationPattern),
	)
}

func (index textSearchIndex) isFresh(env *common.Env) bool {
	for rel, stored := range index.stamps {
		data, hasData := env.StampFileFrom(rel, common.SourceData)
		mods, hasMods := env.StampFileFrom(rel, common.SourceMods)
		if stored.hasData != hasData || (hasData && stored.data != data) ||
			stored.hasMods != hasMods || (hasMods && stored.mods != mods) {
			return false
		}
	}
	return true
}
