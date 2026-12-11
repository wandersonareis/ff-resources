package services

import (
	"os"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/lockit"
	"ffresources/internal/families/ffx/profile/common"
)

// TestPS4TextLockitReal valida o caminho de leitura do PS4 ponta a ponta por
// cima do overlay multi-parte: eventos (inclusive os bins que diferem entre
// plataformas), LocKit e macrodic. Opt-in:
//
//	FFX_PS4_ROOT="D:\...\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE" \
//	  go test ./internal/families/ffx/service -run TestPS4TextLockitReal
func TestPS4TextLockitReal(t *testing.T) {
	root := strings.TrimSpace(os.Getenv("FFX_PS4_ROOT"))
	if root == "" {
		t.Skip("FFX_PS4_ROOT não definido")
	}
	if _, err := os.Stat(root); err != nil {
		t.Skipf("FFX_PS4_ROOT inacessível: %v", err)
	}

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
	common.SetCurrentPlatform(common.PlatformPS4)
	common.SetCurrentGameVersion(common.GameVersionFFX)
	common.SetModsRoot(t.TempDir())
	common.SetModsEnabled(false)
	common.ReopenPsarcForRoot(root, common.GameVersionFFX)

	svc := NewMetadataService(nil)

	// Validação da instalação e raiz da sidebar: a pasta real precisa ser
	// aceita como PS4 e as partes da VERSÃO ATIVA (13 FFX) listadas.
	val := ValidateGameInstallAt(root)
	if !val.OK || val.Platform != "ps4" {
		t.Fatalf("ValidateGameInstallAt: %+v", val)
	}
	if len(val.Containers) < 13 {
		t.Fatalf("containers = %d (esperado 13 do FFX)", len(val.Containers))
	}
	roots, err := svc.ListVbfRoots()
	if err != nil {
		t.Fatalf("ListVbfRoots: %v", err)
	}
	if len(roots) != 1 || roots[0].Parts != 13 || roots[0].Version != "ffx" {
		t.Fatalf("raiz da sidebar = %+v", roots)
	}

	// Event bin que difere do PC/PS3 (azit0600: 5017 bytes no PS4).
	event, err := svc.GetEntry(KindEvents, "azit0600", common.GameVersionFFX)
	if err != nil {
		t.Fatalf("GetEntry events azit0600: %v", err)
	}
	if len(event.Rows) == 0 {
		t.Fatal("evento azit0600 sem rows (bin PS4 não decodificou)")
	}
	rows := 0
	for _, row := range event.Rows {
		for _, text := range row.Original {
			if text != "" {
				rows++
				break
			}
		}
	}
	if rows == 0 {
		t.Fatal("evento azit0600 sem coluna Original")
	}

	// Battle text (um dos bins que divergem do PC).
	battle, err := svc.GetEntry(KindBattleText, "bika00_10", common.GameVersionFFX)
	if err != nil {
		t.Fatalf("GetEntry battletext bika00_10: %v", err)
	}
	if len(battle.Rows) == 0 {
		t.Fatal("battle bika00_10 sem rows")
	}

	ids := lockit.SortedIDs(common.GameVersionFFX)
	if len(ids) == 0 {
		t.Fatal("nenhum layout de lockit registrado")
	}
	lk, err := svc.GetEntry(KindLockit, ids[0], common.GameVersionFFX)
	if err != nil {
		t.Fatalf("GetEntry lockit %s: %v", ids[0], err)
	}
	if len(lk.Rows) == 0 {
		t.Fatalf("lockit %s sem rows", ids[0])
	}

	macros, err := svc.ListEntries(KindMacro, common.GameVersionFFX)
	if err != nil {
		t.Fatalf("ListEntries macro: %v", err)
	}
	if len(macros) == 0 {
		t.Fatal("macrodic.dcp sem chunks no PS4")
	}
}
