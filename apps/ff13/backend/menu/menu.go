package menu

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Build monta a árvore do menu nativo do FF13. A part é explícita em cada
// grupo (FFXIII/FFXIII-2/LRFFXIII); nenhuma ação depende da aba visível.
// Ordem: Arquivo, Imagens (telas apontadas), Texto (export/import por part +
// ferramentas de artefato) e Ajuda.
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

	// Extrair/Importar imagens apontadas: itens únicos, sem part — as telas
	// escolhem o arquivo, as imagens e o formato/DDS, e gravam ao lado do
	// binário (import: pasta imported/ reaproveitável da mesma origem).
	imageMenu := menu.AddSubmenu("Imagens")
	imageMenu.Add("Extrair imagens…").
		OnClick(func(*application.Context) { c.onExtractImages() })
	imageMenu.Add("Importar imagens…").
		OnClick(func(*application.Context) { c.onImportImages() })

	textoMenu := menu.AddSubmenu("Texto")
	// Exportar texto…: janela filha compartilhada (/w/#text-export) — fluxo
	// APONTADO avulso, um artefato por binário ao lado de cada um.
	textoMenu.Add("Exportar texto…").
		OnClick(func(*application.Context) { c.onExportTextScreen() })
	// Exportar multi-escopo: janela filha (/w/#multi-export) com a seleção de
	// versões do jogo × plataformas × variantes; independe da aba visível.
	c.exportMultiItem = textoMenu.Add("Exportar multi-escopo…").
		OnClick(func(*application.Context) { c.onExportMulti() })
	// Importar texto…: janela filha compartilhada (/w/#text-import) — import
	// APONTADO avulso (binário + texto compatível, abas Arquivo/Pasta).
	textoMenu.Add("Importar texto…").
		OnClick(func(*application.Context) { c.onImportTextScreen() })
	c.importMultiItem = textoMenu.Add("Importar multi-escopo (translated/text)…").
		OnClick(func(*application.Context) { c.onImportMulti() })
	textoMenu.AddSeparator()
	c.addTextToolsMenu(textoMenu)

	c.addHelpMenu(menu)
	// Estado inicial (o refresh também roda nos eventos de config/fonte).
	c.RefreshMultiMenu()

	return menu
}
