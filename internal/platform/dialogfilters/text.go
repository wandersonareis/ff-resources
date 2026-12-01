// Package dialogfilters contém os filtros nativos compartilhados pelos apps.
// Os filtros não têm coringa "*.*": o primeiro item é "todos os formatos
// compatíveis" (padrão do diálogo) e cada formato tem o seu, com a extensão
// visível no rótulo.
package dialogfilters

import "github.com/wailsapp/wails/v3/pkg/application"

// IndividualTextFilters são os formatos de texto separados.
func IndividualTextFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "JSON (*.json)", Pattern: "*.json"},
		{DisplayName: "Strings (*.strings)", Pattern: "*.strings"},
		{DisplayName: "CSV (*.csv)", Pattern: "*.csv"},
		{DisplayName: "Excel (*.xlsx)", Pattern: "*.xlsx"},
		{DisplayName: "PO (*.po)", Pattern: "*.po"},
	}
}

// TextImportFilters devolve o filtro padrão "todos os formatos de texto"
// seguido dos filtros individuais. Sem "*.*".
func TextImportFilters() []application.FileFilter {
	filters := []application.FileFilter{
		{DisplayName: "Todos os formatos de texto (*.json;*.strings;*.csv;*.xlsx;*.po)", Pattern: "*.json;*.strings;*.csv;*.xlsx;*.po"},
	}
	return append(filters, IndividualTextFilters()...)
}
