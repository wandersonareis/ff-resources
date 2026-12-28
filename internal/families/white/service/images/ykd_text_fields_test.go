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

func setupYkdTitle0(t *testing.T) (string, func()) {
	t.Helper()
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
	return ref, func() {}
}

func TestYkdTextHeightFontRealTitle0(t *testing.T) {
	ref, _ := setupYkdTitle0(t)
	screen, err := (ImageService{}).GetYkdScreen("part1", ref)
	if err != nil {
		t.Fatalf("GetYkdScreen: %v", err)
	}
	textIndex := -1
	var before common.YkdText
	for i := range screen.Items {
		item := screen.Items[i]
		if item.Kind == "text" && item.BlockType == 5 && item.Text != nil {
			textIndex = item.BlockIndex
			before = *item.Text
			break
		}
	}
	if textIndex < 0 {
		t.Skip("nenhum bloco de texto tipo 5 no fixture")
	}
	if before.OriginalFontSize == 0 || before.OriginalWidth == 0 {
		t.Fatalf("originais não preenchidos: %+v", before)
	}
	height := int32(24)
	fontSize := int32(14)
	updated, err := (ImageService{}).ApplyYkdText("part1", ref, common.YkdTextPatch{
		BlockIndex: textIndex,
		Width:      before.Width,
		Height:     &height,
		FontSize:   &fontSize,
	})
	if err != nil {
		t.Fatalf("ApplyYkdText(height/font): %v", err)
	}
	got := updated.Blocks[textIndex].Text
	if got.Height != height || got.FontSize != fontSize || got.Width != before.Width {
		t.Fatalf("campos não atualizados: got=%+v want h=%d f=%d", got, height, fontSize)
	}
	var updatedItem *common.YkdItem
	for i := range updated.Items {
		if updated.Items[i].Kind == "text" && updated.Items[i].BlockIndex == textIndex {
			updatedItem = &updated.Items[i]
			break
		}
	}
	if updatedItem == nil || updatedItem.Text == nil {
		t.Fatal("item de texto não encontrado após apply")
	}
	if updatedItem.Text.OriginalFontSize != before.OriginalFontSize {
		t.Fatalf("OriginalFontSize mudou: got=%d want=%d", updatedItem.Text.OriginalFontSize, before.OriginalFontSize)
	}
	neg := int32(-1)
	if _, err := (ImageService{}).ApplyYkdText("part1", ref, common.YkdTextPatch{
		BlockIndex: textIndex, Width: before.Width, Height: &neg,
	}); err == nil {
		t.Fatal("altura negativa deveria falhar")
	}
	tiny := int32(1)
	if _, err := (ImageService{}).ApplyYkdText("part1", ref, common.YkdTextPatch{
		BlockIndex: textIndex, Width: before.Width, FontSize: &tiny,
	}); err == nil {
		t.Fatal("fonte fora da faixa deveria falhar")
	}
}

func TestYkdTextFontSizeRejectsType6(t *testing.T) {
	setupYkdTitle0(t)
	root, _ := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data"))
	if _, err := os.Stat(filepath.Join(root, "part1", "gui", "resident", "system.win32.xgr")); err != nil {
		t.Skip("system.win32.xgr ausente")
	}
	ref := core.EncodeImageRef(core.ImageRef{
		Source: "data", Path: "gui/resident/system.win32.xgr",
		Entry: "rec:gr_mainmenu.ykd", Payload: "gui/resident/system.win32.imgb", Platform: "win32",
	})
	screen, err := (ImageService{}).GetYkdScreen("part1", ref)
	if err != nil {
		t.Fatalf("GetYkdScreen: %v", err)
	}
	index := -1
	for i := range screen.Blocks {
		if screen.Blocks[i].Type == 6 && screen.Blocks[i].Text != nil {
			index = i
			break
		}
	}
	if index < 0 {
		t.Skip("nenhum bloco tipo 6 no fixture")
	}
	font := int32(16)
	_, err = (ImageService{}).ApplyYkdText("part1", ref, common.YkdTextPatch{
		BlockIndex: index, Width: screen.Blocks[index].Text.Width, FontSize: &font,
	})
	if err == nil {
		t.Fatal("FontSize em bloco tipo 6 (estilo) deveria falhar")
	}
}
