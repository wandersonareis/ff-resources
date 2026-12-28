package common

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ffresources/internal/platform/psarc"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/logging"
	"ffresources/internal/shared/modslayout"
	"ffresources/internal/shared/textkey"
)

// EnvConfig é a configuração imutável de UMA árvore/operação do FFX.
// A construção de um Env não toca estado global: cada operação (UI com a
// árvore ativa, export multi por plataforma, preload, teste) pode ter o seu.
type EnvConfig struct {
	Root        string
	Platform    Platform
	Version     GameVersion
	ModsEnabled bool
	// ModsRoot é a raiz configurada (config ModsLocation). Vazio deriva
	// <Root>/mods.
	ModsRoot string
	// ExportsRoot é a raiz configurada dos artefatos (ExportsLocation).
	// Vazio deriva <ModsRoot>/exports.
	ExportsRoot string
	// NSWTitleSegment é "<TITLE_ID>/romfs". Vazio usa o fallback constante.
	NSWTitleSegment string
	// DataCommonDir é o complemento data/common. Vazio usa <ExecDir>/data/common.
	DataCommonDir string
	// TranslatedRoot é a raiz configurada de tradução (TranslateLocation).
	// Vazio deriva <ModsRoot>/translated.
	TranslatedRoot string
	// GameExeLocation é o executável do jogo configurado (ou a pasta romfs
	// do dump no NSW). Vazio = nenhum .vbf configurado.
	GameExeLocation string
	// PlatformLocations é o snapshot dos caminhos configurados por
	// plataforma (chave = Platform.String()).
	PlatformLocations map[string]string
	PSARC             *psarc.Set
	VBF               *VBFSource
}

// VBFSource é o overlay de leitura de UM .vbf. É imutável depois de criado;
// não existe escopo global nem serialização entre leitores diferentes.
type VBFSource struct {
	overlay map[string][]byte
	decode  func(string) ([]byte, bool)
}

// Env é o contexto explícito do FFX. Os campos de configuração são
// imutáveis; stores/caches pertencem ao Env (StoreFor) e nunca são
// compartilhados entre contextos.
type Env struct {
	cfg    EnvConfig
	stores *storeRegistry
}

type storeRegistry struct {
	mu sync.Mutex
	m  map[string]any
}

func NewEnv(cfg EnvConfig) *Env {
	cfg.Root = strings.TrimSpace(cfg.Root)
	if cfg.Root != "" {
		cfg.Root = filepath.Clean(cfg.Root)
	}
	if cfg.Platform == "" {
		cfg.Platform = PlatformSteam
	}
	if cfg.Version.String() == "" {
		cfg.Version = GameVersionFFX
	}
	cfg.ModsRoot = strings.TrimSpace(cfg.ModsRoot)
	if cfg.ModsRoot != "" {
		cfg.ModsRoot = filepath.Clean(cfg.ModsRoot)
	}
	cfg.ExportsRoot = strings.TrimSpace(cfg.ExportsRoot)
	if cfg.ExportsRoot != "" {
		cfg.ExportsRoot = filepath.Clean(cfg.ExportsRoot)
	}
	cfg.NSWTitleSegment = strings.TrimSpace(cfg.NSWTitleSegment)
	if cfg.NSWTitleSegment == "" {
		cfg.NSWTitleSegment = ResolveNSWTitleSegment("")
	}
	cfg.DataCommonDir = strings.TrimSpace(cfg.DataCommonDir)
	if cfg.DataCommonDir == "" {
		cfg.DataCommonDir = filepath.Join(GetExecDir(), DirData, "common")
	}
	cfg.TranslatedRoot = strings.TrimSpace(cfg.TranslatedRoot)
	if cfg.TranslatedRoot != "" {
		cfg.TranslatedRoot = filepath.Clean(cfg.TranslatedRoot)
	}
	cfg.GameExeLocation = strings.TrimSpace(cfg.GameExeLocation)
	if cfg.PlatformLocations != nil {
		cp := make(map[string]string, len(cfg.PlatformLocations))
		for k, v := range cfg.PlatformLocations {
			cp[k] = v
		}
		cfg.PlatformLocations = cp
	}
	return &Env{
		cfg:    cfg,
		stores: &storeRegistry{m: map[string]any{}},
	}
}

// StoreFor devolve (criando uma vez) um valor ligado ao contexto. É o
// substituto dos singletons de cache/store: cada Env tem os seus.
func StoreFor[T any](e *Env, key string, init func() T) T {
	if e == nil {
		panic("common: StoreFor com Env nil")
	}
	e.stores.mu.Lock()
	defer e.stores.mu.Unlock()
	if v, ok := e.stores.m[key]; ok {
		return v.(T)
	}
	v := init()
	e.stores.m[key] = v
	return v
}

func (e *Env) Root() string            { return e.cfg.Root }
func (e *Env) Platform() Platform      { return e.cfg.Platform }
func (e *Env) Version() GameVersion    { return e.cfg.Version }
func (e *Env) ModsEnabled() bool       { return e.cfg.ModsEnabled }
func (e *Env) NSWTitleSegment() string { return e.cfg.NSWTitleSegment }
func (e *Env) DataCommonDir() string   { return e.cfg.DataCommonDir }
func (e *Env) GameExeLocation() string { return e.cfg.GameExeLocation }
func (e *Env) PSARC() *psarc.Set       { return e.cfg.PSARC }

// PlatformLocation devolve o caminho configurado (snapshot) da plataforma.
func (e *Env) PlatformLocation(p Platform) string {
	if e == nil || e.cfg.PlatformLocations == nil {
		return ""
	}
	return strings.TrimSpace(e.cfg.PlatformLocations[p.String()])
}

// Config devolve uma cópia do snapshot de configuração (para derivar
// contextos de operação sem tocar no estado do processo).
func (e *Env) Config() EnvConfig {
	cfg := e.cfg
	if cfg.PlatformLocations != nil {
		cp := make(map[string]string, len(cfg.PlatformLocations))
		for k, v := range cfg.PlatformLocations {
			cp[k] = v
		}
		cfg.PlatformLocations = cp
	}
	return cfg
}

// TranslatedRoot devolve a raiz de tradução configurada ou <ModsRoot>/translated.
func (e *Env) TranslatedRoot() string {
	if e.cfg.TranslatedRoot != "" {
		return e.cfg.TranslatedRoot
	}
	if root := e.ModsRoot(); root != "" {
		return DefaultTranslatedDir(root)
	}
	return ""
}

// TranslatedTextRoot é a raiz de textos traduzidos: <TranslatedRoot>/text.
func (e *Env) TranslatedTextRoot() string {
	return filepath.Join(e.TranslatedRoot(), TranslatedTextSubdir)
}

// TranslatedImagesRoot é a raiz de imagens traduzidas: <TranslatedRoot>/images.
func (e *Env) TranslatedImagesRoot() string {
	return filepath.Join(e.TranslatedRoot(), TranslatedImagesSubdir)
}

const (
	TranslatedTextSubdir   = "text"
	TranslatedImagesSubdir = "images"
)

// WithVersion devolve uma cópia do contexto com outra versão (e o PSARC
// correspondente, quando reaberto explicitamente via ReopenPSARC).
func (e *Env) WithVersion(version GameVersion) *Env {
	cfg := e.cfg
	cfg.Version = version
	return &Env{cfg: cfg, stores: e.stores}
}

// WithVBF instala um overlay de .vbf neste contexto. O Env devolvido é uma
// cópia imutável; o original não é alterado.
func (e *Env) WithVBF(overlay map[string][]byte, decode func(string) ([]byte, bool)) *Env {
	normalized := make(map[string][]byte, len(overlay))
	for k, v := range overlay {
		normalized[vbfKey(k)] = v
	}
	cfg := e.cfg
	cfg.VBF = &VBFSource{overlay: normalized, decode: decode}
	return &Env{cfg: cfg, stores: e.stores}
}

func (e *Env) VBFActive() bool {
	return e != nil && e.cfg.VBF != nil
}

func (e *Env) vbfLookup(p string) ([]byte, bool) {
	if e == nil || e.cfg.VBF == nil {
		return nil, false
	}
	if data, ok := e.cfg.VBF.overlay[vbfKey(p)]; ok {
		return data, true
	}
	if e.cfg.VBF.decode == nil {
		return nil, false
	}
	return e.cfg.VBF.decode(p)
}

// WithPSARC devolve uma cópia com o conjunto informado (sem fechar o antigo).
func (e *Env) WithPSARC(set *psarc.Set) *Env {
	cfg := e.cfg
	cfg.PSARC = set
	return &Env{cfg: cfg, stores: e.stores}
}

// Close fecha o PSARC do contexto (quando houver).
func (e *Env) Close() {
	if e != nil && e.cfg.PSARC != nil {
		_ = e.cfg.PSARC.Close()
	}
}

// ModsRoot devolve a raiz de mods configurada ou <Root>/mods.
func (e *Env) ModsRoot() string {
	if e.cfg.ModsRoot != "" {
		return e.cfg.ModsRoot
	}
	if e.cfg.Root == "" {
		return ""
	}
	return filepath.Join(e.cfg.Root, ModsFolderName)
}

func (e *Env) modsLayout() modslayout.Layout {
	binarySegment := e.cfg.Platform.String()
	if e.cfg.Platform == PlatformNSW {
		binarySegment = filepath.Join(binarySegment, filepath.FromSlash(e.cfg.NSWTitleSegment))
	}
	return modslayout.NewWithBinarySegment(e.ModsRoot(), e.cfg.Platform.String(), binarySegment, e.cfg.ExportsRoot)
}

func (e *Env) ModsDirFor() string { return e.modsLayout().PlatformDir() }

func (e *Env) ModsImagesRoot() string { return e.modsLayout().ImagesDir() }

func (e *Env) ModsExportsDir() string { return e.modsLayout().ExportsDir() }

func (e *Env) ModsPathFor(rel string) string { return e.modsLayout().PathFor(rel) }

func (e *Env) ResolveModsCIPath(rel string) (string, bool) {
	rel = filepath.FromSlash(strings.TrimPrefix(strings.ReplaceAll(rel, "\\", "/"), "/"))
	return resolvePathCIFrom(e.ModsDirFor(), rel)
}

func (e *Env) getModdedFile(path string) string {
	rel := filepath.FromSlash(strings.TrimPrefix(strings.ReplaceAll(path, "\\", "/"), "/"))
	return filepath.Join(e.ModsDirFor(), rel)
}

func (e *Env) getRealFile(path string) string {
	return filepath.Join(e.cfg.Root, path)
}

func (e *Env) ResolvePathCI(rel string) (string, bool) {
	return resolvePathCIFrom(e.cfg.Root, rel)
}

func (e *Env) resolveCommonPath(rel string) (string, bool) {
	root := e.DataCommonDir()
	if strings.TrimSpace(root) == "" {
		return "", false
	}
	rel = filepath.FromSlash(strings.TrimPrefix(strings.ReplaceAll(rel, "\\", "/"), "/"))
	if strings.TrimSpace(rel) == "" {
		return "", false
	}
	exact := filepath.Join(root, rel)
	if _, err := os.Stat(exact); err == nil {
		return exact, true
	}
	return resolvePathCIFrom(root, rel)
}

func (e *Env) DataPlatformDir(platform Platform) string {
	return filepath.Join(GetExecDir(), DirData, platform.String())
}

func (e *Env) HasLocalData() bool {
	return DirHasFiles(e.DataPlatformDir(e.cfg.Platform)) || DirHasFiles(e.DataCommonDir())
}

// FileSource e as constantes ficam em file_accessor.go; os métodos abaixo
// resolvem caminhos no contexto.
func (e *Env) NewFileAccessor(path string) (FileAccessor, error) {
	return e.NewFileAccessorFrom(path, SourcePreferred)
}

func (e *Env) NewFileAccessorFrom(path string, src FileSource) (FileAccessor, error) {
	if src.IsVbfSource() {
		if filepath.IsAbs(path) {
			return FileAccessor{}, fmt.Errorf("fonte %s não aceita caminho absoluto: %s", src, path)
		}
		return e.newVbfAccessor(path, src)
	}

	resolvedPath, err := e.resolvePathFrom(path, src)
	if err != nil {
		return FileAccessor{}, err
	}

	fileInfo, exists := getFileInfo(resolvedPath)
	if !exists {
		if ci, ok := e.resolvePathCIForSource(path, src); ok {
			resolvedPath = ci
			fileInfo, exists = getFileInfo(ci)
		}
	}
	if !exists && !src.IsVbfSource() && src != SourceMods {
		if size, isDir, ok := e.psarcStat(path); ok {
			if isDir {
				return FileAccessor{
					RootPath:     path,
					ResolvedPath: resolvedPath,
					Info:         psarcFileInfo{name: filepath.Base(path), dir: true, mod: e.psarcModTime()},
					Exists:       true,
					psarc:        true,
					source:       src,
					env:          e,
				}, nil
			}
			return FileAccessor{
				RootPath:     path,
				ResolvedPath: "psarc:" + filepath.ToSlash(path),
				Info:         psarcFileInfo{name: filepath.Base(path), size: int64(size), mod: e.psarcModTime()},
				Size:         int64(size),
				Exists:       true,
				psarc:        true,
				source:       src,
				env:          e,
			}, nil
		}
	}

	if !exists && !src.IsVbfSource() && src != SourceMods && !filepath.IsAbs(path) {
		if p, ok := e.resolveCommonPath(path); ok {
			resolvedPath = p
			foundInfo, found := getFileInfo(p)
			if found {
				fileInfo, exists = foundInfo, true
			}
		}
	}

	return FileAccessor{
		RootPath:     path,
		ResolvedPath: resolvedPath,
		Info:         fileInfo,
		Size:         getFileSize(fileInfo),
		Exists:       exists,
		source:       src,
		env:          e,
	}, nil
}

func (e *Env) NewRealFileAccessor(path string) (FileAccessor, error) {
	return e.NewFileAccessorFrom(path, SourceData)
}

func (e *Env) resolvePathFrom(path string, src FileSource) (string, error) {
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	switch src {
	case SourceData:
		return e.getRealFile(path), nil
	case SourceMods:
		return e.getModdedFile(path), nil
	case SourceVbf, SourceVbfPreferred:
		return vbfPathFor(path), nil
	default:
		if !e.cfg.ModsEnabled {
			return e.getRealFile(path), nil
		}
		moddedPath := e.getModdedFile(path)
		if fileExists(moddedPath) {
			return moddedPath, nil
		}
		return e.getRealFile(path), nil
	}
}

func (e *Env) resolvePathCIForSource(path string, src FileSource) (string, bool) {
	if filepath.IsAbs(path) {
		return "", false
	}
	rel := filepath.FromSlash(path)
	switch src {
	case SourceMods:
		return e.ResolveModsCIPath(rel)
	case SourceData:
		return e.ResolvePathCI(rel)
	default:
		if p, ok := e.ResolveModsCIPath(rel); ok {
			return p, true
		}
		return e.ResolvePathCI(rel)
	}
}

func (e *Env) newVbfAccessor(p string, src FileSource) (FileAccessor, error) {
	acc := FileAccessor{RootPath: p, ResolvedPath: vbfPathFor(p), source: src, vbf: true, env: e}
	if src == SourceVbfPreferred && e.cfg.ModsEnabled {
		modsPath := e.getModdedFile(filepath.FromSlash(p))
		if info, err := os.Stat(modsPath); err == nil && !info.IsDir() {
			acc.ResolvedPath = modsPath
			acc.Info = info
			acc.Size = info.Size()
			acc.Exists = true
			acc.vbf = false
			return acc, nil
		}
	}
	if data, ok := e.vbfLookup(p); ok {
		acc.mem = data
		acc.Size = int64(len(data))
		acc.Exists = true
	}
	return acc, nil
}

func (e *Env) StampFileFrom(rel string, src FileSource) (FileStamp, bool) {
	acc, err := e.NewFileAccessorFrom(rel, src)
	if err != nil || !acc.Exists {
		return FileStamp{}, false
	}
	return FileStamp{
		Path:    acc.ResolvedPath,
		Size:    acc.Size,
		ModTime: acc.Info.ModTime(),
	}, true
}

func (e *Env) StampFile(rel string) (FileStamp, bool) {
	return e.StampFileFrom(rel, SourcePreferred)
}

// ---- PSARC ----

func (e *Env) ActivePsarc() *psarc.Set { return e.cfg.PSARC }

func (e *Env) psarcReadEntry(rel string) ([]byte, bool) {
	if e == nil || e.cfg.PSARC == nil {
		return nil, false
	}
	data, err := e.cfg.PSARC.Read(rel)
	if err != nil {
		return nil, false
	}
	return data, true
}

func (e *Env) psarcStat(rel string) (size uint64, isDir, ok bool) {
	if e == nil || e.cfg.PSARC == nil {
		return 0, false, false
	}
	return e.cfg.PSARC.Stat(rel)
}

func (e *Env) psarcModTime() time.Time {
	if e == nil || e.cfg.PSARC == nil {
		return time.Time{}
	}
	return e.cfg.PSARC.ModTime()
}

func (e *Env) PsarcInfo() PsarcInfo {
	if e == nil || e.cfg.PSARC == nil {
		return PsarcInfo{}
	}
	return PsarcInfo{
		Active:  true,
		Path:    e.cfg.PSARC.Path(),
		Parts:   e.cfg.PSARC.Parts(),
		Entries: uint32(e.cfg.PSARC.EntriesCount()),
		Size:    e.cfg.PSARC.Size(),
	}
}

func (e *Env) relFromRoot(p string) (string, bool) {
	root := filepath.Clean(e.cfg.Root)
	if root == "" || root == "." {
		return "", false
	}
	rel, err := filepath.Rel(root, filepath.Clean(p))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

func (e *Env) relFromRootOrTop(p string) (string, bool) {
	if strings.EqualFold(filepath.Clean(p), filepath.Clean(e.cfg.Root)) {
		return "", true
	}
	return e.relFromRoot(p)
}

func (e *Env) ReadDirMerged(dir string) ([]fs.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	rel, ok := e.relFromRootOrTop(dir)
	if !ok {
		return entries, err
	}
	seen := make(map[string]bool, len(entries))
	for _, entry := range entries {
		seen[strings.ToLower(entry.Name())] = true
	}
	extra := make([]fs.DirEntry, 0, 8)
	if a := e.ActivePsarc(); a != nil {
		if _, _, inPsarc := e.psarcStat(rel); inPsarc {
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
				extra = append(extra, psarcDirEntry{name: child.Name, dir: child.IsDir, size: size, mod: e.psarcModTime()})
			}
		}
	}
	commonBase := e.DataCommonDir()
	if rel != "" {
		commonBase = filepath.Join(commonBase, filepath.FromSlash(rel))
	}
	if commonEntries, cerr := os.ReadDir(commonBase); cerr == nil {
		for _, entry := range commonEntries {
			if seen[strings.ToLower(entry.Name())] {
				continue
			}
			seen[strings.ToLower(entry.Name())] = true
			extra = append(extra, entry)
		}
	}
	if err != nil && len(extra) == 0 {
		return nil, err
	}
	return append(entries, extra...), nil
}

func (e *Env) StatMerged(path string) (fs.FileInfo, error) {
	info, err := os.Stat(path)
	if err == nil {
		return info, nil
	}
	rel, ok := e.relFromRootOrTop(path)
	if !ok {
		return nil, err
	}
	if size, isDir, ok := e.psarcStat(rel); ok {
		return psarcFileInfo{name: filepath.Base(path), size: int64(size), dir: isDir, mod: e.psarcModTime()}, nil
	}
	commonBase := e.DataCommonDir()
	if rel != "" {
		commonBase = filepath.Join(commonBase, filepath.FromSlash(rel))
	}
	if info, cerr := os.Stat(commonBase); cerr == nil {
		return info, nil
	}
	if p, ok := e.resolveCommonPath(rel); ok {
		if info, cerr := os.Stat(p); cerr == nil {
			return info, nil
		}
	}
	return nil, err
}

func (e *Env) WalkFilesMerged(root string, fn func(rel string, size int64)) {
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

	relRoot, ok := e.relFromRootOrTop(root)
	if !ok {
		return
	}
	prefix := strings.ToLower(strings.Trim(filepath.ToSlash(relRoot), "/"))
	if a := e.ActivePsarc(); a != nil {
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

	commonBase := e.DataCommonDir()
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

func (e *Env) ResolveSourceLocation(rel string) SourceLocation {
	rel = normalizeRel(rel)
	if rel == "" {
		return SourceLocation{}
	}
	if abs, ok := e.ResolvePathCI(filepath.FromSlash(rel)); ok {
		if real, ok := e.relFromRoot(abs); ok {
			return SourceLocation{Rel: real, Path: abs, Exists: true}
		}
	}
	if a := e.ActivePsarc(); a != nil {
		if i, ok := a.Lookup(rel); ok {
			name := strings.TrimPrefix(filepath.ToSlash(a.EntryAt(i).Name), "/")
			if name != "" {
				return SourceLocation{Rel: name, Exists: true, Psarc: true}
			}
		}
	}
	if abs, ok := e.resolveCommonPath(rel); ok {
		if relCommon, rerr := filepath.Rel(e.DataCommonDir(), abs); rerr == nil {
			relCommon = filepath.ToSlash(relCommon)
			if relCommon != "." && !strings.HasPrefix(relCommon, "../") {
				return SourceLocation{Rel: relCommon, Path: abs, Exists: true}
			}
		}
	}
	if e.VBFActive() {
		if _, ok := e.vbfLookup(rel); ok {
			return SourceLocation{Rel: rel, Exists: true}
		}
	}
	return SourceLocation{}
}

func (e *Env) ModsPathForSource(rel string) (string, bool) {
	rel = normalizeRel(rel)
	if rel == "" {
		return "", false
	}
	loc := e.ResolveSourceLocation(rel)
	if !loc.Exists {
		return "", false
	}
	if existing, ok := e.ResolveModsCIPath(filepath.FromSlash(rel)); ok {
		return existing, true
	}
	return e.ModsPathFor(loc.Rel), true
}

func (e *Env) CheckWritablePath(path string) error {
	clean := filepath.Clean(path)
	if strings.EqualFold(filepath.Ext(clean), ".vbf") {
		return fmt.Errorf("%w: %s", ErrVbfImmutable, clean)
	}
	target := strings.ToLower(clean)
	if withinDir(e.ModsRoot(), target) {
		return nil
	}
	if e.cfg.Root == "" {
		return nil
	}
	if !withinDir(e.cfg.Root, target) {
		return nil
	}
	return fmt.Errorf(
		"gravação fora do mods bloqueada: %s (data/ e o .vbf são somente leitura; destino válido é o ModsRoot)",
		clean)
}

func (e *Env) WriteBytesToFileAnywhere(path string, data []byte) error {
	CreateDirectories(path)
	err := os.WriteFile(path, data, 0644)
	e.recordWrite(path, len(data), err)
	return err
}

func (e *Env) WriteBytesToFile(path string, data []byte) error {
	if err := e.CheckWritablePath(path); err != nil {
		e.recordWrite(path, len(data), err)
		return err
	}
	return e.WriteBytesToFileAnywhere(path, data)
}

func (e *Env) RecordWrites(fn func()) (records []WriteRecord) {
	return e.recordWrites(fn)
}

func (e *Env) recordWrite(path string, n int, err error) {
	e.deliverWrite(WriteRecord{Path: path, Bytes: n, Err: err})
}

func (e *Env) ModsRelative(version GameVersion, path string) (loc, pattern string) {
	if dir := e.ModsDirFor(); dir != "" {
		for _, code := range SupportedLanguageCodes() {
			prefix := filepath.Join(dir, filepath.FromSlash(GetLocalizationRootForVersion(version, code)))
			if rel, ok := trimPathPrefix(path, prefix); ok {
				if rel == "" {
					return code, ""
				}
				return code, filepath.ToSlash(rel)
			}
		}
	}
	return "", path
}

func (e *Env) ArtifactOptions(langs []string) formatters.Options {
	return artifactOptionsFor(e.cfg.Platform, e.CheckWritablePath, langs)
}

func (e *Env) TextArtifactOptions(version GameVersion, langs []string) formatters.Options {
	opts := e.ArtifactOptions(langs)
	opts.RowKey = e.TextRowKey(version)
	return opts
}

func (e *Env) TextRowKey(version GameVersion) formatters.RowKeyFunc {
	return func(entry dto.FileEntry, row dto.TextRow, locale string) (string, error) {
		key, err := e.TextRowKeyOf(version, entry, row, locale)
		if err != nil {
			return "", err
		}
		return key.String(), nil
	}
}

func (e *Env) TextRowKeyOf(version GameVersion, entry dto.FileEntry, row dto.TextRow, locale string) (textkey.Key, error) {
	return textRowKeyOf(e.cfg.Platform, version, entry, row, locale)
}

// psarcCandidateSets devolve os conjuntos PSARC candidatos da versão/plataforma
// na ordem de busca (raiz, data/, PS3_GAME/USRDIR, USRDIR).
func psarcCandidateSetsFor(root string, platform Platform, version GameVersion) [][]string {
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
		if platform == PlatformPS4 {
			paths = PS4PartPaths(dir, version)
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

// ReopenPSARC devolve uma cópia do contexto com o(s) PSARC da versão/raiz
// abertos (ou sem overlay quando não há archive/plataforma Steam).
func (e *Env) ReopenPSARC() *Env {
	out := e.WithPSARC(nil)
	if strings.TrimSpace(e.cfg.Root) == "" || e.cfg.Platform == PlatformSteam {
		return out
	}
	root := filepath.Clean(e.cfg.Root)
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		root = filepath.Dir(root)
	}
	for _, paths := range psarcCandidateSetsFor(root, e.cfg.Platform, e.cfg.Version) {
		set, err := psarc.OpenSet(paths)
		if err != nil {
			loggingService.Warn("psarc: não abriu %s: %v", strings.Join(paths, ", "), err)
			continue
		}
		out = e.WithPSARC(set)
		loggingService.Info("psarc: overlay ativo %s (%d parte(s), %d entradas)",
			set.Path(), set.Parts(), set.EntriesCount())
		for _, skipped := range set.Skipped() {
			loggingService.Warn("psarc: parte ignorada %s: %v", skipped.Path, skipped.Err)
		}
		return out
	}
	loggingService.Info("psarc: nenhum PSARC da versão em %s (usando árvore em disco)", root)
	return out
}

// RefreshPSARC só reabre quando o conjunto ativo não corresponde mais aos
// candidatos da raiz/versão.
func (e *Env) RefreshPSARC() *Env {
	if strings.TrimSpace(e.cfg.Root) == "" || e.cfg.Platform == PlatformSteam {
		return e.WithPSARC(nil)
	}
	sets := psarcCandidateSetsFor(e.cfg.Root, e.cfg.Platform, e.cfg.Version)
	if len(sets) == 0 {
		return e.WithPSARC(nil)
	}
	if cur := e.ActivePsarc(); cur != nil {
		for _, candidate := range sets {
			if samePsarcPaths(cur.Paths(), candidate) {
				return e
			}
		}
	}
	return e.ReopenPSARC()
}
