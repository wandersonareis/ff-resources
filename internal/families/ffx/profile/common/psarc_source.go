package common

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ffresources/internal/platform/psarc"
	"ffresources/internal/shared/logging"
)

// Overlay de PSARC: a árvore pode estar dentro de FFX_Data.psarc (PS3, um
// arquivo) ou FFX_Data_P1..P13/FFX-2_Data_P1..P8 (PS4, várias partes) com
// algumas pastas soltas (LocKit, Sound, Video, tabelas de encoding). O app
// NÃO exige a extração: o conjunto aberto aqui serve de fallback de LEITURA
// para qualquer caminho relativo ao GameFilesRoot, e a listagem
// (ReadDir/Stat/Walk) mescla disco + entradas dos archives.
//
// Prioridade: disco (inclusive mods/) > PSARC. Escrita continua só em mods/.

var (
	psarcMu     sync.RWMutex
	activePsarc *psarc.Set
)

// SetPsarcSet troca o conjunto ativo (fecha o anterior).
func SetPsarcSet(s *psarc.Set) {
	psarcMu.Lock()
	old := activePsarc
	activePsarc = s
	psarcMu.Unlock()
	if old != nil && old != s {
		_ = old.Close()
	}
}

// ClosePsarcArchive fecha o overlay (troca de pasta/plataforma).
func ClosePsarcArchive() { SetPsarcSet(nil) }

// ActivePsarc devolve o conjunto ativo (nil quando não há overlay).
func ActivePsarc() *psarc.Set {
	psarcMu.RLock()
	defer psarcMu.RUnlock()
	return activePsarc
}

// psarcCandidateSets devolve os conjuntos PSARC candidatos da VERSÃO na raiz
// apontada, na ordem de busca (raiz, data/, PS3_GAME/USRDIR, USRDIR). Um
// conjunto por pasta; o primeiro que ABRIR vira o overlay.
func psarcCandidateSets(root string, version GameVersion) [][]string {
	root = filepath.Clean(root)
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		root = filepath.Dir(root)
	}
	dirs := []string{root, filepath.Join(root, DirData)}
	if d, ok := FindEntryCI(root, "PS3_GAME"); ok {
		dirs = append(dirs, filepath.Join(d, "USRDIR"))
	}
	if d, ok := FindEntryCI(root, "USRDIR"); ok {
		dirs = append(dirs, d)
	}
	out := make([][]string, 0, len(dirs))
	seen := map[string]bool{}
	for _, dir := range dirs {
		key := strings.ToLower(filepath.Clean(dir))
		if seen[key] {
			continue
		}
		seen[key] = true

		var paths []string
		if CurrentPlatform() == PlatformPS4 {
			paths = PS4PartPaths(dir, version)
			// Repack do PS4 pode ter gerado o arquivo único: aceita como
			// fallback (mesmo leitor, sem partes).
			if len(paths) == 0 {
				if p, ok := PS3PsarcPath(dir, version); ok {
					paths = []string{p}
				}
			}
		} else if p, ok := PS3PsarcPath(dir, version); ok {
			paths = []string{p}
		}
		if len(paths) > 0 {
			out = append(out, paths)
		}
	}
	return out
}

// samePsarcPaths compara o conjunto ativo com um candidato, sem caixa
// (Windows) e com caminho limpo.
func samePsarcPaths(active, candidate []string) bool {
	if len(active) != len(candidate) {
		return false
	}
	for i := range active {
		if !strings.EqualFold(filepath.Clean(active[i]), filepath.Clean(candidate[i])) {
			return false
		}
	}
	return true
}

// RefreshPsarcForRoot reabre o overlay da árvore quando o conjunto ativo não
// corresponde mais à raiz/versão. É o gate do RELOAD: o usuário pode ter
// renomeado/movido o PSARC com o app aberto (o arquivo ausente no boot deixa
// `ActivePsarc()` nil e `ListRoots` vazio para sempre).
//
// Diferente de ReopenPsarcForRoot, NÃO fecha nem relê o TOC quando o conjunto
// aberto já é um dos candidatos — o reload pode ser chamado várias vezes.
func RefreshPsarcForRoot(root string, version GameVersion) {
	if strings.TrimSpace(root) == "" || CurrentPlatform() == PlatformSteam {
		ClosePsarcArchive()
		return
	}
	sets := psarcCandidateSets(root, version)
	if len(sets) == 0 {
		ClosePsarcArchive()
		return
	}
	if cur := ActivePsarc(); cur != nil {
		for _, candidate := range sets {
			if samePsarcPaths(cur.Paths(), candidate) {
				return
			}
		}
	}
	ReopenPsarcForRoot(root, version)
}

// ReopenPsarcForRoot fecha o overlay atual e abre o(s) PSARC da VERSÃO ativa
// na raiz apontada (pasta do jogo/USRDIR, PS3_GAME ou o próprio disc root).
// No PS4 abre TODAS as partes, em ordem natural, como um conjunto só. Sem
// archive correspondente, o app segue na árvore extraída em disco.
func ReopenPsarcForRoot(root string, version GameVersion) {
	if strings.TrimSpace(root) == "" {
		ClosePsarcArchive()
		return
	}
	if CurrentPlatform() == PlatformSteam {
		ClosePsarcArchive()
		return
	}
	root = filepath.Clean(root)
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		root = filepath.Dir(root)
	}
	for _, paths := range psarcCandidateSets(root, version) {
		set, err := psarc.OpenSet(paths)
		if err != nil {
			loggingService.Warn("psarc: não abriu %s: %v", strings.Join(paths, ", "), err)
			continue
		}
		SetPsarcSet(set)
		loggingService.Info("psarc: overlay ativo %s (%d parte(s), %d entradas)",
			set.Path(), set.Parts(), set.EntriesCount())
		for _, skipped := range set.Skipped() {
			loggingService.Warn("psarc: parte ignorada %s: %v", skipped.Path, skipped.Err)
		}
		return
	}
	loggingService.Info("psarc: nenhum PSARC da versão em %s (usando árvore em disco)", root)
	ClosePsarcArchive()
}

// relFromRoot devolve o caminho relativo ao GameFilesRoot com "/" (e false
// quando o caminho está fora da raiz).
func relFromRoot(p string) (string, bool) {
	root := filepath.Clean(GameFilesRoot)
	if root == "" || root == "." {
		return "", false
	}
	rel, err := filepath.Rel(root, filepath.Clean(p))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// psarcReadEntry lê uma entrada do archive ativo (com o lock de leitura, para
// o close de um reopen esperar).
func psarcReadEntry(rel string) ([]byte, bool) {
	psarcMu.RLock()
	defer psarcMu.RUnlock()
	if activePsarc == nil {
		return nil, false
	}
	data, err := activePsarc.Read(rel)
	if err != nil {
		return nil, false
	}
	return data, true
}

// psarcStat consulta o archive ativo.
func psarcStat(rel string) (size uint64, isDir, ok bool) {
	psarcMu.RLock()
	defer psarcMu.RUnlock()
	if activePsarc == nil {
		return 0, false, false
	}
	return activePsarc.Stat(rel)
}

// relFromRootOrTop devolve o relativo à raiz do jogo (GameFilesRoot); o
// próprio GameFilesRoot vira rel="" (ok=true), diferente de relFromRoot.
func relFromRootOrTop(p string) (string, bool) {
	if strings.EqualFold(filepath.Clean(p), filepath.Clean(GameFilesRoot)) {
		return "", true
	}
	return relFromRoot(p)
}

// ReadDirMerged é o os.ReadDir com overlay do PSARC e complemento de
// data/common: entradas do disco + PSARC + common que não existem antes
// (deduplicados por nome, sem caixa). Funciona também para diretório que só
// existe no archive/common.
func ReadDirMerged(dir string) ([]fs.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	rel, ok := relFromRootOrTop(dir)
	if !ok {
		return entries, err
	}
	seen := make(map[string]bool, len(entries))
	for _, e := range entries {
		seen[strings.ToLower(e.Name())] = true
	}
	extra := make([]fs.DirEntry, 0, 8)
	if a := ActivePsarc(); a != nil {
		if _, _, inPsarc := psarcStat(rel); inPsarc {
			for _, child := range a.Children(rel) {
				if seen[strings.ToLower(child.Name)] {
					continue
				}
				seen[strings.ToLower(child.Name)] = true
				var size int64
				if !child.IsDir {
					key := child.Name
					if rel != "" {
						key = rel + "/" + child.Name
					}
					if n, _, ok := a.Stat(key); ok {
						size = int64(n)
					}
				}
				extra = append(extra, psarcDirEntry{name: child.Name, dir: child.IsDir, size: size, mod: psarcModTime()})
			}
		}
	}
	commonDir := DataCommonDir()
	commonBase := commonDir
	if rel != "" {
		commonBase = filepath.Join(commonDir, filepath.FromSlash(rel))
	}
	if commonEntries, cerr := os.ReadDir(commonBase); cerr == nil {
		for _, e := range commonEntries {
			if seen[strings.ToLower(e.Name())] {
				continue
			}
			seen[strings.ToLower(e.Name())] = true
			extra = append(extra, e)
		}
	}
	if err != nil && len(extra) == 0 {
		return nil, err
	}
	return append(entries, extra...), nil
}

// StatMerged é o os.Stat com overlay do PSARC e complemento de data/common.
func StatMerged(path string) (fs.FileInfo, error) {
	info, err := os.Stat(path)
	if err == nil {
		return info, nil
	}
	rel, ok := relFromRootOrTop(path)
	if !ok {
		return nil, err
	}
	if size, isDir, ok := psarcStat(rel); ok {
		return psarcFileInfo{name: filepath.Base(path), size: int64(size), dir: isDir, mod: psarcModTime()}, nil
	}
	commonBase := DataCommonDir()
	if rel != "" {
		commonBase = filepath.Join(commonBase, filepath.FromSlash(rel))
	}
	if info, cerr := os.Stat(commonBase); cerr == nil {
		return info, nil
	}
	if p, ok := resolveCommonPath(rel); ok {
		if info, cerr := os.Stat(p); cerr == nil {
			return info, nil
		}
	}
	return nil, err
}

// WalkFilesMerged percorre os ARQUIVOS de root no disco + no PSARC + no
// data/common, com o caminho relativo a root (slash). O callback recebe o rel
// e o tamanho.
func WalkFilesMerged(root string, fn func(rel string, size int64)) {
	seen := map[string]bool{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		seen[strings.ToLower(rel)] = true
		var size int64
		if info, ierr := d.Info(); ierr == nil {
			size = info.Size()
		}
		fn(rel, size)
		return nil
	})

	relRoot, ok := relFromRootOrTop(root)
	if !ok {
		return
	}
	prefix := strings.ToLower(strings.Trim(filepath.ToSlash(relRoot), "/"))
	if a := ActivePsarc(); a != nil {
		for _, name := range a.FilesUnder(prefix) {
			rel := name
			if prefix != "" {
				rel = strings.TrimPrefix(name, prefix+"/")
				if rel == name {
					continue
				}
			}
			if seen[strings.ToLower(rel)] {
				continue
			}
			if size, _, ok := a.Stat(name); ok {
				seen[strings.ToLower(rel)] = true
				fn(rel, int64(size))
			}
		}
	}

	// data/common: mesma árvore relativa a root.
	commonBase := DataCommonDir()
	if relRoot != "" {
		commonBase = filepath.Join(commonBase, filepath.FromSlash(relRoot))
	}
	_ = filepath.WalkDir(commonBase, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(commonBase, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if seen[strings.ToLower(rel)] {
			return nil
		}
		seen[strings.ToLower(rel)] = true
		var size int64
		if info, ierr := d.Info(); ierr == nil {
			size = info.Size()
		}
		fn(rel, size)
		return nil
	})
}

// PsarcInfo é o retrato do overlay ativo (para log/snapshot da UI).
type PsarcInfo struct {
	Active  bool
	Path    string
	Parts   int
	Entries uint32
	Size    int64
}

// CurrentPsarcInfo devolve o overlay ativo (Active=false quando não há).
func CurrentPsarcInfo() PsarcInfo {
	psarcMu.RLock()
	defer psarcMu.RUnlock()
	if activePsarc == nil {
		return PsarcInfo{}
	}
	return PsarcInfo{
		Active:  true,
		Path:    activePsarc.Path(),
		Parts:   activePsarc.Parts(),
		Entries: uint32(activePsarc.EntriesCount()),
		Size:    activePsarc.Size(),
	}
}

// psarcModTime devolve o mtime do archive ativo (carimbo dos arquivos do
// overlay; o conteúdo do PSARC não muda entre leituras).
func psarcModTime() time.Time {
	psarcMu.RLock()
	defer psarcMu.RUnlock()
	if activePsarc == nil {
		return time.Time{}
	}
	return activePsarc.ModTime()
}

// psarcFileInfo implementa fs.FileInfo para entradas do PSARC.
type psarcFileInfo struct {
	name string
	size int64
	dir  bool
	mod  time.Time
}

func (f psarcFileInfo) Name() string       { return f.name }
func (f psarcFileInfo) Size() int64        { return f.size }
func (f psarcFileInfo) ModTime() time.Time { return f.mod }
func (f psarcFileInfo) IsDir() bool        { return f.dir }
func (f psarcFileInfo) Sys() any           { return nil }
func (f psarcFileInfo) Mode() fs.FileMode {
	if f.dir {
		return fs.ModeDir | 0o755
	}
	return 0o644
}

// psarcDirEntry implementa fs.DirEntry para entradas do PSARC.
type psarcDirEntry struct {
	name string
	dir  bool
	size int64
	mod  time.Time
}

func (e psarcDirEntry) Name() string { return e.name }
func (e psarcDirEntry) IsDir() bool  { return e.dir }
func (e psarcDirEntry) Type() fs.FileMode {
	if e.dir {
		return fs.ModeDir
	}
	return 0
}
func (e psarcDirEntry) Info() (fs.FileInfo, error) {
	return psarcFileInfo{name: e.name, size: e.size, dir: e.dir, mod: e.mod}, nil
}
