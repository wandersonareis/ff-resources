package main

import (
	"embed"
	"os"
	"time"

	"ffresources/apps/ffx/backend/menu"
	"ffresources/internal/platform/appupdater"
	"ffresources/internal/platform/appwindows"
	"ffresources/internal/shared/apppresence"
	logging "ffresources/internal/shared/logging"

	ffxservice "ffresources/apps/ffx/backend/service"

	"ffresources/internal/families/ffx/profile/interactions"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/out
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

// logoUS é o logo usado na documentação (assets/logo_us.png) —
// embutido no package main (go:embed não aceita "..") e injetado no
// appwindows, que o serve em base64 na janela Sobre de HTML puro.
//
//go:embed assets/logo_us.png
var logoUS []byte

// currentVersion é a versão do RELEASE TRAIN em execução. Builds de release a
// injetam por -ldflags "-X main.currentVersion=<VERSION>" (fonte única no
// arquivo VERSION da raiz); sem isso o valor é "dev", que desliga o check
// silencioso de startup do updater.
var currentVersion = "dev"

// appVersion é a versão exibida do app (semver própria), também injetada por
// -ldflags ("-X main.appVersion=<apps/ffx/VERSION>"). Pode ser diferente do
// release train.
var appVersion = "dev"

func main() {
	logging.Configure(logging.Options{App: "ffx", Version: appVersion, EntryPoint: "backend"})
	logging.Init()
	logging.StartSession()
	defer logging.EndSession()
	defer func() {
		if recovered := recover(); recovered != nil {
			logging.LogPanic(recovered)
			panic(recovered)
		}
	}()

	appInstance := ffxservice.NewApp()

	// v2: wails.Run(&options.App{...}) combinava opções, janela e execução.
	// v3 separa em application.New (app + serviços), Window.NewWithOptions
	// (janela) e app.Run (event loop).
	app := application.New(application.Options{
		Name: "FINAL FANTASY X and X-2 HD Remaster Resources Editor",
		Icon: icon,
		// Modo servidor (`wails3 task build:server` com -tags server): o
		// mesmo binário sobe como HTTP puro, sem janela nativa, servindo o
		// frontend em http://localhost:9246 — bindings e eventos atravessam
		// o /wails/runtime do Wails no mesmo origem. No build desktop
		// (sem a tag) estas opções são ignoradas.
		//
		// 8080 é o default do Wails e a porta mais batida do dev web
		// (proxies, dev servers, Docker de exemplo): a 9246 segue a faixa
		// do dev server do projeto (a 9245 do `wails3 dev`). WAILS_SERVER_
		// HOST/PORT sobrepõem em runtime (Docker/CI) sem rebuild.
		Server: application.ServerOptions{
			Host: "localhost",
			Port: 9246,
			// O import em lote valida muitos artefatos e pode passar dos 30s
			// padrão do Wails; sem estes timeouts o server fecha a conexão.
			ReadTimeout:  5 * time.Minute,
			WriteTimeout: 10 * time.Minute,
			IdleTimeout:  2 * time.Minute,
		},
		// App (sessão/ciclo de vida) + serviços por domínio.
		Services: ffxservice.Services(appInstance),
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		// v2: OnBeforeClose. shouldQuit devolve true para PERMITIR a saída,
		// o inverso do `prevent` do v2.
		ShouldQuit:   func() bool { return ffxservice.ShouldQuit(appInstance) },
		Logger:       logging.NewSlogLogger(),
		LogLevel:     logging.SlogLevel(),
		PanicHandler: logging.HandleWailsPanic,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: apppresence.FFXInstanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				focusMainWindow()
			},
		},
		Windows: application.WindowsOptions{
			// v2: WebviewUserDataPath: "" (default %APPDATA%\<binário>).
			WebviewUserDataPath: "",
		},
	})

	// Presença consultada pelo launcher (inclusive após fechar/reabrir) e por
	// outros processos. O single instance acima já garantiu que não há outra
	// instância; uma falha aqui é erro de ambiente.
	presence, err := apppresence.Acquire(apppresence.FFXInstanceID)
	if err != nil {
		logging.RecordError("app.startup", err, logging.Fields{"stage": "presence"})
		logging.EndSession()
		os.Exit(1)
	}
	defer presence.Close()

	// Auto-update (backend/appupdater): provider de releases do GitHub +
	// janela de update em pt-BR. Depois de application.New — é dentro dele
	// que o updater entra em modo helper (WAILS_UPDATER_HELPER=1), troca o
	// binário e encerra antes de qualquer código daqui rodar — e antes do
	// event loop. Falhar aqui é erro de configuração, não de rede.
	if err := appupdater.Init(app, currentVersion, appVersion, appupdater.Config{
		Repository:  "wandersonareis/ff-resources",
		AssetPrefix: "spira",
		WindowTitle: "Atualização — FINAL FANTASY X | X-2 HD Remaster",
		Theme: func() string {
			return interactions.NewInteractionService().FFXAppConfig().GetTheme()
		},
	}); err != nil {
		logging.RecordError("app.startup", err, logging.Fields{"stage": "updater"})
		logging.EndSession()
		os.Exit(1)
	}

	// Menu nativo do app (backend puro, zero JS): os handlers moram em
	// backend/menu e as operações em internal/families/ffx/appcore — o mesmo
	// núcleo que um CLI futuro usaria. Instalado após o app existir e antes do
	// event loop.
	menuController := menu.NewController(appInstance.MetadataService)
	app.Menu.Set(menu.Build(app, menuController))
	// Itens multi-escopo acompanham config/plataforma/versão/fonte: o estado é
	// recalculado a cada eco (config, troca de plataforma ou detecção).
	app.Event.On("AppConfigChanged", func(*application.CustomEvent) {
		menuController.RefreshMultiMenu()
	})
	// No Linux o v3.1.0 anexa o menu da aplicacao a TODAS as janelas; o hook
	// abaixo remove o menu das secundarias (filhas e updater), mantendo-o so
	// na principal ("main").
	appwindows.InstallMenuOnlyOnMain(app)

	// Logo da janela Sobre: o go:embed do appwindows não alcança docs/,
	// então quem embute é o main e injeta aqui (o Sobre é HTML puro — o
	// logo entra em base64 no documento).
	appwindows.SetAboutLogo(logoUS)

	// v2: Title/Width/Height/MinWidth/MinHeight/BackgroundColour/WindowStartState
	// moravam em options.App; no v3 viraram opções da janela. O menu e o menu
	// de contexto padrão continuam desligados/ligados por default
	// (EnableDefaultContextMenu: true vira DefaultContextMenuDisabled: false).
	//
	// UseApplicationMenu: no v3 o app.Menu.Set NÃO basta no Windows/Linux —
	// cada janela precisa ACEITAR o menu do app (o default é false, por
	// compatibilidade). No macOS não há efeito: lá o menu é sempre global.
	_ = app.Window.NewWithOptions(application.WebviewWindowOptions{
		// Name identifica a principal no registry (appwindows): as janelas
		// filhas nascem ligadas a ela (AttachModal) e fecham junto com ela.
		Name:               "main",
		Title:              "FINAL FANTASY X and X-2 HD Remaster Resources Editor",
		Width:              1280,
		Height:             800,
		MinWidth:           1024,
		MinHeight:          600,
		StartState:         application.WindowStateNormal,
		BackgroundColour:   application.NewRGB(255, 255, 255),
		URL:                "/",
		UseApplicationMenu: true,
		// v2: mac.Options{TitleBar, Appearance} — no v3 essas opções passaram
		// para a janela.
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBar{
				AppearsTransparent:   true,
				HideToolbarSeparator: true,
			},
			Appearance: application.NSAppearanceNameDarkAqua,
		},
	})

	// Check silencioso de atualização (~5s depois): só encontra release mais
	// nova e, nesse caso, abre a janela de update. No-op em build "dev".
	appupdater.StartupCheck(app)

	if err := app.Run(); err != nil {
		logging.RecordError("app.shutdown", err, logging.Fields{"stage": "run"})
		logging.EndSession()
		os.Exit(1)
	}
}

// focusMainWindow é chamado quando uma segunda instância do app é aberta:
// foca a janela existente em vez de criar outra.
func focusMainWindow() {
	application.InvokeSync(func() {
		if app := application.Get(); app != nil {
			if window, ok := app.Window.Get("main"); ok {
				window.UnMinimise()
				window.Show()
				window.Focus()
			}
		}
	})
}
