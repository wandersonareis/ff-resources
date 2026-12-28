package images

import (
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/shared/dto"
	"os"
	"path/filepath"
	"testing"
)

func writeImageFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("dds"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestImageImportBatchWritesVariantDirectories(t *testing.T) {
	mods := servicetest.TempDir(t)
	data := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)

	acc := NewImageImportBatch(config.LoadEnv())
	if err := acc.addDirect("u", "gui/a.dds.phyre", []byte("u"), "u"); err != nil {
		t.Fatal(err)
	}
	if err := acc.addDirect("c", "gui/a.dds.phyre", []byte("c"), "c"); err != nil {
		t.Fatal(err)
	}
	acc.addTable("u", "gui/a.win32.xfv", []byte("tabela"))
	acc.addTable("c", "gui/a.win32.xfv", []byte("tabela"))
	updated, failed, warnings := acc.deliver("part1", dto.ImageImportOptions{WriteMods: true})
	if len(failed) != 0 || len(warnings) != 0 {
		t.Fatalf("deliver falhou: %v / %v", failed, warnings)
	}
	if len(updated) != 2 {
		t.Fatalf("updated = %v", updated)
	}
	for rel, want := range map[string]string{"steam/part1_u": "u", "steam/part1_c": "c"} {
		path := filepath.Join(mods, rel, "gui", "a.dds.phyre")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if string(raw) != want {
			t.Fatalf("%s = %q, quer %q", path, raw, want)
		}
	}
	// A tabela do par acompanha o payload em cada variante.
	for _, dir := range []string{"part1_u", "part1_c"} {
		path := filepath.Join(mods, "steam", dir, "gui", "a.win32.xfv")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("tabela ausente em %s: %v", dir, err)
		}
		if string(raw) != "tabela" {
			t.Fatalf("%s = %q, quer %q", path, raw, "tabela")
		}
	}
}

func TestImageRelFromPathDetectsVariant(t *testing.T) {
	mods := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_MODS", mods)

	path := filepath.Join(mods, "steam", "part1_u", "gui", "resident", "title0.win32.xgr")
	writeImageFile(t, path)
	ref, err := (&ImageService{}).ImageRefFromPath("part1", path)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := core.DecodeImageRef(ref)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Variant != "u" {
		t.Fatalf("variant = %q", decoded.Variant)
	}
	if decoded.Path != "gui/resident/title0.win32.xgr" {
		t.Fatalf("path = %q", decoded.Path)
	}
}
