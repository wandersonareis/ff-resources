package service

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// assertNoWildcard garante que nenhum filtro usa o coringa "*.*".
func assertNoWildcard(t *testing.T, filters []application.FileFilter) {
	t.Helper()
	for _, f := range filters {
		if strings.Contains(f.Pattern, "*.*") {
			t.Fatalf("filtro com coringa: %q (%s)", f.DisplayName, f.Pattern)
		}
	}
}

func hasPattern(filters []application.FileFilter, pattern string) bool {
	for _, f := range filters {
		if f.Pattern == pattern {
			return true
		}
	}
	return false
}

func TestTextImportFilters(t *testing.T) {
	filters := textImportFilters()
	assertNoWildcard(t, filters)
	if len(filters) == 0 || !strings.Contains(filters[0].DisplayName, "Todos os formatos") {
		t.Fatalf("primeiro filtro não é 'todos os formatos': %+v", filters)
	}
	for _, ext := range []string{"json", "strings", "csv", "xlsx", "po"} {
		if !hasPattern(filters, "*."+ext) {
			t.Fatalf("filtro individual .%s ausente: %+v", ext, filters)
		}
	}
}

func TestNodeImportFilters(t *testing.T) {
	filters := nodeImportFilters()
	assertNoWildcard(t, filters)
	if len(filters) == 0 || !strings.Contains(filters[0].DisplayName, "Todos os formatos") {
		t.Fatalf("primeiro filtro não é 'todos os formatos': %+v", filters)
	}
	for _, ext := range []string{"json", "strings", "csv", "xlsx", "po", "ztr"} {
		if !hasPattern(filters, "*."+ext) {
			t.Fatalf("filtro individual .%s ausente: %+v", ext, filters)
		}
	}
	if !hasPattern(filters, "*.bin;*.wpd") {
		t.Fatalf("filtro de binário/WPD ausente: %+v", filters)
	}
}

func TestImageImportFilters(t *testing.T) {
	single := imageImportFilters()
	assertNoWildcard(t, single)
	if !hasPattern(single, "*.dds") {
		t.Fatalf("filtro DDS ausente: %+v", single)
	}

	node := imageNodeImportFilters()
	assertNoWildcard(t, node)
	if len(node) == 0 || !strings.Contains(node[0].DisplayName, "Todos os formatos") {
		t.Fatalf("primeiro filtro de imagem não é 'todos os formatos': %+v", node)
	}
	for _, ext := range []string{"dds", "imgb", "xgr", "xfv", "bin"} {
		found := false
		for _, f := range node {
			if strings.Contains(f.Pattern, "*."+ext) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("extensão .%s ausente nos filtros de imagem: %+v", ext, node)
		}
	}
}
