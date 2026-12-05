package main

import (
	"embed"
	"log"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"ffresources/internal/shared/apppresence"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/tray.png
var trayIcon []byte

var (
	mainWindow     *application.WebviewWindow
	systemTray     *application.SystemTray
	launcherHidden atomic.Bool
)

func init() {
	// Evento interno do launcher: backend -> frontend com os IDs rodando.
	application.RegisterEvent[[]string](eventRunning)
}

// main function serves as the application's entry point. It initializes the
// application, creates the launcher window and registers the services used by
// the frontend.
func main() {
	app := application.New(application.Options{
		Name:        "FF Resources",
		Description: "Launcher da suíte FF Resources",
		Services: []application.Service{
			application.NewService(launcherService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: apppresence.LauncherInstanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				showLauncher()
			},
		},
	})

	// O single instance acima já impediu uma segunda instância. Esta presença
	// é a mesma que o launcher consulta nos outros apps; mantê-la aqui também
	// deixa o launcher discoverable para ferramentas futuras.
	presence, err := apppresence.Acquire(apppresence.LauncherInstanceID)
	if err != nil {
		log.Printf("launcher: presença: %v", err)
		os.Exit(1)
	}
	defer presence.Close()

	// Janela larga o bastante para os dois cards lado a lado (FFX e FFXIII).
	mainWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "FF Resources",
		Width:     1080,
		Height:    720,
		MinWidth:  900,
		MinHeight: 620,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		Windows: application.WindowsWindow{
			Theme: application.Dark,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	if launchMode == "production" {
		setupTray(app)
	}
	launcherService.start()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// setupTray cria o ícone da bandeja usado quando o launcher está oculto.
func setupTray(app *application.App) {
	systemTray = app.SystemTray.New()
	systemTray.SetIcon(trayIcon)
	systemTray.SetTooltip("FF Resources")

	menu := app.NewMenu()
	menu.Add("Mostrar launcher").OnClick(func(*application.Context) {
		showLauncher()
	})
	menu.AddSeparator()
	menu.Add("Sair").OnClick(func(*application.Context) {
		app.Quit()
	})
	systemTray.SetMenu(menu)

	systemTray.OnClick(showLauncher)
	systemTray.OnDoubleClick(showLauncher)
	systemTray.OnRightClick(func() {
		systemTray.OpenMenu()
	})

	// O tray entra no app.Run; esconde depois que ele existir, se o launcher
	// ainda estiver visível.
	go func() {
		time.Sleep(400 * time.Millisecond)
		application.InvokeSync(func() {
			if systemTray != nil && !launcherHidden.Load() {
				systemTray.Hide()
			}
		})
	}()
}

// showLauncher restaura a janela (tray, duplo clique ou segunda instância).
func showLauncher() {
	application.InvokeSync(func() {
		launcherHidden.Store(false)
		if systemTray != nil {
			systemTray.Hide()
		}
		if mainWindow != nil {
			mainWindow.UnMinimise()
			mainWindow.Show()
			mainWindow.Focus()
		}
	})
}

// hideLauncher esconde a janela para a bandeja. No Linux, além do tray,
// minimiza para a barra de tarefas: o tray depende do desktop (StatusNotifier).
func hideLauncher() {
	application.InvokeSync(func() {
		launcherHidden.Store(true)
		if mainWindow != nil {
			if runtime.GOOS == "linux" {
				mainWindow.Minimise()
			} else {
				mainWindow.Hide()
			}
		}
		if systemTray != nil {
			systemTray.Show()
			// Reaplica depois do Show: alguns shells limpam o szTip no
			// NIM_MODIFY de estado (mostrar/ocultar).
			systemTray.SetTooltip("FF Resources")
		}
	})
}

func isLauncherHidden() bool {
	return launcherHidden.Load()
}
