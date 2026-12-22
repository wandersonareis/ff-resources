package textkey

import "testing"

// 11. Normalização de locale: aliases documentados resolvem para a mesma
// forma canônica; locale desconhecido é preservado (só caixa/separador).
func TestCanonicalLocale(t *testing.T) {
	cases := []struct{ in, want string }{
		{"us", "us"},
		{"US", "us"},
		{" en ", "us"},
		{"jp", "jp"},
		{"ja", "jp"},
		{"fr", "fr"},
		{"fra", "fr"},
		{"gr", "gr"},
		{"de", "gr"},
		{"it", "it"},
		{"ita", "it"},
		{"sp", "sp"},
		{"es", "sp"},
		{"ch", "ch"},
		{"zh", "ch"},
		{"kr", "kr"},
		{"ko", "kr"},
		{"br", "br"},
		{"pt-BR", "br"},
		{"PT_br", "br"},
		{"ck", "ck"},
		{"uk", "uk"},
		{"ru", "ru"},
		{"xx", "xx"},
		{"XX_yy", "xx-yy"},
		{"pt-PT", "pt-pt"},
	}
	for _, tc := range cases {
		got := CanonicalLocale(tc.in)
		if got != tc.want {
			t.Fatalf("CanonicalLocale(%q) = %q, quer %q", tc.in, got, tc.want)
		}
		if again := CanonicalLocale(got); again != got {
			t.Fatalf("CanonicalLocale não idempotente em %q: %q -> %q", tc.in, got, again)
		}
	}
}

func TestParseCanonicalizesLocale(t *testing.T) {
	const in = "gtk1|FFX|HD|ps3||PT-BR|path/x.bin||000000000001|0123456789abcdef|texto|src=US|dst=pt_br"
	k := mustParse(t, in)
	if k.Locale != "br" {
		t.Fatalf("locale = %q, quer %q", k.Locale, "br")
	}
	if *k.Src != "us" || *k.Dst != "br" {
		t.Fatalf("par = (%q, %q), quer (%q, %q)", *k.Src, *k.Dst, "us", "br")
	}
	if got := k.Side(); got != SideTarget {
		t.Fatalf("Side() = %v, quer target", got)
	}
	const want = "gtk1|FFX|HD|ps3||br|path/x.bin||000000000001|0123456789abcdef|texto|src=us|dst=br"
	if got := k.String(); got != want {
		t.Fatalf("String() = %q, quer %q", got, want)
	}
}
