package formatters

// Identidade gtk1 dos artefatos de texto v4.
//
// A partir da v4 a chave da linha é a chave genérica de texto do pacote
// textkey ("gtk1|title|version|platform|part|locale|path|variant|order|xxh64|raw"
// com o par opcional "|src=…|dst=…"). A v3 e anteriores continuam legíveis com
// a chave antiga (SourceKey) intacta: nada de reinterpretar chave legada como
// gtk1.
//
// Na escrita v4 a chave vem, nesta ordem:
//  1. de row.Key, quando ela já é gtk1 (o locale é ajustado para a linha);
//  2. de Options.RowKey, o hook do app para origens legadas;
//  3. de DefaultRowKey, o upgrade padrão determinístico.
//
// O par source/target continua existindo no gtk1: a chave da linha é a do lado
// source (locale = source) quando há texto source; a do target é a MESMA chave
// com o locale trocado para dst (o hash do source não é recalculado). Sem
// source, vale a chave do target. Idiomas de referência não carregam o par.

import (
	"fmt"
	"sort"
	"strings"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

// RowKeyFunc constrói a chave gtk1 de uma linha na escrita v4 de um artefato
// legado. entry é a entrada dona da row, row a linha e locale o idioma emitido
// (fonte, alvo ou referência, já na forma canônica).
type RowKeyFunc func(entry dto.FileEntry, row dto.TextRow, locale string) (string, error)

// RowAnchorLocale devolve o idioma que ancora a chave de UMA row: o source
// quando há texto source, senão o target, senão o primeiro idioma de Text em
// ordem alfabética (determinístico), senão o source do perfil.
func RowAnchorLocale(row dto.TextRow, opts Options) string {
	source := textkey.CanonicalLocale(opts.Source())
	target := textkey.CanonicalLocale(opts.Target())
	if row.Source != "" || row.Text[opts.Source()] != "" {
		return source
	}
	if row.Target != "" || row.Text[opts.Target()] != "" {
		return target
	}
	langs := make([]string, 0, len(row.Text))
	for lang, text := range row.Text {
		if text != "" {
			langs = append(langs, lang)
		}
	}
	sort.Strings(langs)
	if len(langs) > 0 {
		return textkey.CanonicalLocale(langs[0])
	}
	return source
}

// KeyForRow devolve a chave gtk1 que a linha (row, locale) escreve no artefato
// v4. row.Key que já é gtk1 é reusada (só o locale muda); senão o hook
// Options.RowKey decide; sem hook, DefaultRowKey.
func KeyForRow(entry dto.FileEntry, row dto.TextRow, locale string, opts Options) (string, error) {
	locale = textkey.CanonicalLocale(locale)
	if base, err := textkey.Parse(strings.TrimSpace(row.Key)); err == nil {
		return keyForLocale(base, row, locale, opts), nil
	}
	if opts.RowKey != nil {
		raw, err := opts.RowKey(entry, row, locale)
		if err != nil {
			return "", err
		}
		k, err := textkey.Parse(strings.TrimSpace(raw))
		if err != nil {
			return "", fmt.Errorf("artifact: RowKey inválida para %q[%d] locale %q: %w",
				entry.Metadata.ID, row.Index, locale, err)
		}
		return k.String(), nil
	}
	return DefaultRowKey(entry, row, locale, opts)
}

// keyForLocale ajusta uma chave gtk1 existente ao locale da linha: o lado
// target herda o hash do source (mesma chave, só o locale muda); a volta ao
// source e as referências recalculam o hash do texto; referência perde o par.
func keyForLocale(base textkey.Key, row dto.TextRow, locale string, opts Options) string {
	out := base
	out.Locale = locale
	switch {
	case out.HasPair() && locale == *out.Src:
		if base.Locale != locale {
			out.XXH64 = contentHashFor(row, locale, opts)
		}
	case out.HasPair() && locale == *out.Dst:
		// O hash do source permanece: o target é a mesma chave com o
		// locale trocado, nunca um hash novo.
	case out.HasPair():
		out.Src, out.Dst = nil, nil
		out.XXH64 = contentHashFor(row, locale, opts)
	case base.Locale != locale:
		out.XXH64 = contentHashFor(row, locale, opts)
	}
	return out.String()
}

// DefaultRowKey é o upgrade padrão de uma origem legada (v1/v2/v3) para gtk1:
//
//	title    = Options.App
//	version  = Options.Version
//	platform = Options.Platform
//	part     = primeiro segmento de entry.Metadata.Key quando ele é uma part
//	           do jogo (part1, part2, …; dto.VariantOfKey), senão vazio
//	path     = entry.Metadata.Key (sem o segmento de variante; fallback: ID)
//	variant  = variante do mesmo segmento (u/c/a/v), senão vazio
//	locale   = idioma da linha
//	order    = row.Index (negativo vira 0)
//	raw      = row.Name (qualificador do campo, quando existe)
//	xxh64    = hash do texto-fonte para o par (o mesmo nos dois lados); senão
//	           o hash do texto da linha
//	src/dst  = Options.Source()/Target() quando a row tem par; referência sem par
//
// Limitações: a origem legada não guarda o ID cru do arquivo (ex.: ZTR do
// FF13), a part real fora da convenção do prefixo nem o par quando o DTO não o
// traz; sem Options.App/Version a chave fica com title/version vazios e a
// identidade se apoia em path/order/raw. Linhas distintas que compartilhem
// todos esses campos colidem — o hook RowKey existe para o app resolver com o
// contexto que só ele tem.
func DefaultRowKey(entry dto.FileEntry, row dto.TextRow, locale string, opts Options) (string, error) {
	locale = textkey.CanonicalLocale(locale)
	sourceLocale := textkey.CanonicalLocale(opts.Source())
	targetLocale := textkey.CanonicalLocale(opts.Target())
	source := rowSourceText(row, opts)
	target := rowTargetText(row, opts)

	path, part, variant := dto.VariantOfKey(strings.TrimSpace(entry.Metadata.Key))
	if !isGamePart(part) {
		// O primeiro segmento do FFX é a versão (ffx/ffx2), não uma part:
		// ele continua no path e o campo part fica vazio, como manda o gtk1.
		part = ""
	}
	if path == "" {
		path = strings.TrimSpace(entry.Metadata.ID)
	}
	order := row.Index
	if order < 0 {
		order = 0
	}
	k := textkey.Key{
		Title:    opts.App,
		Version:  opts.Version,
		Platform: opts.Platform,
		Part:     part,
		Locale:   locale,
		Path:     path,
		Variant:  variant,
		Order:    uint64(order),
		Raw:      row.Name,
	}
	if paired := sourceLocale != targetLocale && (source != "" || target != ""); paired {
		src, dst := sourceLocale, targetLocale
		k.Src, k.Dst = &src, &dst
	}
	switch {
	case k.HasPair() && locale == targetLocale && source != "":
		// Target: a mesma chave do source com o locale trocado.
		k.XXH64 = sourceHash(row, source, sourceLocale)
	case k.HasPair() && locale != sourceLocale && locale != targetLocale:
		// Referência: o par é da linha source/target, não da chave de
		// referência de conteúdo.
		k.Src, k.Dst = nil, nil
		k.XXH64 = contentHashFor(row, locale, opts)
	default:
		k.XXH64 = contentHashFor(row, locale, opts)
	}
	if err := k.Validate(); err != nil {
		return "", fmt.Errorf("artifact: upgrade padrão de chave para %q[%d]: %w",
			entry.Metadata.ID, row.Index, err)
	}
	return k.String(), nil
}

// isGamePart reconhece o segmento de part do gtk1 (part1, part2, …): só ele
// vira Part; um primeiro segmento de versão (ffx/ffx2) fica no path.
func isGamePart(seg string) bool {
	rest, ok := strings.CutPrefix(strings.ToLower(seg), "part")
	if !ok || rest == "" {
		return false
	}
	for i := 0; i < len(rest); i++ {
		if rest[i] < '0' || rest[i] > '9' {
			return false
		}
	}
	return true
}

// rowSourceText é o texto do idioma fonte no DTO (Source vence Text).
func rowSourceText(row dto.TextRow, opts Options) string {
	if row.Source != "" {
		return row.Source
	}
	return row.Text[opts.Source()]
}

// rowTargetText é o texto do alvo no DTO. Sem alvo configurado (target =
// source) só o campo Target conta: Text[source] é o original, não tradução.
func rowTargetText(row dto.TextRow, opts Options) string {
	if row.Target != "" {
		return row.Target
	}
	if target := opts.Target(); target != opts.Source() {
		return row.Text[target]
	}
	return ""
}

// contentHashFor escolhe o xxh64 da linha: o do texto-fonte no lado source; o
// hash da própria linha nos demais casos; o do source como último recurso
// quando a linha não tem texto (a chave nunca fica sem hash).
func contentHashFor(row dto.TextRow, locale string, opts Options) string {
	sourceLocale := textkey.CanonicalLocale(opts.Source())
	if locale == sourceLocale {
		if source := rowSourceText(row, opts); source != "" {
			return sourceHash(row, source, sourceLocale)
		}
	}
	if h := normalizeHash(row.Hash[locale]); h != "" {
		return h
	}
	if text := row.Text[locale]; text != "" {
		return hash.Sum64Hex(text)
	}
	if source := rowSourceText(row, opts); source != "" {
		return sourceHash(row, source, sourceLocale)
	}
	return hash.Sum64Hex("")
}

// sourceHash é o hash do texto-fonte: o do DTO quando é hex de 16, senão o
// calculado do texto.
func sourceHash(row dto.TextRow, source, sourceLocale string) string {
	if h := normalizeHash(row.Hash[sourceLocale]); h != "" {
		return h
	}
	return hash.Sum64Hex(source)
}

// normalizeHash aceita só hex de 16 (o formato do xxh64 do gtk1), com ou sem
// o prefixo "$" do artefato; qualquer outra coisa é ignorada.
func normalizeHash(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	h = strings.TrimPrefix(h, hash.RefPrefix)
	if len(h) != 16 {
		return ""
	}
	for i := 0; i < len(h); i++ {
		c := h[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return ""
		}
	}
	return h
}

// rowHasGTK1 diz se a chave já é gtk1 válida (usado nos avisos da conversão).
func rowHasGTK1(key string) bool {
	_, err := textkey.Parse(strings.TrimSpace(key))
	return err == nil
}
