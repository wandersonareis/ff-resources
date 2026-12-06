package service

import (
	"ffresources/internal/families/white/profile/common"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/shared/dto"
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

func TestImageExportRootVariant(t *testing.T) {
	mods := t.TempDir()
	t.Setenv("FF_RESOURCES_MODS", mods)

	cases := []struct {
		part    string
		variant string
		want    string
	}{
		{"part1", "", "part1"},
		{"part1", "u", "part1_u"},
		{"part1", "c", "part1_c"},
		{"part2", "c", "part2_c"},
		{"part3", "a", "part3_a"},
		{"part3", "v", "part3_v"},
	}
	for _, tc := range cases {
		got, err := ImageExportRootVariant(tc.part, tc.variant)
		if err != nil {
			t.Fatalf("ImageExportRootVariant(%s,%s): %v", tc.part, tc.variant, err)
		}
		want := filepath.Join(mods, "edits", "images", tc.want)
		if got != want {
			t.Fatalf("root = %q, quer %q", got, want)
		}
	}
	if _, err := ImageExportRootVariant("part1", "zz"); err == nil {
		t.Fatal("esperava erro para variante inválida")
	}
}

func TestListDirNodesVariantSetsImageRef(t *testing.T) {
	nodes := ListDirNodesVariant(
		parts.Get("part1"),
		BuildIndexTree([]IndexEntry{{Path: "gui/resident/foo.dds", Size: 1}}),
		"gui/resident", "", "u",
	)
	if len(nodes) != 1 || nodes[0].ImageRef == "" {
		t.Fatalf("nó de imagem ausente: %+v", nodes)
	}
	ref, err := DecodeImageRef(nodes[0].ImageRef)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Variant != "u" {
		t.Fatalf("variant = %q", ref.Variant)
	}
}

func TestImageExportPathUsesRefVariant(t *testing.T) {
	mods := t.TempDir()
	t.Setenv("FF_RESOURCES_MODS", mods)

	ref := EncodeImageRef(ImageRef{Source: "data", Path: "gui/resident/foo.dds", Variant: "u"})
	got, err := (Service{}).ImageExportPath("part1", ref, "dds")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(mods, "edits", "images", "part1_u", "gui", "resident", "foo.dds")
	if got != want {
		t.Fatalf("path = %q, quer %q", got, want)
	}
}

func TestImageExtractTargetSeparatesVariant(t *testing.T) {
	root := t.TempDir()
	u := ImageRef{Source: "filelist", Path: "gui/a.xgr", Variant: "u"}
	c := ImageRef{Source: "filelist", Path: "gui/a.xgr", Variant: "c"}
	neutral := ImageRef{Source: "filelist", Path: "gui/a.xgr"}

	got, err := imageExtractTarget("part1", u, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "u"); got != want {
		t.Fatalf("destino u = %q, quer %q", got, want)
	}
	got, err = imageExtractTarget("part1", c, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "c"); got != want {
		t.Fatalf("destino c = %q, quer %q", got, want)
	}
	got, err = imageExtractTarget("part1", neutral, root)
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("destino neutro = %q, quer %q", got, root)
	}
}

func TestImageImportBatchWritesVariantDirectories(t *testing.T) {
	mods := t.TempDir()
	data := t.TempDir()
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)

	acc := newImageImportBatch()
	if err := acc.addDirect("u", "gui/a.dds.phyre", []byte("u"), "u"); err != nil {
		t.Fatal(err)
	}
	if err := acc.addDirect("c", "gui/a.dds.phyre", []byte("c"), "c"); err != nil {
		t.Fatal(err)
	}
	updated, failed, warnings := acc.deliver(&Service{}, "part1", dto.ImageImportOptions{WriteMods: true})
	if len(failed) != 0 || len(warnings) != 0 {
		t.Fatalf("deliver falhou: %v / %v", failed, warnings)
	}
	if len(updated) != 2 {
		t.Fatalf("updated = %v", updated)
	}
	for rel, want := range map[string]string{"part1_u": "u", "part1_c": "c"} {
		path := filepath.Join(mods, rel, "gui", "a.dds.phyre")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if string(raw) != want {
			t.Fatalf("%s = %q, quer %q", path, raw, want)
		}
	}
}

func TestImageRelFromPathDetectsVariant(t *testing.T) {
	mods := t.TempDir()
	t.Setenv("FF_RESOURCES_MODS", mods)

	path := filepath.Join(mods, "part1_u", "gui", "resident", "title0.win32.xgr")
	writeImageFile(t, path)
	ref, err := (&Service{}).ImageRefFromPath("part1", path)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeImageRef(ref)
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

func TestBulkImageItemsUsesVariantRoots(t *testing.T) {
	mods := t.TempDir()
	data := t.TempDir()
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)

	writeImageFile(t, filepath.Join(mods, "translated", "images", "part1", "gui", "neutral.dds"))
	writeImageFile(t, filepath.Join(mods, "translated", "images", "part1_u", "gui", "english.dds"))
	writeImageFile(t, filepath.Join(mods, "edits", "images", "part1_u", "gui", "english-edit.dds"))

	items, err := (&Service{}).bulkImageItems("part1", "u", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !strings.Contains(items[0].Root, "part1_u") {
		t.Fatalf("fonte u = %+v", items)
	}
	items, err = (&Service{}).bulkImageItems("part1", "u", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("fonte u + edits = %+v", items)
	}
	items, err = (&Service{}).bulkImageItems("part1", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !strings.Contains(items[0].Root, filepath.Join("images", "part1")) {
		t.Fatalf("fonte neutra = %+v", items)
	}
}

func TestListImportSourcesDetectsImageVariant(t *testing.T) {
	mods := t.TempDir()
	data := t.TempDir()
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)

	writeImageFile(t, filepath.Join(mods, "translated", "images", "part1_u", "gui", "a.dds"))

	sources, err := (&Service{}).ListImportSources("part1", "text_image", "", false)
	if err != nil {
		t.Fatal(err)
	}
	var found *common.ImportSource
	for i := range sources {
		if sources[i].Variant == "u" {
			found = &sources[i]
			break
		}
	}
	if found == nil || found.Images != 1 {
		t.Fatalf("fonte de imagem u ausente: %+v", sources)
	}
}
