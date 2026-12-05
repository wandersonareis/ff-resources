package menu

import (
	"fmt"

	"ffresources/internal/platform/appupdater"
	"ffresources/internal/platform/appwindows"
	"ffresources/internal/platform/nativedialog"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// onAbout mostra a ficha do app em diálogo nativo (a janela About HTML é do
// FFX e tem conteúdo/logo daquele jogo).
func (c *Controller) onAbout() {
	msg := fmt.Sprintf(
		"FINAL FANTASY XIII Trilogy Resources Editor\n\n"+
			"Versão do app: %s\n"+
			"Versão do release: %s\n\n"+
			"Código-fonte: %s\n"+
			"Releases: %s",
		appupdater.AppVersion(),
		appupdater.CurrentVersion(),
		appwindows.RepositoryURL,
		appwindows.ReleasesURL,
	)
	nativedialog.Info("Sobre", msg)
}

// onCheckUpdates abre a janela de atualização e roda check → download →
// verificação → stage. Sem release nova a janela fica no estado "atualizado".
func (c *Controller) onCheckUpdates() {
	if err := appupdater.CheckNow(); err != nil {
		nativedialog.Error("Procurar atualizações", nativedialog.ClassifyError(err))
	}
}

// addHelpMenu monta o grupo Ajuda.
func (c *Controller) addHelpMenu(menu *application.Menu) {
	helpMenu := menu.AddSubmenu("Ajuda")
	helpMenu.Add("Sobre").OnClick(func(*application.Context) {
		c.onAbout()
	})
	helpMenu.AddSeparator()
	helpMenu.Add("Procurar atualizações…").OnClick(func(*application.Context) {
		c.onCheckUpdates()
	})
}
