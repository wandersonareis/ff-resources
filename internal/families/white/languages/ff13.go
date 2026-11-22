// Package languages centraliza o catálogo de idiomas da família White
// (FINAL FANTASY XIII / XIII-2 / Lightning Returns).
//
// O catálogo é EXCLUSIVO da trilogia: o FFX usa outros códigos (por exemplo
// "de" para alemão), então não dá para reaproveitar common.SupportedLanguages.
// Aqui o alemão é "gr", como nos arquivos do jogo, e os códigos de traduções
// comunitárias (ck/uk/ru) entram como idiomas de referência.
//
// O backend NÃO carrega nomes humanos: a UI resolve o rótulo a partir do
// código (i18n no frontend). O código é a identidade estável usada nos
// arquivos (txtres_<code>.ztr) e nos artefatos.
package languages

// FF13 é o catálogo canônico COMPLETO da trilogia, na ordem de exibição. O
// inglês vem primeiro; ck/uk/ru são traduções comunitárias e continuam no
// catálogo para reconhecer/referenciar os arquivos, mesmo quando não são
// oferecidas como idioma fonte.
var FF13 = []string{
	"us", "jp", "fr", "gr", "it", "sp", "ch", "kr", "ck", "uk", "ru",
}

// sourceExcluded são os idiomas que aparecem no catálogo (referência) mas não
// são oferecidos como idioma fonte: a cobertura é pequena/irregular na
// trilogia (ck/uk praticamente não existem no part3; ru tem poucos arquivos).
var sourceExcluded = map[string]bool{
	"ck": true,
	"uk": true,
	"ru": true,
}

// FF13Codes devolve só os códigos, na ordem canônica. É a lista que alimenta a
// unitLangs (sufixo de arquivo), o codec/paleta e o profile da família.
func FF13Codes() []string {
	out := make([]string, len(FF13))
	copy(out, FF13)
	return out
}

// SourceCodes devolve os códigos que podem ser escolhidos como idioma FONTE.
// ck/uk/ru continuam reconhecidos como referência, mas não entram no seletor
// de source.
func SourceCodes() []string {
	out := make([]string, 0, len(FF13))
	for _, code := range FF13 {
		if !sourceExcluded[code] {
			out = append(out, code)
		}
	}
	return out
}

// IsSourceLanguage diz se o código pode ser usado como idioma fonte.
func IsSourceLanguage(code string) bool {
	if sourceExcluded[code] {
		return false
	}
	for _, l := range FF13 {
		if l == code {
			return true
		}
	}
	return false
}
