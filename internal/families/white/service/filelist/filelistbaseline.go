package filelist

// BASELINE do filelist com mods externos.
//
// O app não exige o “original” do jogo. Ele escolhe, POR CAMINHO:
//   - a entrada do backup pristine do app, quando o caminho não mudou fora do
//     app (evita comparar a tradução já inserida com ela mesma);
//   - a entrada do filelist atual, quando o caminho mudou fora do app;
//   - data/partN, quando o caminho não está no filelist.
//
// O conflito também é por caminho: um mod externo em outro arquivo não abre
// modal nem interrompe a tradução.

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

// FilelistConflictError é devolvido pelo insert quando um alvo mudou fora do
// app e o chamador não escolheu rebase.
type FilelistConflictError struct {
	Conflict dto.FilelistConflict
}

func (e *FilelistConflictError) Error() string {
	if e == nil {
		return "filelist: conflito de alteração externa"
	}
	if e.Conflict.Message != "" {
		return e.Conflict.Message
	}
	return "filelist: alvo alterado fora do app; rebase ou abort"
}

type baselineView struct {
	sources           *core.SourceIndex
	paths             map[string]core.UnitSource
	pathsByVariant    map[string]map[string]core.UnitSource
	external          map[string]bool
	externalByVariant map[string]map[string]bool
	warnings          []string
}

func invalidateBaselineCache(env *common.Env, part string) {
	if env != nil {
		env.ResetStores()
	}
}

func baselineViewFor(env *common.Env, part string) *baselineView {
	part = common.NormalizePartID(part)
	dataRoot, _ := env.DataRoot("data")
	modsRoot, _ := env.DataRoot("mods")
	st := stateFor(env)
	key := part + "|" + env.GameRoot(part) + "|" + dataRoot + "|" + env.CommonPartRoot(part) + "|" + modsRoot
	st.baselineMu.Lock()
	if v, ok := st.baselineCache[key]; ok {
		st.baselineMu.Unlock()
		return v
	}
	st.baselineMu.Unlock()

	v := buildBaselineView(env, part)
	st.baselineMu.Lock()
	st.baselineCache[key] = v
	st.baselineMu.Unlock()
	return v
}

// backupFilelistLoader lê os .bak do manifesto. Um filelist sem backup usa o
// vivo (ele não foi modificado pelo app, ou o backup se perdeu).
type backupFilelistLoader struct {
	part     string
	game     fl.GameCode
	backups  map[string]string
	disk     map[string]*fl.Collection
	embedded map[string]*fl.Collection
	warnings []string
}

func newBackupFilelistLoader(part string, man *insertManifest) *backupFilelistLoader {
	l := &backupFilelistLoader{
		part:     part,
		game:     parts.Get(part).GameCode(),
		backups:  map[string]string{},
		disk:     map[string]*fl.Collection{},
		embedded: map[string]*fl.Collection{},
	}
	if man != nil {
		for p, b := range man.Filelists {
			l.backups[filepath.Clean(p)] = b
		}
	}
	return l
}

func (l *backupFilelistLoader) LoadDisk(env *common.Env, path string) (*fl.Collection, error) {
	clean := filepath.Clean(path)
	if c, ok := l.disk[clean]; ok {
		return c, nil
	}
	backup := l.backups[clean]
	if backup != "" {
		if _, err := os.Stat(backup); err != nil {
			l.warnings = append(l.warnings,
				fmt.Sprintf("filelist: backup ausente para %s; usando o estado atual", filepath.Base(clean)))
			backup = ""
		}
	}
	var (
		c   *fl.Collection
		err error
	)
	if backup != "" {
		var raw []byte
		raw, err = os.ReadFile(backup)
		if err == nil {
			c, err = fl.Parse(raw, l.game)
		}
	}
	if c == nil || err != nil {
		c, err = LoadFilelist(env, path, l.part)
	}
	if err != nil {
		return nil, err
	}
	l.disk[clean] = c
	return c, nil
}

func (l *backupFilelistLoader) LoadEmbedded(env *common.Env, parent *core.FilelistIndex, virtual string) (*fl.Collection, error) {
	if parent == nil {
		return nil, fmt.Errorf("indice pai invalido")
	}
	key := parent.Path + "#" + virtual
	if c, ok := l.embedded[key]; ok {
		return c, nil
	}
	c, err := readEmbeddedIndexRaw(parent, virtual, l.game)
	if err != nil {
		return nil, err
	}
	l.embedded[key] = c
	return c, nil
}

func buildBaselineView(env *common.Env, part string) *baselineView {
	p := parts.Get(part)
	view := &baselineView{
		paths:             map[string]core.UnitSource{},
		pathsByVariant:    map[string]map[string]core.UnitSource{},
		external:          map[string]bool{},
		externalByVariant: map[string]map[string]bool{},
		sources:           &core.SourceIndex{Units: map[string]map[string]core.UnitSource{}, ByVariant: map[string]map[string]map[string]core.UnitSource{}},
	}
	if env.GameRoot(p.ID()) == "" {
		return view
	}

	man, _, err := LoadInsertManifest(env, part)
	if err != nil {
		logging.Warn("filelist: lendo manifesto de baseline: %v", err)
	}

	currentDisc := DiscoverPart(env, p)
	currentPaths := BuildFileSources(env, p, currentDisc.Indexes)

	if man != nil && len(man.Filelists) > 0 {
		loader := newBackupFilelistLoader(part, man)
		backupDisc := DiscoverPartWith(env, p, loader)
		backupPaths := BuildFileSources(env, p, backupDisc.Indexes)
		view.warnings = append(view.warnings, loader.warnings...)
		if manifestHasExternalChange(man) {
			view.paths, view.external = mergeBaselinePaths(env, part, currentPaths, backupPaths, man)
		} else {
			// Só inserções do app: o backup já é a visão correta e o merge
			// por caminho (O(n²) em filelist grande) é desnecessário.
			view.paths = backupPaths
		}
	} else {
		// Sem backup: não há o que comparar. Evita o merge O(n²) no jogo real.
		view.paths = currentPaths
	}

	// Visão por áudio: cada filelist é resolvido separadamente. O merge
	// continua sendo por caminho, mas só entre índices da mesma sigla.
	for _, variant := range p.Siglas(env.Platform()) {
		currentV := BuildFileSourcesVariant(env, p, currentDisc.Indexes, variant)
		if man != nil && len(man.Filelists) > 0 {
			loader := newBackupFilelistLoader(part, man)
			backupDisc := DiscoverPartWith(env, p, loader)
			backupV := BuildFileSourcesVariant(env, p, backupDisc.Indexes, variant)
			if manifestHasExternalChange(man) {
				paths, external := mergeBaselinePaths(env, part, currentV, backupV, man)
				view.pathsByVariant[variant] = paths
				view.externalByVariant[variant] = external
			} else {
				view.pathsByVariant[variant] = backupV
			}
		} else {
			view.pathsByVariant[variant] = currentV
		}
	}
	view.sources = unitSourcesFromPaths(view.paths)
	for variant, paths := range view.pathsByVariant {
		idx := unitSourcesFromPaths(paths)
		for unitID, byLang := range idx.ByVariant {
			byVar := view.sources.ByVariant[unitID]
			if byVar == nil {
				byVar = map[string]map[string]core.UnitSource{}
				view.sources.ByVariant[unitID] = byVar
			}
			byVar[variant] = byLang[variant]
		}
	}
	for key := range view.external {
		view.warnings = append(view.warnings,
			fmt.Sprintf("filelist: %s mudou fora do app; usando o estado atual", key))
	}
	return view
}

// manifestHasExternalChange verifica, pelo hash dos filelists, se algum deles
// mudou fora do app. Sem State (manifesto v1) assume que não — o próximo
// insert grava o State e a detecção passa a valer.
func manifestHasExternalChange(man *insertManifest) bool {
	if man == nil {
		return false
	}
	for path, st := range man.State {
		if st.LastWrittenSHA1 == "" {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return true
		}
		cur := sha1Hex(raw)
		if cur != st.LastWrittenSHA1 && cur != st.BackupSHA1 {
			return true
		}
	}
	return false
}

func sameFileLocation(a, b core.UnitSource) bool {
	la, oka := unitSourceLocation(a)
	lb, okb := unitSourceLocation(b)
	if !oka || !okb {
		return false
	}
	return la.PosSectors == lb.PosSectors &&
		la.UncmpSize == lb.UncmpSize &&
		la.CmpSize == lb.CmpSize
}

func unitSourceLocation(s core.UnitSource) (fl.FileLocation, bool) {
	if s.Coll == nil || strings.TrimSpace(s.VPath) == "" {
		return fl.FileLocation{}, false
	}
	refs := s.Coll.FindByPathFold(s.VPath)
	if len(refs) == 0 {
		return fl.FileLocation{}, false
	}
	loc, err := fl.ParseFileInfo(s.Coll.Chunks[refs[0].Chunk].Entries[refs[0].Entry].FileInfo)
	if err != nil {
		return fl.FileLocation{}, false
	}
	return loc, true
}

func appOwnedLocation(env *common.Env, part string, s core.UnitSource, man *insertManifest) bool {
	if man == nil {
		return false
	}
	norm := normalizeInsertRel(s.Rel)
	gameRoot := env.GameRoot(part)
	for _, rec := range slices.Backward(man.Patches) {

		if normalizeInsertRel(rec.RelPath) != norm {
			continue
		}
		if rec.Bin != "" && s.Bin != "" && gameRoot != "" {
			if rel, err := relTo(gameRoot, s.Bin); err == nil && !strings.EqualFold(rec.Bin, rel) {
				continue
			}
		}
		loc, ok := unitSourceLocation(s)
		if !ok {
			return false
		}
		if loc.PosSectors == rec.NewPos &&
			loc.UncmpSize == rec.NewUncmp &&
			loc.CmpSize == rec.NewCmp {
			return true
		}
	}
	for _, rec := range slices.Backward(man.Inserts) {

		if normalizeInsertRel(rec.RelPath) != norm {
			continue
		}
		if rec.Bin != "" && s.Bin != "" && !strings.EqualFold(rec.Bin, s.Bin) {
			continue
		}
		loc, ok := unitSourceLocation(s)
		if !ok {
			return false
		}
		return loc.PosSectors == rec.PosSectors &&
			loc.UncmpSize == rec.UncmpSize &&
			loc.CmpSize == rec.CmpSize
	}
	for _, b := range man.Blobs {
		if b.Bin == "" || s.Bin == "" || gameRoot == "" {
			continue
		}
		rel, err := relTo(gameRoot, s.Bin)
		if err != nil || !strings.EqualFold(b.Bin, rel) {
			continue
		}
		loc, ok := unitSourceLocation(s)
		if !ok {
			return false
		}
		if loc.PosSectors == b.PosSectors &&
			loc.UncmpSize == b.UncmpSize &&
			loc.CmpSize == b.CmpSize {
			return true
		}
	}
	return false
}

func mergeBaselinePaths(env *common.Env, part string, current, backup map[string]core.UnitSource, man *insertManifest) (map[string]core.UnitSource, map[string]bool) {
	keys := make([]string, 0, len(current)+len(backup))
	seen := map[string]bool{}
	for k := range current {
		seen[k] = true
		keys = append(keys, k)
	}
	for k := range backup {
		if !seen[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	out := make(map[string]core.UnitSource, len(keys))
	external := map[string]bool{}
	for _, k := range keys {
		cur, curOK := current[k]
		bak, bakOK := backup[k]
		switch {
		case bakOK && (!curOK || sameFileLocation(bak, cur) || appOwnedLocation(env, part, cur, man)):
			out[k] = bak
		case curOK:
			out[k] = cur
			if bakOK && !sameFileLocation(bak, cur) && !appOwnedLocation(env, part, cur, man) {
				external[k] = true
			}
		case bakOK:
			out[k] = bak
		}
	}
	return out, external
}

func unitSourcesFromPaths(paths map[string]core.UnitSource) *core.SourceIndex {
	idx := &core.SourceIndex{
		Units:     map[string]map[string]core.UnitSource{},
		ByVariant: map[string]map[string]map[string]core.UnitSource{},
	}
	keys := make([]string, 0, len(paths))
	for k := range paths {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		src := paths[k]
		unitID, lang, ok := core.FilelistUnitID(src.Rel)
		if !ok {
			continue
		}
		langs := idx.Units[unitID]
		if langs == nil {
			langs = map[string]core.UnitSource{}
			idx.Units[unitID] = langs
		}
		if _, exists := langs[lang]; !exists {
			langs[lang] = src
		}
		if src.Variant == "" {
			continue
		}
		byVar := idx.ByVariant[unitID]
		if byVar == nil {
			byVar = map[string]map[string]core.UnitSource{}
			idx.ByVariant[unitID] = byVar
		}
		byLang := byVar[src.Variant]
		if byLang == nil {
			byLang = map[string]core.UnitSource{}
			byVar[src.Variant] = byLang
		}
		if _, exists := byLang[lang]; !exists {
			byLang[lang] = src
		}
	}
	return idx
}

// BaselineSources devolve o índice unidade→idioma→fonte já na visão por
// caminho (backup para caminho limpo, atual para caminho externo).
func BaselineSources(env *common.Env, part string) *core.SourceIndex {
	return baselineViewFor(env, part).sources
}

// BaselineSourcesVariant devolve a visão de baseline do áudio indicado. A
// variante vazia cai na visão neutra/padrão.
func BaselineSourcesVariant(env *common.Env, part, variant string) *core.SourceIndex {
	return baselineViewFor(env, part).sources
}

// BaselineWarnings devolve os avisos da visão de baseline.
func BaselineWarnings(env *common.Env, part string) []string {
	return append([]string(nil), baselineViewFor(env, part).warnings...)
}

// ReadBaselineFilelistBytes lê um caminho interno na visão de baseline.
func ReadBaselineFilelistBytes(env *common.Env, part, rel string) ([]byte, error) {
	return ReadBaselineFilelistBytesVariant(env, part, rel, "")
}

// ReadBaselineFilelistBytesVariant lê um caminho na visão do áudio indicado.
// variant vazio cai na visão neutra/padrão.
func ReadBaselineFilelistBytesVariant(env *common.Env, part, rel, variant string) ([]byte, error) {
	key := normalizeInsertRel(rel)
	if key == "" {
		return nil, fmt.Errorf("filelist: caminho vazio")
	}
	view := baselineViewFor(env, part)
	src, ok := view.paths[key]
	if variant != "" {
		if paths := view.pathsByVariant[variant]; paths != nil {
			src, ok = paths[key]
		}
	}
	if !ok || src.Bin == "" || src.Coll == nil {
		return nil, fmt.Errorf("filelist: %s não encontrado", rel)
	}
	return core.ReadSource(src)
}

// BaselineImageContainerRel resolve o caminho canônico de um container na
// visão de baseline (usado pelo lote de imagens por caminho).
func BaselineImageContainerRel(env *common.Env, part, dir string) (string, bool) {
	return BaselineImageContainerRelVariant(env, part, dir, "")
}

// BaselineImageContainerRelVariant resolve o container na visão do áudio
// indicado. Variante vazia cai na visão neutra/padrão.
func BaselineImageContainerRelVariant(env *common.Env, part, dir, variant string) (string, bool) {
	part = common.NormalizePartID(part)
	want := core.NormalizeImageRel(dir)
	if want == "" {
		return "", false
	}
	view := baselineViewFor(env, part)
	paths := view.paths
	if variant != "" {
		if byVariant := view.pathsByVariant[variant]; byVariant != nil {
			paths = byVariant
		}
	}
	for _, src := range paths {
		rel := src.Rel
		if rel == "" {
			continue
		}
		if !core.IsContainerExt(rel) {
			continue
		}
		if core.NormalizeImageRel(rel) == want {
			return rel, true
		}
	}
	return "", false
}

// BaselineContainerForPayload localiza o container pareado com um .imgb na
// visão de baseline (backup/atual). Devolve o caminho canônico e os bytes.
func BaselineContainerForPayload(env *common.Env, part, payloadRel string) (string, []byte, error) {
	part = common.NormalizePartID(part)
	payloadKey := core.NormalizeImageRel(payloadRel)
	if payloadKey == "" {
		return "", nil, fmt.Errorf("caminho do .imgb vazio")
	}
	view := baselineViewFor(env, part)
	candidates := make([]string, 0, 2)
	for key, src := range view.paths {
		rel := src.Rel
		if rel == "" {
			rel = key
		}
		if !core.IsContainerExt(rel) {
			continue
		}
		if core.NormalizeImageRel(core.ImagePairPath(rel)) != payloadKey {
			continue
		}
		candidates = append(candidates, rel)
	}
	if len(candidates) == 0 {
		return "", nil, fmt.Errorf("tabela do .imgb não encontrada: %s", payloadRel)
	}
	sort.Strings(candidates)
	rel := candidates[0]
	raw, err := ReadBaselineFilelistBytes(env, part, rel)
	if err != nil {
		return "", nil, err
	}
	if _, err := core.ImageRecordsFromRaw(part, rel, raw); err != nil {
		return "", nil, fmt.Errorf("tabela %s inválida: %v", rel, err)
	}
	return rel, raw, nil
}

// ConflictForUnit checa os caminhos de uma unidade de texto.
func ConflictForUnit(env *common.Env, part string, u *core.TextUnit) dto.FilelistConflict {
	return ConflictForUnitVariant(env, part, u, "")
}

// ConflictForUnitVariant só considera o filelist do áudio indicado.
func ConflictForUnitVariant(env *common.Env, part string, u *core.TextUnit, variant string) dto.FilelistConflict {
	if u == nil {
		return dto.FilelistConflict{}
	}
	rels := make([]string, 0, len(u.Sources))
	for _, src := range u.Sources {
		if src.Rel != "" {
			rels = append(rels, src.Rel)
		}
	}
	return CheckFilelistConflictVariant(env, part, rels, variant)
}

// MergeFilelistConflict acumula alvos de conflito sem duplicar.
func MergeFilelistConflict(dst *dto.FilelistConflict, src dto.FilelistConflict) {
	if dst == nil || !src.Changed {
		return
	}
	seen := map[string]bool{}
	keyOf := func(t dto.FilelistConflictTarget) string {
		return strings.ToLower(t.Variant) + "|" + normalizeInsertRel(t.RelPath)
	}
	for _, t := range dst.Targets {
		seen[keyOf(t)] = true
	}
	for _, t := range src.Targets {
		key := keyOf(t)
		if key == "|" || seen[key] {
			continue
		}
		seen[key] = true
		dst.Targets = append(dst.Targets, t)
	}
	if len(dst.Targets) > 0 {
		dst.Changed = true
		dst.Message = fmt.Sprintf(
			"filelist: %d alvo(s) do import mudaram fora do app; rebase ou abort",
			len(dst.Targets))
	}
}

// CheckFilelistConflict devolve os ALVOS do import cuja entrada mudou fora do
// app. Caminhos não mencionados não entram no conflito.
func CheckFilelistConflict(env *common.Env, part string, rels []string) dto.FilelistConflict {
	return CheckFilelistConflictVariant(env, part, rels, "")
}

// CheckFilelistConflictVariant devolve os alvos do áudio indicado cuja entrada
// mudou fora do app. variant vazio usa a visão neutra/padrão.
func CheckFilelistConflictVariant(env *common.Env, part string, rels []string, variant string) dto.FilelistConflict {
	part = common.NormalizePartID(part)
	view := baselineViewFor(env, part)
	paths := view.paths
	external := view.external
	if variant != "" {
		if pv := view.pathsByVariant[variant]; pv != nil {
			paths = pv
			external = view.externalByVariant[variant]
		}
	}
	conflict := dto.FilelistConflict{Targets: []dto.FilelistConflictTarget{}}
	seen := map[string]bool{}
	for _, rel := range rels {
		key := normalizeInsertRel(rel)
		if key == "" || !external[key] || seen[key] {
			continue
		}
		seen[key] = true
		src := paths[key]
		conflict.Targets = append(conflict.Targets, dto.FilelistConflictTarget{
			RelPath: src.Rel,
			Variant: variant,
			Bin:     src.Bin,
			Reason:  "entrada do filelist mudou fora do app",
		})
	}
	if len(conflict.Targets) > 0 {
		conflict.Changed = true
		conflict.Message = fmt.Sprintf(
			"filelist: %d alvo(s) do import mudaram fora do app; rebase ou abort",
			len(conflict.Targets))
	}
	return conflict
}

// rebaseBaselineTargets adota o estado atual dos filelists que contêm os alvos
// do conflito. É executado no insert, já sob lockPartWrite.
func rebaseBaselineTargets(env *common.Env, part string, targets []dto.FilelistConflictTarget) error {
	part = common.NormalizePartID(part)
	man, _, err := LoadInsertManifest(env, part)
	if err != nil {
		return err
	}
	if man == nil {
		man = emptyInsertManifest()
	}
	p := parts.Get(part)
	rebased := map[string]bool{}
	for _, t := range targets {
		for _, ref := range findInsertTargetsForVariant(env, p, t.RelPath, t.Variant) {
			disk := ref.idx
			for disk != nil && disk.Level > 0 {
				disk = disk.ParentIndex
			}
			if disk == nil || disk.Path == "" || rebased[disk.Path] {
				continue
			}
			if err := rebaseOneFilelist(env, part, man, disk.Path); err != nil {
				return err
			}
			rebased[disk.Path] = true
		}
	}
	if len(rebased) > 0 {
		man.Inserts = nil
		kept := man.Patches[:0]
		for _, patch := range man.Patches {
			abs := filepath.Clean(filepath.Join(env.GameRoot(part), filepath.FromSlash(patch.Filelist)))
			if !rebased[abs] {
				kept = append(kept, patch)
			}
		}
		man.Patches = kept
		man.UpdatedAt = time.Now().UTC()
	}
	if err := saveInsertManifest(env, part, man); err != nil {
		return err
	}
	InvalidateAfterFilelistWrite(env, part)
	return nil
}

func rebaseOneFilelist(env *common.Env, part string, man *insertManifest, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("lendo filelist %s: %w", filepath.Base(path), err)
	}
	backup, err := storeFilelistBackup(env, part, path, raw)
	if err != nil {
		return err
	}
	man.Filelists[path] = backup
	man.State[path] = insertFilelistState{
		BackupSHA1:      sha1Hex(raw),
		LastWrittenSHA1: sha1Hex(raw),
	}
	// Adota o tamanho atual de todos os bins conhecidos. Assim um mod externo
	// que cresceu um bin não é truncado por um Reverter posterior.
	_, bins := ScanPartFiles(env, parts.Get(part))
	for _, bin := range bins {
		if st, serr := os.Stat(bin); serr == nil {
			man.Bins[bin] = st.Size()
			man.BinLast[bin] = st.Size()
			man.BinMod[bin] = st.ModTime().UnixNano()
		}
	}
	for bin := range man.Bins {
		if st, serr := os.Stat(bin); serr == nil {
			man.Bins[bin] = st.Size()
			man.BinLast[bin] = st.Size()
			man.BinMod[bin] = st.ModTime().UnixNano()
		}
	}
	return nil
}
