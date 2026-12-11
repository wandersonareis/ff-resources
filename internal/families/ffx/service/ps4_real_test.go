package services

import (
	"os"
	"path/filepath"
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
	// PS3/PS4 não usam .vbf: a raiz da sidebar vem da fachada PSARC.
	roots, err := svc.ListPsarcRoots()
	if err != nil {
		t.Fatalf("ListPsarcRoots: %v", err)
	}
	if len(roots) != 1 || roots[0].Parts != 13 || roots[0].Version != "ffx" {
		t.Fatalf("raiz da sidebar = %+v", roots)
	}

	// Textura do conjunto PS4 (GNM): o id sai do próprio índice e a leitura
	// decodifica via overlay, sem árvore extraída.
	imgID := firstPsarcImageID(t)
	image, err := svc.GetImageFrom(KindImages, imgID, common.GameVersionFFX, common.SourceData)
	if err != nil {
		t.Fatalf("GetImageFrom %s: %v", imgID, err)
	}
	if image.Width == 0 || len(image.PNGData) == 0 {
		t.Fatalf("textura %s veio vazia: %+v", imgID, image)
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

// firstPsarcImageID devolve o id de uma textura da árvore FFX no PSARC ativo
// (caminho do índice → (kind, id) pelo mesmo matcher da árvore).
func firstPsarcImageID(t *testing.T) string {
	t.Helper()
	a := common.ActivePsarc()
	if a == nil {
		t.Fatal("nenhum PSARC aberto")
	}
	for _, name := range a.Names() {
		low := strings.TrimPrefix(strings.ToLower(name), "/")
		if !strings.HasPrefix(low, "ffx_data/") || !strings.HasSuffix(low, ".dds.phyre") {
			continue
		}
		tgt, ok := matchVbfPath(filepath.Base(a.Path()), name)
		if ok && tgt.Kind == KindImages && !tgt.Loose {
			return tgt.ID
		}
	}
	t.Fatal("nenhuma textura .dds.phyre na árvore ffx do PSARC")
	return ""
}
