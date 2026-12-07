package interactions

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/logging"
	"os"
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

func resolveLocationPath(config IAppConfig, configKey, defaultDirName string) string {
	if config != nil {
		if path := config.GetLocation(configKey); path != "" {
			return path
		}
	}

	fa, err := common.NewFileAccessor(defaultDirName)
	if err != nil {
		return ""
	}
	return fa.ResolvedPath
}

// sharedTextModsRootFor devolve o root de mods COMPARTILHADO de texto para a
// plataforma ativa. Texto (ffx_ps2/…) é idêntico em Steam e PS3 e o tradutor
// mantém um único store; imagens ficam no root da plataforma (GCM x DX11).
//
// Steam é a fonte canônica do store (é onde a árvore de tradução vive); o
// fallback é o <mods> ao lado do TranslateLocation configurado (config antigo
// apontando para o disc root). "" = sem compartilhamento.
func sharedTextModsRootFor(config IAppConfig, platform common.Platform) string {
	if platform == common.PlatformSteam || config == nil {
		common.SetSteamOriginalRoot("")
		return ""
	}
	var candidates []string
	if steam := strings.TrimSpace(config.GetLocation("SteamGameFilesLocation")); steam != "" {
		candidates = append(candidates, filepath.Join(steam, common.ModsFolder))
	}
	if tl := strings.TrimSpace(config.GetLocation("TranslateLocation")); tl != "" &&
		strings.EqualFold(filepath.Base(tl), common.ModsTranslatedDir) {
		candidates = append(candidates, filepath.Dir(tl))
	}
	for _, dir := range candidates {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			// Ponte de alinhamento por hash do `us`: a árvore ORIGINAL do
			// Steam é o pai do mods compartilhado, quando existe.
			steamRoot := filepath.Dir(dir)
			if info, ierr := os.Stat(filepath.Join(steamRoot, "ffx_ps2")); ierr == nil && info.IsDir() {
				common.SetSteamOriginalRoot(steamRoot)
				loggingService.Info("mods: original do Steam para alinhamento por hash em %s", steamRoot)
			} else {
				common.SetSteamOriginalRoot("")
			}
			loggingService.Info("mods: texto compartilhado em %s", dir)
			return dir
		}
	}
	common.SetSteamOriginalRoot("")
	return ""
}

// ApplySharedTextModsRoot recalcula o root compartilhado de TEXTO a partir do
// config atual + plataforma ativa. Usado depois da troca de plataforma/caminho
// (o boot já passa pelo applyConfig).
func (s *InteractionService) ApplySharedTextModsRoot() {
	common.SetSharedTextModsRoot(sharedTextModsRootFor(s.FFXAppConfig(), common.CurrentPlatform()))
}

func resolveTranslatePath(config IAppConfig, gameDir string) string {
	if config != nil {
		if path := config.GetLocation("TranslateLocation"); path != "" {
			return path
		}
	}

	if gameDir != "" {
		return common.DefaultTranslatedDir(gameDir)
	}

	fa, err := common.NewFileAccessor(common.DirTranslated)
	if err != nil {
		return ""
	}
	return fa.ResolvedPath
}

func defaultAppConfig() *AppConfig {
	return &AppConfig{
		filePath:    filepath.Join(common.GetExecDir(), "config", "config.json"),
		locations:   defaultLocations(),
		gameVersion: common.GameVersionFFX,
	}
}

// applyConfig injeta o config no singleton, resolve as localizações e
// sincroniza os globals (GameFilesRoot, CurrentGameVersion). Usado pelo
// construtor normal e pelo construtor com config customizado (testes/scripts).
func (s *InteractionService) applyConfig(config IAppConfig) {
	configured := resolveLocationPath(config, "GameFilesLocation", common.DirData)
	platform := config.GetPlatform()
	// PS3: normaliza para a raiz de dados (USRDIR) quando o usuário apontou
	// o disc root (PS3_GAME/USRDIR). A árvore solta e o .psarc vivem lá.
	gameDir := common.EffectiveRoot(configured, platform)
	translateDir := resolveTranslatePath(config, gameDir)

	s.mu.Lock()
	s.ffxAppConfig = config
	s.GameLocation = newGameLocation(gameDir, config)
	s.TranslateLocation = newTranslateLocation(translateDir, config)
	s.mu.Unlock()

	common.SetCurrentGameVersion(config.GetGameVersion())
	common.SetCurrentPlatform(platform)
	common.SetSharedTextModsRoot(sharedTextModsRootFor(config, platform))
	if gameDir != "" {
		common.SetGameFilesRoot(gameDir)
		common.ReopenPsarcForRoot(gameDir, config.GetGameVersion())
	} else {
		if platform != common.PlatformSteam {
			common.GameFilesRoot = ""
		}
		common.ClosePsarcArchive()
	}
	loggingService.Info("config: plataforma=%s configurado=%q efetivo=%q versão=%s",
		platform, configured, gameDir, config.GetGameVersion())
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
