package service

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"ffresources/apps/ff13/backend/dialog"
	"ffresources/internal/families/white/profile/config"
	whiteservice "ffresources/internal/families/white/service"
	"ffresources/internal/platform/dialogfilters"
)

// SelectImportFile abre o seletor de UM artefato de texto (JSON/Strings/CSV/
// XLSX/PO). O diretório inicial é o de trabalho da tradução:
// translated/text/<part>. Ao clicar em importar, as pastas translated/text e
// translated/images da part são criadas se ainda não existirem.
func (FF13Service) SelectImportFile(part string) string {
	part = config.NormalizePart(part)
	_ = whiteservice.Service{}.EnsureTranslatedDirs(part)
	root, _ := config.DataRoot("mods")
	dir := whiteservice.TranslatedTextRoot(part)
	if !dirExists(dir) {
		dir = whiteservice.TranslatedTextBaseRoot()
	}
	if !dirExists(dir) {
		dir = root
	}
	return dialog.PickFile("Importar textos…", dir, textImportFilters()...)
}

// SelectImportNodeFile abre o seletor do import POR NÓ: o mesmo diálogo
// aceita os 5 formatos de texto e os binários .ztr/.bin/.wpd. A extensão
// decide o caminho no backend.
func (FF13Service) SelectImportNodeFile(part string) string {
	part = config.NormalizePart(part)
	_ = whiteservice.Service{}.EnsureTranslatedDirs(part)
	root, _ := config.DataRoot("mods")
	dir := whiteservice.TranslatedTextRoot(part)
	if !dirExists(dir) {
		dir = whiteservice.TranslatedTextBaseRoot()
	}
	if !dirExists(dir) {
		dir = root
	}
	return dialog.PickFile("Importar no filelist…", dir, nodeImportFilters()...)
}

// individualTextFilters são os formatos de texto separados, com a extensão no
// rótulo. O primeiro filtro de cada seletor é sempre "todos os formatos
// compatíveis"; não existe o coringa *.*.
func individualTextFilters() []application.FileFilter {
	return dialogfilters.IndividualTextFilters()
}

func textImportFilters() []application.FileFilter {
	return dialogfilters.TextImportFilters()
}

func nodeImportFilters() []application.FileFilter {
	filters := []application.FileFilter{
		{DisplayName: "Todos os formatos compatíveis (*.json;*.strings;*.csv;*.xlsx;*.po;*.ztr;*.bin;*.wpd)", Pattern: "*.json;*.strings;*.csv;*.xlsx;*.po;*.ztr;*.bin;*.wpd"},
		{DisplayName: "Texto — todos (*.json;*.strings;*.csv;*.xlsx;*.po)", Pattern: "*.json;*.strings;*.csv;*.xlsx;*.po"},
	}
	filters = append(filters, dialogfilters.IndividualTextFilters()...)
	return append(filters,
		application.FileFilter{DisplayName: "ZTR (*.ztr)", Pattern: "*.ztr"},
		application.FileFilter{DisplayName: "Binário/WPD (*.bin;*.wpd)", Pattern: "*.bin;*.wpd"},
	)
}
