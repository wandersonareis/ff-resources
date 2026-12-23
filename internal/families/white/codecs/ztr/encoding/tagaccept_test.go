package encoding

import "testing"

// TestAcceptsTagPerGame: a tabela é por JOGO, não só idioma. O ICON F0:4C
// existe no FF132 e não no FF131.
func TestAcceptsTagPerGame(t *testing.T) {
	if AcceptsTag(FF131, "us", "ICON", 0xF0, 0x4C) {
		t.Error("FF131/us não deveria ter ICON F0:4C")
	}
	if !AcceptsTag(FF132, "us", "ICON", 0xF0, 0x4C) {
		t.Error("FF132/us deveria ter ICON F0:4C")
	}
	if !AcceptsTag(FF133, "us", "ICON", 0xF0, 0x4C) {
		t.Error("FF133/us deveria ter ICON F0:4C (mesma tabela do FF132)")
	}
	if got := ExpectedPairs(FF131, "us", "ICON"); len(got) == 0 {
		t.Error("FF131/us sem ICON esperado")
	}
	found := false
	for _, tag := range ExpectedPairs(FF132, "us", "ICON") {
		if tag.B1 == 0xF0 && tag.B2 == 0x4C {
			found = true
		}
	}
	if !found {
		t.Error("ExpectedPairs(FF132, us, ICON) deveria conter F0:4C")
	}
}

// TestAcceptsTagPerLanguage: o mesmo par muda com o codepage do idioma (a
// paleta CLR é do idioma).
func TestAcceptsTagPerLanguage(t *testing.T) {
	if !AcceptsTag(FF131, "us", "CLR", 0xF9, 0x40) {
		t.Error("FF131/us deveria ter CLR F9:40")
	}
	if AcceptsTag(FF131, "ch", "CLR", 0xF9, 0x40) {
		t.Error("FF131/ch não usa a paleta latin (F9:40)")
	}
	if !AcceptsTag(FF131, "ch", "CLR", 0xFE, 0x40) {
		t.Error("FF131/ch deveria ter CLR FE:40")
	}
	if AcceptsTag(FF131, "xx", "CLR", 0xF9, 0x40) {
		t.Error("idioma desconhecido não pode ser aceito")
	}
}

// TestAcceptsTagPairControl: 81:40 é controle de par ({TEXT_U3000}) e entra
// como RAW; classe desconhecida não entra.
func TestAcceptsTagPairControl(t *testing.T) {
	if !AcceptsTag(FF131, "us", "RAW", 0x81, 0x40) {
		t.Error("RAW 81:40 deveria existir como controle de par")
	}
	if AcceptsTag(FF131, "us", "FOO", 0x81, 0x40) {
		t.Error("classe desconhecida não pode ser aceita")
	}
	if got := ExpectedPairs(FF131, "us", "RAW"); len(got) == 0 {
		t.Error("ExpectedPairs(RAW) vazio")
	}
}
