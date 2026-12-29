package csv

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

// v4Key monta a chave gtk1 do fixture: path com "/", par opcional src=us/
// dst=br e raw vazio por padrão.
func v4Key(t *testing.T, locale string, order uint64, xxh64, raw string, pair bool) string {
	t.Helper()
	k := textkey.Key{
		Title:    "FFX",
		Version:  "ffx",
		Platform: "steam",
		Locale:   textkey.CanonicalLocale(locale),
		Path:     "ffx/event/obj_ps3/ev001/ev001.bin",
		Order:    order,
		XXH64:    xxh64,
		Raw:      raw,
	}
	if pair {
		src, dst := "us", "br"
		k.Src, k.Dst = &src, &dst
	}
	if err := k.Validate(); err != nil {
		t.Fatalf("chave do fixture inválida: %v", err)
	}
	return k.String()
}

// v4Collection tem uma row com par src/dst e referência jp, e uma row só de
// referência (chave sem par) que não pode sair no artefato (sem source).
func v4Collection(t *testing.T) (dto.Collection, string, string) {
	t.Helper()
	sourceHash := hash.Sum64Hex("Hello")
	jpHash := hash.Sum64Hex("こんにちは")
	us := v4Key(t, "us", 0, sourceHash, "", true)
	jp := v4Key(t, "jp", 1, jpHash, "name", false)
	return dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/ev001/ev001.bin", ID: "ev001"},
			Rows: []dto.TextRow{
				{
					Index:  0,
					Key:    us,
					Hash:   map[string]string{"us": sourceHash, "br": sourceHash, "jp": jpHash},
					Text:   map[string]string{"us": "Hello", "jp": "こんにちは"},
					Source: "Hello",
					Target: "Olá",
				},
				{
					Index: 1,
					Key:   jp,
					Hash:  map[string]string{"jp": jpHash},
					Text:  map[string]string{"jp": "こんにちは"},
				},
			},
		},
	}, us, jp
}

// A v4 grava o header mínimo (key,text,divergent), sem as colunas booleanas
// source/target nem row_key/id/name/index/hash, e o round-trip devolve as rows
// com a chave gtk1 (par preservado; referência sem par).
func TestV4WritesMinimalHeaderAndRoundTrips(t *testing.T) {
	c, us, jp := v4Collection(t)
	raw, err := NewCSVFormatter().Marshal(c)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if lines[0] != strings.Join(tabular.HeaderV4, ",") {
		t.Fatalf("header v4 = %q", lines[0])
	}
	for _, forbidden := range []string{"row_key", "source", "target"} {
		if strings.Contains(lines[0], forbidden) {
			t.Fatalf("header v4 não pode ter %q: %q", forbidden, lines[0])
		}
	}
	// Row 0: jp da referência + us + br (target por último). Row 1 sem source
	// não existe no artefato.
	if len(lines) != 4 {
		t.Fatalf("linhas = %d, queria header + 3:\n%s", len(lines), raw)
	}
	if strings.Contains(string(raw), jp) {
		t.Fatalf("row sem idioma-fonte não pode ser exportada:\n%s", raw)
	}

	back, err := NewCSVFormatter().Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	entry := back["ev001"]
	if entry.Metadata.Key != "ffx/event/obj_ps3/ev001/ev001.bin" {
		t.Fatalf("metadata: %+v", entry.Metadata)
	}
	if len(entry.Rows) != 1 {
		t.Fatalf("rows = %d, queria só a row com source", len(entry.Rows))
	}
	first := entry.Rows[0]
	if first.Key != us {
		t.Fatalf("chave da row = %q, queria %q", first.Key, us)
	}
	if first.Source != "Hello" || first.Target != "Olá" {
		t.Fatalf("par source/target: %+v", first)
	}
	if first.Text["us"] != "Hello" || first.Text["jp"] != "こんにちは" {
		t.Fatalf("textos: %+v", first.Text)
	}
	if first.Hash["br"] != hash.Sum64Hex("Hello") {
		t.Fatalf("o target deve herdar o hash do source: %+v", first.Hash)
	}
}

// v4 malformada (chave que não é gtk1) é ERRO, nunca lida como legado.
func TestV4RejectsMalformedKey(t *testing.T) {
	raw := strings.Join([]string{
		strings.Join(tabular.HeaderV4, ","),
		"0a75a91375b27d44#1|ev001,Hello,false",
	}, "\n")
	if _, err := NewCSVFormatter().Unmarshal([]byte(raw)); err == nil ||
		!strings.Contains(err.Error(), "gtk1") {
		t.Fatalf("esperava erro de gtk1, veio: %v", err)
	}
}

// WriteVersion=3 continua gravando a gramática legada com a SourceKey.
func TestV4WriteVersion3KeepsLegacy(t *testing.T) {
	c, _, _ := v4Collection(t)
	opts := formatters.DefaultOptions()
	opts.WriteVersion = formatters.Version3
	raw, err := NewCSVFormatter().MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("marshal v3: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if lines[0] != strings.Join(tabular.HeaderV3, ",") {
		t.Fatalf("header v3 = %q", lines[0])
	}
}
