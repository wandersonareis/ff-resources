package menu

import (
	"strings"

	"ffresources/internal/families/white/profile/parts"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// menuPart é uma part da trilogia no menu (rótulo curto, como no header).
type menuPart struct {
	id    string
	label string
}

var menuParts = []menuPart{
	{id: "part1", label: "FFXIII"},
	{id: "part2", label: "FFXIII-2"},
	{id: "part3", label: "LRFFXIII"},
}

// textFormat é um formato do submenu de texto.
type textFormat struct {
	key   string
	label string
}

var textFormats = []textFormat{
	{key: "json", label: "JSON"},
	{key: "strings", label: "Strings"},
	{key: "csv", label: "CSV"},
	{key: "xlsx", label: "XLSX"},
	{key: "po", label: "PO (gettext)"},
}

var kindLabels = map[string]string{
	parts.KindAC:       "Habilidades",
	parts.KindResident: "Residentes",
	parts.KindZone:     "Zonas",
	parts.KindEvent:    "Eventos",
	parts.KindScenario: "Cenários",
	parts.KindText:     "Textos",
}

func kindLabel(kind string) string {
	if label, ok := kindLabels[strings.ToLower(strings.TrimSpace(kind))]; ok {
		return label
	}
	return kind
}

func formatLabel(format string) string {
	for _, f := range textFormats {
		if f.key == format {
			return f.label
		}
	}
	return strings.ToUpper(format)
}

func partLabel(part string) string {
	for _, p := range menuParts {
		if p.id == part {
			return p.label
		}
	}
	return part
}

func artifactFormatFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Artefatos com refs (*.json;*.strings;*.csv;*.xlsx)", Pattern: "*.json;*.strings;*.csv;*.xlsx"},
		{DisplayName: "JSON (*.json)", Pattern: "*.json"},
		{DisplayName: "Strings (*.strings)", Pattern: "*.strings"},
		{DisplayName: "CSV (*.csv)", Pattern: "*.csv"},
		{DisplayName: "XLSX (*.xlsx)", Pattern: "*.xlsx"},
	}
}

func textImportFilters(format string) []application.FileFilter {
	label := formatLabel(format)
	pattern := "*." + format
	return []application.FileFilter{
		{DisplayName: label + " (" + pattern + ")", Pattern: pattern},
	}
}

func imageContainerFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Containers de imagem (*.xgr;*.xfv;*.trb;*.wpd;*.bin;*.grs;*.wdb;*.xwb;*.xwp)", Pattern: "*.xgr;*.xfv;*.trb;*.wpd;*.bin;*.grs;*.wdb;*.xwb;*.xwp"},
		{DisplayName: "Imagens diretas (*.dds;*.png)", Pattern: "*.dds;*.png"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}

func imageImportContainerFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Containers de imagem (*.xgr;*.xfv;*.trb;*.wpd;*.bin;*.grs;*.wdb;*.xwb;*.xwp)", Pattern: "*.xgr;*.xfv;*.trb;*.wpd;*.bin;*.grs;*.wdb;*.xwb;*.xwp"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}

func ddsFilter() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "DirectDraw Surface (*.dds)", Pattern: "*.dds"},
	}
}
