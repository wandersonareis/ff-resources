package service

import (
	"path/filepath"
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
