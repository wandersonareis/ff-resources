package service

import (
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/shared/dto"
)

func writeDataZtr(t *testing.T, root, unitID string, keys, texts []string) {
	t.Helper()
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"), testZtrBlob(t, keys, texts))
}

func writeValidationArtifact(t *testing.T, unitID string, rows ...dto.TextRow) string {
	t.Helper()
	path := filepath.Join(TranslatedTextRoot("part1"), "art.json")
	writeTextArtifact(t, path, textUnitCollection(unitID, "part1", rows...))
	return path
}

// TestValidateTextDataOnly: o baseline é data/partN; existir só em mods NÃO
// vale como encontrado.
func TestValidateTextDataOnly(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	// Só em mods/ — o baseline do bulk é data/.
	writeFile(t, filepath.Join(root, "mods", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if v.Found || v.Compatible {
		t.Fatalf("esperado não encontrado em data, veio %+v", v)
	}
	if len(v.Warnings) == 0 || !strings.Contains(v.Warnings[0], "data/partN") {
		t.Fatalf("esperado aviso de data, veio %+v", v.Warnings)
	}
}

// TestValidateTextIncompatibleUnit: chaves de outra unidade = incompatível.
func TestValidateTextIncompatibleUnit(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	writeDataZtr(t, root, unitID, []string{"real1", "real2"}, []string{"A", "B"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "resident1", Source: "X", Target: "Y"},
		dto.TextRow{Index: 1, Name: "resident2", Source: "Z", Target: "W"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if !v.Found || v.Compatible {
		t.Fatalf("esperado encontrado e incompatível, veio %+v", v)
	}
	if v.KeysPresent != 0 || len(v.Errors) == 0 {
		t.Fatalf("esperado 0 presentes + erro, veio %+v", v)
	}
}

// TestValidateTextPartial: 1+ chave casa = compatível com aviso.
func TestValidateTextPartial(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/partial/txtres"
	writeDataZtr(t, root, unitID, []string{"id1", "id2"}, []string{"A", "B"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if !v.Compatible || v.KeysPresent != 1 || v.KeysMissing != 1 {
		t.Fatalf("esperado compatível/parcial, veio %+v", v)
	}
	if len(v.Warnings) == 0 {
		t.Fatalf("esperado aviso de parcial, veio %+v", v)
	}
}

// TestValidateTextRepeatedKeys: chave repetida é repetição real (conta por
// ocorrência, não vira "extra").
func TestValidateTextRepeatedKeys(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/repeat/txtres"
	writeDataZtr(t, root, unitID, []string{"a", "a", "b"}, []string{"A1", "A2", "B"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "a", Source: "A1", Target: "T1"},
		dto.TextRow{Index: 1, Name: "a", Source: "A2", Target: "T2"},
		dto.TextRow{Index: 2, Name: "b", Source: "B", Target: "T3"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if !v.Compatible || v.KeysPresent != 3 || v.KeysExtra != 0 || v.KeysMissing != 0 {
		t.Fatalf("chave repetida deveria casar por ocorrência, veio %+v", v)
	}
}

// TestValidateImageDataMissing: container fora de data = aviso de não
// encontrado (nunca erro).
func TestValidateImageDataMissing(t *testing.T) {
	setupBulkRoot(t)
	v, err := (&Service{}).ValidateImage("part1", dto.ValidationSourceData, dto.ImageValidateItem{
		Path: "gui/resident/missing.win32.xgr/461728_256_1.dds",
	})
	if err != nil {
		t.Fatalf("ValidateImage: %v", err)
	}
	if v.Found || v.Compatible {
		t.Fatalf("esperado não encontrado, veio %+v", v)
	}
	if len(v.Warnings) == 0 || !strings.Contains(v.Warnings[0], "container não encontrado") {
		t.Fatalf("esperado aviso de container, veio %+v", v.Warnings)
	}
}

// TestValidateImageSoloFile: sem a pasta do container não há rastro.
func TestValidateImageSoloFile(t *testing.T) {
	setupBulkRoot(t)
	v, err := (&Service{}).ValidateImage("part1", dto.ValidationSourceData, dto.ImageValidateItem{
		Path: "solta.dds",
	})
	if err != nil {
		t.Fatalf("ValidateImage: %v", err)
	}
	if v.Found {
		t.Fatalf("arquivo solto não deveria ser encontrado: %+v", v)
	}
	if len(v.Warnings) == 0 || !strings.Contains(v.Warnings[0], "arquivo solto") {
		t.Fatalf("esperado aviso de arquivo solto, veio %+v", v.Warnings)
	}
}
