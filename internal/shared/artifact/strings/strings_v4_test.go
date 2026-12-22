package strings_test

import (
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	ffxmetadata "ffresources/internal/families/ffx/profile/metadata"
	formatters "ffresources/internal/shared/artifact"
	fmtstrings "ffresources/internal/shared/artifact/strings"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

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

// O .strings v4 mantém a gramática v3 com version=4 e k=<gtk1> em TODA linha;
// a leitura devolve a chave do par (source) e a da referência sem par.
func TestV4WritesGTK1AndRoundTrips(t *testing.T) {
	sourceHash := hash.Sum64Hex("Hello")
	jpHash := hash.Sum64Hex("こんにちは")
	us := v4Key(t, "us", 0, sourceHash, "", true)
	jp := v4Key(t, "jp", 1, jpHash, "name", false)
	c := dto.Collection{
		"ev001": {
			Metadata: ffxmetadata.NewEventMetadata("ev001", common.GameVersionFFX).WithRowCount(2),
			Rows: []dto.TextRow{
				{
					Index:  0,
					Key:    us,
					Hash:   map[string]string{"us": sourceHash, "jp": jpHash},
					Text:   map[string]string{"us": "Hello", "jp": "こんにちは"},
					Source: "Hello",
					Target: "Olá",
				},
				{Index: 1, Key: jp, Hash: map[string]string{"jp": jpHash}, Text: map[string]string{"jp": "こんにちは"}},
			},
		},
	}
	raw, err := fmtstrings.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	out := string(raw)
	if !strings.Contains(out, "version=4 source=us target=br") {
		t.Fatalf("header v4 ausente:\n%s", out)
	}
	if !strings.Contains(out, ":k="+us+":0:us║") || !strings.Contains(out, ":k="+us+":0:br║") {
		t.Fatalf("k= do par deveria repetir na linha do fonte e do alvo:\n%s", out)
	}
	if !strings.Contains(out, ":k="+jp+":1:jp║") {
		t.Fatalf("k= da referência sem par:\n%s", out)
	}

	back, err := fmtstrings.Unmarshal(raw)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	rows := back["ev001"].Rows
	if rows[0].Key != us || rows[0].Source != "Hello" || rows[0].Target != "Olá" {
		t.Fatalf("row 0: %+v", rows[0])
	}
	if rows[0].Text["jp"] != "こんにちは" {
		t.Fatalf("row 0 referência: %+v", rows[0].Text)
	}
	if rows[1].Key != jp {
		t.Fatalf("row 1: %+v", rows[1])
	}
}

// v4 malformada: header version=4 sem k= na linha, ou k= que não é gtk1.
func TestV4RejectsMalformedLines(t *testing.T) {
	for _, line := range []string{
		"ev001:0:us║$" + hash.Sum64Hex("Hi") + " = Hi",
		"ev001:k=0a75a91375b27d44#1:0:us║$" + hash.Sum64Hex("Hi") + " = Hi",
	} {
		raw := "/*key=ffx/events/ev001/ev001.bin row_count=1 version=4 source=us target=br*/\n" + line + "\n"
		if _, err := fmtstrings.Unmarshal([]byte(raw)); err == nil {
			t.Fatalf("esperava erro de v4 para %q", line)
		}
	}
}

// WriteVersion=3 mantém a gramática v3 (k= só no modo posicional).
func TestV4WriteVersion3KeepsLegacy(t *testing.T) {
	legacy := "0a75a91375b27d44#1|azit0000"
	c := dto.Collection{
		"azit0000": {
			Metadata: ffxmetadata.NewEventMetadata("azit0000", common.GameVersionFFX).WithRowCount(1),
			Rows: []dto.TextRow{{
				Index: 0,
				Key:   legacy,
				Hash:  map[string]string{"us": "Hello"},
				Text:  map[string]string{"us": "Hello"},
			}},
		},
	}
	opts := formatters.DefaultOptions()
	opts.WriteVersion = formatters.Version3
	raw, err := fmtstrings.MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("MarshalOptions v3: %v", err)
	}
	out := string(raw)
	if !strings.Contains(out, "version=3 source=us target=br") || !strings.Contains(out, ":k="+legacy+":") {
		t.Fatalf("v3 inesperada:\n%s", out)
	}
}
