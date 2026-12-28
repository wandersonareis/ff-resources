package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/images"
	loggingService "ffresources/internal/shared/logging"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// COLEÇÃO de data/partN: o INVENTÁRIO do que foi extraído, cacheado por part.
//
// A coleção tem duas camadas:
//
//   - o INVENTÁRIO (as entradas: unidades de texto e arquivos fora do
//     escopo) — a varredura do disco, feita UMA vez por part;
//   - o CONTEÚDO (a visão default decodificada de cada unidade) — o que a
//     tabela mostra.
//
// A coleção existe para que a troca de aba não pague a varredura: a aba ativa
// pede a coleção (construída na hora se ainda não existir) e as outras duas
// entram em background pelo PreloadVersions.
//
// A árvore /data mostra só as UNIDADES DE TEXTO (Text=true): os arquivos
// fora do escopo ficam no inventário do backend (são o que o filelist
// mostra) e não viram folha.

// DataCollection é a coleção de UMA part.
type DataCollection struct {
	// entries é o inventário (unidades + arquivos fora do escopo).
	entries []core.DataEntry
	// units indexa as unidades de texto por id.
	units map[string]*core.TextUnit
	// content guarda a visão default (o slot "us") de cada unidade já
	// decodificada.
	content map[string]*core.UnitContent
	// mu protege units e content (a coleção é lida de várias goroutines:
	// a aba ativa e o preload das outras parts).
	mu sync.Mutex
}

// UnitsOfKind devolve as unidades de texto da coleção, ordenadas por ID.
// kind vazio devolve todas (o export usa isso para "todos os kinds").
func (c *DataCollection) UnitsOfKind(kind string) []*core.TextUnit {
	kind = strings.ToLower(strings.TrimSpace(kind))
	c.mu.Lock()
	units := make([]*core.TextUnit, 0, len(c.units))
	for _, u := range c.units {
		if kind != "" && u.Kind != kind {
			continue
		}
		units = append(units, u)
	}
	c.mu.Unlock()
	sort.Slice(units, func(i, j int) bool { return units[i].ID < units[j].ID })
	return units
}

// dataBuild é uma construção de coleção EM CURSO: quem pedir a coleção
// enquanto ela é montada espera o mesmo resultado (a varredura do disco
// acontece uma vez só).
type dataBuild struct {
	done chan struct{}
	coll *DataCollection
	err  error
}

type collectionState struct {
	mu       sync.Mutex
	cache    map[string]*DataCollection
	builders map[string]*dataBuild
}

func collectionStateFor(env *common.Env) *collectionState {
	return common.StoreFor(env, "white.text.collection", func() *collectionState {
		return &collectionState{cache: map[string]*DataCollection{}, builders: map[string]*dataBuild{}}
	})
}

// collectionKey identifica a coleção: a PART e as raízes de data/mods.
//
// A raiz entra na chave porque o mesmo app pode apontar para árvores
// diferentes (o env FF_RESOURCES_DATA/FF_RESOURCES_MODS muda entre
// execuções) — coleções de raízes diferentes não podem se misturar.
func collectionKey(env *common.Env, part string) string {
	data, _ := env.DataRoot("data")
	commonRoot := env.CommonPartRoot(part)
	mods, _ := env.DataRoot("mods")
	return common.NormalizePartID(part) + "|" + data + "|" + commonRoot + "|" + mods + "|" + env.DefaultLanguage()
}

// CollectionFor devolve a coleção da part, construindo se preciso.
//
// A construção é única por part: a demanda (ListDataEntries) e o preload
// podem chegar juntos (o usuário troca de aba enquanto o preload roda) e
// quem pedir durante a construção espera o MESMO resultado.
func CollectionFor(env *common.Env, part string) (*DataCollection, error) {
	part = common.NormalizePartID(part)
	st := collectionStateFor(env)
	key := collectionKey(env, part)
	st.mu.Lock()
	if c, ok := st.cache[key]; ok {
		st.mu.Unlock()
		return c, nil
	}
	if b, ok := st.builders[key]; ok {
		st.mu.Unlock()
		<-b.done
		return b.coll, b.err
	}
	b := &dataBuild{done: make(chan struct{})}
	st.builders[key] = b
	st.mu.Unlock()

	coll, err := buildDataCollection(env, part)

	st.mu.Lock()
	delete(st.builders, key)
	if err == nil {
		st.cache[key] = coll
	}
	st.mu.Unlock()

	b.coll, b.err = coll, err
	close(b.done)
	return coll, err
}

// buildDataCollection monta a coleção da part: varre data/partN uma vez e
// separa as unidades de texto dos arquivos fora do escopo.
func buildDataCollection(env *common.Env, part string) (*DataCollection, error) {
	p := parts.Get(part)
	roots := env.DataReadRoots(part)
	if len(roots) == 0 {
		return nil, os.ErrNotExist
	}
	units, others, err := ScanDataRoots(env, roots, p)
	if err != nil {
		return nil, err
	}
	coll := &DataCollection{
		entries: make([]core.DataEntry, 0, len(units)+len(others)),
		units:   make(map[string]*core.TextUnit, len(units)),
		content: map[string]*core.UnitContent{},
	}
	// mods/<part>[_<sigla>] é o espelho do data/partN: a unidade cujo primário
	// já existe lá está traduzida. A árvore usa isso para preferir a cópia
	// certa quando o mesmo caminho visual aparece no global e na zona. O neutro
	// entra como LEITURA de legado, ao lado das variantes reais.
	modsRoots := []string{}
	audioOrder := filelist.AudioVariants(env, part)
	for _, v := range append(append([]string{}, audioOrder...), core.SourceNeutral) {
		if root, err := core.PartRootVariantPath(env, "mods", part, v); err == nil && root != "" {
			modsRoots = append(modsRoots, root)
		}
	}
	membership := filelist.AudioMembershipFor(env, part)
	for _, u := range units {
		coll.units[u.ID] = u
		entry := core.DataEntry{
			ID:        u.ID,
			Label:     u.Label,
			Type:      u.Type,
			Kind:      u.Kind,
			Text:      true,
			Langs:     u.Langs,
			Primary:   u.Primary,
			Files:     u.Files,
			Container: u.Container,
			Ztrs:      dataZtrsForUnit(u, membership, audioOrder),
		}
		if u.Primary != "" {
			for _, modsDir := range modsRoots {
				if _, serr := os.Stat(filepath.Join(modsDir, filepath.FromSlash(u.Primary))); serr == nil {
					entry.Modded = true
					break
				}
			}
		}
		coll.entries = append(coll.entries, entry)
	}
	for _, rel := range others {
		coll.entries = append(coll.entries, core.DataEntry{
			ID:    rel,
			Label: path.Base(rel),
			Type:  p.EntryType(rel),
			Text:  false,
		})
	}
	// Imagens/containers de imagem do inventário. O conjunto inclui os
	// arquivos das unidades de texto para o pareamento .xgr/.bin + .imgb.
	all := make(map[string]bool, len(others)+64)
	for _, rel := range others {
		all[images.LowerRel(rel)] = true
	}
	for _, u := range units {
		for _, f := range u.Files {
			all[images.LowerRel(f)] = true
		}
	}
	coll.entries = append(coll.entries, images.ImageDataEntries(env, part, all)...)
	sort.Slice(coll.entries, func(i, j int) bool { return coll.entries[i].ID < coll.entries[j].ID })
	return coll, nil
}

// dataZtrsForUnit descreve cada arquivo de texto da unidade para a árvore
// /data: idioma, caminho relativo, container e as siglas de áudio cujos
// filelists indexam aquele arquivo. A membership é a mesma das imagens
// (filelist.AudioMembershipFor); arquivo sem índice fica sem variantes
// (legado/neutro). A ordem das siglas segue a ordem canônica da part
// (u antes de c; a antes de v).
func dataZtrsForUnit(u *core.TextUnit, membership map[string][]string, audioOrder []string) []core.DataZtr {
	if u == nil || len(u.Files) == 0 {
		return nil
	}
	langs := make([]string, 0, len(u.Files))
	for lang := range u.Files {
		langs = append(langs, lang)
	}
	sort.Slice(langs, func(i, j int) bool {
		ri, rj := core.LangRank(langs[i]), core.LangRank(langs[j])
		if ri != rj {
			return ri < rj
		}
		return langs[i] < langs[j]
	})
	out := make([]core.DataZtr, 0, len(langs))
	for _, lang := range langs {
		rel := u.Files[lang]
		if rel == "" {
			continue
		}
		container := ""
		if src, ok := u.Sources[lang]; ok {
			container = src.Container
		}
		if container == "" {
			container = core.ContainerOfExt(rel)
		}
		key := strings.ToLower(strings.ReplaceAll(rel, "\\", "/"))
		vs := orderedAudioVariants(membership[key], audioOrder)
		out = append(out, core.DataZtr{
			Lang:      lang,
			Rel:       rel,
			Container: container,
			Variants:  vs,
		})
	}
	return out
}

func orderedAudioVariants(vs []string, order []string) []string {
	if len(vs) == 0 {
		return nil
	}
	rank := make(map[string]int, len(order))
	for i, v := range order {
		rank[strings.ToLower(v)] = i
	}
	seen := make(map[string]bool, len(vs))
	out := make([]string, 0, len(vs))
	for _, v := range vs {
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, oki := rank[out[i]]
		rj, okj := rank[out[j]]
		if oki != okj {
			return oki
		}
		if oki && rj != ri {
			return ri < rj
		}
		return out[i] < out[j]
	})
	return out
}

// ListDataEntries devolve o INVENTÁRIO de data/partN: as unidades de texto e
// os arquivos fora do escopo.
//
// É a carga da aba: a coleção é cacheada por part, então a troca de aba não
// paga a varredura de novo.
func (TextService) ListDataEntries(part string) ([]core.DataEntry, error) {
	env := TextService{}.env()
	coll, err := CollectionFor(env, common.NormalizePartID(part))
	if err != nil {
		return nil, err
	}
	if coll.entries == nil {
		// Contrato do binding: lista vazia é [], nunca null (o frontend
		// filtra/map direto e um null quebraria a árvore).
		return []core.DataEntry{}, nil
	}
	return coll.entries, nil
}

// PreloadVersions monta as coleções das parts informadas em BACKGROUND: é o
// que faz a troca de aba ser instantânea (a aba ativa pede a própria
// coleção; as outras duas ficam prontas).
//
// Idempotente: part já cacheada é pulada.
func (TextService) PreloadVersions(partIDs []string) {
	env := TextService{}.env()
	for _, id := range partIDs {
		part := common.NormalizePartID(id)
		st := collectionStateFor(env)
		key := collectionKey(env, part)
		st.mu.Lock()
		_, cached := st.cache[key]
		_, building := st.builders[key]
		st.mu.Unlock()
		if cached || building {
			continue
		}
		go func(part string) {
			if _, err := CollectionFor(env, part); err != nil {
				loggingService.Warn("preload da coleção %s falhou", part)
			}
		}(part)
	}
}

// InvalidateDataCollection limpa o cache da part: a próxima leitura refaz a
// varredura (e o conteúdo decodificado). É o que acontece quando o mods/
// muda (um save) ou quando o app recarrega a aba a frio.
func (s TextService) InvalidateDataCollection(part string) {
	env := s.env()
	invalidateCollection(env, common.NormalizePartID(part))
}

// invalidateCollection tira a coleção da part do cache.
func invalidateCollection(env *common.Env, part string) {
	if env != nil {
		env.ResetStores()
	}
}

// CollectionUnit devolve a unidade de texto da coleção (a do data/partN) e,
// se ela não estiver lá, resolve pelo white bin (o arquivo pode não ter sido
// extraído) — a unidade resolvida entra no cache da coleção.
func CollectionUnit(env *common.Env, coll *DataCollection, part, id string) (*core.TextUnit, error) {
	coll.mu.Lock()
	unit, ok := coll.units[id]
	coll.mu.Unlock()
	if ok {
		return unit, nil
	}
	roots := env.DataReadRoots(part)
	if len(roots) == 0 {
		return nil, os.ErrNotExist
	}
	var err error
	unit, err = ResolveUnitRoots(env, roots, parts.Get(part), id)
	if err != nil {
		return nil, err
	}
	coll.mu.Lock()
	coll.units[id] = unit
	coll.mu.Unlock()
	return unit, nil
}

// unitContentOf devolve a visão default (o slot "us") da unidade, com cache
// na coleção: o pristine, o texto atual (mods-first) e as referências dos
// demais idiomas.
func unitContentOf(env *common.Env, coll *DataCollection, part string, unit *core.TextUnit) (*core.UnitContent, error) {
	coll.mu.Lock()
	content, ok := coll.content[unit.ID]
	coll.mu.Unlock()
	if ok {
		return content, nil
	}
	FillUnitVariant(env, part, unit)
	content, err := core.ReadUnitContent(env, part, unit)
	if err != nil {
		return nil, err
	}
	coll.mu.Lock()
	coll.content[unit.ID] = content
	coll.mu.Unlock()
	return content, nil
}

// normalizeLang devolve o código de idioma normalizado ("us", "jp"...); ""
// quando o código não é do catálogo.
func normalizeLang(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" {
		return ""
	}
	if !core.IsUnitLang(lang) {
		return ""
	}
	return lang
}
