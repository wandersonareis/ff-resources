package formatters_test

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

func gtkBase(t *testing.T, locale string, pair bool) textkey.Key {
	t.Helper()
	k := textkey.Key{
		Title:    "FFX",
		Version:  "ffx",
		Platform: "steam",
		Part:     "ffx",
		Locale:   textkey.CanonicalLocale(locale),
		Path:     "ffx/event/obj_ps3/ev001/ev001.bin",
		Order:    7,
		XXH64:    hash.Sum64Hex("Hello"),
	}
	if pair {
		src, dst := "us", "br"
		k.Src, k.Dst = &src, &dst
	}
	if err := k.Validate(); err != nil {
		t.Fatalf("chave base inválida: %v", err)
	}
	return k
}

// O upgrade padrão é determinístico e alimenta o gtk1 com os campos
// disponíveis: perfil (App/Version/Platform), metadata (path/part) e row
// (order/name/hash/texto).
func TestDefaultRowKeyDeterministic(t *testing.T) {
	opts := formatters.DefaultOptions()
	opts.App = "FFX"
	opts.Version = "ffx"
	opts.Platform = "ps3"
	entry := dto.FileEntry{Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/ev001/ev001.bin", ID: "ev001"}}
	row := dto.TextRow{
		Index:  7,
		Name:   "desc",
		Hash:   map[string]string{"us": hash.Sum64Hex("Hello")},
		Text:   map[string]string{"us": "Hello"},
		Source: "Hello",
		Target: "Olá",
	}
	first, err := formatters.DefaultRowKey(entry, row, "us", opts)
	if err != nil {
		t.Fatalf("default: %v", err)
	}
	second, err := formatters.DefaultRowKey(entry, row, "us", opts)
	if err != nil || first != second {
		t.Fatalf("não determinístico: %q != %q (%v)", first, second, err)
	}
	k, err := textkey.Parse(first)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if k.Title != "FFX" || k.Version != "ffx" || k.Platform != "ps3" {
		t.Fatalf("perfil: %+v", k)
	}
	if k.Path != "ffx/event/obj_ps3/ev001/ev001.bin" || k.Part != "" {
		t.Fatalf("metadata: %+v", k)
	}
	if k.Order != 7 || k.Raw != "desc" || k.Locale != "us" {
		t.Fatalf("row: %+v", k)
	}
	if !k.HasPair() || *k.Src != "us" || *k.Dst != "br" {
		t.Fatalf("par: %+v", k)
	}
	if k.XXH64 != hash.Sum64Hex("Hello") {
		t.Fatalf("hash: %q", k.XXH64)
	}
}

// part/variant saem do primeiro segmento da metadata só quando ele é uma part
// do jogo (partN); a versão do FFX fica no path.
func TestDefaultRowKeyPartAndVariant(t *testing.T) {
	entry := dto.FileEntry{Metadata: dto.Metadata{Key: "part2_u/db/ai.bin", ID: "ai"}}
	row := dto.TextRow{Index: 3, Text: map[string]string{"us": "Hi"}}
	raw, err := formatters.DefaultRowKey(entry, row, "us", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("default: %v", err)
	}
	k, err := textkey.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if k.Part != "part2" || k.Variant != "u" || k.Path != "part2/db/ai.bin" {
		t.Fatalf("part/variant/path: %+v", k)
	}
}

// O target é a MESMA chave do source com o locale trocado: o hash não é
// recalculado nem muda.
func TestKeyForRowTargetSwapsLocaleKeepsHash(t *testing.T) {
	base := gtkBase(t, "us", true)
	row := dto.TextRow{
		Index: 7, Key: base.String(),
		Hash:   map[string]string{"us": hash.Sum64Hex("Hello")},
		Text:   map[string]string{"us": "Hello"},
		Source: "Hello", Target: "Olá",
	}
	entry := dto.FileEntry{Metadata: dto.Metadata{Key: base.Path, ID: "ev001"}}
	raw, err := formatters.KeyForRow(entry, row, "br", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	got, err := textkey.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := base
	want.Locale = "br"
	if got.String() != want.String() {
		t.Fatalf("target = %q, queria %q", got.String(), want.String())
	}
	if got.XXH64 != base.XXH64 {
		t.Fatalf("hash do source mudou: %q != %q", got.XXH64, base.XXH64)
	}
}

// O hook do app decide a chave; nil cai no upgrade padrão e chave inválida
// devolvida pelo hook é erro.
func TestKeyForRowHook(t *testing.T) {
	entry := dto.FileEntry{Metadata: dto.Metadata{Key: "ffx/a.bin", ID: "a"}}
	row := dto.TextRow{Index: 0, Text: map[string]string{"us": "Hello"}}
	opts := formatters.DefaultOptions()
	custom := gtkBase(t, "us", false)
	opts.RowKey = func(e dto.FileEntry, r dto.TextRow, locale string) (string, error) {
		if e.Metadata.ID != "a" || r.Index != 0 || locale != "us" {
			t.Fatalf("hook recebeu %+v %+v %q", e.Metadata, r, locale)
		}
		return custom.String(), nil
	}
	raw, err := formatters.KeyForRow(entry, row, "us", opts)
	if err != nil || raw != custom.String() {
		t.Fatalf("hook: %q (%v)", raw, err)
	}

	opts.RowKey = func(dto.FileEntry, dto.TextRow, string) (string, error) {
		return "0a75a91375b27d44#1", nil
	}
	if _, err := formatters.KeyForRow(entry, row, "us", opts); err == nil ||
		!strings.Contains(err.Error(), "RowKey inválida") {
		t.Fatalf("esperava erro de hook inválido, veio: %v", err)
	}
}
