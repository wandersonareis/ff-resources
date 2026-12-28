package service

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/images"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/parts"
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
	// A raiz de mods passa pela subpasta da plataforma ativa (layout
	// data/<plataforma>, mods/<plataforma>).
	mods := servicetest.PlatformDataRoot(t)
	t.Setenv("FF_RESOURCES_MODS", mods)
	env := config.LoadEnv()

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
		got, err := core.ImageExportRootVariant(env, tc.part, tc.variant)
		if err != nil {
			t.Fatalf("core.ImageExportRootVariant(%s,%s): %v", tc.part, tc.variant, err)
		}
		want := filepath.Join(mods, "exports", "images", tc.want)
		if got != want {
			t.Fatalf("root = %q, quer %q", got, want)
		}
	}
	if _, err := core.ImageExportRootVariant(env, "part1", "zz"); err == nil {
		t.Fatal("esperava erro para variante inválida")
	}
}

func TestListDirNodesVariantSetsImageRef(t *testing.T) {
	nodes := filelist.ListDirNodesVariant(
		config.LoadEnv(),
		parts.Get("part1"),
		filelist.BuildIndexTree([]filelist.IndexEntry{{Path: "gui/resident/foo.dds", Size: 1}}),
		"gui/resident", "", "u",
	)
	if len(nodes) != 1 || nodes[0].ImageRef == "" {
		t.Fatalf("nó de imagem ausente: %+v", nodes)
	}
	ref, err := core.DecodeImageRef(nodes[0].ImageRef)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Variant != "u" {
		t.Fatalf("variant = %q", ref.Variant)
	}
}

func TestImageExportPathUsesRefVariant(t *testing.T) {
	mods := servicetest.PlatformDataRoot(t)
	t.Setenv("FF_RESOURCES_MODS", mods)

	ref := core.EncodeImageRef(core.ImageRef{Source: "data", Path: "gui/resident/foo.dds", Variant: "u"})
	got, err := (Service{}).ImageExportPath("part1", ref, "dds")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(mods, "exports", "images", "part1_u", "gui", "resident", "foo.dds")
	if got != want {
		t.Fatalf("path = %q, quer %q", got, want)
	}
}

func TestImageExtractTargetSeparatesVariant(t *testing.T) {
	root := servicetest.TempDir(t)
	u := core.ImageRef{Source: "filelist", Path: "gui/a.xgr", Variant: "u"}
	c := core.ImageRef{Source: "filelist", Path: "gui/a.xgr", Variant: "c"}
	neutral := core.ImageRef{Source: "filelist", Path: "gui/a.xgr"}

	env := config.LoadEnv()
	got, err := images.ImageExtractTarget(env, "part1", u, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "u"); got != want {
		t.Fatalf("destino u = %q, quer %q", got, want)
	}
	got, err = images.ImageExtractTarget(env, "part1", c, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "c"); got != want {
		t.Fatalf("destino c = %q, quer %q", got, want)
	}
	got, err = images.ImageExtractTarget(env, "part1", neutral, root)
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("destino neutro = %q, quer %q", got, root)
	}
}

func TestListImportSourcesDetectsImageVariant(t *testing.T) {
	mods := servicetest.PlatformDataRoot(t)
	data := servicetest.PlatformDataRoot(t)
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
