package menu

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Build monta a árvore do menu nativo do FF13. A part é explícita em cada
// grupo (FFXIII/FFXIII-2/LRFFXIII); nenhuma ação depende da aba visível.
func Build(a *application.App, c *Controller) *application.Menu {
	menu := a.NewMenu()

	fileMenu := menu.AddSubmenu("Arquivo")
	// Converter artefato: janela filha compartilhada (/w/#convert); o menu
	// só abre — perfil, probe e escrita moram no serviço artifactconvert.
	fileMenu.Add("Converter artefato…").
		OnClick(func(*application.Context) { c.onConvert() })
	fileMenu.AddSeparator()
	fileMenu.Add("Sair").
		SetAccelerator("Ctrl+Q").
		OnClick(func(*application.Context) { c.onQuit(a) })

	exportMenu := menu.AddSubmenu("Exportar")
	for _, p := range menuParts {
		c.addTextExportMenu(p.id, exportMenu)
	}

	importMenu := menu.AddSubmenu("Importar")
	for _, p := range menuParts {
		c.addTextImportMenu(p.id, importMenu)
	}

	imageMenu := menu.AddSubmenu("Imagens")
	for _, p := range menuParts {
		c.addImageMenu(p.id, imageMenu)
	}

	c.addDedupeMenu(menu)
	c.addHelpMenu(menu)

	return menu
}
