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
// app.Menu.Set(...). A ordem dos itens é a régua combinada: Arquivo,
// Imagens (telas apontadas), Texto (Exportar/Importar por kind + ferramentas
// de artefato) e Ajuda.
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

	// ---- Imagens ---------------------------------------------------------
	// Extrair/Importar imagens apontadas: só abrem as janelas filhas
	// compartilhadas (/w/#image-extract, /w/#image-import) — os arquivos são
	// escolhidos, vistos e validados dentro da tela, sem depender de aba
	// ativa nem de versão selecionada (import: saída em imported/ ao lado
	// do binário).
	imageMenu := menu.AddSubmenu("Imagens")
	imageMenu.Add("Extrair imagens…").
		OnClick(func(*application.Context) { c.onExtractImages() })
	imageMenu.Add("Importar imagens…").
		OnClick(func(*application.Context) { c.onImportImages() })

	// ---- Texto (export/import por kind + artefato avulso: $hash) ---------
	// Exportar/Importar são por kind da árvore de data; Separar/Unir abrem a
	// janela filha compartilhada já no modo (/w/#separate, /w/#join);
	// Dedupe/Resolver são os atalhos nativos de um arquivo (a mesma engine
	// do checkbox sem-dedup das telas).
	artifactMenu := menu.AddSubmenu("Texto")
	// Exportar texto…: janela filha compartilhada (/w/#text-export) — o fluxo
	// AVULSO apontado (binários de texto ou busca em pasta), um artefato por
	// binário ao lado de cada um. O submenu por kind abaixo é legado (saire
	// quando a tela estiver completa — ver docs/plano-export-texto.md).
	artifactMenu.Add("Exportar texto…").
		OnClick(func(*application.Context) { c.onExportTextScreen() })
	// Exportar multi-escopo…: janela filha (/w/#multi-export) com a seleção
	// versões × plataformas, formato e merge/common do export multi. Separado
	// do Exportar texto (avulso apontado) e do submenu por kind (aba ativa).
	artifactMenu.Add("Exportar multi-escopo…").
		OnClick(func(*application.Context) { c.onExportMulti() })
	artifactMenu.AddSeparator()

	// ---- Exportar (export por kind da árvore de data) ---------------------
	exportMenu := artifactMenu.AddSubmenu("Exportar")
	for _, k := range textKinds {
		kindMenu := exportMenu.AddSubmenu(k.label)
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

	// ---- Importar (mesmos kinds de Exportar) ----------------------------
	importMenu := artifactMenu.AddSubmenu("Importar")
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

	artifactMenu.AddSeparator()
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
