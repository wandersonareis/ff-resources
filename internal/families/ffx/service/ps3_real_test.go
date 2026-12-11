package services

import (
	"os"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

// TestPS3TextAndImageReal valida a leitura do PS3 ponta a ponta pelo overlay
// do FFX_Data.psarc: texto (evento) e textura GCM, sem árvore extraída.
// Opt-in:
//
//	FFX_PS3_ROOT="D:\...\PS3_GAME" (ou o USRDIR) \
//	  go test ./internal/families/ffx/service -run TestPS3TextAndImageReal
func TestPS3TextAndImageReal(t *testing.T) {
	root := strings.TrimSpace(os.Getenv("FFX_PS3_ROOT"))
	if root == "" {
		t.Skip("FFX_PS3_ROOT não definido")
	}
	if _, err := os.Stat(root); err != nil {
		t.Skipf("FFX_PS3_ROOT inacessível: %v", err)
	}
	root = common.EffectiveRoot(root, common.PlatformPS3)

	prevRoot := common.GameFilesRoot
	prevMods := common.ModsRoot()
	prevPlatform := common.CurrentPlatform()
	prevVersion := common.CurrentGameVersion()
	prevDisable := common.DisableMods
	t.Cleanup(func() {
		common.ClosePsarcArchive()
		common.SetGameFilesRoot(prevRoot)
		common.SetModsRoot(prevMods)
		common.SetCurrentPlatform(prevPlatform)
		common.SetCurrentGameVersion(prevVersion)
		common.SetModsEnabled(!prevDisable)
	})
	common.SetGameFilesRoot(root)
	common.SetCurrentPlatform(common.PlatformPS3)
	common.SetCurrentGameVersion(common.GameVersionFFX)
	common.SetModsRoot(t.TempDir())
	common.SetModsEnabled(false)
	common.ReopenPsarcForRoot(root, common.GameVersionFFX)

	svc := NewMetadataService(nil)

	val := ValidateGameInstallAt(root)
	if !val.OK || val.Platform != "ps3" {
		t.Fatalf("ValidateGameInstallAt: %+v", val)
	}
	roots, err := svc.ListPsarcRoots()
	if err != nil {
		t.Fatalf("ListPsarcRoots: %v", err)
	}
	if len(roots) != 1 || roots[0].Version != "ffx" || roots[0].Entries == 0 {
		t.Fatalf("raiz da sidebar = %+v", roots)
	}

	event, err := svc.GetEntry(KindEvents, "azit0600", common.GameVersionFFX)
	if err != nil {
		t.Fatalf("GetEntry events azit0600: %v", err)
	}
	if len(event.Rows) == 0 {
		t.Fatal("evento azit0600 sem rows no PS3")
	}

	imgID := firstPsarcImageID(t)
	image, err := svc.GetImageFrom(KindImages, imgID, common.GameVersionFFX, common.SourceData)
	if err != nil {
		t.Fatalf("GetImageFrom %s: %v", imgID, err)
	}
	if image.Width == 0 || len(image.PNGData) == 0 {
		t.Fatalf("textura %s veio vazia: %+v", imgID, image)
	}
}
