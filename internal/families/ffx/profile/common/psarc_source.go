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

// Overlay de PSARC: a árvore do PS3 pode estar dentro de FFX_Data.psarc (o
// disco original) com algumas pastas soltas (LocKit, Sound, Video, tabelas de
// encoding). O app NÃO exige a extração: o archive aberto aqui serve de
// fallback de LEITURA para qualquer caminho relativo ao GameFilesRoot, e a
// listagem (ReadDir/Stat/Walk) mescla disco + entradas do archive.
//
// Prioridade: disco (inclusive mods/) > PSARC. Escrita continua só em mods/.

var (
	psarcMu     sync.RWMutex
	activePsarc *psarc.Archive
)

// SetPsarcArchive troca o archive ativo (fecha o anterior).
func SetPsarcArchive(a *psarc.Archive) {
	psarcMu.Lock()
	old := activePsarc
	activePsarc = a
	psarcMu.Unlock()
	if old != nil && old != a {
		_ = old.Close()
	}
}

// ClosePsarcArchive fecha o overlay (troca de pasta/plataforma).
func ClosePsarcArchive() { SetPsarcArchive(nil) }

// ActivePsarc devolve o archive ativo (nil quando não há overlay).
func ActivePsarc() *psarc.Archive {
	psarcMu.RLock()
	defer psarcMu.RUnlock()
	return activePsarc
}

// ReopenPsarcForRoot fecha o overlay atual e abre o PSARC da VERSÃO ativa na
// raiz apontada (pasta do jogo/USRDIR, PS3_GAME ou o próprio disc root). Sem
// archive correspondente, o app segue na árvore extraída em disco.
func ReopenPsarcForRoot(root string, version GameVersion) {
	if strings.TrimSpace(root) == "" {
		ClosePsarcArchive()
		return
	}
	name := "FFX_Data.psarc"
	if version == GameVersionFFX2 || version == GameVersionLastMiss {
		name = "FFX-2_Data.psarc"
	}
	dirs := []string{root, filepath.Join(root, DirData)}
	if d, ok := FindEntryCI(root, "PS3_GAME"); ok {
		dirs = append(dirs, filepath.Join(d, "USRDIR"))
	}
	if d, ok := FindEntryCI(root, "USRDIR"); ok {
		dirs = append(dirs, d)
	}
	seen := map[string]bool{}
	for _, dir := range dirs {
		key := strings.ToLower(filepath.Clean(dir))
		if seen[key] {
			continue
		}
		seen[key] = true
		p, ok := FindEntryCI(dir, name)
		if !ok {
			continue
		}
		a, err := psarc.Open(p)
		if err != nil {
			loggingService.Warn("psarc: não abriu %s: %v", p, err)
			continue
		}
		SetPsarcArchive(a)
		loggingService.Info("psarc: overlay ativo %s (%d entradas)", p, a.Header.FilesCount)
		return
	}
	loggingService.Info("psarc: nenhum FFX_Data.psarc/FFX-2_Data.psarc em %s (usando árvore em disco)", root)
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

// ReadDirMerged é o os.ReadDir com overlay do PSARC: entradas do disco +
// filhos do archive que não existem em disco (deduplicados por nome, sem
// caixa). Funciona também para diretório que existe SÓ no archive.
func ReadDirMerged(dir string) ([]fs.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	rel, ok := relFromRoot(dir)
	if !ok {
		return entries, err
	}
	if _, _, inPsarc := psarcStat(rel); !inPsarc {
		return entries, err
	}
	a := ActivePsarc()
	if a == nil {
		return entries, err
	}
	seen := make(map[string]bool, len(entries))
	for _, e := range entries {
		seen[strings.ToLower(e.Name())] = true
	}
	extra := make([]fs.DirEntry, 0, 8)
	for _, child := range a.Children(rel) {
		if seen[strings.ToLower(child.Name)] {
			continue
		}
		var size int64
		if !child.IsDir {
			if n, _, ok := a.Stat(rel + "/" + child.Name); ok {
				size = int64(n)
			}
		}
		extra = append(extra, psarcDirEntry{name: child.Name, dir: child.IsDir, size: size, mod: psarcModTime()})
	}
	if err != nil && len(extra) == 0 {
		return nil, err
	}
	return append(entries, extra...), nil
}

// StatMerged é o os.Stat com overlay do PSARC.
func StatMerged(path string) (fs.FileInfo, error) {
	info, err := os.Stat(path)
	if err == nil {
		return info, nil
	}
	rel, ok := relFromRoot(path)
	if !ok {
		return nil, err
	}
	size, isDir, ok := psarcStat(rel)
	if !ok {
		return nil, err
	}
	return psarcFileInfo{name: filepath.Base(path), size: int64(size), dir: isDir, mod: psarcModTime()}, nil
}

// WalkFilesMerged percorre os ARQUIVOS de root no disco + no PSARC, com o
// caminho relativo a root (slash). O callback recebe o rel e o tamanho.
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

	a := ActivePsarc()
	if a == nil {
		return
	}
	relRoot, ok := relFromRoot(root)
	if !ok {
		return
	}
	prefix := strings.ToLower(strings.Trim(filepath.ToSlash(relRoot), "/"))
	names := a.FilesUnder(prefix)
	for _, name := range names {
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
			fn(rel, int64(size))
		}
	}
}

// PsarcInfo é o retrato do overlay ativo (para log/snapshot da UI).
type PsarcInfo struct {
	Active  bool
	Path    string
	Entries uint32
}

// CurrentPsarcInfo devolve o overlay ativo (Active=false quando não há).
func CurrentPsarcInfo() PsarcInfo {
	psarcMu.RLock()
	defer psarcMu.RUnlock()
	if activePsarc == nil {
		return PsarcInfo{}
	}
	return PsarcInfo{Active: true, Path: activePsarc.Path(), Entries: activePsarc.Header.FilesCount}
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
