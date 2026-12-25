package common

// Chave gtk1 do export de texto do FFX (internal/shared/textkey).
//
// A identidade lógica de uma row não é o índice no binário: ela carrega o
// escopo de origem (title/version/platform/path/variant), a ordem intrínseca
// (Index), o XXH64 do texto-fonte e o Name. O par source/target é escrito na
// própria chave (src=us|dst=br): o lado alvo é a MESMA chave do source com o
// locale trocado e o mesmo hash — a tradução nunca muda o hash.
//
// SourceKey (textkey.go) continua existindo só no caminho legado
// (leitura/importação de artefatos v1/v2/v3 e reconciliação com o pristine);
// a v4 escreve gtk1.

import (
	"strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// TextKeyTitle é o title do gtk1 do FFX: a árvore base do jogo ("ffx" para
// FFX/Eternal Calm, "ffx2" para FFX-2/Last Mission). A versão específica
// (lastmiss, eternalcalm) vai no campo version.
func TextKeyTitle(version GameVersion) string {
	return VersionPathName(version)
}

// TextRowKey devolve o hook Options.RowKey do export de texto do FFX:
// monta a chave gtk1 da row no locale emitido (fonte, alvo ou referência).
func TextRowKey(version GameVersion) formatters.RowKeyFunc {
	return func(entry dto.FileEntry, row dto.TextRow, locale string) (string, error) {
		key, err := TextRowKeyOf(version, entry, row, locale)
		if err != nil {
			return "", err
		}
		return key.String(), nil
	}
}

// TextRowKeyPath devolve o path da chave gtk1 para a metadata de uma entrada:
// a Metadata.Key canônica (sem o segmento de variante) ou o ID quando a key
// falta. Para macro, a Key é compartilhada por todos os chunks (a identidade
// é o ID chunk_NN), então o chunk entra no path (#chunk_NN) para rows de
// chunks diferentes com o mesmo Index não colidirem no dedupe de plataforma.
func TextRowKeyPath(meta dto.Metadata) string {
	path, _, _ := dto.VariantOfKey(strings.TrimSpace(meta.Key))
	if path == "" {
		path = strings.TrimSpace(meta.ID)
	}
	if _, ok := dto.ChunkIndexFromID(meta.ID); ok {
		path = path + "#" + meta.ID
	}
	return path
}

// TextRowKeyOf monta e valida a chave gtk1 de uma row do FFX:
//
//	title    = TextKeyTitle (árvore base: ffx/ffx2)
//	version  = GameVersion (ffx, ffx2, lastmiss, eternalcalm)
//	platform = plataforma ativa (a árvore real de origem)
//	part     = vazio (o FFX não tem parts)
//	locale   = idioma da row (canônico)
//	path     = Metadata.Key canônica da entrada (sem o segmento de variante)
//	variant  = variante do prefixo da Metadata.Key, quando houver
//	order    = Index da row no binário
//	raw      = Name da row, quando existir
//	xxh64    = ContentHash do texto-fonte; no par, os dois lados usam o hash do
//	           source (o target é a mesma chave só com o locale trocado)
//	src/dst  = us/br quando a linha tem par
func TextRowKeyOf(version GameVersion, entry dto.FileEntry, row dto.TextRow, locale string) (textkey.Key, error) {
	locale = textkey.CanonicalLocale(locale)
	sourceLocale := textkey.CanonicalLocale(DefaultLocalization)
	targetLocale := textkey.CanonicalLocale(DefaultTargetLocalization)
	source := row.Source
	if source == "" {
		source = row.Text[DefaultLocalization]
	}
	target := row.Target
	if target == "" && targetLocale != sourceLocale {
		target = row.Text[DefaultTargetLocalization]
	}

	path, _, variant := dto.VariantOfKey(strings.TrimSpace(entry.Metadata.Key))
	if path == "" {
		path = strings.TrimSpace(entry.Metadata.ID)
	}
	path = TextRowKeyPath(entry.Metadata)
	order := row.Index
	if order < 0 {
		order = 0
	}

	key := textkey.Key{
		Title:    TextKeyTitle(version),
		Version:  version.String(),
		Platform: CurrentPlatform().String(),
		Locale:   locale,
		Path:     path,
		Variant:  variant,
		Order:    uint64(order),
		Raw:      row.Name,
	}
	if sourceLocale != targetLocale && (source != "" || target != "") {
		src, dst := sourceLocale, targetLocale
		key.Src, key.Dst = &src, &dst
	}
	switch {
	case key.HasPair() && locale == targetLocale && source != "":
		// Lado alvo: mesma chave do source, só o locale muda.
		key.XXH64 = textkey.ContentHash(source)
	case key.HasPair() && locale == sourceLocale:
		key.XXH64 = textkey.ContentHash(source)
	case key.HasPair() && locale != sourceLocale && locale != targetLocale:
		// Idioma de referência: o par é do source/target, não da referência.
		key.Src, key.Dst = nil, nil
		key.XXH64 = textKeyOwnHash(row, locale, target)
	default:
		key.XXH64 = textKeyOwnHash(row, locale, target)
	}
	if err := key.Validate(); err != nil {
		return textkey.Key{}, err
	}
	return key, nil
}

// textKeyOwnHash é o hash de uma row fora do lado source do par: o texto do
// próprio locale (o target projetado quando o locale é o alvo).
func textKeyOwnHash(row dto.TextRow, locale, target string) string {
	if locale == DefaultTargetLocalization && target != "" {
		return textkey.ContentHash(target)
	}
	if text := row.Text[locale]; text != "" {
		return textkey.ContentHash(text)
	}
	return textkey.ContentHash("")
}
