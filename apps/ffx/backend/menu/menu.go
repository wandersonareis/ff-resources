// Montagem do menu nativo do aplicativo (Wails v3). Este arquivo só declara
// ESTRUTURA — rótulos, submenus e a ligação item→handler; os handlers vivem
// em actions.go e as regras no backend/appcore.
//
//	Aqui apenas o backend e o dialog do Wails — nada de frontend JS.
//
// Plataformas: no Windows/Linux o menu aparece na barra de título da
// janela; no macOS, no menu superior.
package menu

import (
	"ffresources/internal/families/ffx/appcore"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Build monta a árvore do menu e devolve o menu pronto para
// app.Menu.Set(...). A ordem dos itens é a régua combinada: Texto por
// kind (árvore de data), Imagem, Dedupe, Importar por kind e Ajuda.
func Build(a *application.App, c *Controller) *application.Menu {
	menu := a.NewMenu()

	// ---- Arquivo ------------------------------------------------------
	fileMenu := menu.AddSubmenu("Arquivo")
	// Popular dados: ÚNICO caminho do populate (menu nativo Wails, sem
	// frontend) — sempre a plataforma ativa, todas as versões, por
	// complemento a partir da lista embutida e dos containers disponíveis.
	fileMenu.Add("Popular dados da plataforma ativa…").
		OnClick(func(*application.Context) { c.onPopulateData() })
	// Conversor de artefatos: janela filha compartilhada (/w/#convert); o menu
	// só abre — perfil, probe e escrita moram no serviço artifactconvert.
	fileMenu.Add("Conversor de artefatos…").
		OnClick(func(*application.Context) { c.onConvert() })
	fileMenu.AddSeparator()
	fileMenu.Add("Sair").
		SetAccelerator("Ctrl+Q").
		OnClick(func(*application.Context) { a.Quit() })

	// ---- Imagem --------------------------------------------------------
	imageMenu := menu.AddSubmenu("Imagem")
	// Extrair imagens apontadas: só abre a janela filha compartilhada
	// (/w/#image-extract) — os phyres são escolhidos, vistos e extraídos
	// dentro da tela, sem depender de aba ativa nem de versão selecionada.
	imageMenu.Add("Extrair imagens…").
		OnClick(func(*application.Context) { c.onExtractImages() })
	// Importar imagens apontadas: espelho apontado da extração — abre a
	// janela filha compartilhada (/w/#image-import); os .dds são escolhidos e
	// validados dentro da tela, com saída em imported/ ao lado do binário.
	imageMenu.Add("Importar imagens…").
		OnClick(func(*application.Context) { c.onImportImages() })
	imageMenu.AddSeparator()
	imageMenu.Add("Importar .dds").
		OnClick(func(*application.Context) { c.onImportImage() })

	// ---- Texto (artefato avulso: agrupamento + $hash) -------------------
	// Separar/Unir abrem a janela filha compartilhada já no modo
	// (/w/#separate, /w/#join); Dedupe/Resolver são os atalhos nativos
	// de um arquivo (a mesma engine do checkbox sem-dedup das telas).
	artifactMenu := menu.AddSubmenu("Texto")
	artifactMenu.Add("Separar artefato…").
		OnClick(func(*application.Context) { c.onSeparate() })
	artifactMenu.Add("Unir artefatos…").
		OnClick(func(*application.Context) { c.onJoin() })
	artifactMenu.AddSeparator()
	dedupeMenu := artifactMenu.AddSubmenu("Dedupe")
	dedupeMenu.Add("Substituir repetidos por hash").
		OnClick(func(*application.Context) { c.onDedupe() })
	dedupeMenu.Add("Resolver hashes").
		OnClick(func(*application.Context) { c.onDupe() })

	// ---- Exportar (export por kind da árvore de data) ---------------------
	textMenu := menu.AddSubmenu("Exportar")
	for _, k := range textKinds {
		kindMenu := textMenu.AddSubmenu(k.label)
		kindMenu.Add("Exportar JSON").
			OnClick(func(*application.Context) { c.onExportText(k.kind, appcore.FormatJSON) })
		kindMenu.Add("Exportar Strings").
			OnClick(func(*application.Context) { c.onExportText(k.kind, appcore.FormatStrings) })
		kindMenu.Add("Exportar CSV").
			OnClick(func(*application.Context) { c.onExportText(k.kind, appcore.FormatCSV) })
		kindMenu.Add("Exportar XLSX").
			OnClick(func(*application.Context) { c.onExportText(k.kind, appcore.FormatXLSX) })
		kindMenu.Add("Exportar PO (gettext)").
			OnClick(func(*application.Context) { c.onExportText(k.kind, appcore.FormatPO) })
	}

	// ---- Importar (mesmos kinds do Texto) -------------------------------
	importMenu := menu.AddSubmenu("Importar")
	for _, k := range textKinds {
		kindMenu := importMenu.AddSubmenu(k.label)
		kindMenu.Add("Importar JSON").
			OnClick(func(*application.Context) { c.onImportText(k.kind, appcore.FormatJSON) })
		kindMenu.Add("Importar Strings").
			OnClick(func(*application.Context) { c.onImportText(k.kind, appcore.FormatStrings) })
		kindMenu.Add("Importar CSV").
			OnClick(func(*application.Context) { c.onImportText(k.kind, appcore.FormatCSV) })
		kindMenu.Add("Importar XLSX").
			OnClick(func(*application.Context) { c.onImportText(k.kind, appcore.FormatXLSX) })
		kindMenu.Add("Importar PO (gettext)").
			OnClick(func(*application.Context) { c.onImportText(k.kind, appcore.FormatPO) })
	}

	// ---- Ajuda ----------------------------------------------------------
	// "Código-fonte" saiu do menu: os links de código-fonte E releases
	// vivem no rodapé da janela Sobre (janela filha de HTML embutido no
	// appwindows).
	helpMenu := menu.AddSubmenu("Ajuda")
	helpMenu.Add("Sobre").
		OnClick(func(*application.Context) { c.onAbout() })
	helpMenu.AddSeparator()
	// Auto-update (backend/appupdater): abre a janela nativa de atualização
	// e roda check → download → verificação → restart. O Wails despacha
	// OnClick fora da thread de UI, então o bloqueio do fluxo não congela
	// a janela.
	helpMenu.Add("Procurar atualizações…").
		OnClick(func(*application.Context) { c.onCheckUpdates() })

	return menu
}
