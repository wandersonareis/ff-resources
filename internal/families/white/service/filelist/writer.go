package filelist

// INSERÇÃO DE MODS NO FILELIST (append + reapontamento).
//
// O formato filelist não cria entradas novas: só reaponta o endereço de um
// caminho que já existe. A inserção, portanto:
//
//  1. acha TODOS os índices que declaram o caminho;
//  2. para cada um, grava o blob no FIM do white bin que ele descreve,
//     alinhado a 2048 bytes, e atualiza os tamanhos/posição das ocorrências;
//  3. reconstrói o índice e, se ele for EMBUTIDO, grava a nova versão no
//     white bin do pai e reaponta a entrada do pai — subindo a cadeia até o
//     filelist de disco;
//  4. grava os filelists de disco de forma atômica, por último.
//
// Ordem de gravação: primeiro os white bins (append), depois os filelists.
// Um crash entre os dois deixa dados órfãos no fim do bin, mas os ponteiros
// antigos continuam válidos — o jogo não quebra.
//
// O manifesto em mods/partN/filelist-inserts.json guarda o tamanho ORIGINAL
// de cada bin e uma cópia de cada filelist antes da primeira alteração. É o
// que permite "reverter inserções". Nada em data/ é tocado.

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/insertledger"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

// InsertItem é UM arquivo a inserir no filelist: o caminho interno (relativo
// a data/partN, o mesmo de mods/) e os bytes do binário já convertido.
type InsertItem struct {
	RelPath string `json:"rel_path"`
	Data    []byte `json:"data"`
	// Variant é o ALVO de áudio (u/c/a/v). Vazio = neutro/padrão legado.
	Variant string `json:"variant,omitempty"`
}

// InsertOutcome descreve o que aconteceu com um InsertItem.
type InsertOutcome struct {
	RelPath    string   `json:"rel_path"`
	Variant    string   `json:"variant,omitempty"`
	Inserted   bool     `json:"inserted"`
	Reason     string   `json:"reason,omitempty"`
	Targets    int      `json:"targets"`
	Entries    int      `json:"entries"`
	Binaries   []string `json:"binaries,omitempty"`
	PosSectors uint64   `json:"pos_sectors,omitempty"`
	UncmpSize  uint32   `json:"uncmp_size,omitempty"`
	CmpSize    uint32   `json:"cmp_size,omitempty"`
	Unchanged  bool     `json:"unchanged,omitempty"`
}

// insertTargetRef é um índice que declara o caminho + o caminho ORIGINAL
// (com o casing do arquivo) que deve ser reapontado.
type insertTargetRef struct {
	idx      *core.FilelistIndex
	origPath string
}

// insertAppendOp é uma gravação planejada.
type insertAppendOp struct {
	bin     string
	offset  int64
	payload []byte
	uncmp   uint32
	cmp     uint32
	verify  bool
	source  []byte
}

// insertPlan acumula o lote inteiro antes de tocar no disco.
type insertPlan struct {
	lens      map[string]int64
	snapshots map[string]int64
	appends   []insertAppendOp
	writes    map[string][]byte
	order     []string
	prepared  map[string]preparedBlob

	patches []insertledger.PatchRecord
	blobs   []insertledger.BlobRecord
}

type preparedBlob struct {
	pos         uint64
	uncmp       uint32
	cmp         uint32
	compressed  bool
	contentHash string
	payloadHash string
}

func newInsertPlan() *insertPlan {
	return &insertPlan{
		lens:      map[string]int64{},
		snapshots: map[string]int64{},
		writes:    map[string][]byte{},
		prepared:  map[string]preparedBlob{},
	}
}

// containerLen devolve o tamanho ATUAL do bin e guarda o snapshot original
// (o valor usado pelo rollback).
func (p *insertPlan) containerLen(bin string) (int64, error) {
	if n, ok := p.lens[bin]; ok {
		return n, nil
	}
	st, err := os.Stat(bin)
	if err != nil {
		return 0, err
	}
	p.lens[bin] = st.Size()
	p.snapshots[bin] = st.Size()
	return st.Size(), nil
}

// appendBlob planeja um append: calcula o alinhamento, prepara a compressão
// e atualiza o tamanho virtual do container.
func preparedKey(bin string, data []byte, compress bool) string {
	return fmt.Sprintf("%s|%t|%s", bin, compress, sha256Hex(data))
}

func (p *insertPlan) appendBlob(bin string, data []byte, compress, verify bool) (posSectors uint64, uncmp, cmp uint32, err error) {
	contentHash := sha256Hex(data)
	key := preparedKey(bin, data, compress)
	if prep, ok := p.prepared[key]; ok {
		return prep.pos, prep.uncmp, prep.cmp, nil
	}
	cur, err := p.containerLen(bin)
	if err != nil {
		return 0, 0, 0, err
	}
	aligned, pos := fl.PlanAppend(cur)
	prepared, err := whitebin.PrepareBlob(data, compress)
	if err != nil {
		return 0, 0, 0, err
	}
	op := insertAppendOp{
		bin:     bin,
		offset:  aligned,
		payload: prepared.Payload,
		uncmp:   prepared.UncmpSize,
		cmp:     prepared.CmpSize,
		verify:  verify,
	}
	if verify {
		op.source = data
	}
	p.appends = append(p.appends, op)
	p.lens[bin] = aligned + int64(len(prepared.Payload))
	p.prepared[key] = preparedBlob{
		pos:         pos,
		uncmp:       prepared.UncmpSize,
		cmp:         prepared.CmpSize,
		compressed:  compress,
		contentHash: contentHash,
		payloadHash: sha256Hex(prepared.Payload),
	}
	return pos, prepared.UncmpSize, prepared.CmpSize, nil
}

// addWrite guarda os bytes finais de um filelist de disco.
func (p *insertPlan) addWrite(path string, data []byte) {
	if _, ok := p.writes[path]; !ok {
		p.order = append(p.order, path)
	}
	p.writes[path] = data
}

// normalizeInsertRel normaliza um caminho interno para casar com os índices:
// minúsculas, barras "/" e sem barra inicial. Mantém o caminho original nos
// registros; só a comparação é normalizada.
func normalizeInsertRel(rel string) string {
	rel = strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	rel = strings.TrimPrefix(rel, "/")
	return strings.ToLower(rel)
}

// findInsertTargetsForVariant filtra pelo filelist de áudio. variant vazio
// mantém o comportamento antigo (todos os índices) para chamadas legadas.
func findInsertTargetsForVariant(p parts.Part, rel, variant string) []insertTargetRef {
	norm := normalizeInsertRel(rel)
	if norm == "" {
		return nil
	}
	disc := DiscoverPart(p)
	out := make([]insertTargetRef, 0, 2)
	for _, idx := range disc.Indexes {
		if idx == nil || idx.Coll == nil || idx.Container == "" {
			continue
		}
		if variant != "" && !strings.EqualFold(core.IndexVariant(p, idx), variant) {
			continue
		}
		// Índice embutido sem a cadeia do pai não tem como ser gravado.
		if idx.Level > 0 && (idx.ParentIndex == nil || idx.IndexBin == "") {
			continue
		}
		zone := core.ZoneOfIndex(idx)
	entries:
		for ci := range idx.Coll.Chunks {
			for ei := range idx.Coll.Chunks[ci].Entries {
				entryPath := fl.EntryPath(idx.Coll.Chunks[ci].Entries[ei].FileInfo)
				if normalizeInsertRel(core.FilelistDataPath(zone, entryPath)) != norm {
					continue
				}
				out = append(out, insertTargetRef{idx: idx, origPath: entryPath})
				break entries
			}
		}
	}
	return out
}

var (
	partWriteMu    sync.Mutex
	partWriteLocks = map[string]*sync.Mutex{}
)

// lockPartWrite serializa as inserções de uma part (mesmo que a UI dispare
// duas importações ao mesmo tempo).
func lockPartWrite(part string) func() {
	partWriteMu.Lock()
	mu := partWriteLocks[part]
	if mu == nil {
		mu = &sync.Mutex{}
		partWriteLocks[part] = mu
	}
	partWriteMu.Unlock()
	mu.Lock()
	return mu.Unlock
}

// InsertBlobs insere um LOTE no filelist. Os itens são agrupados por índice,
// os appends e os filelists são planejados antes de qualquer gravação, e os
// filelists de disco são gravados por último.
//
// Um item que não existe em nenhum índice volta com Inserted=false e Reason
// (o chamador decide se é aviso ou erro). Erro de I/O aborta o lote.
func (s *FilelistService) InsertBlobs(part string, items []InsertItem, resolution ...string) ([]InsertOutcome, error) {
	part = config.NormalizePart(part)
	out := make([]InsertOutcome, len(items))
	for i := range out {
		out[i].RelPath = items[i].RelPath
		out[i].Variant = strings.ToLower(strings.TrimSpace(items[i].Variant))
	}
	if len(items) == 0 {
		return out, nil
	}

	unlock := lockPartWrite(part)
	defer unlock()

	// Conflito é por ALVO: um mod externo em outro caminho não interrompe.
	// Quando o lote mistura áudios, o preflight cobre cada variante.
	byVariant := map[string][]string{}
	for _, it := range items {
		v := strings.ToLower(strings.TrimSpace(it.Variant))
		if v != "" && parts.Get(part).SiglaLanguage(v) == "" {
			return out, fmt.Errorf("variante de áudio inválida para %s: %q", part, it.Variant)
		}
		byVariant[v] = append(byVariant[v], it.RelPath)
	}
	res := ""
	if len(resolution) > 0 {
		res = strings.ToLower(strings.TrimSpace(resolution[0]))
	}
	var conflict dto.FilelistConflict
	for v, rels := range byVariant {
		c := CheckFilelistConflictVariant(part, rels, v)
		if c.Changed {
			MergeFilelistConflict(&conflict, c)
		}
	}
	if conflict.Changed {
		if res == dto.FilelistConflictRebase {
			if err := rebaseBaselineTargets(part, conflict.Targets); err != nil {
				return out, err
			}
		} else {
			return out, &FilelistConflictError{Conflict: conflict}
		}
	}

	// Só marca Inserted=true no retorno de SUCESSO: falha de planejamento,
	// commit ou filelist desfaz o lote (bins truncados/filelists restaurados)
	// e o chamador não pode achar que o item entrou.
	committedOK := false
	defer func() {
		if committedOK {
			return
		}
		for i := range out {
			out[i].Inserted = false
		}
	}()

	p := parts.Get(part)
	if config.GameRoot(p.ID()) == "" {
		return out, fmt.Errorf("filelist: instalação do jogo não configurada para %s", part)
	}
	man, _, err := LoadInsertManifest(part)
	if err != nil {
		return out, err
	}
	if man == nil {
		man = emptyInsertManifest()
	}
	origIndex := buildOriginalIndex(part, p, man)

	type work struct {
		item int
		ref  insertTargetRef
	}
	var works []work
	for i, it := range items {
		if normalizeInsertRel(it.RelPath) == "" {
			out[i].Reason = "caminho inválido"
			continue
		}
		if uint64(len(it.Data)) > 0xFFFFFFFF {
			out[i].Reason = "arquivo grande demais para o filelist"
			continue
		}
		variant := strings.ToLower(strings.TrimSpace(it.Variant))
		targets := findInsertTargetsForVariant(p, it.RelPath, variant)
		if len(targets) == 0 {
			if variant == "" {
				out[i].Reason = "não indexado em nenhum filelist"
			} else {
				out[i].Reason = fmt.Sprintf("não indexado no filelist de áudio %s", variant)
			}
			continue
		}
		for _, t := range targets {
			works = append(works, work{item: i, ref: t})
		}
	}
	if len(works) == 0 {
		return out, nil
	}

	plan := newInsertPlan()
	touched := map[*core.FilelistIndex]bool{}

	// 1) appends dos DADOS, por índice (cada índice tem o seu container).
	for _, w := range works {
		it := items[w.item]
		variant := strings.ToLower(strings.TrimSpace(it.Variant))
		idx := w.ref.idx
		found, compressed := idx.Coll.PathCompressionFold(w.ref.origPath)
		if !found {
			out[w.item].Reason = "caminho não encontrado no índice"
			continue
		}
		refs := idx.Coll.FindByPathFold(w.ref.origPath)
		if len(refs) == 0 {
			out[w.item].Reason = "caminho não encontrado no índice"
			continue
		}
		oldInfos := make([]string, len(refs))
		for i, ref := range refs {
			oldInfos[i] = idx.Coll.Chunks[ref.Chunk].Entries[ref.Entry].FileInfo
		}
		binRel, rerr := relTo(config.GameRoot(part), idx.Container)
		if rerr != nil {
			return out, fmt.Errorf("bin de %s: %w", it.RelPath, rerr)
		}
		contentHash := sha256Hex(it.Data)
		at := time.Now().UTC()

		// Já aponta para bytes idênticos? Não reanexa.
		if cur, xerr := whitebin.ExtractBytes(idx.Container, w.ref.origPath, idx.Coll); xerr == nil && bytes.Equal(cur, it.Data) {
			out[w.item].Inserted = true
			out[w.item].Unchanged = true
			out[w.item].Targets++
			out[w.item].Entries++
			out[w.item].Binaries = appendUnique(out[w.item].Binaries, idx.Container)
			if loc, ok := parseFileInfo(oldInfos[0]); ok {
				plan.blobs = append(plan.blobs, insertledger.BlobRecord{
					Bin:             binRel,
					Variant:         variant,
					PosSectors:      loc.PosSectors,
					UncmpSize:       loc.UncmpSize,
					CmpSize:         loc.CmpSize,
					Compressed:      loc.IsCompressed(),
					ContentSHA256:   contentHash,
					FirstInsertedAt: at,
					LastVerifiedAt:  at,
					PackageID:       man.PackageID,
				})
			}
			continue
		}

		var pos uint64
		var uncmp, cmp uint32
		reused := false
		if blob, ok := man.FindBlob(binRel, variant, compressed, contentHash); ok {
			if raw, xerr := whitebin.ExtractAt(idx.Container, blob.PosSectors, blob.UncmpSize, blob.CmpSize); xerr == nil && sha256Hex(raw) == contentHash {
				pos, uncmp, cmp = blob.PosSectors, blob.UncmpSize, blob.CmpSize
				reused = true
				blob.LastVerifiedAt = at
				plan.blobs = append(plan.blobs, blob)
			}
		}
		if !reused {
			pos, uncmp, cmp, err = plan.appendBlob(idx.Container, it.Data, compressed, true)
			if err != nil {
				return out, fmt.Errorf("planejando %s: %w", it.RelPath, err)
			}
			if prep, ok := plan.prepared[preparedKey(idx.Container, it.Data, compressed)]; ok {
				plan.blobs = append(plan.blobs, insertledger.BlobRecord{
					Bin:             binRel,
					Variant:         variant,
					PosSectors:      prep.pos,
					UncmpSize:       prep.uncmp,
					CmpSize:         prep.cmp,
					Compressed:      compressed,
					ContentSHA256:   contentHash,
					PayloadSHA256:   prep.payloadHash,
					FirstInsertedAt: at,
					LastVerifiedAt:  at,
					PackageID:       man.PackageID,
				})
			}
		}
		n, err := idx.Coll.SetAddressByPathFold(w.ref.origPath, pos, uncmp, cmp)
		if err != nil {
			return out, fmt.Errorf("reapontando %s: %w", it.RelPath, err)
		}
		out[w.item].Inserted = true
		out[w.item].Targets++
		out[w.item].Entries += n
		out[w.item].PosSectors = pos
		out[w.item].UncmpSize = uncmp
		out[w.item].CmpSize = cmp
		out[w.item].Binaries = appendUnique(out[w.item].Binaries, idx.Container)
		touched[idx] = true

		filelistRel, rerr := relTo(config.GameRoot(part), diskIndexPath(idx))
		if rerr != nil {
			return out, fmt.Errorf("filelist de %s: %w", it.RelPath, rerr)
		}
		chain := indexVirtualChain(idx)
		for occ, ref := range refs {
			newInfo := idx.Coll.Chunks[ref.Chunk].Entries[ref.Entry].FileInfo
			newLoc, _ := parseFileInfo(newInfo)
			origInfo := oldInfos[occ]
			origSource := "current"
			if old, ok := findPatch(man, patchKey(insertledger.PatchRecord{
				Filelist: filelistRel, Variant: variant, IndexVirtual: chain,
				EntryPath: w.ref.origPath, Occurrence: occ,
			})); ok && old.OriginalFileInfo != "" {
				origInfo = old.OriginalFileInfo
				origSource = old.OriginalSource
			} else if origIndex != nil {
				if info, ok := origIndex.fileInfo(idx, w.ref.origPath, occ); ok {
					origInfo = info
					origSource = "backup"
				}
			}
			origLoc, _ := parseFileInfo(origInfo)
			prevLoc, _ := parseFileInfo(oldInfos[occ])
			plan.patches = append(plan.patches, insertledger.PatchRecord{
				Filelist:         filelistRel,
				Variant:          variant,
				IndexVirtual:     chain,
				Level:            idx.Level,
				RelPath:          it.RelPath,
				EntryPath:        w.ref.origPath,
				Occurrence:       occ,
				Bin:              binRel,
				OriginalFileInfo: origInfo,
				OriginalPos:      origLoc.PosSectors,
				OriginalUncmp:    origLoc.UncmpSize,
				OriginalCmp:      origLoc.CmpSize,
				OriginalSource:   origSource,
				PreviousFileInfo: oldInfos[occ],
				PreviousPos:      prevLoc.PosSectors,
				PreviousUncmp:    prevLoc.UncmpSize,
				PreviousCmp:      prevLoc.CmpSize,
				NewFileInfo:      newInfo,
				NewPos:           newLoc.PosSectors,
				NewUncmp:         newLoc.UncmpSize,
				NewCmp:           newLoc.CmpSize,
				ContentSHA256:    contentHash,
				At:               at,
			})
		}
	}

	if len(touched) == 0 {
		// Nada a gravar: os itens já estavam apontando para os mesmos bytes.
		committedOK = true
		return out, nil
	}

	// 2) cadeia de índices: do mais profundo para o de disco. Cada índice é
	// reconstruído UMA vez, já com todas as atualizações dos filhos.
	all := map[*core.FilelistIndex]bool{}
	for idx := range touched {
		for cur := idx; cur != nil; cur = cur.ParentIndex {
			all[cur] = true
		}
	}
	list := make([]*core.FilelistIndex, 0, len(all))
	for idx := range all {
		list = append(list, idx)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Level != list[j].Level {
			return list[i].Level > list[j].Level
		}
		return list[i].Path < list[j].Path
	})

	for _, idx := range list {
		data, err := idx.Coll.Build()
		if err != nil {
			return out, fmt.Errorf("reconstruindo %s: %w", core.IndexNameOf(idx), err)
		}
		// Sanidade: o índice precisa voltar a ser parseável.
		if _, err := fl.Parse(data, p.GameCode()); err != nil {
			return out, fmt.Errorf("índice reconstruído inválido (%s): %w", core.IndexNameOf(idx), err)
		}
		if idx.Level == 0 || idx.IndexBin == "" {
			plan.addWrite(idx.Path, data)
			continue
		}
		parent := idx.ParentIndex
		if parent == nil {
			return out, fmt.Errorf("índice embutido sem pai: %s", idx.Path)
		}
		_, compressed := parent.Coll.PathCompressionFold(idx.Virtual)
		pos, uncmp, cmp, err := plan.appendBlob(idx.IndexBin, data, compressed, false)
		if err != nil {
			return out, fmt.Errorf("gravando índice %s no pai: %w", core.IndexNameOf(idx), err)
		}
		if _, err := parent.Coll.SetAddressByPathFold(idx.Virtual, pos, uncmp, cmp); err != nil {
			return out, fmt.Errorf("reapontando índice %s no pai: %w", core.IndexNameOf(idx), err)
		}
	}

	// 3) confere que ninguém mexeu nos bins desde o planejamento.
	for bin, orig := range plan.snapshots {
		st, err := os.Stat(bin)
		if err != nil {
			return out, fmt.Errorf("white bin %s: %w", filepath.Base(bin), err)
		}
		if st.Size() != orig {
			return out, fmt.Errorf(
				"white bin %s mudou durante a importação (tamanho %d, esperado %d) — tente de novo",
				filepath.Base(bin), st.Size(), orig)
		}
	}

	// 3.5) diário do que VAI ser gravado, para reconciliar um crash.
	if err := writePendingManifest(part, plan); err != nil {
		return out, err
	}

	// 4) grava os bins (append), verificando o que os dados apontam.
	committed := map[string]bool{}
	for _, op := range plan.appends {
		if err := whitebin.AppendPayload(op.bin, op.offset, op.payload); err != nil {
			rollbackBins(plan.snapshots, committed)
			return out, fmt.Errorf("gravando em %s: %w", filepath.Base(op.bin), err)
		}
		committed[op.bin] = true
	}
	for _, op := range plan.appends {
		if !op.verify {
			continue
		}
		got, err := whitebin.ExtractAt(op.bin, uint64(op.offset/2048), op.uncmp, op.cmp)
		if err != nil {
			rollbackBins(plan.snapshots, committed)
			return out, fmt.Errorf("verificando gravação em %s: %w", filepath.Base(op.bin), err)
		}
		if !bytes.Equal(got, op.source) {
			rollbackBins(plan.snapshots, committed)
			return out, fmt.Errorf("verificação pós-gravação falhou em %s", filepath.Base(op.bin))
		}
	}

	// 5) grava os filelists de disco, com backup da versão anterior.
	var writtenFiles []writtenFilelist
	for _, path := range plan.order {
		orig, err := os.ReadFile(path)
		if err != nil {
			restoreWritten(writtenFiles)
			rollbackBins(plan.snapshots, committed)
			return out, fmt.Errorf("lendo filelist %s: %w", filepath.Base(path), err)
		}
		backup, err := ensureFilelistBackup(part, path, orig)
		if err != nil {
			restoreWritten(writtenFiles)
			rollbackBins(plan.snapshots, committed)
			return out, err
		}
		if err := writeFileAtomic(path, plan.writes[path]); err != nil {
			restoreWritten(writtenFiles)
			rollbackBins(plan.snapshots, committed)
			return out, fmt.Errorf("gravando filelist %s: %w", filepath.Base(path), err)
		}
		writtenFiles = append(writtenFiles, writtenFilelist{
			path:     path,
			backup:   backup,
			original: orig,
		})
	}

	// 6) journal de rollback. Falha aqui não desfaz a inserção (os dados já
	// estão no lugar); só registra que o "reverter" não terá a trilha.
	recordInsertManifest(part, plan, out, writtenFiles)

	committedOK = true
	InvalidateAfterFilelistWrite(part)
	return out, nil
}

// RestoreFilelistInserts desfaz as inserções da part. Com todos os filelists
// compatíveis, restaura o backup inteiro e trunca os bins; com mods externos,
// restaura somente as linhas registradas no ledger e não trunca.
func (s *FilelistService) RestoreFilelistInserts(part string) (common.FilelistRestoreResult, error) {
	return s.restoreFilelistInserts(part, false)
}

// filelistsCompatible informa se TODOS os filelists do ledger estão no último
// estado gravado pelo app (ou já no backup) e se o backup confere. Só nesse
// caso o fast path de restaurar o filelist inteiro é seguro.
func filelistsCompatible(man *insertManifest) bool {
	if man == nil {
		return false
	}
	for path := range man.Filelists {
		cur, err := os.ReadFile(path)
		if err != nil {
			return false
		}
		st := man.State[path]
		curHash := sha1Hex(cur)
		if st.LastWrittenSHA1 == "" || (curHash != st.LastWrittenSHA1 && curHash != st.BackupSHA1) {
			return false
		}
		backup := man.Filelists[path]
		raw, err := os.ReadFile(backup)
		if err != nil {
			return false
		}
		if st.BackupSHA1 != "" && sha1Hex(raw) != st.BackupSHA1 {
			return false
		}
	}
	return true
}

// restorePatches restaura somente as linhas registradas no ledger. É o caminho
// usado quando o filelist tem mods externos: o backup inteiro não pode ser
// restaurado sem apagar essas alterações.
func (s *FilelistService) restorePatches(part string, man *insertManifest, ledgerPath string) (common.FilelistRestoreResult, error) {
	part = config.NormalizePart(part)
	res := common.FilelistRestoreResult{Warnings: []string{}}
	p := parts.Get(part)
	gameRoot := config.GameRoot(part)
	if gameRoot == "" {
		return res, fmt.Errorf("filelist: instalação do jogo não configurada para %s", part)
	}
	disc := DiscoverPart(p)
	touched := map[*core.FilelistIndex]bool{}
	var applied []insertledger.PatchRecord
	var remaining []insertledger.PatchRecord

	for _, patch := range man.Patches {
		diskPath := filepath.Join(gameRoot, filepath.FromSlash(patch.Filelist))
		idx := findLiveIndex(disc, diskPath, patch.IndexVirtual)
		if idx == nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: índice não encontrado; linha preservada", patch.EntryPath))
			remaining = append(remaining, patch)
			continue
		}
		refs := idx.Coll.FindByPathFold(patch.EntryPath)
		if patch.Occurrence < 0 || patch.Occurrence >= len(refs) {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: ocorrência não encontrada; linha preservada", patch.EntryPath))
			remaining = append(remaining, patch)
			continue
		}
		cur := idx.Coll.Chunks[refs[patch.Occurrence].Chunk].Entries[refs[patch.Occurrence].Entry].FileInfo
		if !fileInfoMatchesNew(cur, patch) {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: linha alterada fora do app; preservada", patch.EntryPath))
			remaining = append(remaining, patch)
			continue
		}
		if patch.OriginalFileInfo == "" {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: linha original ausente no ledger; preservada", patch.EntryPath))
			remaining = append(remaining, patch)
			continue
		}
		ok, err := idx.Coll.SetFileInfoByPathFold(patch.EntryPath, patch.Occurrence, patch.OriginalFileInfo)
		if err != nil || !ok {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: não foi possível restaurar a linha; preservada", patch.EntryPath))
			remaining = append(remaining, patch)
			continue
		}
		applied = append(applied, patch)
		touched[idx] = true
	}

	if len(touched) > 0 {
		rp := newInsertPlan()
		all := map[*core.FilelistIndex]bool{}
		for idx := range touched {
			for cur := idx; cur != nil; cur = cur.ParentIndex {
				all[cur] = true
			}
		}
		list := make([]*core.FilelistIndex, 0, len(all))
		for idx := range all {
			list = append(list, idx)
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].Level != list[j].Level {
				return list[i].Level > list[j].Level
			}
			return list[i].Path < list[j].Path
		})
		for _, idx := range list {
			data, err := idx.Coll.Build()
			if err != nil {
				return res, fmt.Errorf("reconstruindo %s: %w", core.IndexNameOf(idx), err)
			}
			if _, err := fl.Parse(data, p.GameCode()); err != nil {
				return res, fmt.Errorf("índice reconstruído inválido (%s): %w", core.IndexNameOf(idx), err)
			}
			if idx.Level == 0 || idx.IndexBin == "" {
				rp.addWrite(idx.Path, data)
				continue
			}
			parent := idx.ParentIndex
			if parent == nil {
				return res, fmt.Errorf("índice embutido sem pai: %s", idx.Path)
			}
			_, compressed := parent.Coll.PathCompressionFold(idx.Virtual)
			pos, uncmp, cmp, err := rp.appendBlob(idx.IndexBin, data, compressed, false)
			if err != nil {
				return res, fmt.Errorf("gravando índice %s no pai: %w", core.IndexNameOf(idx), err)
			}
			if _, err := parent.Coll.SetAddressByPathFold(idx.Virtual, pos, uncmp, cmp); err != nil {
				return res, fmt.Errorf("reapontando índice %s no pai: %w", core.IndexNameOf(idx), err)
			}
		}

		for bin, orig := range rp.snapshots {
			st, err := os.Stat(bin)
			if err != nil {
				return res, fmt.Errorf("white bin %s: %w", filepath.Base(bin), err)
			}
			if st.Size() != orig {
				return res, fmt.Errorf("white bin %s mudou durante o restore (tamanho %d, esperado %d)", filepath.Base(bin), st.Size(), orig)
			}
		}
		for _, op := range rp.appends {
			if err := whitebin.AppendPayload(op.bin, op.offset, op.payload); err != nil {
				return res, fmt.Errorf("gravando em %s: %w", filepath.Base(op.bin), err)
			}
		}
		for _, path := range rp.order {
			if err := writeFileAtomic(path, rp.writes[path]); err != nil {
				return res, fmt.Errorf("gravando filelist %s: %w", filepath.Base(path), err)
			}
			// Não atualizar LastWrittenSHA1 aqui: o filelist continua com mods
			// externos, então uma nova tentativa deve permanecer no restore por
			// linha (o fast path restauraria o backup inteiro e apagaria mods).
			res.Filelists++
		}
		for bin, size := range rp.lens {
			man.BinLast[bin] = size
			man.BinMod[bin] = fileModUnix(bin)
		}
	}

	man.Patches = remaining
	if len(remaining) == 0 {
		for _, backup := range man.Filelists {
			_ = os.Remove(backup)
		}
		_ = os.Remove(ledgerPath)
	} else if len(applied) > 0 {
		man.UpdatedAt = time.Now().UTC()
		_ = saveInsertManifest(part, man)
	}

	res.Applied = res.Filelists
	InvalidateAfterFilelistWrite(part)
	return res, nil
}

// restoreFilelistInserts é o motor do restore. keepBackup mantém o manifesto e
// os backups depois de voltar ao pristine: é o usado ANTES de uma nova
// inserção, para o mesmo backup limpo servir de base em toda reinserção.
//
// O backup é sempre o da PRIMEIRA inserção (recordInsertManifest nunca
// sobrescreve o snapshot original); com keepBackup o ciclo fica "restaura do
// backup, aplica por cima e mantém o backup" — sem precisar adivinhar se o
// estado atual é original.
func (s *FilelistService) restoreFilelistInserts(part string, keepBackup bool) (common.FilelistRestoreResult, error) {
	part = config.NormalizePart(part)
	res := common.FilelistRestoreResult{Warnings: []string{}}

	unlock := lockPartWrite(part)
	defer unlock()

	man, path, err := LoadInsertManifest(part)
	if err != nil {
		return res, err
	}
	if man == nil {
		return res, nil
	}

	if !filelistsCompatible(man) {
		if len(man.Patches) > 0 {
			return s.restorePatches(part, man, path)
		}
		res.Warnings = append(res.Warnings,
			"filelist foi alterado fora do app e não há linhas originais no ledger; nada foi restaurado para não apagar mods")
		return res, nil
	}

	// 1) filelists de volta ao conteúdo original.
	paths := make([]string, 0, len(man.Filelists))
	for p := range man.Filelists {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	filelistFailed := false
	for _, p := range paths {
		// Reverter só é permitido quando o conteúdo atual é o último gravado
		// pelo app (ou já é o backup). Alteração externa não é descartada.
		if current, cerr := os.ReadFile(p); cerr == nil {
			if st, ok := man.State[p]; ok && st.LastWrittenSHA1 != "" {
				curHash := sha1Hex(current)
				if curHash != st.LastWrittenSHA1 && curHash != st.BackupSHA1 {
					res.Warnings = append(res.Warnings,
						fmt.Sprintf("%s foi alterado fora do app — não revertido; rebaseie primeiro",
							filepath.Base(p)))
					filelistFailed = true
					continue
				}
				if curHash == st.BackupSHA1 {
					// Já está no backup.
					res.Filelists++
					continue
				}
			}
		}
		backup := man.Filelists[p]
		data, rerr := os.ReadFile(backup)
		if rerr != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("backup ausente para %s: %v", filepath.Base(p), rerr))
			filelistFailed = true
			continue
		}
		if werr := writeFileAtomic(p, data); werr != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("restaurando %s: %v", filepath.Base(p), werr))
			filelistFailed = true
			continue
		}
		res.Filelists++
	}

	// 2) bins de volta ao tamanho original. Se QUALQUER filelist não voltou,
	// o truncamento é CANCELADO: um índice novo apontando para um setor que
	// deixou de existir quebraria o jogo.
	if filelistFailed {
		res.Warnings = append(res.Warnings,
			"white bins NÃO foram truncados porque um ou mais filelists não puderam ser restaurados")
	} else {
		bins := make([]string, 0, len(man.Bins))
		for b := range man.Bins {
			bins = append(bins, b)
		}
		sort.Strings(bins)
		for _, bin := range bins {
			orig := man.Bins[bin]
			st, serr := os.Stat(bin)
			if serr != nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %v", filepath.Base(bin), serr))
				continue
			}
			last, hasLast := man.BinLast[bin]
			switch {
			case st.Size() == orig:
				// já está no tamanho original
			case st.Size() < orig:
				res.Warnings = append(res.Warnings, fmt.Sprintf(
					"%s está menor que o original (%d < %d) — não truncado",
					filepath.Base(bin), st.Size(), orig))
			case hasLast && st.Size() != last:
				res.Warnings = append(res.Warnings, fmt.Sprintf(
					"%s mudou fora do app (%d ≠ último %d) — não truncado",
					filepath.Base(bin), st.Size(), last))
			default:
				if terr := os.Truncate(bin, orig); terr != nil {
					res.Warnings = append(res.Warnings, fmt.Sprintf("truncando %s: %v", filepath.Base(bin), terr))
					continue
				}
				res.Bins++
				res.Bytes += st.Size() - orig
			}
		}
	}

	// 3) limpa o journal e os backups SÓ quando tudo foi revertido E o
	// chamador quer o revert completo. Com avisos (ex.: bin menor que o
	// original), o manifesto fica para uma nova tentativa; antes de reinserir
	// (keepBackup) ele também fica, porque o backup pristine continua valendo.
	if len(res.Warnings) == 0 && !keepBackup {
		for _, backup := range man.Filelists {
			_ = os.Remove(backup)
		}
		if rerr := os.Remove(path); rerr != nil && !os.IsNotExist(rerr) {
			res.Warnings = append(res.Warnings, fmt.Sprintf("removendo manifesto: %v", rerr))
		}
	}
	res.Applied = res.Filelists + res.Bins

	InvalidateAfterFilelistWrite(part)
	return res, nil
}

// rollbackBins trunca os bins já gravados de volta ao tamanho original.
func rollbackBins(snapshots map[string]int64, committed map[string]bool) {
	for bin := range committed {
		orig, ok := snapshots[bin]
		if !ok {
			continue
		}
		if err := os.Truncate(bin, orig); err != nil {
			logging.Error("filelist: rollback falhou")
		}
	}
}

// writtenFilelist é um filelist já gravado nesta operação + o backup pristine
// e o conteúdo imediatamente anterior (para o rollback desta operação não
// desfazer inserções de execuções anteriores).
type writtenFilelist struct {
	path     string
	backup   string
	original []byte
}

// restoreWritten devolve os filelists já gravados ao conteúdo anterior DESTA
// operação.
func restoreWritten(files []writtenFilelist) {
	for _, f := range files {
		if f.original == nil {
			continue
		}
		_ = writeFileAtomic(f.path, f.original)
	}
}

// appendUnique adiciona s em out se ainda não estiver lá.
func appendUnique(out []string, s string) []string {
	for _, v := range out {
		if strings.EqualFold(v, s) {
			return out
		}
	}
	return append(out, s)
}

// writeFileAtomic escreve tmp + rename no mesmo diretório.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".fflist-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// filelistBackupPathFor calcula o caminho do .bak sem criar diretórios (usado
// também na leitura/reconciliação). A variante do filelist manda; o neutro
// entra só como LEITURA do backup legado quando ele existe.
func filelistBackupPathFor(part, path string) (string, error) {
	sum := sha1.Sum([]byte(strings.ToLower(filepath.Clean(path))))
	name := hex.EncodeToString(sum[:6]) + "-" + filepath.Base(path) + ".bak"
	variant := parts.Get(part).SiglaOf(filepath.Base(path))
	neutral := filepath.Join(config.PlatformPartRoot(config.Platform().String(), "mods", part), insertBackupDirName, name)
	if variant == "" {
		return neutral, nil
	}
	root, err := core.PartRootVariantPath("mods", part, variant)
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(root, insertBackupDirName, name)
	if _, serr := os.Stat(candidate); serr == nil {
		return candidate, nil
	}
	if _, serr := os.Stat(neutral); serr == nil {
		return neutral, nil
	}
	return candidate, nil
}

// filelistBackupPath devolve o caminho do .bak de um filelist de disco,
// criando a pasta de backup NA VARIANTE quando necessário. Sem variante não
// cria nada (o neutro é somente leitura de legado).
func filelistBackupPath(part, path string) (string, error) {
	variant := parts.Get(part).SiglaOf(filepath.Base(path))
	if variant == "" {
		return "", core.ErrNeutralReadOnly
	}
	root, err := core.PartRootVariant("mods", part, variant)
	if err != nil {
		return "", err
	}
	sum := sha1.Sum([]byte(strings.ToLower(filepath.Clean(path))))
	name := hex.EncodeToString(sum[:6]) + "-" + filepath.Base(path) + ".bak"
	p := filepath.Join(root, insertBackupDirName, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", fmt.Errorf("criando pasta de backup do filelist: %w", err)
	}
	return p, nil
}

// ensureFilelistBackup cria (uma vez) o backup do filelist antes de
// sobrescrevê-lo; se o backup já existe, devolve o caminho sem tocar nele
// (o primeiro backup é o pristine, o que interessa para o reverter).
func ensureFilelistBackup(part, path string, orig []byte) (string, error) {
	backup, err := filelistBackupPath(part, path)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(backup); err == nil {
		return backup, nil
	}
	if err := writeFileAtomic(backup, orig); err != nil {
		return "", fmt.Errorf("fazendo backup de %s: %w", filepath.Base(path), err)
	}
	return backup, nil
}

// storeFilelistBackup grava/reescreve o backup com o conteúdo dado. É o usado
// quando o app ADOTA o estado atual como nova base (sem backup ou rebase).
func storeFilelistBackup(part, path string, data []byte) (string, error) {
	backup, err := filelistBackupPath(part, path)
	if err != nil {
		return "", err
	}
	if err := writeFileAtomic(backup, data); err != nil {
		return "", fmt.Errorf("gravando backup de %s: %w", filepath.Base(path), err)
	}
	return backup, nil
}

// saveInsertManifest grava o ledger gob na raiz DA VARIANTE dona do manifesto.
// O neutro é somente leitura de legado: se o manifesto não pertence a nenhum
// áudio, nada é gravado (não cria estado neutro).
func saveInsertManifest(part string, man *insertManifest) error {
	variant := manifestOwnerVariant(part, man)
	if variant == "" {
		return nil
	}
	path, err := insertLedgerPath(part, variant)
	if err != nil {
		return err
	}
	led, err := ledgerFromManifest(part, man)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return insertledger.Save(path, led)
}

// manifestOwnerVariant devolve a sigla do primeiro caminho do manifesto (em
// ordem determinística). O manifesto é ÚNICO por part: ele mora na raiz da
// variante que governa, e o Load varre todas as variantes.
func manifestOwnerVariant(part string, man *insertManifest) string {
	if man == nil {
		return ""
	}
	p := parts.Get(part)
	paths := make([]string, 0, len(man.Filelists)+len(man.Bins)+len(man.Inserts))
	for path := range man.Filelists {
		paths = append(paths, path)
	}
	for path := range man.State {
		paths = append(paths, path)
	}
	for path := range man.Bins {
		paths = append(paths, path)
	}
	for path := range man.BinLast {
		paths = append(paths, path)
	}
	for _, rec := range man.Inserts {
		paths = append(paths, rec.Bin)
	}
	for _, rec := range man.Patches {
		paths = append(paths, rec.Filelist, rec.Bin)
	}
	for _, rec := range man.Blobs {
		paths = append(paths, rec.Bin)
	}
	if man.Pending != nil {
		for path := range man.Pending.Files {
			paths = append(paths, path)
		}
		for path := range man.Pending.Bins {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	for _, path := range paths {
		if v := p.SiglaOf(filepath.Base(path)); v != "" {
			return v
		}
	}
	for _, rec := range man.Patches {
		if p.SiglaLanguage(rec.Variant) != "" {
			return strings.ToLower(strings.TrimSpace(rec.Variant))
		}
	}
	for _, rec := range man.Blobs {
		if p.SiglaLanguage(rec.Variant) != "" {
			return strings.ToLower(strings.TrimSpace(rec.Variant))
		}
	}
	return ""
}

// fileModUnix devolve o mtime em UnixNano (0 se falhar).
func fileModUnix(path string) int64 {
	st, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return st.ModTime().UnixNano()
}

// InvalidateAfterFilelistWrite limpa TODOS os caches que dependem do
// filelist/white bin: árvore, índices embutidos, fontes, coleção de texto e
// índices de imagem. Sem isso a UI continuaria lendo as posições antigas.
//
// É exportado também para o apoio de testes, que monta instalações sintéticas
// e precisa começar de um cache limpo.
func InvalidateAfterFilelistWrite(part string) {
	filelistMu.Lock()
	filelistCache = map[string]*fl.Collection{}
	filelistMu.Unlock()

	embeddedMu.Lock()
	embeddedCache = map[string]*fl.Collection{}
	embeddedMu.Unlock()

	binsMu.Lock()
	for k := range binsCache {
		if strings.HasPrefix(k, part+"|") {
			delete(binsCache, k)
		}
	}
	binsMu.Unlock()

	sourcesMu.Lock()
	for k := range sourcesCache {
		if strings.HasPrefix(k, part+"|") {
			delete(sourcesCache, k)
		}
	}
	sourcesMu.Unlock()

	InvalidateImageContainerIndex(part)
	InvalidateImageFileIndex(part)
	invalidateBaselineCache(part)
	core.InvalidateCollection(part)
}

// ---- manifesto de rollback ----

const (
	insertManifestName  = "filelist-inserts.json"
	insertBackupDirName = ".filelist-backup"
)

type insertManifest struct {
	Version   int                            `json:"version"`
	PackageID string                         `json:"package_id,omitempty"`
	Status    string                         `json:"status,omitempty"`
	CreatedAt time.Time                      `json:"created_at"`
	UpdatedAt time.Time                      `json:"updated_at"`
	Bins      map[string]int64               `json:"bins"`
	BinLast   map[string]int64               `json:"bin_last_size,omitempty"`
	BinMod    map[string]int64               `json:"bin_last_mod_unix,omitempty"`
	Filelists map[string]string              `json:"filelists"`
	State     map[string]insertFilelistState `json:"filelist_state,omitempty"`
	Pending   *insertPending                 `json:"pending,omitempty"`
	Inserts   []insertRecord                 `json:"inserts"`
	Blobs     []insertledger.BlobRecord      `json:"-"`
	Patches   []insertledger.PatchRecord     `json:"-"`
}

// insertFilelistState guarda a identidade do backup e do último conteúdo
// gravado pelo app. É o que permite distinguir "inserção minha" de "mod
// externo" e decidir se o Reverter é seguro.
type insertFilelistState struct {
	BackupSHA1      string `json:"backup_sha1"`
	LastWrittenSHA1 string `json:"last_written_sha1"`
}

// insertPending é o diário mínimo de crash: os hashes/tamanhos que o insert
// VAI gravar. Na carga seguinte, se o estado atual já é o "next", o manifesto
// é finalizado; senão o Pending é descartado.
type insertPending struct {
	Files map[string]string `json:"files,omitempty"`
	Bins  map[string]int64  `json:"bins,omitempty"`
}

type insertRecord struct {
	RelPath    string `json:"rel_path"`
	Bin        string `json:"bin"`
	PosSectors uint64 `json:"pos_sectors"`
	UncmpSize  uint32 `json:"uncmp_size"`
	CmpSize    uint32 `json:"cmp_size"`
	Entries    int    `json:"entries"`
	At         string `json:"at"`
}

func insertManifestPath(part, variant string) (string, error) {
	root, err := core.PartRootVariantPath("mods", part, variant)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, insertManifestName), nil
}

func insertLedgerPath(part, variant string) (string, error) {
	root, err := core.PartRootVariantPath("mods", part, variant)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, InsertLedgerName), nil
}

// mergeInsertManifests junta os manifestos das variantes na visão única que o
// resto do serviço usa (o manifesto é gravado por variante dona, mas o estado
// em memória continua completo).
func mergeInsertManifests(dst, src *insertManifest) *insertManifest {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	maps.Copy(dst.Bins, src.Bins)
	maps.Copy(dst.BinLast, src.BinLast)
	maps.Copy(dst.BinMod, src.BinMod)
	maps.Copy(dst.Filelists, src.Filelists)
	maps.Copy(dst.State, src.State)
	dst.Inserts = append(dst.Inserts, src.Inserts...)
	dst.Blobs = append(dst.Blobs, src.Blobs...)
	dst.Patches = append(dst.Patches, src.Patches...)
	if src.Pending != nil {
		if dst.Pending == nil {
			dst.Pending = &insertPending{Files: map[string]string{}, Bins: map[string]int64{}}
		}
		maps.Copy(dst.Pending.Files, src.Pending.Files)
		maps.Copy(dst.Pending.Bins, src.Pending.Bins)
	}
	if src.UpdatedAt.After(dst.UpdatedAt) {
		dst.UpdatedAt = src.UpdatedAt
	}
	return dst
}

// LoadInsertManifest lê o manifesto das VARIANTES (o estado novo) e, se não
// houver nenhum, do neutro como LEGADO de leitura. O retorno é a visão única
// mesclada + o caminho do primeiro ledger encontrado.
func LoadInsertManifest(part string) (*insertManifest, string, error) {
	part = config.NormalizePart(part)
	var man *insertManifest
	foundPath := ""
	for _, variant := range parts.Get(part).Siglas() {
		ledgerPath, err := insertLedgerPath(part, variant)
		if err != nil {
			return nil, "", err
		}
		led, lerr := insertledger.Load(ledgerPath)
		if errors.Is(lerr, insertledger.ErrNotFound) {
			continue
		}
		if lerr != nil {
			return nil, ledgerPath, lerr
		}
		one, merr := manifestFromLedger(part, led)
		if merr != nil {
			return nil, ledgerPath, merr
		}
		reconcilePendingManifest(part, one)
		man = mergeInsertManifests(man, one)
		if foundPath == "" {
			foundPath = ledgerPath
		}
	}
	if man != nil {
		return man, foundPath, nil
	}

	// Legado: ledger neutro.
	ledgerPath, err := insertLedgerPath(part, core.SourceNeutral)
	if err != nil {
		return nil, "", err
	}
	if led, lerr := insertledger.Load(ledgerPath); lerr == nil {
		man, merr := manifestFromLedger(part, led)
		if merr != nil {
			return nil, ledgerPath, merr
		}
		reconcilePendingManifest(part, man)
		return man, ledgerPath, nil
	} else if !errors.Is(lerr, insertledger.ErrNotFound) {
		return nil, ledgerPath, lerr
	}

	// Migração somente-leitura do JSON v2 antigo (neutro). O formato canônico
	// passa a ser o gob na variante; o JSON é renomeado para .bak no fim.
	jsonPath, err := insertManifestPath(part, core.SourceNeutral)
	if err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ledgerPath, nil
		}
		return nil, jsonPath, err
	}
	var migrated insertManifest
	if err := json.Unmarshal(data, &migrated); err != nil {
		return nil, jsonPath, fmt.Errorf("manifesto de inserções ilegível: %w", err)
	}
	if migrated.Bins == nil {
		migrated.Bins = map[string]int64{}
	}
	if migrated.BinLast == nil {
		migrated.BinLast = map[string]int64{}
	}
	if migrated.BinMod == nil {
		migrated.BinMod = map[string]int64{}
	}
	if migrated.Filelists == nil {
		migrated.Filelists = map[string]string{}
	}
	if migrated.State == nil {
		migrated.State = map[string]insertFilelistState{}
	}
	if migrated.PackageID == "" {
		migrated.PackageID = defaultPackageID
	}
	if migrated.Status == "" {
		migrated.Status = insertledger.StatusInstalled
	}
	if migrated.CreatedAt.IsZero() {
		migrated.CreatedAt = time.Now().UTC()
	}
	if migrated.UpdatedAt.IsZero() {
		migrated.UpdatedAt = migrated.CreatedAt
	}
	reconcilePendingManifest(part, &migrated)
	if err := saveInsertManifest(part, &migrated); err != nil {
		return nil, jsonPath, fmt.Errorf("migrando manifesto para gob: %w", err)
	}
	_ = os.Rename(jsonPath, jsonPath+".bak")
	if owner := manifestOwnerVariant(part, &migrated); owner != "" {
		if ownerPath, perr := insertLedgerPath(part, owner); perr == nil {
			ledgerPath = ownerPath
		}
	}
	return &migrated, ledgerPath, nil
}

// reconcilePendingManifest resolve um insert interrompido: se os arquivos já
// estão no estado "next", finaliza; senão descarta o diário e mantém o estado
// antigo (o próximo insert trata o mesmo caminho como alteração de bin).
func reconcilePendingManifest(part string, man *insertManifest) {
	if man == nil || man.Pending == nil {
		return
	}
	ok := true
	for p, want := range man.Pending.Files {
		raw, err := os.ReadFile(p)
		if err != nil || sha1Hex(raw) != want {
			ok = false
			break
		}
	}
	if ok {
		for p, want := range man.Pending.Files {
			st := man.State[p]
			st.LastWrittenSHA1 = want
			if st.BackupSHA1 == "" {
				if backup, berr := filelistBackupPathFor(part, p); berr == nil {
					if raw, rerr := os.ReadFile(backup); rerr == nil {
						st.BackupSHA1 = sha1Hex(raw)
						if _, exists := man.Filelists[p]; !exists {
							man.Filelists[p] = backup
						}
					}
				}
			}
			man.State[p] = st
		}
		maps.Copy(man.BinLast, man.Pending.Bins)
	}
	man.Pending = nil
}

func sha1Hex(data []byte) string {
	sum := sha1.Sum(data)
	return hex.EncodeToString(sum[:])
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func emptyInsertManifest() *insertManifest {
	now := time.Now().UTC()
	return &insertManifest{
		Version:   3,
		PackageID: defaultPackageID,
		Status:    insertledger.StatusInstalled,
		CreatedAt: now,
		UpdatedAt: now,
		Bins:      map[string]int64{},
		BinLast:   map[string]int64{},
		BinMod:    map[string]int64{},
		Filelists: map[string]string{},
		State:     map[string]insertFilelistState{},
	}
}

func writePendingManifest(part string, plan *insertPlan) error {
	man, _, err := LoadInsertManifest(part)
	if err != nil {
		return err
	}
	if man == nil {
		man = emptyInsertManifest()
	}
	man.Version = 3
	man.Status = insertledger.StatusInstalling
	man.UpdatedAt = time.Now().UTC()
	man.Pending = &insertPending{
		Files: map[string]string{},
		Bins:  map[string]int64{},
	}
	for _, path := range plan.order {
		man.Pending.Files[path] = sha1Hex(plan.writes[path])
	}
	for bin := range plan.snapshots {
		man.Pending.Bins[bin] = plan.lens[bin]
	}
	return saveInsertManifest(part, man)
}

// recordInsertManifest grava/atualiza o journal. O snapshot dos bins e o
// backup dos filelists são mantidos da PRIMEIRA inserção: "reverter" volta ao
// estado pristine, não ao estado da última importação.
func recordInsertManifest(part string, plan *insertPlan, out []InsertOutcome, files []writtenFilelist) {
	man, _, err := LoadInsertManifest(part)
	if err != nil {
		logging.Error("filelist: manifesto de inserções: %v", err)
		return
	}
	if man == nil {
		man = emptyInsertManifest()
	}
	man.Version = 3
	man.Status = insertledger.StatusInstalled
	man.UpdatedAt = time.Now().UTC()
	man.Pending = nil
	for bin, orig := range plan.snapshots {
		if _, ok := man.Bins[bin]; !ok {
			man.Bins[bin] = orig
		}
		if size, ok := plan.lens[bin]; ok {
			man.BinLast[bin] = size
		}
		man.BinMod[bin] = fileModUnix(bin)
	}
	for _, f := range files {
		if _, ok := man.Filelists[f.path]; !ok {
			man.Filelists[f.path] = f.backup
		}
		backupRaw, rerr := os.ReadFile(f.backup)
		if rerr == nil {
			man.State[f.path] = insertFilelistState{
				BackupSHA1:      sha1Hex(backupRaw),
				LastWrittenSHA1: sha1Hex(plan.writes[f.path]),
			}
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, o := range out {
		if !o.Inserted {
			continue
		}
		bin := ""
		if len(o.Binaries) > 0 {
			bin = o.Binaries[0]
		}
		man.Inserts = append(man.Inserts, insertRecord{
			RelPath:    o.RelPath,
			Bin:        bin,
			PosSectors: o.PosSectors,
			UncmpSize:  o.UncmpSize,
			CmpSize:    o.CmpSize,
			Entries:    o.Entries,
			At:         now,
		})
	}
	for _, b := range plan.blobs {
		upsertBlob(man, b)
	}
	for _, p := range plan.patches {
		upsertPatch(man, p)
	}
	if err := saveInsertManifest(part, man); err != nil {
		logging.Error("filelist: gravando manifesto: %v", err)
	}
}
