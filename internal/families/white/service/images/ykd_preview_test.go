package images

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"testing"
)

// TestYkdScreenRealTitle0 valida o parser + resolução de texturas contra o
// container title0 que o repositório usa nos testes de imagem. Sem dados,
// vira skip.
func TestYkdScreenRealTitle0(t *testing.T) {
	servicetest.EnableMods(t)
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "part1", "gui", "resident", "title0.win32.xgr")); err != nil {
		t.Skip("dados do FF13 ausentes")
	}
	t.Setenv("FF_RESOURCES_DATA", root)
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	InvalidateYkdCaches(config.LoadEnv(), "part1")

	ref := core.EncodeImageRef(core.ImageRef{
		Source:   "data",
		Path:     "gui/resident/title0.win32.xgr",
		Entry:    "rec:gr_title_parts.ykd",
		Payload:  "gui/resident/title0.win32.imgb",
		Platform: "win32",
		Variant:  "u",
	})
	screen, err := (ImageService{}).GetYkdScreen("part1", ref)
	if err != nil {
		t.Fatalf("GetYkdScreen: %v", err)
	}
	if screen.Stats.Blocks == 0 || screen.Stats.Resources == 0 || screen.Stats.Items == 0 {
		t.Fatalf("tela vazia: %+v", screen.Stats)
	}
	if screen.Stats.Textures == 0 {
		t.Fatalf("nenhuma textura resolvida: missing=%v", screen.MissingTextures)
	}
	for _, item := range screen.Items {
		if item.Kind != "sprite" {
			continue
		}
		if item.Texture != "" {
			texture, ok := screen.Textures[item.Texture]
			if !ok || texture.PNGData == "" {
				t.Fatalf("item com textura %q sem PNG", item.Texture)
			}
		}
		if item.ViewWidth == 0 || item.ViewHeight == 0 {
			t.Fatalf("item sem tamanho de exibição: %+v", item)
		}
	}
	t.Logf("title0: blocks=%d resources=%d items=%d textures=%d missing=%d text=%d",
		screen.Stats.Blocks, screen.Stats.Resources, screen.Stats.Items,
		screen.Stats.Textures, screen.Stats.MissingTextures, screen.Stats.TextNodes)

	// Edição de uma caixa de texto: grava o container em mods/ e a prévia
	// recarregada reflete a nova largura.
	textIndex := -1
	for i, block := range screen.Blocks {
		if block.Text != nil {
			textIndex = i
			break
		}
	}
	if textIndex < 0 {
		t.Fatal("nenhum nó de texto para editar")
	}
	original := *screen.Blocks[textIndex].Text
	patch := common.YkdTextPatch{BlockIndex: textIndex, Width: original.Width + 137}
	updated, err := (ImageService{}).ApplyYkdText("part1", ref, patch)
	if err != nil {
		t.Fatalf("ApplyYkdText: %v", err)
	}
	if got := updated.Blocks[textIndex].Text.Width; got != patch.Width {
		t.Fatalf("largura não atualizada: got=%d want=%d", got, patch.Width)
	}
	modsRoot, err := core.PartRootVariantPath(config.LoadEnv(), "mods", "part1", "u")
	if err != nil {
		t.Fatal(err)
	}
	modsFile := filepath.Join(modsRoot, "gui", "resident", "title0.win32.xgr")
	if _, serr := os.Stat(modsFile); serr != nil {
		t.Fatalf("container não gravado em mods: %v", serr)
	}

	// Acima do teto (2× a largura original/limite da tela) é recusado.
	if _, err := (ImageService{}).ApplyYkdText("part1", ref, common.YkdTextPatch{
		BlockIndex: textIndex,
		Width:      original.Width*3 + 1,
	}); err == nil {
		t.Fatalf("largura acima do teto deveria falhar (original=%d)", original.Width)
	}
}

// TestYkdResourceSourceRealTitle0 valida a edição in-place do retângulo de
// corte de um sprite contra o container title0: o novo corte aparece na prévia
// recarregada e um retângulo fora da textura é recusado. Sem dados, vira skip.
func TestYkdResourceSourceRealTitle0(t *testing.T) {
	servicetest.EnableMods(t)
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "part1", "gui", "resident", "title0.win32.xgr")); err != nil {
		t.Skip("dados do FF13 ausentes")
	}
	t.Setenv("FF_RESOURCES_DATA", root)
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	InvalidateYkdCaches(config.LoadEnv(), "part1")

	ref := core.EncodeImageRef(core.ImageRef{
		Source:   "data",
		Path:     "gui/resident/title0.win32.xgr",
		Entry:    "rec:gr_title_parts.ykd",
		Payload:  "gui/resident/title0.win32.imgb",
		Platform: "win32",
		Variant:  "u",
	})
	screen, err := (ImageService{}).GetYkdScreen("part1", ref)
	if err != nil {
		t.Fatalf("GetYkdScreen: %v", err)
	}

	var resource *common.YkdResource
	for i := range screen.Resources {
		candidate := &screen.Resources[i]
		if candidate.Texture != "" && (candidate.Type == 0 || candidate.Type == 5) {
			resource = candidate
			break
		}
	}
	if resource == nil {
		t.Skip("nenhum sprite com textura e retângulo para editar")
	}

	patch := common.YkdResourcePatch{
		ResourceIndex: resource.Index,
		SourceX:       resource.SourceX,
		SourceY:       resource.SourceY,
		// Encolher a largura nunca sai da textura (as células têm ≥ 2px);
		// crescer dependeria da posição da célula na atlas.
		SourceWidth:  resource.SourceWidth - 1,
		SourceHeight: resource.SourceHeight,
	}
	updated, err := (ImageService{}).ApplyYkdResourceSource("part1", ref, patch)
	if err != nil {
		t.Fatalf("ApplyYkdResourceSource: %v", err)
	}
	var found *common.YkdResource
	for i := range updated.Resources {
		if updated.Resources[i].Index == patch.ResourceIndex {
			found = &updated.Resources[i]
			break
		}
	}
	if found == nil || found.SourceWidth != patch.SourceWidth {
		t.Fatalf("retângulo não atualizado: got=%+v want width=%d", found, patch.SourceWidth)
	}
	modsRoot, err := core.PartRootVariantPath(config.LoadEnv(), "mods", "part1", "u")
	if err != nil {
		t.Fatal(err)
	}
	if _, serr := os.Stat(filepath.Join(modsRoot, "gui", "resident", "title0.win32.xgr")); serr != nil {
		t.Fatalf("container não gravado em mods: %v", serr)
	}

	// Retângulo fora da textura é recusado.
	if _, err := (ImageService{}).ApplyYkdResourceSource("part1", ref, common.YkdResourcePatch{
		ResourceIndex: resource.Index,
		SourceX:       resource.SourceX,
		SourceY:       resource.SourceY,
		SourceWidth:   resource.SourceWidth + 4096,
		SourceHeight:  resource.SourceHeight,
	}); err == nil {
		t.Fatal("retângulo fora da textura deveria falhar")
	}

	// Recurso sem retângulo (Empty/Full) é recusado com clareza.
	for _, candidate := range screen.Resources {
		if candidate.Type == 1 || candidate.Type == 3 {
			if _, err := (ImageService{}).ApplyYkdResourceSource("part1", ref, common.YkdResourcePatch{
				ResourceIndex: candidate.Index,
				SourceX:       0,
				SourceY:       0,
				SourceWidth:   1,
				SourceHeight:  1,
			}); err == nil {
				t.Fatalf("recurso tipo %d deveria falhar", candidate.Type)
			}
			break
		}
	}
}
