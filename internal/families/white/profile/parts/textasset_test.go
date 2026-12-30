package parts

import (
	"testing"

	"ffresources/internal/families/white/profile/common"
)

// A lista de pares de TEXTO é estática por part e plataforma e não pode trocar
// de par sem que alguém reveja o que é imagem/zona.
func TestTextAssetOf(t *testing.T) {
	want := map[string]TextAsset{
		"part1": {Filelist: "filelistu.win32.bin", WhiteBin: "white_imgu.win32.bin"},
		"part2": {Filelist: "filelist_scru.win32.bin", WhiteBin: "white_scru.win32.bin"},
		"part3": {Filelist: "filelista.win32.bin", WhiteBin: "white_imga.win32.bin"},
	}
	for part, asset := range want {
		if got := TextAssetFor(part, common.PlatformWin32); got != asset {
			t.Errorf("%s: %+v, quer %+v", part, got, asset)
		}
	}
	// Id desconhecido cai no part1 (mesma normalização do pacote).
	if got := TextAssetFor("lixo", common.PlatformWin32); got != want["part1"] {
		t.Errorf("id inválido: %+v, quer %+v", got, want["part1"])
	}
}

func TestTextAssetOfConsoles(t *testing.T) {
	if got := TextAssetFor("part2", common.PlatformPS3); got.Filelist != "filelistu.ps3.bin" || got.WhiteBin != "white_imgu.ps3.bin" {
		t.Errorf("part2 ps3: %+v", got)
	}
	if got := TextAssetFor("part3", common.PlatformPS3); got.Filelist != "filelist2u.ps3.bin" || got.WhiteBin != "white_img2u.ps3.bin" {
		t.Errorf("part3 ps3: %+v", got)
	}
	if got := TextAssetFor("part2", common.PlatformX360); got.Filelist != "filelist_scre.x360.bin" || got.WhiteBin != "white_scre.x360.bin" {
		t.Errorf("part2 x360: %+v", got)
	}
	if got := TextAssetFor("part3", common.PlatformX360); got.Filelist != "filelist2u.x360.bin" || got.WhiteBin != "white_img2u.x360.bin" {
		t.Errorf("part3 x360: %+v", got)
	}
}
