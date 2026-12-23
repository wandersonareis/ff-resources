package text

// Identidade gtk1 do FF13 nos artefatos de texto v4.
//
// A chave é a do pacote compartilhado textkey:
//
//	gtk1|ff13|hd|<plataforma>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>
//
// com o par opcional |src=<src>|dst=<dst>. O escopo vem do metadata da
// entrada (part e variante de áudio no prefixo da chave) e o path é o ID da
// unidade (o caminho interno real, SEM sufixo de idioma e sem a part). O resto
// vem da row: locale do lado, order intrínseco (Index no ZTR), xxh64 do
// CONTEÚDO e raw = ID bruto do ZTR.
//
// O raw é o elo com o binário: ApplyTexts reescreve o ZTR por ID, então a
// importação v4 reconcilia pela chave gtk1 mas grava sempre pelo raw
// (core.TextNodeRowName).

import (
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

const (
	// TextKeyTitle é o title do FF13 na chave gtk1.
	TextKeyTitle = "ff13"
	// TextKeyVersion é a version do FF13 na chave gtk1 (HD Remaster).
	TextKeyVersion = "hd"
)

// FF13RowKeyHook devolve o hook formatters.Options.RowKey do FF13 para a
// plataforma ATIVA.
func FF13RowKeyHook() formatters.RowKeyFunc {
	return FF13RowKeyHookFor(config.Platform().String())
}

// FF13RowKeyHookFor é o hook para uma plataforma EXPLÍCITA (o export multi lê
// várias sem trocar a ativa). A plataforma e o par de idiomas são resolvidos
// UMA vez: config.Platform lê o config a cada chamada e o hook roda por linha.
func FF13RowKeyHookFor(platform string) formatters.RowKeyFunc {
	// Identidade do artefato: win32/pc/windows viram steam (o filesystem
	// interno continua win32).
	platform = common.NormalizeArtifactPlatform(platform)
	source := config.DefaultLanguage()
	target := config.TargetLanguage()
	return func(entry dto.FileEntry, row dto.TextRow, locale string) (string, error) {
		return ff13RowKey(entry, row, locale, platform, source, target)
	}
}

// ff13RowKey monta a chave gtk1 de uma row do artefato de texto do FF13.
//
// O par src/dst só existe no lado source/target (referência não carrega o
// par) e a chave do target é a do source com o locale trocado: o xxh64 é
// sempre o do texto-fonte, nunca recalculado pelo texto traduzido.
func ff13RowKey(entry dto.FileEntry, row dto.TextRow, locale, platform, sourceLang, targetLang string) (string, error) {
	locale = textkey.CanonicalLocale(locale)
	sourceLocale := textkey.CanonicalLocale(sourceLang)
	targetLocale := textkey.CanonicalLocale(targetLang)
	part, variant := metadataTextKeyScope(entry)
	order := row.Index
	if order < 0 {
		order = 0
	}
	k := textkey.Key{
		Title:    TextKeyTitle,
		Version:  TextKeyVersion,
		Platform: platform,
		Part:     part,
		Locale:   locale,
		Path:     textKeyEntryPath(entry, part),
		Variant:  variant,
		Order:    uint64(order),
		Raw:      textKeyRaw(row),
	}
	if sourceLocale != targetLocale &&
		(locale == sourceLocale || locale == targetLocale) &&
		(textKeySourceText(row, sourceLocale) != "" || textKeyTargetText(row, sourceLocale, targetLocale) != "") {
		src, dst := sourceLocale, targetLocale
		k.Src, k.Dst = &src, &dst
	}
	k.XXH64 = textKeyContentHash(row, locale, sourceLocale, targetLocale)
	if err := k.Validate(); err != nil {
		return "", err
	}
	return k.String(), nil
}

// metadataTextKeyScope lê part e variante de áudio do prefixo do metadata.key
// ("part1_u/<unit>" -> part1, u).
func metadataTextKeyScope(entry dto.FileEntry) (part, variant string) {
	_, seg, v := dto.VariantOfKey(entry.Metadata.Key)
	if !isTextKeyPart(seg) {
		return "", strings.ToLower(strings.TrimSpace(v))
	}
	return strings.ToLower(strings.TrimSpace(seg)), strings.ToLower(strings.TrimSpace(v))
}

// isTextKeyPart reconhece o segmento de part (part1, part2, …): um diretório
// que só COMEÇA com "part" (ex.: "participants") não é part.
func isTextKeyPart(seg string) bool {
	rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(seg)), "part")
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

// textKeyEntryPath devolve o caminho interno REAL da unidade: o metadata.id
// (ou a chave sem a part), normalizado, sem sufixo de idioma e sem repetir a
// part.
func textKeyEntryPath(entry dto.FileEntry, part string) string {
	id := strings.TrimSpace(entry.Metadata.ID)
	canonical, _, _ := dto.VariantOfKey(entry.Metadata.Key)
	fromKey := canonical
	if part != "" && len(fromKey) >= len(part) && strings.EqualFold(fromKey[:len(part)], part) {
		fromKey = strings.TrimPrefix(fromKey[len(part):], "/")
	}
	path := id
	// Id sem pasta (só o basename) perde a árvore: a chave ainda a tem.
	if path == "" || (!strings.Contains(path, "/") && strings.Contains(fromKey, "/")) {
		path = fromKey
	}
	path = strings.TrimSpace(strings.ReplaceAll(path, "\\", "/"))
	path = strings.TrimPrefix(path, "/")
	if part != "" && strings.HasPrefix(strings.ToLower(path), strings.ToLower(part)+"/") {
		path = path[len(part)+1:]
	}
	return textKeyStripLang(path)
}

// textKeyStripLang remove o sufixo de idioma (e a extensão) do último
// segmento: o path da chave é a UNIDADE, não o arquivo "_us.ztr".
func textKeyStripLang(path string) string {
	if path == "" {
		return ""
	}
	dir, base := "", path
	if i := strings.LastIndex(path, "/"); i >= 0 {
		dir, base = path[:i], path[i+1:]
	}
	if b, lang := core.ParseUnitFileName(base); lang != "" {
		base = b
	}
	if dir == "" {
		return base
	}
	return dir + "/" + base
}

// textKeyRaw é o ID bruto do ZTR: o campo raw da chave quando a row já é gtk1
// (v4) e, no legado, o Name da row.
func textKeyRaw(row dto.TextRow) string {
	if k, err := textkey.Parse(strings.TrimSpace(row.Key)); err == nil {
		if raw := strings.TrimSpace(k.Raw); raw != "" {
			return raw
		}
	}
	return strings.TrimSpace(row.Name)
}

// textKeySourceText é o texto do idioma fonte (Source vence Text).
func textKeySourceText(row dto.TextRow, sourceLocale string) string {
	if s := row.Source; s != "" {
		return s
	}
	if t := row.Text[sourceLocale]; t != "" {
		return t
	}
	for lang, text := range row.Text {
		if text != "" && textkey.CanonicalLocale(lang) == sourceLocale {
			return text
		}
	}
	return ""
}

// textKeyTargetText é o texto do alvo (Target vence Text do alvo); vazio
// quando o alvo é o próprio fonte (o par não existe).
func textKeyTargetText(row dto.TextRow, sourceLocale, targetLocale string) string {
	if row.Target != "" {
		return row.Target
	}
	if targetLocale == sourceLocale {
		return ""
	}
	if t := row.Text[targetLocale]; t != "" {
		return t
	}
	for lang, text := range row.Text {
		if text != "" && textkey.CanonicalLocale(lang) == targetLocale {
			return text
		}
	}
	return ""
}

// textKeyContentHash escolhe o xxh64: o do texto-fonte no lado source e no
// target (mesma chave, só o locale muda); o do próprio texto nas referências.
func textKeyContentHash(row dto.TextRow, locale, sourceLocale, targetLocale string) string {
	if locale == sourceLocale || (locale == targetLocale && targetLocale != sourceLocale) {
		if h := textKeyRowHash(row, sourceLocale); h != "" {
			return h
		}
		if source := textKeySourceText(row, sourceLocale); source != "" {
			return textkey.ContentHash(source)
		}
		return textkey.ContentHash("")
	}
	if h := textKeyRowHash(row, locale); h != "" {
		return h
	}
	return textkey.ContentHash(row.Text[locale])
}

// textKeyRowHash devolve o hash já calculado da row no locale (aceita o
// prefixo "$" do artefato e códigos de idioma não canônicos).
func textKeyRowHash(row dto.TextRow, locale string) string {
	if h := normalizeTextKeyHash(row.Hash[locale]); h != "" {
		return h
	}
	for lang, raw := range row.Hash {
		if textkey.CanonicalLocale(lang) != locale {
			continue
		}
		if h := normalizeTextKeyHash(raw); h != "" {
			return h
		}
	}
	return ""
}

// normalizeTextKeyHash aceita só o hex de 16 do xxh64 (com/sem "$").
func normalizeTextKeyHash(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	h = strings.TrimPrefix(h, "$")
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

// rowTextKeyPath devolve o path da row quando ela é gtk1 ("" no legado).
func rowTextKeyPath(row dto.TextRow) string {
	k, err := textkey.Parse(strings.TrimSpace(row.Key))
	if err != nil {
		return ""
	}
	return k.Path
}

// StampEntryScopeFromTextKey completa o metadata.key de entradas v4 lidas de
// formatos que não repetem a part no metadata (os tabulares v4 só gravam o
// path do gtk1): "<part>[_<variante>]/<path>". Entrada já com part no prefixo
// fica intacta. É o que mantém a guarda de app e o probe de variante das
// ferramentas avulsas funcionando sobre a v4.
func StampEntryScopeFromTextKey(c dto.Collection) {
	for id, entry := range c {
		_, seg, _ := dto.VariantOfKey(entry.Metadata.Key)
		if isTextKeyPart(seg) {
			continue
		}
		path, part, variant, ok := rowTextKeyScope(entry.Rows)
		if !ok || part == "" {
			continue
		}
		if path == "" {
			path = strings.TrimSpace(entry.Metadata.Key)
		}
		entry.Metadata.Key = dto.WithVariantPrefix(part+"/"+strings.TrimPrefix(path, "/"), variant)
		c[id] = entry
	}
}

// rowTextKeyScope devolve o escopo declarado pela PRIMEIRA row gtk1 da
// entrada (path, part, variante). ok=false quando a entrada é legada.
func rowTextKeyScope(rows []dto.TextRow) (path, part, variant string, ok bool) {
	for _, row := range rows {
		k, err := textkey.Parse(strings.TrimSpace(row.Key))
		if err != nil {
			continue
		}
		return k.Path, k.Part, strings.ToLower(k.Variant), true
	}
	return "", "", "", false
}
