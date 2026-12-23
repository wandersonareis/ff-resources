package textkey

import "strings"

// localeAliases mapeia códigos alternativos de idioma para o código canônico.
// A evidência mora no próprio repositório, não é invenção:
//
//   - internal/shared/artifact/options.go (SourceAliases/TargetAliases)
//     declara as equivalências usadas nos artefatos;
//   - internal/families/white/languages/ff13.go usa os slots do jogo
//     ("us", "jp", "gr", …) e documenta que no FF13 o alemão é "gr";
//   - internal/families/ffx/profile/common/languages.go usa "de" para alemão,
//     por isso "de" é alias de "gr" (o mesmo idioma em famílias diferentes).
//
// Os valores são todos códigos canônicos que NÃO são chaves deste mapa, o que
// garante a idempotência da canonização.
var localeAliases = map[string]string{
	"en":    "us", // SourceAliases["us"]  = {us, en}
	"ja":    "jp", // SourceAliases["jp"]  = {jp, ja}
	"fra":   "fr", // SourceAliases["fr"]  = {fr, fra}
	"de":    "gr", // SourceAliases["gr"]  = {gr, de}
	"ita":   "it", // SourceAliases["it"]  = {it, ita}
	"es":    "sp", // SourceAliases["sp"]  = {sp, es}
	"zh":    "ch", // SourceAliases["ch"]  = {ch, zh}
	"ko":    "kr", // SourceAliases["kr"]  = {kr, ko}
	"pt-br": "br", // TargetAliases["br"]  = {br, pt-BR}
}

// CanonicalLocale normaliza um código de idioma para a forma canônica da
// chave: trim, caixa baixa, "_" -> "-" e resolução dos aliases documentados
// acima. Locale desconhecido é preservado (só a normalização de caixa e
// separador se aplica): o pacote NÃO inventa mapeamentos.
//
// A canonização é idempotente:
// CanonicalLocale(CanonicalLocale(x)) == CanonicalLocale(x).
func CanonicalLocale(locale string) string {
	s := strings.ToLower(strings.TrimSpace(locale))
	s = strings.ReplaceAll(s, "_", "-")
	if canonical, ok := localeAliases[s]; ok {
		return canonical
	}
	return s
}
