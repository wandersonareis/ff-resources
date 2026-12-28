package interactions

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/logging"

	"path/filepath"
	"strings"
	"sync"
)

// InteractionService é o ponto de acesso do app às localizações configuradas
// e à sessão ativa. O Env devolvido é um snapshot imutável: rotinas em voo
// (preload, export multi) continuam com o delas enquanto a config muda.
type InteractionService struct {
	mu                sync.RWMutex
	ffxAppConfig      IAppConfig
	GameLocation      IGameLocation
	TranslateLocation ITranslateLocation

	env     *common.Env
	envRev  uint64
	retired []*common.Env
}

var (
	interactionInstance *InteractionService
	interactionOnce     sync.Once
)

// resolveTranslatePath resolve a raiz dos artefatos de tradução
// (<mods>/translated por padrão).
func resolveTranslatePath(config IAppConfig, modsRoot string) string {
	if config != nil {
		if path := config.GetLocation("TranslateLocation"); path != "" {
			return path
		}
	}
	if modsRoot != "" {
		return common.DefaultTranslatedDir(modsRoot)
	}
	return ""
}

// resolveExportsPath resolve a raiz dos artefatos de exportação
// (config ExportsLocation).
func resolveExportsPath(config IAppConfig, modsRoot string) string {
	if config != nil {
		if path := config.GetLocation("ExportsLocation"); path != "" {
			return path
		}
	}
	if modsRoot != "" {
		return common.DefaultExportsDir(modsRoot)
	}
	return ""
}

func defaultAppConfig() *AppConfig {
	return &AppConfig{
		filePath:      filepath.Join(common.GetExecDir(), "config", "config.json"),
		locations:     defaultLocations(),
		gameVersion:   common.GameVersionFFX,
		layoutVersion: currentLayoutVersion,
	}
}

// resolveConfiguredGameDir aplica a resolução da raiz de dados por
// plataforma: Steam lê sempre <exec>/data/steam; PS3/PS4 usam o caminho da
// plataforma (dump/workspace apontado, vazio = não configurado); NSW usa o
// workspace local data/nsw.
func resolveConfiguredGameDir(config IAppConfig) (platform common.Platform, configured, gameDir string) {
	platform = config.GetPlatform()
	steamDir := dataPlatformDir(common.GetExecDir(), common.PlatformSteam)
	if platform == common.PlatformSteam {
		configured = steamDir
	} else {
		configured = strings.TrimSpace(config.GetPlatformLocation(platform))
		if configured != "" && sameLocation(configured, steamDir) {
			loggingService.Warn(
				"config: %s apontava para a árvore do Steam (%s); ignore e reaponte o dump",
				platform, configured)
			configured = ""
		}
		if configured == "" {
			configured = defaultLocations()[common.PlatformLocationKey(platform)]
		}
	}
	gameDir = common.EffectiveRoot(configured, platform)
	return platform, configured, gameDir
}

// NewEnvForConfig materializa o Env (snapshot imutável) de um config.
func NewEnvForConfig(config IAppConfig) *common.Env {
	if config == nil {
		return nil
	}
	platform, _, gameDir := resolveConfiguredGameDir(config)
	modsRoot := resolveModsPath(config)
	platformLocs := map[string]string{}
	for _, p := range common.ConfigurablePlatforms() {
		platformLocs[p.String()] = config.GetPlatformLocation(p)
	}
	cfg := common.EnvConfig{
		Root:              gameDir,
		Platform:          platform,
		Version:           config.GetGameVersion(),
		ModsEnabled:       config.GetEnableMods(),
		ModsRoot:          modsRoot,
		ExportsRoot:       resolveExportsPath(config, modsRoot),
		TranslatedRoot:    resolveTranslatePath(config, modsRoot),
		GameExeLocation:   config.GetGameExeLocation(),
		NSWTitleSegment:   common.ResolveNSWTitleSegment(config.GetGameExeLocation()),
		PlatformLocations: platformLocs,
	}
	return common.NewEnv(cfg).ReopenPSARC()
}

// applyConfig injeta o config no serviço e reconstrói a sessão. Não toca em
// nenhum estado global de common.
func (s *InteractionService) applyConfig(config IAppConfig) {
	platform, configured, gameDir := resolveConfiguredGameDir(config)

	s.mu.Lock()
	s.ffxAppConfig = config
	s.GameLocation = newGameLocation(gameDir, config)
	modsRoot := resolveModsPath(config)
	s.TranslateLocation = newTranslateLocation(resolveTranslatePath(config, modsRoot), config)
	if s.env != nil {
		s.retired = append(s.retired, s.env)
	}
	s.env = nil
	s.envRev = 0
	s.mu.Unlock()

	loggingService.Info(
		"config: plataforma=%s configurado=%q efetivo=%q mods=%q versão=%s",
		platform, configured, gameDir, modsRoot, config.GetGameVersion())
}

// resolveModsPath resolve a raiz de mods: config ModsLocation quando
// apontado, senão o default ao lado do app (<exec>/data/mods).
func resolveModsPath(config IAppConfig) string {
	if config != nil {
		if p := strings.TrimSpace(config.GetLocation("ModsLocation")); p != "" {
			return p
		}
	}
	return filepath.Join(common.GetExecDir(), common.DirData, common.ModsFolderName)
}

// NewInteractionService devolve o singleton, criando na primeira chamada
// a partir do config.json padrão.
func NewInteractionService() *InteractionService {
	interactionOnce.Do(func() {
		config := NewAppConfig()
		if config == nil {
			config = defaultAppConfig()
		}
		interactionInstance = &InteractionService{}
		interactionInstance.applyConfig(config)
	})
	return interactionInstance
}

// NewInteractionServiceWithConfig re-injeta um config customizado no
// singleton (testes e scripts CLI).
func NewInteractionServiceWithConfig(config *AppConfig) *InteractionService {
	s := NewInteractionService()
	s.applyConfig(config)
	return s
}

// FFXAppConfig devolve o config atual.
func (i *InteractionService) FFXAppConfig() IAppConfig {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.ffxAppConfig
}

type revisionedConfig interface {
	Revision() uint64
}

func configRevision(config IAppConfig) (uint64, bool) {
	if r, ok := config.(revisionedConfig); ok {
		return r.Revision(), true
	}
	return 0, false
}

// Env devolve o snapshot ativo da sessão, reconstruindo-o quando a config
// mudou. O Env devolvido pertence ao chamador durante a operação; trocar a
// config não o invalida.
func (i *InteractionService) Env() *common.Env {
	i.mu.RLock()
	cfg := i.ffxAppConfig
	env := i.env
	rev := i.envRev
	i.mu.RUnlock()
	if cfg == nil {
		return nil
	}
	curRev, hasRev := configRevision(cfg)
	if env != nil && hasRev && rev == curRev {
		return env
	}
	newEnv := NewEnvForConfig(cfg)
	i.mu.Lock()
	if i.ffxAppConfig == cfg {
		if i.env != nil && i.env != newEnv {
			i.retired = append(i.retired, i.env)
		}
		i.env = newEnv
		if hasRev {
			i.envRev = curRev
		}
	}
	i.mu.Unlock()
	return newEnv
}

// RefreshEnv força a reconstrução do snapshot ativo (reabre o PSARC da
// raiz/versão atuais). Usado pelo reload da árvore de conteúdo.
func (i *InteractionService) RefreshEnv() *common.Env {
	i.mu.RLock()
	cfg := i.ffxAppConfig
	i.mu.RUnlock()
	if cfg == nil {
		return nil
	}
	newEnv := NewEnvForConfig(cfg)
	i.mu.Lock()
	if i.ffxAppConfig == cfg {
		if i.env != nil && i.env != newEnv {
			i.retired = append(i.retired, i.env)
		}
		i.env = newEnv
		if rev, ok := configRevision(cfg); ok {
			i.envRev = rev
		}
	}
	i.mu.Unlock()
	return newEnv
}

// Close fecha os PSARC dos Envs da sessão (shutdown do app).
func (i *InteractionService) Close() {
	i.mu.Lock()
	envs := append([]*common.Env{}, i.retired...)
	i.retired = nil
	if i.env != nil {
		envs = append(envs, i.env)
		i.env = nil
		i.envRev = 0
	}
	i.mu.Unlock()
	for _, env := range envs {
		env.Close()
	}
}
