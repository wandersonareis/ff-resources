package common

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
)

// EnvConfig é a configuração imutável de UMA operação do FF13 (snapshot do
// config, plataforma, idiomas e raízes). Construir um Env não toca em estado
// global do processo.
type EnvConfig struct {
	Platform Platform
	// Part é a part ativa do snapshot (part1/part2/part3).
	Part string

	// DataBaseRaw/ModsBaseRaw são as raízes configuradas (sem a subpasta de
	// plataforma). ExportsRoot é a raiz única dos artefatos (sem subpasta).
	DataBaseRaw string
	ModsBaseRaw string
	ExportsRoot string
	DataBaseErr error
	ModsBaseErr error

	// GameRootOverride vem de FF_RESOURCES_GAME_ROOT (vale para qualquer
	// part/plataforma). GameRoots indexa "plataforma|part".
	GameRootOverride string
	GameRoots        map[string]string

	EnableMods      bool
	DefaultLanguage string
	TargetLanguage  string
}

// Env é o contexto explícito de operação do FF13. Os campos são imutáveis;
// stores/caches pertencem ao Env via StoreFor.
type Env struct {
	cfg    EnvConfig
	stores *storeRegistry
}

type storeRegistry struct {
	mu sync.Mutex
	m  map[string]any
}

func NewEnv(cfg EnvConfig) *Env {
	if cfg.Platform == "" {
		cfg.Platform = PlatformWin32
	}
	if cfg.Part == "" {
		cfg.Part = "part1"
	}
	if cfg.DefaultLanguage == "" {
		cfg.DefaultLanguage = "us"
	}
	if cfg.TargetLanguage == "" {
		cfg.TargetLanguage = "br"
	}
	if cfg.GameRoots != nil {
		cp := make(map[string]string, len(cfg.GameRoots))
		for k, v := range cfg.GameRoots {
			cp[k] = v
		}
		cfg.GameRoots = cp
	}
	return &Env{cfg: cfg, stores: &storeRegistry{m: map[string]any{}}}
}

// StoreFor devolve (criando uma vez) um valor ligado ao contexto.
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

// ResetStores descarta todos os caches/estados derivados deste contexto.
func (e *Env) ResetStores() {
	if e == nil {
		return
	}
	e.stores.mu.Lock()
	e.stores.m = map[string]any{}
	e.stores.mu.Unlock()
}

// Config devolve uma cópia do snapshot de configuração.
func (e *Env) Config() EnvConfig {
	cfg := e.cfg
	if cfg.GameRoots != nil {
		cp := make(map[string]string, len(cfg.GameRoots))
		for k, v := range cfg.GameRoots {
			cp[k] = v
		}
		cfg.GameRoots = cp
	}
	return cfg
}

// WithPart devolve uma cópia com a part ativa trocada (compartilha stores).
func (e *Env) WithPart(part string) *Env {
	part = NormalizePartID(part)
	if part == "" {
		part = "part1"
	}
	cfg := e.cfg
	cfg.Part = part
	return &Env{cfg: cfg, stores: e.stores}
}

// WithPlatform devolve uma cópia com outra plataforma e os roots dela
// (compartilha stores; usado em operações multi-plataforma/testes).
func (e *Env) WithPlatform(p Platform) *Env {
	cfg := e.cfg
	cfg.Platform = ParsePlatform(p.String())
	return &Env{cfg: cfg, stores: e.stores}
}

// WithGameRoot devolve uma cópia com a raiz da part/plataforma atual trocada.
func (e *Env) WithGameRoot(root string) *Env {
	cfg := e.cfg
	cfg.GameRootOverride = strings.TrimSpace(root)
	return &Env{cfg: cfg, stores: e.stores}
}

func (e *Env) Platform() Platform           { return e.cfg.Platform }
func (e *Env) Part() string                 { return e.cfg.Part }
func (e *Env) EnableModsEnabled() bool      { return e.cfg.EnableMods }
func (e *Env) DefaultLanguage() string      { return e.cfg.DefaultLanguage }
func (e *Env) TargetLanguage() string       { return e.cfg.TargetLanguage }
func (e *Env) ActivePart() string           { return e.cfg.Part }
func (e *Env) GameRoots() map[string]string { return e.cfg.GameRoots }

func (e *Env) DataRoot(kind string) (string, error) {
	base := e.cfg.DataBaseRaw
	err := e.cfg.DataBaseErr
	if kind == "mods" {
		base = e.cfg.ModsBaseRaw
		err = e.cfg.ModsBaseErr
	}
	if strings.TrimSpace(base) == "" {
		if err != nil {
			return "", err
		}
		return "", fmt.Errorf("raiz %s não configurada", kind)
	}
	root := base
	if sub := DataSubdir(e.cfg.Platform); sub != "" {
		if !strings.EqualFold(filepath.Base(filepath.Clean(root)), sub) {
			root = filepath.Join(root, sub)
		}
	}
	return root, nil
}

// ModsBaseRoot devolve a raiz de mods SEM a subpasta de plataforma — a base
// de `<mods>/<plataforma>/partN` e da pasta compartilhada do import
// multi-escopo (`<mods>/translated/text`).
func (e *Env) ModsBaseRoot() (string, error) {
	base := strings.TrimSpace(e.cfg.ModsBaseRaw)
	if base == "" {
		if e.cfg.ModsBaseErr != nil {
			return "", e.cfg.ModsBaseErr
		}
		return "", fmt.Errorf("raiz mods não configurada")
	}
	return filepath.Clean(base), nil
}

func (e *Env) ExportsRoot() (string, error) {
	if strings.TrimSpace(e.cfg.ExportsRoot) == "" {
		if e.cfg.ModsBaseErr != nil {
			return "", e.cfg.ModsBaseErr
		}
		return "", fmt.Errorf("raiz de exports não configurada")
	}
	return e.cfg.ExportsRoot, nil
}

// dataBaseForPlatform normaliza a raiz base de dados (sem subpasta de
// plataforma), aceitando override apontando para data/<plataforma> ou data/common.
func (e *Env) dataBaseForPlatform() string {
	base := strings.TrimSpace(e.cfg.DataBaseRaw)
	if base == "" {
		return ""
	}
	base = filepath.Clean(base)
	if isDataPlatformSubdir(base) {
		base = filepath.Dir(base)
	}
	if strings.EqualFold(filepath.Base(base), "common") {
		return base
	}
	return base
}

func (e *Env) PlatformCommonRoot(platform Platform) string {
	base := e.dataBaseForPlatform()
	if base == "" {
		return ""
	}
	if strings.EqualFold(filepath.Base(base), "common") {
		return base
	}
	return filepath.Join(base, "common")
}

func (e *Env) PlatformCommonPartRoot(platform Platform, part string, disc ...string) string {
	dir := e.PlatformCommonRoot(platform)
	if dir == "" {
		return ""
	}
	if len(disc) > 0 {
		if d := strings.TrimSpace(disc[0]); d != "" {
			dir = filepath.Join(dir, d)
		}
	}
	return filepath.Join(dir, NormalizePartID(part))
}

func (e *Env) CommonPartRoot(part string, disc ...string) string {
	return e.PlatformCommonPartRoot(e.cfg.Platform, part, disc...)
}

func (e *Env) PlatformPartRoot(platform, kind, part string, disc ...string) string {
	p := ParsePlatform(platform)
	sub := DataSubdir(p)
	base := strings.TrimSpace(e.cfg.DataBaseRaw)
	if strings.EqualFold(strings.TrimSpace(kind), "mods") {
		base = strings.TrimSpace(e.cfg.ModsBaseRaw)
	}
	if base == "" {
		return ""
	}
	base = filepath.Clean(base)
	if sub != "" && !strings.EqualFold(filepath.Base(base), sub) {
		base = filepath.Join(base, sub)
	}
	if len(disc) > 0 {
		if d := strings.TrimSpace(disc[0]); d != "" {
			base = filepath.Join(base, d)
		}
	}
	return filepath.Join(base, NormalizePartID(part))
}

func (e *Env) PartRoot(kind, part string, disc ...string) (string, error) {
	base, err := e.DataRoot(kind)
	if err != nil {
		return "", err
	}
	dir := base
	if len(disc) > 0 {
		if d := strings.TrimSpace(disc[0]); d != "" {
			dir = filepath.Join(dir, d)
		}
	}
	return filepath.Join(dir, NormalizePartID(part)), nil
}

func (e *Env) DataReadRootsFor(platform Platform, part string, disc ...string) []string {
	part = NormalizePartID(part)
	platformRoot := e.PlatformPartRoot(platform.String(), "data", part, disc...)
	commonRoot := e.PlatformCommonPartRoot(platform, part, disc...)
	out := make([]string, 0, 2)
	if platformRoot != "" {
		out = append(out, platformRoot)
	}
	if commonRoot != "" && !strings.EqualFold(platformRoot, commonRoot) {
		out = append(out, commonRoot)
	}
	return out
}

func (e *Env) DataReadRoots(part string, disc ...string) []string {
	return e.DataReadRootsFor(e.cfg.Platform, part, disc...)
}

func (e *Env) GameRoot(part string) string {
	return e.GameRootFor(part, "")
}

func (e *Env) GameRootFor(part, platform string) string {
	if v := strings.TrimSpace(e.cfg.GameRootOverride); v != "" {
		return v
	}
	if e.cfg.GameRoots == nil {
		return ""
	}
	p := ""
	if strings.TrimSpace(platform) != "" {
		p = ParsePlatform(platform).String()
	} else {
		p = e.cfg.Platform.String()
	}
	return e.cfg.GameRoots[p+"|"+NormalizePartID(part)]
}

func NormalizePartID(part string) string {
	switch strings.ToLower(strings.TrimSpace(part)) {
	case "part2":
		return "part2"
	case "part3":
		return "part3"
	default:
		return "part1"
	}
}

func isDataPlatformSubdir(dir string) bool {
	base := filepath.Base(filepath.Clean(dir))
	for _, p := range ConfigurablePlatforms() {
		if strings.EqualFold(base, DataSubdir(p)) {
			return true
		}
	}
	return false
}

// ArtifactPlatformOf é um atalho para o nome da plataforma do Env no artefato.
func (e *Env) ArtifactPlatform() string {
	return ArtifactPlatform(e.cfg.Platform)
}
