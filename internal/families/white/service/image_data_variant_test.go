package service

import (
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
)

// TestDataImageRefSeesModsVariant fixa a precedência da leitura de imagens:
// uma ref NEUTRA (a árvore /data não separa áudio) consulta as siglas da part
// antes do neutro legado; uma ref com variante explícita fica restrita a ela
// (mais o neutro) e nunca lê outro áudio.
func TestDataImageRefSeesModsVariant(t *testing.T) {
	servicetest.EnableMods(t)
	mods := servicetest.PlatformDataRoot(t)
	data := servicetest.PlatformDataRoot(t)
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)
	env := config.LoadEnv()

	const rel = "gui/resident/x.dds"
	servicetest.WriteFile(t, filepath.Join(data, "part1", filepath.FromSlash(rel)), []byte("data"))
	servicetest.WriteFile(t, filepath.Join(mods, "part1_u", filepath.FromSlash(rel)), []byte("mods-u"))
	servicetest.WriteFile(t, filepath.Join(mods, "part1_c", filepath.FromSlash(rel)), []byte("mods-c"))

	cases := []struct {
		name    string
		variant string
		want    string
	}{
		{"ref neutra usa a primeira sigla", "", "mods-u"},
		{"ref u", "u", "mods-u"},
		{"ref c não vaza para u", "c", "mods-c"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, err := filelist.ResolveImageFile(env, "part1", core.ImageRef{Source: "data", Path: rel, Variant: tc.variant})
			if err != nil {
				t.Fatal(err)
			}
			raw, rerr := f.Read()
			if rerr != nil {
				t.Fatal(rerr)
			}
			if string(raw) != tc.want {
				t.Fatalf("leu %q de %s; esperava %q", raw, f.Disk, tc.want)
			}
		})
	}
}

// TestDataImageRefFallsBackToPristine: sem mod em nenhuma sigla, a ref neutra
// continua lendo data/ (nada de erro).
func TestDataImageRefFallsBackToPristine(t *testing.T) {
	servicetest.EnableMods(t)
	mods := servicetest.PlatformDataRoot(t)
	data := servicetest.PlatformDataRoot(t)
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)
	env := config.LoadEnv()

	const rel = "gui/resident/y.dds"
	servicetest.WriteFile(t, filepath.Join(data, "part1", filepath.FromSlash(rel)), []byte("data"))

	f, err := filelist.ResolveImageFile(env, "part1", core.ImageRef{Source: "data", Path: rel})
	if err != nil {
		t.Fatal(err)
	}
	raw, rerr := f.Read()
	if rerr != nil {
		t.Fatal(rerr)
	}
	if string(raw) != "data" {
		t.Fatalf("leu %q de %s; esperava o pristine de data", raw, f.Disk)
	}
}
