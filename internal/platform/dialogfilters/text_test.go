package dialogfilters

import (
	"strings"
	"testing"
)

func TestTextImportFiltersNoWildcard(t *testing.T) {
	filters := TextImportFilters()
	if len(filters) != 6 {
		t.Fatalf("filtros = %d, esperado 6 (todos + 5 formatos)", len(filters))
	}
	if !strings.Contains(filters[0].DisplayName, "Todos os formatos") {
		t.Fatalf("primeiro filtro não é 'todos': %+v", filters[0])
	}
	for _, f := range filters {
		if strings.Contains(f.Pattern, "*.*") {
			t.Fatalf("curinga *.* em %q", f.DisplayName)
		}
	}
	for _, ext := range []string{"json", "strings", "csv", "xlsx", "po"} {
		found := false
		for _, f := range filters {
			if f.Pattern == "*."+ext {
				found = true
			}
		}
		if !found {
			t.Fatalf("filtro .%s ausente", ext)
		}
	}
}
