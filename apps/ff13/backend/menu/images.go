package menu

import (
	"fmt"
	"strings"

	"ffresources/internal/platform/nativedialog"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/opresult"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// onExportImages é Imagens ▸ <part> ▸ Exportar .dds/.png do container.
func (c *Controller) onExportImages(part, format string) {
	title := "Exportar ." + format + " (" + partLabel(part) + ")"
	path, ok := nativedialog.PickOpenSingle(title+" — selecione o container", imageContainerFilters())
	if !ok {
		return
	}

	refs, err := c.svc.ListImageRefsFromPath(part, path)
	if err != nil {
		fail(title, err)
		return
	}
	if len(refs) == 0 {
		nativedialog.Info(title, "Nenhum registro de imagem encontrado no arquivo apontado.")
		return
	}

	res, err := c.svc.ExportImages(part, refs, format, "")
	if err != nil {
		fail(title, err)
		return
	}

	msg := fmt.Sprintf("%d imagem(ns) exportada(s).", len(res.Done))
	if len(res.Done) > 0 {
		msg += "\n\n" + joinCapped(res.Done, 8)
	}
	if len(res.Failed) > 0 {
		msg += fmt.Sprintf("\n\nFalhas (%d):\n%s", len(res.Failed), joinCapped(res.Failed, 6))
		nativedialog.Warn(title+" — concluído com ressalvas", strings.TrimSpace(msg))
		return
	}
	nativedialog.Info(title+" — concluído", strings.TrimSpace(msg))
}

// onImportImagePair é Imagens ▸ <part> ▸ Importar DDS em imagem.
// O container identifica a tabela; o nome do DDS identifica o registro.
func (c *Controller) onImportImagePair(part string) {
	title := "Importar DDS em imagem (" + partLabel(part) + ")"
	container, ok := nativedialog.PickOpenSingle(title+" — selecione o container", imageImportContainerFilters())
	if !ok {
		return
	}
	dds, ok := nativedialog.PickOpenSingle(title+" — selecione o .dds", ddsFilter())
	if !ok {
		return
	}

	opts := dto.ImageImportOptions{WriteMods: true}
	summary, err := c.svc.PreviewImportImagePair(part, container, dds, opts)
	if err != nil {
		fail(title, err)
		return
	}
	if !summary.Compatible {
		nativedialog.Warn(title+" — incompatível", imagePairMessage(summary))
		return
	}
	if idx, ok := nativedialog.Choose(title+" — prévia", imagePairMessage(summary), "Continuar", "Cancelar"); !ok || idx != 0 {
		return
	}

	writeMods, insertFilelist, ok := c.askDestination(part, title)
	if !ok {
		return
	}
	opts.WriteMods = writeMods
	opts.InsertFilelist = insertFilelist

	summary, err = c.svc.ImportImagePair(part, container, dds, opts)
	if err != nil && isFilelistConflict(err) {
		if idx, ok := nativedialog.Choose(
			"Conflito de filelist",
			err.Error()+"\n\nAdotar o estado atual do filelist e continuar?",
			"Adotar estado atual",
			"Cancelar",
		); ok && idx == 0 {
			opts.FilelistConflictResolution = dto.FilelistConflictRebase
			summary, err = c.svc.ImportImagePair(part, container, dds, opts)
		} else {
			return
		}
	}
	if err != nil {
		fail(title, err)
		return
	}
	opresult.Emit(opresult.Result{
		Kind:    "import",
		Tone:    opresult.ToneSuccess,
		Title:   title,
		Summary: "DDS importado com sucesso.",
		Sections: []opresult.Section{{
			Title: "Detalhes",
			Items: strings.Split(strings.TrimSpace(imagePairMessage(summary)), "\n"),
		}},
	})
}

// onImportImagesTranslated é Imagens ▸ <part> ▸ Importar imagens de
// translated/images/<part>.
func (c *Controller) onImportImagesTranslated(part string) {
	title := "Importar imagens de translated/images (" + partLabel(part) + ")"
	preview, err := c.svc.PreviewImportImages(part)
	if err != nil {
		fail(title, err)
		return
	}
	if preview.Max == 0 {
		opresult.Emit(opresult.Result{
			Kind:    "import",
			Tone:    opresult.ToneWarning,
			Title:   title,
			Summary: "Nenhum .dds encontrado em translated/images/" + part + ".",
		})
		return
	}
	if idx, ok := nativedialog.Choose(title+" — prévia", imagePreviewMessage(preview), "Continuar", "Cancelar"); !ok || idx != 0 {
		return
	}

	entries := make([]dto.ImageImportSelectionEntry, 0, len(preview.Entries))
	for _, e := range preview.Entries {
		if e.ValidationError == "" && e.Selected {
			entries = append(entries, dto.ImageImportSelectionEntry{ID: e.ID, Image: true})
		}
	}
	if len(entries) == 0 {
		opresult.Emit(opresult.Result{
			Kind:    "import",
			Tone:    opresult.ToneWarning,
			Title:   title,
			Summary: "Nada a importar — nenhuma imagem nova/diferente selecionada.",
		})
		return
	}

	writeMods, insertFilelist, ok := c.askDestination(part, title)
	if !ok {
		return
	}
	selection := dto.ImageImportSelection{
		Entries:        entries,
		WriteMods:      writeMods,
		InsertFilelist: insertFilelist,
	}
	if insertFilelist && preview.Conflict != nil && preview.Conflict.Changed {
		if idx, ok := nativedialog.Choose(
			"Conflito de filelist",
			"O filelist foi alterado fora do app.\n\nAdotar o estado atual e continuar?",
			"Adotar estado atual",
			"Cancelar",
		); ok && idx == 0 {
			selection.FilelistConflictResolution = dto.FilelistConflictRebase
		} else {
			return
		}
	}

	res, err := c.svc.ImportImages(part, selection)
	if err != nil {
		fail(title, err)
		return
	}
	tone := opresult.ToneSuccess
	if len(res.Failed) > 0 || len(res.Warnings) > 0 {
		tone = opresult.ToneWarning
	}
	sections := make([]opresult.Section, 0, 2)
	if len(res.Warnings) > 0 {
		sections = append(sections, opresult.Section{
			Title: "Avisos", Items: res.Warnings, Tone: "warning",
		})
	}
	if len(res.Failed) > 0 {
		sections = append(sections, opresult.Section{
			Title: fmt.Sprintf("Falhas (%d)", len(res.Failed)),
			Items: res.Failed,
			Tone:  "error",
		})
	}
	opresult.Emit(opresult.Result{
		Kind:     "import",
		Tone:     tone,
		Title:    title,
		Summary:  fmt.Sprintf("%d imagem(ns) atualizada(s).", len(res.Updated)),
		Sections: sections,
	})
}

// addImageMenu preenche Imagens ▸ <part>.
func (c *Controller) addImageMenu(part string, imageMenu *application.Menu) {
	partMenu := imageMenu.AddSubmenu(partLabel(part))
	partMenu.Add("Exportar .dds do container…").OnClick(func(*application.Context) {
		c.onExportImages(part, "dds")
	})
	partMenu.Add("Exportar .png do container…").OnClick(func(*application.Context) {
		c.onExportImages(part, "png")
	})
	partMenu.AddSeparator()
	partMenu.Add("Importar DDS em imagem (container + DDS)…").OnClick(func(*application.Context) {
		c.onImportImagePair(part)
	})
	partMenu.Add("Importar imagens de translated/images…").OnClick(func(*application.Context) {
		c.onImportImagesTranslated(part)
	})
}
