package services

import "testing"

// IsServableRel é o predicado oficial de "formato compatível com o app"
// (usado pelo gerador da lista do populate): texto servível e imagem
// .dds.phyre passam; internos do runtime do jogo não.
func TestIsServableRel(t *testing.T) {
	servable := []string{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp",
		"ffx_ps2/ffx/master/new_uspc/event/obj_ps3/az/azit0000/azit0000.bin",
		"ffx_ps2/ffx2/master/new_uspc/battle/btl/bika00_10/bika00_10.bin",
		"ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2",
		"ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin",
		"ffx-2_data/gamedata/ps3data/lockit/ffx2_loc_kit_ps3_jp.bin",
		"ffx_data/gamedata/ps3data/yonishi_data/dat_et/et_ffx/tex/d3d11/15040_19_0_0_128_128.dds.phyre",
	}
	for _, rel := range servable {
		if !IsServableRel(rel) {
			t.Fatalf("IsServableRel(%q) = false, esperado servível", rel)
		}
	}

	// Runtime do jogo / artefatos de extração: o app não serve nenhum destes.
	notServable := []string{
		"ffx_data/gamedata/ps3data/event/ch/obj/bl/bltz0000/tex/texlist.txt",
		"ffx_ps2/ffx/master/new_uspc/battle/btl/bika00_10/bika00_10.ftc",
		"ffx-2_data/gamedata/ps3data/flash/escmenu.swf",
		"ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.txt",
		"ffx_ps2/ffx/master/new_uspc/event/obj_ps3/az/azit0000/azit0000.mp4",
	}
	for _, rel := range notServable {
		if IsServableRel(rel) {
			t.Fatalf("IsServableRel(%q) = true, esperado não-servível", rel)
		}
	}
}
