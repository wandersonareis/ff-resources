package services

import (
	"os"
	"path/filepath"
	"strings"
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

// Só o container da versão ATIVA é necessário: o da outra versão não pode
// entrar na lista (nem faltar derruba a validação).
func TestValidateGameInstallPS3ValidatesOnlyActiveVersion(t *testing.T) {
	prevPlatform := common.CurrentPlatform()
	prevVersion := common.CurrentGameVersion()
	t.Cleanup(func() {
		common.SetCurrentPlatform(prevPlatform)
		common.SetCurrentGameVersion(prevVersion)
	})
	common.SetCurrentPlatform(common.PlatformPS3)
	common.SetCurrentGameVersion(common.GameVersionFFX)

	root := t.TempDir()
	for _, name := range []string{"FFX_Data.psarc", "FFX-2_Data.psarc"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("psarc"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	res := ValidateGameInstallAt(root)
	if !res.OK || len(res.Containers) != 1 {
		t.Fatalf("validação FFX: %+v", res)
	}
	if res.Containers[0].Name != "FFX_Data.psarc" {
		t.Fatalf("container = %+v", res.Containers[0])
	}

	// Versão ativa FFX-2: só o FFX-2_Data.psarc é necessário.
	common.SetCurrentGameVersion(common.GameVersionFFX2)
	res = ValidateGameInstallAt(root)
	if !res.OK || len(res.Containers) != 1 || res.Containers[0].Name != "FFX-2_Data.psarc" {
		t.Fatalf("validação FFX-2: %+v", res)
	}

	// Sem o container da versão ativa, a pasta é recusada (não há árvore).
	root2 := t.TempDir()
	if err := os.WriteFile(filepath.Join(root2, "FFX_Data.psarc"), []byte("psarc"), 0o644); err != nil {
		t.Fatal(err)
	}
	res = ValidateGameInstallAt(root2)
	if res.OK {
		t.Fatalf("pasta sem o container da versão ativa aceita: %+v", res)
	}
	if !strings.Contains(strings.Join(res.Errors, "\n"), "FFX-2_Data.psarc") {
		t.Fatalf("erro sem o arquivo necessário: %v", res.Errors)
	}
}
