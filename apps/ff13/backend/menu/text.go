package menu

import (
	"fmt"
	"path/filepath"

	"ffresources/internal/families/white/profile/parts"
	whiteservice "ffresources/internal/families/white/service"
	"ffresources/internal/platform/appwindows"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/opresult"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// onExportText é Texto ▸ Exportar ▸ <part> ▸ <kind> ▸ <formato>.
func (c *Controller) onExportText(part, kind, format string) {
	items := []whiteservice.ExportPlanItem{{Kind: kind, Source: "data"}}
	c.exportItems(part, kindLabel(kind), items, format)
}

// onExportAllKinds é Texto ▸ Exportar ▸ <part> ▸ Todos os tipos ▸ <formato>:
// um arquivo por kind, como o "Exportar todos os tipos" do header.
func (c *Controller) onExportAllKinds(part, format string) {
	kinds := parts.Kinds(part)
	items := make([]whiteservice.ExportPlanItem, 0, len(kinds))
	for _, kind := range kinds {
		items = append(items, whiteservice.ExportPlanItem{Kind: kind, Source: "data"})
	}
	c.exportItems(part, "todos os tipos", items, format)
}

func (c *Controller) exportItems(part, what string, items []whiteservice.ExportPlanItem, format string) {
	title := "Exportar " + what + " (" + partLabel(part) + ") — " + formatLabel(format)

	targets, err := c.svc.ExportArtifactTargets(part, items, format)
	if err != nil {
		fail(title, err)
		return
	}
	if existing := existingTargets(targets); !confirmOverwriteTargets(existing) {
		return
	}

	paths, err := c.svc.ExportArtifactBatch(items, part, nil, format, dto.ExportOptions{Decode: true})
	if err != nil {
		fail(title, err)
		return
	}
	if len(paths) == 0 {
		opresult.Emit(opresult.Result{
			Kind:    "export",
			Tone:    opresult.ToneWarning,
			Title:   title,
			Summary: "Nada para exportar.",
		})
		return
	}
	destination := filepath.Dir(paths[0])
	opresult.Emit(opresult.Result{
		Kind:        "export",
		Tone:        opresult.ToneSuccess,
		Title:       title,
		Summary:     fmt.Sprintf("%d arquivo(s) gerado(s)", len(paths)),
		Destination: destination,
		Sections:    []opresult.Section{{Title: "Arquivos gerados", Items: paths}},
	})
}

// onImportTextScreen é Texto ▸ Importar texto…: só abre a janela filha
// compartilhada (/w/#text-import) — o binário, o texto e a validação da pasta
// vivem na tela.
func (c *Controller) onImportTextScreen() {
	if err := appwindows.Open("text-import"); err != nil {
		fail("Importar texto", err)
	}
}

// onImportMulti é Texto ▸ Importar multi-escopo…: só abre a janela filha
// compartilhada (/w/#multi-import) - a seleção de plataformas/versões e o
// resumo do import vivem na tela.
func (c *Controller) onImportMulti() {
	if ok, reason := c.multiScopeReady(); !ok {
		fail("Importar multi-escopo", fmt.Errorf("%s", reason))
		return
	}
	if err := appwindows.Open("multi-import"); err != nil {
		fail("Importar multi-escopo", err)
	}
}

// addTextExportMenu preenche Texto ▸ Exportar ▸ <part>.
func (c *Controller) addTextExportMenu(part string, exportMenu *application.Menu) {
	partMenu := exportMenu.AddSubmenu(partLabel(part))
	for _, kind := range parts.Kinds(part) {
		kindMenu := partMenu.AddSubmenu(kindLabel(kind))
		for _, f := range textFormats {
			kindMenu.Add("Exportar " + f.label).OnClick(func(*application.Context) {
				c.onExportText(part, kind, f.key)
			})
		}
	}
	allMenu := partMenu.AddSubmenu("Todos os tipos")
	for _, f := range textFormats {
		allMenu.Add("Exportar " + f.label).OnClick(func(*application.Context) {
			c.onExportAllKinds(part, f.key)
		})
	}
}
