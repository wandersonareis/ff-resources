package service

import (
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"ffresources/apps/ff13/backend/dialog"
	"ffresources/internal/families/white/profile/config"
)

// SelectImportFile abre o seletor de UM artefato de texto (JSON/Strings/CSV/
// XLSX/PO). O diretório inicial é o edits/ do export; se ele não existir,
// cai no translated/text/<part> e, por fim, na raiz de mods.
func (FF13Service) SelectImportFile(part string) string {
	part = config.NormalizePart(part)
	root, err := config.DataRoot("mods")
	if err != nil {
		return dialog.PickFile("Importar textos…", "", textImportFilters()...)
	}
	dir := filepath.Join(root, "edits")
	if !dirExists(dir) {
		dir = filepath.Join(root, "translated", "text", part)
	}
	if !dirExists(dir) {
		dir = root
	}
	return dialog.PickFile("Importar textos…", dir, textImportFilters()...)
}

// SelectImportNodeFile abre o seletor do import POR NÓ: o mesmo diálogo
// aceita os 5 formatos de texto e os binários .ztr/.bin. A extensão decide
// o caminho no backend.
func (FF13Service) SelectImportNodeFile(part string) string {
	part = config.NormalizePart(part)
	root, err := config.DataRoot("mods")
	if err != nil {
		return dialog.PickFile("Importar no filelist…", "", nodeImportFilters()...)
	}
	dir := filepath.Join(root, "edits")
	if !dirExists(dir) {
		dir = filepath.Join(root, "translated", "text", part)
	}
	if !dirExists(dir) {
		dir = root
	}
	return dialog.PickFile("Importar no filelist…", dir, nodeImportFilters()...)
}

func nodeImportFilters() []application.FileFilter {
	filters := textImportFilters()
	filters = append([]application.FileFilter{
		{DisplayName: "Texto ou binário (*.json;*.strings;*.csv;*.xlsx;*.po;*.ztr;*.bin)", Pattern: "*.json;*.strings;*.csv;*.xlsx;*.po;*.ztr;*.bin"},
	}, filters...)
	return filters
}

func textImportFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "JSON (*.json)", Pattern: "*.json"},
		{DisplayName: "Strings (*.strings)", Pattern: "*.strings"},
		{DisplayName: "CSV (*.csv)", Pattern: "*.csv"},
		{DisplayName: "Excel (*.xlsx)", Pattern: "*.xlsx"},
		{DisplayName: "PO (*.po)", Pattern: "*.po"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}
