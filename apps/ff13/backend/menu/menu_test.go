package menu

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/shared/dto"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestLabels(t *testing.T) {
	if got := partLabel("part3"); got != "LRFFXIII" {
		t.Fatalf("partLabel = %q", got)
	}
	if got := kindLabel("scenario"); got != "Cenários" {
		t.Fatalf("kindLabel = %q", got)
	}
	if got := formatLabel("po"); got != "PO (gettext)" {
		t.Fatalf("formatLabel = %q", got)
	}
}

func TestImageContainerFiltersAcceptXfv(t *testing.T) {
	for name, filters := range map[string][]application.FileFilter{
		"export": imageContainerFilters(),
		"import": imageImportContainerFilters(),
	} {
		found := false
		for _, f := range filters {
			if strings.Contains(f.Pattern, "*.xfv") && strings.Contains(f.DisplayName, "*.xfv") {
				found = true
			}
		}
		if !found {
			t.Fatalf("filtro de %s sem *.xfv: %+v", name, filters)
		}
	}
}

func TestJoinCapped(t *testing.T) {
	if got := joinCapped([]string{"a", "b"}, 5); got != "a\nb" {
		t.Fatalf("joinCapped = %q", got)
	}
	got := joinCapped([]string{"a", "b", "c", "d"}, 2)
	if !strings.Contains(got, "… e mais 2") {
		t.Fatalf("joinCapped = %q", got)
	}
}

func TestExistingTargets(t *testing.T) {
	dir := t.TempDir()
	exists := filepath.Join(dir, "a.json")
	if err := os.WriteFile(exists, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := existingTargets([]string{exists, filepath.Join(dir, "missing.json")})
	if len(got) != 1 || got[0] != exists {
		t.Fatalf("existingTargets = %v", got)
	}
}

func TestImportSummaryMessage(t *testing.T) {
	msg := importSummaryMessage(dto.ImportSummary{
		Path:       "C:/tmp/resident.json",
		Format:     "json",
		Kind:       "resident",
		EntryCount: 2,
		Warnings:   []string{"aviso"},
	})
	for _, want := range []string{"resident.json", "JSON", "Residentes", "Unidades: 2", "aviso"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("mensagem sem %q:\n%s", want, msg)
		}
	}
}
