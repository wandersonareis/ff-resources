package service

import (
	"os"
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

func TestImportNodeBinarySizeWarning(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	small := filepath.Join(root, "tiny.ztr")
	writeFile(t, small, []byte{1, 2, 3})
	got, err := (&Service{}).PreviewImportNode("part1", unitID, small, dto.TextImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Binary || !got.SizeWarning || got.Compatible != true {
		t.Fatalf("summary = %+v", got)
	}
	_ = os.Remove(small)
}
