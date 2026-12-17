package menu

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Build monta a árvore do menu nativo do FF13. A part é explícita em cada
// grupo (FFXIII/FFXIII-2/LRFFXIII); nenhuma ação depende da aba visível.
func Build(a *application.App, c *Controller) *application.Menu {
	menu := a.NewMenu()

	fileMenu := menu.AddSubmenu("Arquivo")
	// Conversor de artefatos: janela filha compartilhada (/w/#convert); o menu
	// só abre — perfil, probe e escrita moram no serviço artifactconvert.
	fileMenu.Add("Conversor de artefatos…").
		OnClick(func(*application.Context) { c.onConvert() })
	fileMenu.Add("Popular dados…").
		OnClick(func(*application.Context) { c.onPopulateData() })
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
	// Extrair/Importar imagens apontadas: itens únicos, sem part — as telas
	// escolhem o arquivo, as imagens e o formato/DDS, e gravam ao lado do
	// binário (import: pasta imported/ reaproveitável da mesma origem).
	imageMenu.AddSeparator()
	imageMenu.Add("Extrair imagens…").
		OnClick(func(*application.Context) { c.onExtractImages() })
	imageMenu.Add("Importar imagens…").
		OnClick(func(*application.Context) { c.onImportImages() })

	c.addTextMenu(menu)
	c.addHelpMenu(menu)

	return menu
}
