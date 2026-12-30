package menu

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"path/filepath"

	"ffresources/internal/families/white/profile/parts"
	whiteservice "ffresources/internal/families/white/service"
	"ffresources/internal/platform/appwindows"
	"ffresources/internal/platform/nativedialog"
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

// onImportMulti é Texto ▸ Importar ▸ Multi-escopo…: só abre a janela filha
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

// onImportText é Texto ▸ Importar ▸ <part> ▸ <kind> ▸ <formato>. O artefato
// é filtrado pelo kind escolhido (TextImportOptions.Kinds).
func (c *Controller) onImportText(part, kind, format string) {
	title := "Importar " + kindLabel(kind) + " (" + partLabel(part) + ") — " + formatLabel(format)
	path, ok := nativedialog.PickOpenSingle(title+" — selecione o artefato", textImportFilters(format))
	if !ok {
		return
	}

	writeMods, insertFilelist, ok := c.askDestination(part, title)
	if !ok {
		return
	}
	opts := common.TextImportOptions{
		Kinds:          []string{kind},
		WriteMods:      writeMods,
		InsertFilelist: insertFilelist,
	}
	summary, err := c.svc.PreviewImport(part, path, opts)
	if err != nil {
		fail(title, err)
		return
	}
	if len(summary.Errors) > 0 {
		nativedialog.Warn(title+" — bloqueado", joinCapped(summary.Errors, 8))
		return
	}

	if idx, ok := nativedialog.Choose(title+" — prévia", importSummaryMessage(summary), "Continuar", "Cancelar"); !ok || idx != 0 {
		return
	}

	changed, err := c.svc.ImportFile(part, path, opts)
	if err != nil && isFilelistConflict(err) {
		if idx, ok := nativedialog.Choose(
			"Conflito de filelist",
			err.Error()+"\n\nAdotar o estado atual do filelist e continuar?",
			"Adotar estado atual",
			"Cancelar",
		); ok && idx == 0 {
			opts.FilelistConflictResolution = dto.FilelistConflictRebase
			changed, err = c.svc.ImportFile(part, path, opts)
		} else {
			return
		}
	}
	if err != nil {
		fail(title, err)
		return
	}

	if changed == 0 {
		opresult.Emit(opresult.Result{
			Kind:    "import",
			Tone:    opresult.ToneWarning,
			Title:   title,
			Summary: "Nada a importar — os values são iguais ao texto atual ou ao original.",
		})
		return
	}
	opresult.Emit(opresult.Result{
		Kind:    "import",
		Tone:    opresult.ToneSuccess,
		Title:   title,
		Summary: fmt.Sprintf("%d texto(s) atualizado(s).", changed),
	})
}

// onImportTranslatedBatch é Texto ▸ Importar ▸ <part> ▸ Lote de translated/text.
func (c *Controller) onImportTranslatedBatch(part string) {
	title := "Importar lote de translated/text (" + partLabel(part) + ")"
	kinds := parts.Kinds(part)
	writeMods, insertFilelist, ok := c.askDestination(part, title)
	if !ok {
		return
	}
	opts := common.TextImportOptions{WriteMods: writeMods, InsertFilelist: insertFilelist}

	batch, err := c.svc.PreviewImportTranslatedWithOptions(part, kinds, opts)
	if err != nil {
		fail(title, err)
		return
	}
	if batch.EntryCount == 0 && len(batch.Files) == 0 {
		opresult.Emit(opresult.Result{
			Kind:    "import",
			Tone:    opresult.ToneWarning,
			Title:   title,
			Summary: "Nenhum artefato encontrado em translated/text/" + part + ".",
		})
		return
	}

	if idx, ok := nativedialog.Choose(title+" — prévia", batchSummaryMessage(batch), "Continuar", "Cancelar"); !ok || idx != 0 {
		return
	}

	res, err := c.svc.ImportTranslated(part, kinds, opts)
	if err != nil && isFilelistConflict(err) {
		if idx, ok := nativedialog.Choose(
			"Conflito de filelist",
			err.Error()+"\n\nAdotar o estado atual do filelist e continuar?",
			"Adotar estado atual",
			"Cancelar",
		); ok && idx == 0 {
			opts.FilelistConflictResolution = dto.FilelistConflictRebase
			res, err = c.svc.ImportTranslated(part, kinds, opts)
		} else {
			return
		}
	}
	if err != nil {
		fail(title, err)
		return
	}

	tone := opresult.ToneSuccess
	if len(res.Errors) > 0 || len(res.Warnings) > 0 {
		tone = opresult.ToneWarning
	}
	sections := make([]opresult.Section, 0, 2)
	if len(res.Warnings) > 0 {
		sections = append(sections, opresult.Section{
			Title: "Avisos", Items: res.Warnings, Tone: "warning",
		})
	}
	if len(res.Errors) > 0 {
		sections = append(sections, opresult.Section{
			Title: "Erros", Items: res.Errors, Tone: "error",
		})
	}
	opresult.Emit(opresult.Result{
		Kind:     "import",
		Tone:     tone,
		Title:    title,
		Summary:  fmt.Sprintf("%d texto(s) atualizado(s) em %d unidade(s).", res.ChangedTexts, res.EntryCount),
		Sections: sections,
	})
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

// addTextImportMenu preenche Texto ▸ Importar ▸ <part>.
func (c *Controller) addTextImportMenu(part string, importMenu *application.Menu) {
	partMenu := importMenu.AddSubmenu(partLabel(part))
	for _, kind := range parts.Kinds(part) {
		kindMenu := partMenu.AddSubmenu(kindLabel(kind))
		for _, f := range textFormats {
			kindMenu.Add("Importar " + f.label).OnClick(func(*application.Context) {
				c.onImportText(part, kind, f.key)
			})
		}
	}
	partMenu.AddSeparator()
	partMenu.Add("Lote de translated/text (todos os tipos)…").OnClick(func(*application.Context) {
		c.onImportTranslatedBatch(part)
	})
}
