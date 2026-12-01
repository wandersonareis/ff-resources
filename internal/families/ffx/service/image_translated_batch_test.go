package services

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

func writeBatchFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("dds"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestWalkTranslatedImagesDDSOnly: translated/images aceita SOMENTE .dds;
// .dds.phyre é binário e fica em mods/. Subpastas são válidas (o id carrega o
// caminho interno), mas caminho fora de gamedata/ps3data/ vira inválido.
func TestWalkTranslatedImagesDDSOnly(t *testing.T) {
	root := t.TempDir()
	writeBatchFile(t, filepath.Join(root, "gamedata", "ps3data", "img", "a.dds"))
	writeBatchFile(t, filepath.Join(root, "gamedata", "ps3data", "img", "sub", "b.dds"))
	writeBatchFile(t, filepath.Join(root, "gamedata", "ps3data", "img", "bin.dds.phyre"))
	writeBatchFile(t, filepath.Join(root, "fora", "c.dds"))
	// Outra versão explícita no prefixo: ignorada na aba FFX.
	writeBatchFile(t, filepath.Join(root, "ffx-2_data", "gamedata", "ps3data", "img", "d.dds"))

	translated, sources, invalid, binaries := walkTranslatedImages(root, common.GameVersionFFX)
	if !translated["gamedata/ps3data/img/a"] || !translated["gamedata/ps3data/img/sub/b"] {
		t.Fatalf("ids .dds ausentes: %+v", translated)
	}
	if translated["gamedata/ps3data/img/bin"] {
		t.Fatal(".dds.phyre não pode ser aceito em translated/images")
	}
	if translated["gamedata/ps3data/img/d"] {
		t.Fatal("ffx-2_data não pode entrar na aba FFX")
	}
	if len(sources) != 2 {
		t.Fatalf("sources = %+v, esperado 2 .dds", sources)
	}
	if len(invalid) != 1 || filepath.ToSlash(invalid[0]) != "fora/c.dds" {
		t.Fatalf("invalid = %v, esperado fora/c.dds", invalid)
	}
	if len(binaries) != 1 || filepath.ToSlash(binaries[0]) != "gamedata/ps3data/img/bin.dds.phyre" {
		t.Fatalf("binaries = %v, esperado bin.dds.phyre", binaries)
	}
}

// TestTranslateImageIDUsesDDS: a extensão da fonte é .dds; o id perde só ela.
func TestTranslateImageIDUsesDDS(t *testing.T) {
	id, ok := translateImageID("ffx_data/gamedata/ps3data/img/a.dds")
	if !ok || id != "gamedata/ps3data/img/a" {
		t.Fatalf("id = %q ok=%v", id, ok)
	}
	if _, ok := translateImageID("gamedata/ps3data/img/a.dds.phyre"); ok {
		t.Fatal(".dds.phyre não é fonte")
	}
}
