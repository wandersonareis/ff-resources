package po

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

func v4Key(t *testing.T, locale string, order uint64, xxh64 string, pair bool) string {
	t.Helper()
	k := textkey.Key{
		Title:    "FFX",
		Version:  "ffx",
		Platform: "steam",
		Locale:   textkey.CanonicalLocale(locale),
		Path:     "ffx/battle/btl/bika00_10/bika00_10.bin",
		Order:    order,
		XXH64:    xxh64,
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

// O PO v4 declara X-Format-Version: 4 e leva o gtk1 no `key` do comentário de
// import; o round-trip devolve a mesma chave.
func TestV4WritesGTK1AndRoundTrips(t *testing.T) {
	source := "Whew!"
	sourceHash := hash.Sum64Hex(source)
	us := v4Key(t, "us", 0, sourceHash, true)
	c := dto.Collection{
		"bika00_10": {
			Metadata: dto.Metadata{Key: "ffx/battle/btl/bika00_10/bika00_10.bin", ID: "bika00_10"},
			Rows: []dto.TextRow{{
				Index:  0,
				Key:    us,
				Hash:   map[string]string{"us": sourceHash},
				Text:   map[string]string{"us": source, "sp": "¡Ufa!"},
				Source: source,
				Target: "Ufa!",
			}},
		},
	}
	raw, err := POFormatter{}.Marshal(c)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	out := string(raw)
	if !strings.Contains(out, "X-Format-Version: 4") {
		t.Fatalf("header sem X-Format-Version 4:\n%s", out)
	}
	if !strings.Contains(out, `"key":"`+us+`"`) {
		t.Fatalf("metadata sem o gtk1:\n%s", out)
	}
	back, err := POFormatter{}.Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	row := back["bika00_10"].Rows[0]
	if row.Key != us || row.Source != source || row.Target != "Ufa!" {
		t.Fatalf("round-trip: %+v", row)
	}
}

// PO v4 com chave que não é gtk1 é ERRO.
func TestV4RejectsMalformedKey(t *testing.T) {
	raw := []byte("msgid \"\"\n" +
		"msgstr \"\"\n" +
		"\"X-Format-Version: 4\\n\"\n" +
		"\"X-Source-Language: us\\n\"\n" +
		"\"X-Target-Language: br\\n\"\n" +
		"\n" +
		"#. import: {\"file\":\"ffx/a.bin\",\"name\":\"a\",\"index\":0,\"lang\":\"us\",\"hash\":\"$0000000000000000\",\"key\":\"0a75a91375b27d44#1\"}\n" +
		"msgctxt \"a|0\"\n" +
		"msgid \"Hello\"\n" +
		"msgstr \"Ola\"\n")
	if _, err := (POFormatter{}).Unmarshal(raw); err == nil || !strings.Contains(err.Error(), "gtk1") {
		t.Fatalf("esperava erro de gtk1, veio: %v", err)
	}
}

// WriteVersion=3 mantém o PO legado (SourceKey), sem exigir gtk1.
func TestV4WriteVersion3KeepsLegacy(t *testing.T) {
	legacy := "0a75a91375b27d44#1|bika00_10"
	c := sampleCollection()
	row := c["bika00_10"].Rows[0]
	row.Key = legacy
	entry := c["bika00_10"]
	entry.Rows = []dto.TextRow{row}
	c["bika00_10"] = entry

	opts := formatters.DefaultOptions()
	opts.WriteVersion = formatters.Version3
	raw, err := POFormatter{}.MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("marshal v3: %v", err)
	}
	if !strings.Contains(string(raw), "X-Format-Version: 3") ||
		!strings.Contains(string(raw), `"key":"`+legacy+`"`) {
		t.Fatalf("PO v3 inesperado:\n%s", raw)
	}
}
