package languages

import (
	"reflect"
	"testing"
)

// TestFF13Catalog fixa o catálogo exclusivo da trilogia: os oito idiomas do
// jogo mais as traduções comunitárias ck/uk/ru, sem duplicatas. O inglês é o
// slot editável e vem primeiro. O backend só guarda códigos.
func TestFF13Catalog(t *testing.T) {
	want := []string{"us", "jp", "fr", "gr", "it", "sp", "ch", "kr", "ck", "uk", "ru"}
	if got := FF13Codes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("FF13Codes() = %v, queria %v", got, want)
	}
	seen := make(map[string]bool, len(want))
	for _, code := range FF13 {
		if code == "" {
			t.Fatal("idioma sem código")
		}
		if seen[code] {
			t.Fatalf("código duplicado: %q", code)
		}
		seen[code] = true
	}
}

// TestSourceCodes exclui ck/uk/ru apenas do seletor de source; o catálogo
// completo continua com eles.
func TestSourceCodes(t *testing.T) {
	want := []string{"us", "jp", "fr", "gr", "it", "sp", "ch", "kr"}
	if got := SourceCodes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("SourceCodes() = %v, queria %v", got, want)
	}
	for _, code := range []string{"ck", "uk", "ru"} {
		if IsSourceLanguage(code) {
			t.Errorf("%s não deveria ser source", code)
		}
	}
	for _, code := range want {
		if !IsSourceLanguage(code) {
			t.Errorf("%s deveria ser source", code)
		}
	}
	if IsSourceLanguage("zz") {
		t.Error("zz não deveria ser source")
	}
}
