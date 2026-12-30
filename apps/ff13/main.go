package main

import (
	"embed"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	ff13menu "ffresources/apps/ff13/backend/menu"
	ff13service "ffresources/apps/ff13/backend/service"
	"ffresources/internal/platform/appupdater"
	"ffresources/internal/platform/appwindows"
	"ffresources/internal/shared/apppresence"
	logging "ffresources/internal/shared/logging"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/out
var assets embed.FS

// currentVersion é a versão do RELEASE TRAIN (tag do GitHub), injetada por
// -ldflags "-X main.currentVersion=<VERSION>". "dev" desliga o check de
// startup do updater.
var currentVersion = "dev"

// appVersion é a versão exibida do app (semver própria), injetada por
// -ldflags "-X main.appVersion=<apps/ff13/VERSION>".
var appVersion = "dev"

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[string]("time")
}

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {
	logging.Configure(logging.Options{App: "ff13", Version: appVersion, EntryPoint: "backend"})
	logging.Init()
	logging.StartSession()
	defer logging.EndSession()
	defer func() {
		if recovered := recover(); recovered != nil {
			logging.LogPanic(recovered)
			panic(recovered)
		}
	}()

	// Uma única instância do serviço é compartilhada pelos bindings e pelo
	// menu nativo (o menu opera no backend, sem depender da UI).
	ff13Svc := ff13service.New()
	gameInstallSvc := ff13service.NewGameInstallService(ff13Svc.Service)

	app := application.New(application.Options{
		Name:         "FF13 Resources Editor",
		Description:  "FINAL FANTASY XIII Trilogy Resources Editor",
		Logger:       logging.NewSlogLogger(),
		LogLevel:     logging.SlogLevel(),
		PanicHandler: logging.HandleWailsPanic,
		// Server mode (task run:server): o import em lote valida centenas de
		// unidades contra o filelist e pode passar dos 30s padrão do Wails.
		// Sem estes timeouts o Wails fecha a conexão e o frontend recebe
		// "Empty reply from server" no preview. Desktop ignora estas opções.
		Server: application.ServerOptions{
			ReadTimeout:  5 * time.Minute,
			WriteTimeout: 10 * time.Minute,
			IdleTimeout:  2 * time.Minute,
		},
		Services: []application.Service{
			application.NewService(ff13Svc),
			application.NewService(gameInstallSvc),
			application.NewService(&ff13service.LogService{}),
			application.NewService(&ff13service.WindowService{}),
			application.NewService(&ff13service.UpdateService{}),
			application.NewService(ff13service.NewConvertService()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: apppresence.FF13InstanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				focusMainWindow()
			},
		},
	})

	// Presença consultada pelo launcher (inclusive após fechar/reabrir) e por
	// outros processos. O single instance acima já garantiu que não há outra
	// instância; uma falha aqui é erro de ambiente.
	presence, err := apppresence.Acquire(apppresence.FF13InstanceID)
	if err != nil {
		logging.RecordError("app.startup", err, logging.Fields{"stage": "presence"})
		logging.EndSession()
		os.Exit(1)
	}
	defer presence.Close()

	// Auto-update: releases do repo do monorepo; o asset deste app é pulse-*.
	if err := appupdater.Init(app, currentVersion, appVersion, appupdater.Config{
		Repository:  "wandersonareis/ff-resources",
		AssetPrefix: "pulse",
		WindowTitle: "Atualização — FINAL FANTASY XIII Trilogy",
	}); err != nil {
		logging.RecordError("app.startup", err, logging.Fields{"stage": "updater"})
		logging.EndSession()
		os.Exit(1)
	}

	// Menu nativo do FF13 (backend puro): export/import de texto por part e
	// kind, imagens por container + DDS, dedupe/dupe de artefatos e Ajuda.
	menuController := ff13menu.NewController(ff13Svc.Service)
	app.Menu.Set(ff13menu.Build(app, menuController))
	// Itens multi-escopo acompanham config/plataforma/part/fonte: o estado é
	// recalculado a cada eco (config, troca de aba ou raiz do jogo resolvida).
	app.Event.On("AppConfigChanged", func(*application.CustomEvent) {
		menuController.RefreshMultiMenu()
	})
	app.Event.On("GameRootChanged", func(*application.CustomEvent) {
		menuController.RefreshMultiMenu()
	})
	// No Linux o v3.1.0 anexa o menu da aplicacao a TODAS as janelas; o hook
	// abaixo remove o menu das secundarias (filhas e updater), mantendo-o so
	// na principal ("main").
	appwindows.InstallMenuOnlyOnMain(app)
	// A config do FF13 nasce na altura real do formulário (o fitContent só
	// ajusta diferenças pequenas de quebra de linha/validação) em vez dos 560
	// do catálogo compartilhado com o FFX (que usa altura fixa com rolagem).
	appwindows.SetWindowHeight("config", 428)

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		// Name identifica a principal no registry (appwindows): as janelas
		// filhas (config, logs) nascem ligadas a ela e fecham junto.
		Name:  "main",
		Title: "FINAL FANTASY XIII Trilogy Resources Editor",
		// Window sized to the golden ratio (1280 / 800 ≈ 1.6).
		Width:  1280,
		Height: 800,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour:   application.NewRGB(6, 7, 15),
		URL:                "/",
		UseApplicationMenu: true,
	})

	// Create a goroutine that emits an event containing the current time every second.
	// The frontend can listen to this event and update the UI accordingly.
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// Check silencioso de atualização (~5s depois).
	appupdater.StartupCheck(app)

	// Run the application. This blocks until the application has been exited.
	err = app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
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
