package common

import (
	"strings"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// TextKeyTitle é o title do gtk1 do FFX: a árvore base do jogo ("ffx" para
// FFX/Eternal Calm, "ffx2" para FFX-2/Last Mission).
func TextKeyTitle(version GameVersion) string {
	return VersionPathName(version)
}

// TextRowKeyPath devolve o path da chave gtk1 para a metadata de uma entrada:
// a Metadata.Key canônica (sem o segmento de variante) ou o ID quando a key
// falta.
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

func textRowKeyOf(platform Platform, version GameVersion, entry dto.FileEntry, row dto.TextRow, locale string) (textkey.Key, error) {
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
		Platform: platform.String(),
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
		key.XXH64 = textkey.ContentHash(source)
	case key.HasPair() && locale == sourceLocale:
		key.XXH64 = textkey.ContentHash(source)
	case key.HasPair() && locale != sourceLocale && locale != targetLocale:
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

func textKeyOwnHash(row dto.TextRow, locale, target string) string {
	if locale == DefaultTargetLocalization && target != "" {
		return textkey.ContentHash(target)
	}
	if text := row.Text[locale]; text != "" {
		return textkey.ContentHash(text)
	}
	return textkey.ContentHash("")
}
