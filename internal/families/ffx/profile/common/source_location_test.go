package common

import (
	"os"
	"path/filepath"
	"testing"
)

// TestModsPathForSourceKeepsPlatformCase: o destino em mods/ usa o caminho e
// a caixa REAIS do solto da plataforma (PS3 LocKit em FFX_Data/...), não o
// canônico minúsculo do app.
func TestModsPathForSourceKeepsPlatformCase(t *testing.T) {
	root := t.TempDir()
	withGameFilesRoot(t, root)
	prevMods, prevPlatform := ModsRoot(), CurrentPlatform()
	SetModsRoot(filepath.Join(t.TempDir(), "mods"))
	SetCurrentPlatform(PlatformPS3)
	t.Cleanup(func() {
		SetModsRoot(prevMods)
		SetCurrentPlatform(prevPlatform)
	})

	realRel := "FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN"
	realPath := filepath.Join(root, filepath.FromSlash(realRel))
	if err := os.MkdirAll(filepath.Dir(realPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(realPath, []byte("lockit"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, ok := ModsPathForSource("ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin")
	if !ok {
		t.Fatal("ModsPathForSource devolveu ok=false para fonte existente")
	}
	want := filepath.Join(ModsDirFor(), filepath.FromSlash(realRel))
	if got != want {
		t.Fatalf("ModsPathForSource = %q, esperado %q", got, want)
	}
}

// TestModsPathForSourceAbsent: caminho sem fonte não vira binário fantasma.
func TestModsPathForSourceAbsent(t *testing.T) {
	root := t.TempDir()
	withGameFilesRoot(t, root)
	prevMods, prevPlatform := ModsRoot(), CurrentPlatform()
	SetModsRoot(filepath.Join(t.TempDir(), "mods"))
	SetCurrentPlatform(PlatformPS3)
	t.Cleanup(func() {
		SetModsRoot(prevMods)
		SetCurrentPlatform(prevPlatform)
	})

	if path, ok := ModsPathForSource("ffx_ps2/ffx/master/new_chpc/cloudsave/cloud.bin"); ok {
		t.Fatalf("fonte ausente devolveu %q com ok=true", path)
	}
}
