package images

import (
	"bytes"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"testing"
)

// TestYkdNowLoadingRealPart2 valida a detecção barata + tradução direta no
// gr_now_loading real do part2. Sem instalação/config, vira skip.
func TestYkdNowLoadingRealPart2(t *testing.T) {
	servicetest.EnableMods(t)
	root := servicetest.TestGameRoot(t, "part2")
	if root == "" {
		t.Skip("part2 ausente")
	}
	t.Setenv("FF_RESOURCES_DATA", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	InvalidateYkdCaches(config.LoadEnv(), "part2")

	ref := core.EncodeImageRef(core.ImageRef{
		Source:   "data",
		Path:     "gui/resident/system.win32.xgr",
		Entry:    "rec:gr_now_loading.ykd",
		Payload:  "gui/resident/system.win32.imgb",
		Platform: "win32",
		Variant:  "u",
	})
	screen, err := (ImageService{}).GetYkdScreen("part2", ref)
	if err != nil {
		t.Fatalf("GetYkdScreen: %v", err)
	}
	if screen.NowLoading == nil {
		t.Fatalf("gr_now_loading do part2 deveria ser detectado")
	}
	if screen.NowLoading.CurrentText != "NOW LOADING..." {
		t.Fatalf("texto inicial = %q", screen.NowLoading.CurrentText)
	}
	initialBlocks, initialResources := len(screen.Blocks), len(screen.Resources)

	decodedRef, err := core.DecodeImageRef(ref)
	if err != nil {
		t.Fatal(err)
	}
	srcPayload, err := filelist.ResolveImagePayload(config.LoadEnv(), "part2", decodedRef, "gui/resident/system.win32.xgr")
	if err != nil {
		t.Fatalf("ResolveImagePayload fonte: %v", err)
	}
	srcBytes, err := srcPayload.Read()
	if err != nil {
		t.Fatalf("lendo imgb fonte: %v", err)
	}

	hideTrue := true
	updated, err := (ImageService{}).ApplyYkdNowLoading("part2", ref, common.YkdNowLoadingPatch{
		Text:            "CARREGANDO...",
		HidePreRendered: &hideTrue,
	})
	if err != nil {
		t.Fatalf("ApplyYkdNowLoading: %v", err)
	}
	if updated.NowLoading == nil {
		t.Fatal("preview recarregado perdeu a detecção")
	}
	if len(updated.Blocks) != initialBlocks || len(updated.Resources) != initialResources {
		t.Fatalf("modo seguro não pode criar/remover blocos ou recursos: blocks %d->%d resources %d->%d",
			initialBlocks, len(updated.Blocks), initialResources, len(updated.Resources))
	}
	if got := updated.NowLoading.CurrentText; got != "CARREGANDO..." {
		t.Logf("texto decodificado após aplicar = %q", got)
	}
	if !updated.NowLoading.PreRenderedHidden {
		t.Fatal("camadas nlfont deveriam ficar ocultas")
	}
	// R (slots 2 e 3) e A (slots 1 e 6) compartilham o mesmo recurso.
	blockRefs := func() [13]int32 {
		var out [13]int32
		for i, ordinal := range ykdNowLoadingSlotsA {
			refs := updated.Blocks[ordinal].ResourceIndexes
			if len(refs) != 1 {
				t.Fatalf("bloco %d sem ref única", ordinal)
			}
			out[i] = refs[0]
		}
		return out
	}
	refs := blockRefs()
	if refs[2] != refs[3] || refs[1] != refs[6] {
		t.Fatalf("refs de carregando inesperadas: %v", refs)
	}
	if refs[0] == refs[1] || refs[0] == refs[2] || refs[0] == refs[4] {
		t.Fatalf("glifos diferentes não deveriam compartilhar ref: %v", refs)
	}
	if refs[10] != refs[11] || refs[11] != refs[12] {
		t.Fatalf("pontos deveriam compartilhar ref: %v", refs)
	}
	// O arquivo em mods tem o mesmo tamanho do container original (in-place).
	modsRoot, err := core.PartRootVariantPath(config.LoadEnv(), "mods", "part2", "u")
	if err != nil {
		t.Fatal(err)
	}
	modPath := filepath.Join(modsRoot, "gui", "resident", "system.win32.xgr")
	modInfo, err := os.Stat(modPath)
	if err != nil {
		t.Fatalf("mod não gravado: %v", err)
	}
	if modInfo.Size() == 0 {
		t.Fatal("mod vazio")
	}
	imgModPath := filepath.Join(modsRoot, "gui", "resident", "system.win32.imgb")
	imgMod, err := os.ReadFile(imgModPath)
	if err != nil {
		t.Fatalf("par .imgb não foi copiado para mods: %v", err)
	}
	if !bytes.Equal(imgMod, srcBytes) {
		t.Fatalf("imgb em mods difere do original (%d vs %d bytes)", len(imgMod), len(srcBytes))
	}
	// Restaurar NOW LOADING... e reexibir nlfont.
	restore := false
	restored, err := (ImageService{}).ApplyYkdNowLoading("part2", ref, common.YkdNowLoadingPatch{
		Text:            "NOW LOADING...",
		HidePreRendered: &restore,
	})
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if restored.NowLoading == nil || restored.NowLoading.PreRenderedHidden {
		t.Fatal("restore deveria reexibir nlfont")
	}
}
