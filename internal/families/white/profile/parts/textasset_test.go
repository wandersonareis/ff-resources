package parts

import "testing"

// A lista de pares de TEXTO é estática por part e não pode trocar de par sem
// que alguém reveja o que é imagem/zona: o part1 valida o filelistu/white_imgu;
// o part2, o filelist_scru/white_scru (o filelistu dele é só imagem); o part3,
// o filelista/white_imga.
func TestTextAssetOf(t *testing.T) {
	want := map[string]TextAsset{
		"part1": {Filelist: "filelistu.win32.bin", WhiteBin: "white_imgu.win32.bin"},
		"part2": {Filelist: "filelist_scru.win32.bin", WhiteBin: "white_scru.win32.bin"},
		"part3": {Filelist: "filelista.win32.bin", WhiteBin: "white_imga.win32.bin"},
	}
	for part, asset := range want {
		if got := TextAssetOf(part); got != asset {
			t.Errorf("%s: %+v, quer %+v", part, got, asset)
		}
	}
	// Id desconhecido cai no part1 (mesma normalização do pacote).
	if got := TextAssetOf("lixo"); got != want["part1"] {
		t.Errorf("id inválido: %+v, quer %+v", got, want["part1"])
	}
}
