package services

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

func TestValidateGameInstallPS3Disc(t *testing.T) {
	prevPlatform := common.CurrentPlatform()
	prevVersion := common.CurrentGameVersion()
	t.Cleanup(func() {
		common.SetCurrentPlatform(prevPlatform)
		common.SetCurrentGameVersion(prevVersion)
	})
	common.SetCurrentPlatform(common.PlatformPS3)
	common.SetCurrentGameVersion(common.GameVersionFFX)

	root := t.TempDir()
	usrdir := filepath.Join(root, "PS3_GAME", "USRDIR")
	if err := os.MkdirAll(usrdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(usrdir, "FFX_Data.psarc"), []byte("psarc"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := ValidateGameInstallAt(usrdir)
	if res.Platform != "ps3" {
		t.Fatalf("platform = %q (esperado ps3)", res.Platform)
	}
	if !res.OK {
		t.Fatalf("instalação PS3 recusada: %v", res.Errors)
	}
	if len(res.Containers) == 0 || !res.Containers[0].OK {
		t.Fatalf("container psarc não reconhecido: %+v", res.Containers)
	}
}

func TestValidateGameInstallPS3ExtractedTree(t *testing.T) {
	prevPlatform := common.CurrentPlatform()
	prevVersion := common.CurrentGameVersion()
	t.Cleanup(func() {
		common.SetCurrentPlatform(prevPlatform)
		common.SetCurrentGameVersion(prevVersion)
	})
	common.SetCurrentPlatform(common.PlatformPS3)
	common.SetCurrentGameVersion(common.GameVersionFFX)

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "ffx_ps2", "ffx", "master", "new_uspc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "FFX_Data", "GameData", "PS3Data"), 0o755); err != nil {
		t.Fatal(err)
	}

	res := ValidateGameInstallAt(root)
	if res.Platform != "ps3" || !res.OK {
		t.Fatalf("árvore extraída do PS3 recusada: platform=%q ok=%v errs=%v", res.Platform, res.OK, res.Errors)
	}
	found := false
	for _, warning := range res.Warnings {
		if warning != "" {
			found = true
		}
	}
	if !found {
		t.Fatal("esperava warning de árvore extraída (sem .psarc)")
	}
}
