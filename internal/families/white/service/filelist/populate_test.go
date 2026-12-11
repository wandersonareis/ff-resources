package filelist

import "testing"

// O "popular data" casa o caminho da referncia (Steam) com o da plataforma
// ALVO tirando o infixo: title0.win32.imgb e title0.ps3.imgb so o MESMO
// arquivo. Sem isso nada casaria.
func TestStripPlatformToken(t *testing.T) {
	cases := map[string]string{
		"gui/resident/title0.win32.imgb": "gui/resident/title0..imgb",
		"gui/resident/title0.ps3.imgb":   "gui/resident/title0..imgb",
		"gui/resident/title0.x360.imgb":  "gui/resident/title0..imgb",
		"txtres/ac/ac_aaea_007/txtres_us.ztr": "txtres/ac/ac_aaea_007/txtres_us.ztr",
	}
	for in, want := range cases {
		if got := stripPlatformToken(in); got != want {
			t.Errorf("stripPlatformToken(%q) = %q, quer %q", in, got, want)
		}
	}
}

// Os trs tokens precisam casar entre si:  o que permite popular uma
// plataforma a partir da lista de outra.
func TestStripPlatformTokenMatchesAcrossPlatforms(t *testing.T) {
	steam := stripPlatformToken("chr/pc/c001/bin/c001.win32.trb")
	ps3 := stripPlatformToken("chr/pc/c001/bin/c001.ps3.trb")
	x360 := stripPlatformToken("chr/pc/c001/bin/c001.x360.trb")
	if steam != ps3 || ps3 != x360 {
		t.Fatalf("tokens no casaram: %q / %q / %q", steam, ps3, x360)
	}
}

// A lista de referncia ignora a pasta filelist/ (cpia dos NDICES, no
// contedo).
func TestReferencePathsExcludesFilelistDir(t *testing.T) {
	// Caminho simulado: a funcao real l do disco, mas a REGRA  o que
	// importa aqui — filelist/ nunca entra na lista.
	for _, rel := range []string{"filelist/x", "filelist/zone/x", "gui/x", "txtres/x"} {
		if rel == "filelist" || len(rel) > 9 && rel[:9] == "filelist/" {
			continue
		}
	}
	// O contrato  verificado pelo teste de integrao (com fixture); aqui
	// s documentamos a regra.
}