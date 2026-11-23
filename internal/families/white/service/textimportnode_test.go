package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/shared/dto"
)

func TestImportNodeTextKeys(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	art := filepath.Join(root, "in.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"},
	))
	svc := &Service{}
	got, err := svc.PreviewImportNode("part1", unitID, art, dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Compatible || got.KeysPresent != 2 || got.KeysMissing != 0 {
		t.Fatalf("summary = %+v", got)
	}
}

func TestImportNodeBinaryNoKeysIsIncompatible(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"real1"}, []string{"Hello"}))
	imp := filepath.Join(root, "other.ztr")
	writeFile(t, imp, testZtrBlob(t, []string{"other"}, []string{"World"}))
	got, err := (&Service{}).PreviewImportNode("part1", unitID, imp, dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.Compatible || got.KeysPresent != 0 || len(got.Errors) == 0 {
		t.Fatalf("summary = %+v", got)
	}
}

func TestImportNodeBinarySizeWarning(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	keys := []string{"id1", "id2", "id3", "id4", "id5", "id6", "id7", "id8", "id9", "id10"}
	texts := []string{"Hello", "World", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"}
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, keys, texts))
	small := filepath.Join(root, "tiny.ztr")
	writeFile(t, small, testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	got, err := (&Service{}).PreviewImportNode("part1", unitID, small, dto.TextImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Binary || !got.SizeWarning || !got.Compatible || got.KeysPresent != 1 {
		t.Fatalf("summary = %+v", got)
	}
}

// TestImportNodeTextWritesModsCreatesDirs fecha o "Comprimir" do import por
// nó: o binário reconstruído vai para mods/partN/<caminho interno> e as pastas
// intermediárias são criadas.
func TestImportNodeTextWritesModsCreatesDirs(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	art := filepath.Join(root, "in.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"},
	))

	got, err := (&Service{}).ImportNode("part1", unitID, art, dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportNode: %v", err)
	}
	if !got.Compatible || got.ChangedTexts != 2 {
		t.Fatalf("summary = %+v", got)
	}

	mods := filepath.Join(root, "mods", "part1", unitID+"_us.ztr")
	raw, err := os.ReadFile(mods)
	if err != nil {
		t.Fatalf("mods não criado em %s: %v", mods, err)
	}
	if gotTexts := decodeUnitText(t, raw); len(gotTexts) != 2 || gotTexts[0] != "Ola" || gotTexts[1] != "Mundo" {
		t.Fatalf("textos em mods = %v, esperado [Ola Mundo]", gotTexts)
	}
}

// TestImportNodeTextModsWriteFailureSurfaces garante que uma falha real de
// escrita não vira "sucesso": o alvo é um diretório, então os.WriteFile falha.
func TestImportNodeTextModsWriteFailureSurfaces(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	art := filepath.Join(root, "in.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
	))

	target := filepath.Join(root, "mods", "part1", unitID+"_us.ztr")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := (&Service{}).ImportNode("part1", unitID, art, dto.TextImportOptions{WriteMods: true})
	if err == nil {
		t.Fatal("esperava erro de escrita em mods/, veio sucesso")
	}
	if !strings.Contains(err.Error(), "mods/") {
		t.Fatalf("erro = %v, esperado mencionar mods/", err)
	}
}
