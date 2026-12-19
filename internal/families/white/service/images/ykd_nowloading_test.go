package images

import (
	"ffresources/internal/families/white/codecs/ykd"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"strings"
	"testing"
)

func fakeNowLoadingFile() *ykd.File {
	file := &ykd.File{}
	file.Blocks = make([]ykd.Block, 58)
	setBlock := func(ordinal int, refs ...int32) {
		file.Blocks[ordinal].Type = 0
		file.Blocks[ordinal].Tail.ResourceRefs = nil
		for _, ref := range refs {
			file.Blocks[ordinal].Tail.ResourceRefs = append(file.Blocks[ordinal].Tail.ResourceRefs, ykd.ResourceRef{ResourceIndex: ref})
		}
	}
	for i, ref := range ykdNowLoadingRefsA {
		setBlock(ykdNowLoadingSlotsA[i], ref)
	}
	for i, ref := range ykdNowLoadingRefsB {
		setBlock(ykdNowLoadingSlotsB[i], ref)
	}
	indices := []int32{0, 1, 13, 17, 18, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 32, 33, 34, 35, 36, 37, 38, 40, 41, 52, 53, 54, 55, 56, 57, 58, 59, 60}
	for _, idx := range indices {
		res := ykd.Resource{Type: 0, Index: idx, Name: "other"}
		switch {
		case idx >= 24 && idx <= 40 && idx != 33 && idx != 34 && idx != 35 && idx != 36 && idx != 37 && idx != 38 && idx != 41:
			res.Name = "btl_number02"
		case idx >= 52 && idx <= 60:
			res.Name = "btl_number02"
		case idx >= 33 && idx <= 38:
			res.Name = "nlfont"
		}
		file.Resources = append(file.Resources, res)
	}
	return file
}

func TestDetectYkdNowLoadingPathNameThenValidate(t *testing.T) {
	ref := core.ImageRef{Path: "gui/resident/system.win32.xgr", Entry: "rec:gr_now_loading.ykd"}
	file := fakeNowLoadingFile()
	info := detectYkdNowLoading(ref, file)
	if info == nil {
		t.Fatal("layout conhecido deveria ser detectado")
	}
	if len(info.Layers) != 2 || info.MaxGlyphs != 13 || info.PreRenderedHidden {
		t.Fatalf("info inesperada: %+v", info)
	}

	// Caminho/nome errados retornam antes de qualquer varredura.
	wrongPath := ref
	wrongPath.Path = "gui/resident/title0.win32.xgr"
	if detectYkdNowLoading(wrongPath, file) != nil {
		t.Fatal("caminho errado não pode detectar")
	}
	wrongName := ref
	wrongName.Entry = "rec:gr_mainmenu.ykd"
	if detectYkdNowLoading(wrongName, file) != nil {
		t.Fatal("nome errado não pode detectar")
	}

	// Estrutura diferente (part3/remaster) não valida.
	broken := fakeNowLoadingFile()
	broken.Blocks = broken.Blocks[:55]
	broken.Resources = broken.Resources[:30]
	if detectYkdNowLoading(ref, broken) != nil {
		t.Fatal("estrutura incompatível não pode detectar")
	}
	brokenRefs := fakeNowLoadingFile()
	brokenRefs.Blocks[23].Tail.ResourceRefs[0].ResourceIndex = 99
	if detectYkdNowLoading(ref, brokenRefs) != nil {
		t.Fatal("ref para recurso inexistente não pode detectar")
	}
	brokenType := fakeNowLoadingFile()
	brokenType.Blocks[25].Type = 1
	if detectYkdNowLoading(ref, brokenType) != nil {
		t.Fatal("slot que não é sprite não pode detectar")
	}
}

func TestPlanYkdNowLoadingTextLimits(t *testing.T) {
	file := fakeNowLoadingFile()
	layer := detectYkdNowLoading(
		core.ImageRef{Path: "gui/resident/system.win32.xgr", Entry: "rec:gr_now_loading.ykd"},
		file,
	).Layers[0]

	plan, err := planYkdNowLoadingLayer(file, layer, "CARREGANDO...")
	if err != nil {
		t.Fatalf("CARREGANDO...: %v", err)
	}
	if plan.blockRefs[25] != plan.blockRefs[26] {
		t.Fatalf("os dois R deveriam compartilhar o mesmo recorte: %v vs %v", plan.blockRefs[25], plan.blockRefs[26])
	}
	if plan.blockRefs[24] != plan.blockRefs[29] {
		t.Fatalf("os dois A deveriam compartilhar o mesmo recorte: %v vs %v", plan.blockRefs[24], plan.blockRefs[29])
	}
	if len(plan.resourceRects) != 9 {
		t.Fatalf("CARREGANDO... deveria usar 9 recortes, usou %d", len(plan.resourceRects))
	}

	loading, err := planYkdNowLoadingLayer(file, layer, "LOADING...")
	if err != nil {
		t.Fatalf("LOADING...: %v", err)
	}
	blankUsed := false
	for _, rect := range loading.resourceRects {
		if rect == (ykdGlyphRect{ykdTransparentX, ykdTransparentY, 1, 1}) {
			blankUsed = true
		}
	}
	if !blankUsed {
		t.Fatal("LOADING... com 10 glifos deveria reservar 1 recorte transparente")
	}

	if _, err := planYkdNowLoadingLayer(file, layer, "CHARGEMENT..."); err == nil ||
		!strings.Contains(err.Error(), "recortes") {
		t.Fatalf("CHARGEMENT... deveria falhar por 10 glifos diferentes: %v", err)
	}
	if _, err := planYkdNowLoadingLayer(file, layer, "CARICAMENTO..."); err == nil ||
		!strings.Contains(err.Error(), "13") {
		t.Fatalf("CARICAMENTO... deveria falhar por 14 posições: %v", err)
	}
	if _, err := planYkdNowLoadingLayer(file, layer, "CARREGANDO Ç"); err == nil {
		t.Fatal("caractere fora da atlas deveria falhar")
	}

	// Espaço não consome bloco e desloca o cursor.
	withSpace, err := planYkdNowLoadingLayer(file, layer, "CAR REGANDO...")
	if err != nil {
		t.Fatalf("texto com espaço: %v", err)
	}
	if withSpace.blockPos[26][0] == plan.blockPos[26][0] {
		t.Fatal("o espaço deveria deslocar os blocos seguintes")
	}
	if withSpace.blockPos[23][0] != plan.blockPos[23][0] {
		t.Fatal("o primeiro bloco deveria manter a posição inicial")
	}
}

func TestYkdNowLoadingNlFontHideRestore(t *testing.T) {
	file := fakeNowLoadingFile()
	for i := range file.Resources {
		if r := &file.Resources[i]; r.Index == 33 {
			r.SourceX, r.SourceY, r.SourceWidth, r.SourceHeight = 1, 1, 60, 16
		}
	}
	// fakeNowLoadingFile tem 33 recursos, mas sem offsets; apply precisa de
	// bytes válidos, então exercita só a detecção do estado inicial.
	ref := core.ImageRef{Path: "gui/resident/system.win32.xgr", Entry: "rec:gr_now_loading.ykd"}
	if info := detectYkdNowLoading(ref, file); info == nil || info.PreRenderedHidden {
		t.Fatalf("nlfont original não pode contar como oculto: %+v", info)
	}
	for i := range file.Resources {
		if r := &file.Resources[i]; r.Index >= 33 && r.Index <= 38 {
			r.SourceX, r.SourceY, r.SourceWidth, r.SourceHeight = ykdNlFontTransparentX, ykdNlFontTransparentY, 1, 1
		}
	}
	if info := detectYkdNowLoading(ref, file); info == nil || !info.PreRenderedHidden {
		t.Fatalf("nlfont transparente deveria contar como oculto: %+v", info)
	}
	_ = common.YkdNowLoadingPatch{}
}
