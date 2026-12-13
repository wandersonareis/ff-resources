package interactions

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/logging"

	"path/filepath"
	"strings"
	"sync"
)

// InteractionService é o ponto de acesso único às localizações do jogo
// (gamefiles, translated) e ao config persistido. O singleton é criado sob
// demanda e protegido por mu para acesso concorrente seguro (goroutines
// de preload, workers de import).
type InteractionService struct {
	mu                sync.RWMutex
	ffxAppConfig      IAppConfig
	GameLocation      IGameLocation
	TranslateLocation ITranslateLocation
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
// (config ExportsLocation). O caminho é GLOBAL — a subpasta da plataforma é
// acrescentada por common.ModsExportsDir.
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

// applyConfig injeta o config no singleton, resolve as localizações e
// sincroniza os globals (GameFilesRoot, ModsRoot, CurrentGameVersion,
// CurrentPlatform). Usado pelo construtor normal e pelo construtor com
// config customizado (testes/scripts).
func (s *InteractionService) applyConfig(config IAppConfig) {
	platform := config.GetPlatform()
	// A raiz de dados é POR PLATAFORMA e não tem fallback:
	//   - Steam lê sempre <exec>/data/steam (o .vbf/install fica no
	//     GameExeLocation); o <exec>/data antigo nunca é usado;
	//   - PS3/PS4 leem a chave da plataforma (dump/workspace apontado); vazio
	//     significa "não configurado", não herda o Steam.
	steamDir := dataPlatformDir(common.GetExecDir(), common.PlatformSteam)
	var configured string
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
	// PS3: normaliza para a raiz de dados (USRDIR) quando o usuário apontou
	// o disc root (PS3_GAME/USRDIR). A árvore solta e o .psarc vivem lá.
	gameDir := common.EffectiveRoot(configured, platform)

	s.mu.Lock()
	s.ffxAppConfig = config
	s.GameLocation = newGameLocation(gameDir, config)
	s.mu.Unlock()

	common.SetCurrentGameVersion(config.GetGameVersion())
	common.SetCurrentPlatform(platform)
	// O prefixo "<TITLE_ID>/romfs" do overlay do NSW sai da origem
	// configurada (a pasta do dump); sem ela vale o fallback constante.
	common.SetNSWTitleSegmentFromPath(config.GetGameExeLocation())
	if gameDir != "" {
		common.SetGameFilesRoot(gameDir)
		common.ReopenPsarcForRoot(gameDir, config.GetGameVersion())
	} else {
		if platform != common.PlatformSteam {
			common.GameFilesRoot = ""
		}
		common.ClosePsarcArchive()
	}
	// ModsRoot: config explícito ou <gamefiles>/mods. A troca de plataforma
	// NÃO muda a raiz (a tradução deixa de vazar entre plataformas) — muda o
	// subtree lido/escrito por ModsDirFor.
	modsRoot := resolveModsPath(config)
	common.SetModsRoot(modsRoot)
	common.SetModsExportsRoot(resolveExportsPath(config, modsRoot))
	translateDir := resolveTranslatePath(config, modsRoot)
	s.mu.Lock()
	s.TranslateLocation = newTranslateLocation(translateDir, config)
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
// singleton. Existe para testes e scripts CLI que precisam apontar para
// diretórios de teste em vez dos arquivos reais do jogo.
func NewInteractionServiceWithConfig(config *AppConfig) *InteractionService {
	s := NewInteractionService()
	s.applyConfig(config)
	return s
}

// FFXAppConfig devolve o config atual (leitura pontual; valores são
// repassados aos chamadores, sem acoplamento ao estado interno).
func (i *InteractionService) FFXAppConfig() IAppConfig {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.ffxAppConfig
}
