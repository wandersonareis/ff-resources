package service

import (
	"os"
	"path/filepath"

	"ffresources/apps/ffx/backend/dialog"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	"ffresources/internal/families/ffx/service"
	"ffresources/internal/platform/appupdater"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/logging"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ConfigService reúne a configuração do app: localizações do jogo, preferência
// mods-first e escolha do executável — tudo o que o diálogo de configuração
// toca. O equivalente vivia no App (o "god object" do v2).
type ConfigService struct {
	notifier services.INotificationService
}

// snapshot monta o espelho completo do config (locais resolvidos + toggle
// + executável + versão) para o frontend.
func (c *ConfigService) snapshot() dto.AppConfigSnapshot {
	service := interactions.NewInteractionService()
	config := service.FFXAppConfig()
	psarc := common.CurrentPsarcInfo()
	exports := config.GetLocation("ExportsLocation")
	if exports == "" {
		exports = common.DefaultExportsDir(common.ModsRoot())
	}
	return dto.AppConfigSnapshot{
		GameFilesLocation:      config.GetLocation("GameFilesLocation"),
		ModsLocation:           config.GetLocation("ModsLocation"),
		TranslateLocation:      service.TranslateLocation.GetTargetDirectory(),
		ExportsLocation:        exports,
		GameExeLocation:        config.GetGameExeLocation(),
		EnableMods:             config.GetEnableMods(),
		GameVersion:            config.GetGameVersion().String(),
		Platform:               common.CurrentPlatform().String(),
		SteamGameFilesLocation: config.GetPlatformLocation(common.PlatformSteam),
		PS3GameFilesLocation:   config.GetPlatformLocation(common.PlatformPS3),
		PS4GameFilesLocation:   config.GetPlatformLocation(common.PlatformPS4),
		NSWGameFilesLocation:   config.GetPlatformLocation(common.PlatformNSW),
		PsarcActive:            psarc.Active,
		PsarcPath:              psarc.Path,
		PsarcParts:             psarc.Parts,
		PsarcEntries:           psarc.Entries,
		DefaultLanguage:        common.DefaultLocalization,
		TargetLanguage:         common.DefaultTargetLocalization,
	}
}

// GetConfigSnapshot devolve o config inteiro em UMA consulta: é a carga
// inicial do store do frontend — as atualizações vêm pelo evento
// AppConfigChanged, dispensando re-fetch ao reabrir o diálogo.
func (c *ConfigService) GetConfigSnapshot() dto.AppConfigSnapshot {
	return c.snapshot()
}

// emitConfigChanged publica o snapshot pós-mudança no bus do Wails. É o
// "eco" do config: o frontend mantém um único store espelhando o que o
// backend realmente persistiu — o caminho Abs normalizado, o executável
// recusado em silêncio (o persistido continua) e o translated derivado
// do gamefiles novo chegam juntos, sem consulta extra.
func (c *ConfigService) emitConfigChanged() {
	services.EmitEvent("AppConfigChanged", c.snapshot())
}

func (c *ConfigService) SelectDirectory(title string) string {
	return dialog.PickDirectory(title, common.GetExecDir())
}

// GetGameFilesLocation devolve o diretório ATIVO dos arquivos do jogo
// (o da plataforma corrente; vazio quando o usuário ainda não apontou).
func (c *ConfigService) GetGameFilesLocation() string {
	return interactions.NewInteractionService().FFXAppConfig().GetLocation("GameFilesLocation")
}

// GetTranslateLocation devolve o diretório de tradução usado no
// reimport (<game>/mods/translated por padrão). Consulta sob demanda.
func (c *ConfigService) GetTranslateLocation() string {
	return interactions.NewInteractionService().TranslateLocation.GetTargetDirectory()
}

// GetEnableMods devolve a preferência mods-first da carga de binários
// (config EnableMods). Consulta sob demanda para o checkbox de config.
func (c *ConfigService) GetEnableMods() bool {
	return interactions.NewInteractionService().FFXAppConfig().GetEnableMods()
}

// SetEnableMods persiste e aplica o toggle mods-first imediatamente.
//
// A preferência muda a RESOLUÇÃO de caminhos de tudo que já foi carregado
// (DTOs deduplicados, stores de events/help/lockit/eventtable, macros,
// original pristine): os caches derivados da árvore caem aqui — sem isso o
// frontend recarregaria e o backend continuaria servindo conteúdo lido com
// a preferência ANTIGA. O eco AppConfigChanged sai DEPOIS da invalidação,
// então o reload que ele dispara nunca pega cache velho.
func (c *ConfigService) SetEnableMods(enabled bool) error {
	interactions.NewInteractionService().FFXAppConfig().SetEnableMods(enabled)
	services.InvalidateViewCaches()
	c.emitConfigChanged()
	return nil
}

// ResolveEnableModsChange publica a decisão da guarda de edições não
// salvas do checkbox de mods. Os rascunhos de tradução moram na janela
// principal (o editDraft do frontend é POR JANELA — na janela filha de
// config ele é uma instância vazia), então salvar/descartar só pode
// acontecer lá: este evento é o pedido que o AppShell da janela principal
// executa (save/discard + apply), vindo o clique do modal OU da janela
// filha. decision: "save" | "discard".
func (c *ConfigService) ResolveEnableModsChange(enabled bool, decision string) {
	services.EmitEvent("EnableModsChange", map[string]any{
		"enabled":  enabled,
		"decision": decision,
	})
}

// GetTheme devolve o tema persistido ("dark"|"light") — o frontend lê no
// boot para alinhar o backend ao que está no localStorage.
func (c *ConfigService) GetTheme() string {
	return interactions.NewInteractionService().FFXAppConfig().GetTheme()
}

// SetTheme persiste o tema escolhido no toggle e repassa ao updater: a
// janela de atualização é HTML estático (webview separada, sem
// localStorage) e renderiza o valor que o Go guarda na abertura — ver
// docs/updater.md §5.
func (c *ConfigService) SetTheme(theme string) error {
	cfg := interactions.NewInteractionService().FFXAppConfig()
	cfg.SetTheme(theme) // valida dark/light; ignora o resto
	appupdater.SetTheme(cfg.GetTheme())
	return nil
}

// GetGameExeLocation devolve o executável do jogo configurado — é dele que
// sai a pasta onde os .vbf do container moram (FFX_Data.vbf, FFX2_Data.vbf).
// "" = o usuário ainda não escolheu (sem raízes VBF na sidebar).
func (c *ConfigService) GetGameExeLocation() string {
	return interactions.NewInteractionService().FFXAppConfig().GetGameExeLocation()
}

// SetGameExeLocation persiste o caminho do executável do jogo. Os containers
// abertos são fechados: a pasta de busca mudou e os handles antigos não são
// mais alcançáveis (a próxima ListVbfRoots reabre os da nova pasta).
func (c *ConfigService) SetGameExeLocation(path string) {
	interactions.NewInteractionService().FFXAppConfig().SetGameExeLocation(path)
	services.CloseVbfArchives()
	// Eco SEMPRE (o backend recusa caminho fora de FFX.exe/FFX-2.exe em
	// silêncio e mantém o anterior): o snapshot devolve a UI ao estado
	// realmente persistido.
	c.emitConfigChanged()
}

// SetGameVersion persiste a versão do jogo.
func (c *ConfigService) SetGameVersion(version string) error {
	v, err := common.ParseGameVersionStrict(version)
	if err != nil {
		return err
	}
	interactions.NewInteractionService().FFXAppConfig().SetGameVersion(v)
	// A versão escolhe o PSARC do overlay (FFX_Data × FFX-2_Data).
	common.ReopenPsarcForRoot(common.GameFilesRoot, v)
	services.InvalidateViewCaches()
	c.emitConfigChanged()
	return nil
}

// SetPlatform persiste a plataforma (steam|ps3|ps4) e troca o caminho ativo
// para o ÚLTIMO caminho apontado naquela plataforma (o input da UI acompanha
// pelo snapshot). A plataforma muda a validação da instalação, o local/nome
// do lockit e o container de imagem esperado; os caches de view são
// invalidados para a árvore ser relida com o codec certo.
func (c *ConfigService) SetPlatform(platform string) error {
	service := interactions.NewInteractionService()
	cfg := service.FFXAppConfig()
	p := common.ParsePlatform(platform)

	cfg.SetPlatform(p) // persiste Platform, sincroniza GameFilesLocation e SetCurrentPlatform
	newPath := cfg.GetPlatformLocation(p)

	if newPath != "" {
		newPath = common.EffectiveRoot(newPath, p)
		if err := service.GameLocation.SetTargetDirectory(newPath); err != nil {
			return err
		}
		common.ReopenPsarcForRoot(newPath, common.CurrentGameVersion())
	} else {
		// Plataforma sem caminho apontado: a árvore fica vazia até o usuário
		// escolher a pasta (não herdamos o caminho da outra plataforma).
		common.GameFilesRoot = ""
		common.ClosePsarcArchive()
	}
	// Os roots de mods/translated/exports são GLOBAIS: trocar a plataforma
	// só muda o subtree lido/escrito (<mods>/<plataforma>,
	// <exports>/<plataforma>). Nada de caminho por plataforma aqui.
	common.SetModsRoot(cfg.GetLocation("ModsLocation"))
	common.SetModsExportsRoot(cfg.GetLocation("ExportsLocation"))

	services.InvalidateViewCaches()
	c.emitConfigChanged()
	return nil
}

// SetGameLocation persiste o diretório dos arquivos do jogo NA PLATAFORMA
// ATIVA (o GameFilesLocation legado acompanha) e invalida os caches. A raiz
// de mods NÃO acompanha a pasta do jogo: ela mora ao lado do app (a árvore do
// jogo pode ser somente leitura).
func (c *ConfigService) SetGameLocation(path string) error {
	service := interactions.NewInteractionService()
	cfg := service.FFXAppConfig()
	// Steam lê SEMPRE <app>/data/steam; o .vbf/install fica no GameExeLocation.
	// O input de pasta do Steam é derivado e não muda a fonte de dados. O NSW
	// segue a mesma forma: a árvore pristine é <app>/data/nsw e o dump (romfs)
	// mora no GameExeLocation.
	if cfg.GetPlatform() == common.PlatformSteam || cfg.GetPlatform() == common.PlatformNSW {
		path = filepath.Join(common.GetExecDir(), common.DirData, cfg.GetPlatform().String())
	}
	// PS3: normaliza o disc root para o USRDIR (onde ficam árvore solta e
	// .psarc); o input/config passa a mostrar a pasta efetiva.
	path = common.EffectiveRoot(path, cfg.GetPlatform())

	// SetTargetDirectory grava GameFilesLocation (que, no AppConfig, também
	// grava a chave da plataforma ativa) e sincroniza GameFilesRoot.
	if err := service.GameLocation.SetTargetDirectory(path); err != nil {
		return err
	}
	// PS3: (re)abre o FFX_Data.psarc da pasta apontada; Steam sem psarc fecha.
	common.ReopenPsarcForRoot(path, common.CurrentGameVersion())
	services.InvalidateViewCaches()

	// O GameFilesRoot mudou: reaplica a raiz de mods da config para ela
	// continuar valendo (o ModsRoot não deriva mais da pasta do jogo).
	common.SetModsRoot(cfg.GetLocation("ModsLocation"))
	c.emitConfigChanged()
	return nil
}

// SetModsLocation persiste a raiz dos artefatos/binários de tradução
// (ModsLocation) e aplica no processo. O subtree da plataforma ativa
// (<mods>/<plataforma>) passa a ser a origem/destino dos binários. Na
// mudança, translated e exports voltam aos DEFAULTS dentro da nova raiz
// (mesmo se estavam customizados).
func (c *ConfigService) SetModsLocation(path string) error {
	service := interactions.NewInteractionService()
	cfg := service.FFXAppConfig()

	cfg.SetLocation("ModsLocation", path)
	common.SetModsRoot(path)

	translated := common.DefaultTranslatedDir(path)
	_ = service.TranslateLocation.SetTargetDirectory(translated)
	exports := common.DefaultExportsDir(path)
	cfg.SetLocation("ExportsLocation", exports)
	common.SetModsExportsRoot(exports)

	services.InvalidateViewCaches()
	c.emitConfigChanged()
	return nil
}

// SetTranslateLocation persiste o diretório de tradução.
func (c *ConfigService) SetTranslateLocation(path string) error {
	service := interactions.NewInteractionService()
	if err := service.TranslateLocation.SetTargetDirectory(path); err != nil {
		return err
	}
	// O translated também é candidato a root compartilhado de texto no PS3.

	c.emitConfigChanged()
	return nil
}

// SetExportsLocation persiste a raiz dos artefatos de exportação
// (ExportsLocation). O caminho é GLOBAL — a subpasta da plataforma ativa é
// acrescentada em runtime (<exports>/<plataforma>).
func (c *ConfigService) SetExportsLocation(path string) error {
	cfg := interactions.NewInteractionService().FFXAppConfig()
	cfg.SetLocation("ExportsLocation", path)
	common.SetModsExportsRoot(path)
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}

	services.InvalidateViewCaches()
	c.emitConfigChanged()
	return nil
}

// gameExeDefaultDir devolve a pasta inicial dos seletores do executável/romfs:
// o caminho atual quando ele existe, senão "" (o sistema escolhe).
func (c *ConfigService) gameExeDefaultDir() string {
	current := c.GetGameExeLocation()
	if current == "" {
		return ""
	}
	if info, err := os.Stat(current); err == nil && !info.IsDir() {
		current = filepath.Dir(current)
	}
	if info, err := os.Stat(current); err == nil && info.IsDir() {
		return current
	}
	return ""
}

// SelectGameExeFile abre o seletor nativo para escolher o executável do
// jogo. O filtro é LITERAL — só FFX.exe e FFX-2.exe, sem curinga *.exe —
// e a escolha é conferida de novo aqui: o diálogo do sistema aceita digitar
// qualquer nome no campo de arquivo. Devolve "" no cancelamento e numa
// escolha inválida.
func (c *ConfigService) SelectGameExeFile() string {
	// No NSW o campo guarda a pasta romfs do dump: o seletor é de PASTA e a
	// validação é a do dump do Switch (não há executável no romfs).
	if common.CurrentPlatform() == common.PlatformNSW {
		selection := dialog.PickDirectory(
			"Selecionar a pasta romfs do dump do Switch", c.gameExeDefaultDir())
		normalized, ok := interactions.NormalizeGameRomfs(selection)
		if !ok {
			if selection != "" && c.notifier != nil {
				c.notifier.NotifyWarn(
					"Escolha a pasta romfs do dump (…/0100FE500D0CA000/romfs).")
			}
			return ""
		}
		return normalized
	}
	// Abre na pasta do executável atual quando ela ainda existe.
	defaultDir := ""
	if current := c.GetGameExeLocation(); current != "" {
		dir := filepath.Dir(current)
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			defaultDir = dir
		}
	}
	selection := dialog.PickFile(
		"Selecionar o executável do jogo (FFX.exe ou FFX-2.exe)", defaultDir,
		application.FileFilter{
			DisplayName: "Executável do jogo (FFX.exe; FFX-2.exe)",
			Pattern:     "FFX.exe;FFX-2.exe",
		},
	)
	if selection == "" {
		return ""
	}
	normalized, ok := interactions.NormalizeGameExe(selection)
	if !ok {
		// Só o caminho vai para o diagnóstico — nunca conteúdo de arquivo.
		loggingService.DiagWarn("vbf",
			"executável fora de FFX.exe/FFX-2.exe recusado",
			map[string]any{"path": selection})
		if c.notifier != nil {
			c.notifier.NotifyWarn(
				"Escolha um dos executáveis do jogo: FFX.exe ou FFX-2.exe.")
		}
		return ""
	}
	return normalized
}
