package json_test

import (
	encodingjson "encoding/json"
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

// v4Key monta uma chave gtk1 do fixture (path com "/", raw opcional e par
// src=us/dst=br opcional).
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

func v4Collection(t *testing.T) (dto.Collection, string, string) {
	t.Helper()
	sourceHash := hash.Sum64Hex("Hello")
	jpHash := hash.Sum64Hex("こんにちは")
	us := v4Key(t, "us", 0, sourceHash, "", true)
	jp := v4Key(t, "jp", 1, jpHash, "desc", false)
	return dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/ev001/ev001.bin", ID: "ev001"},
			Rows: []dto.TextRow{
				{
					Index:  0,
					Key:    us,
					Hash:   map[string]string{"us": sourceHash},
					Text:   map[string]string{"us": "Hello", "jp": "こんにちは"},
					Source: "Hello",
					Target: "Olá",
				},
				{Index: 1, Key: jp, Hash: map[string]string{"jp": jpHash}, Text: map[string]string{"jp": "こんにちは"}},
			},
		},
	}, us, jp
}

// A escrita padrão é v4: shape v3 com format_version 4 e a key da row em gtk1.
func TestV4WritesGTK1AndRoundTrips(t *testing.T) {
	c, us, jp := v4Collection(t)
	opts := formatters.DefaultOptions()
	raw, err := json.JSONFormatter{}.MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	out := string(raw)
	for _, want := range []string{
		`"format_version": 4`,
		`"key": "` + us + `"`,
		`"source": "Hello"`,
		`"target": "Olá"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("faltou %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, `"key": "`+jp+`"`) {
		t.Fatalf("row sem source não pode ser exportada:\n%s", out)
	}

	back, err := json.JSONFormatter{}.UnmarshalOptions(raw, opts)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	rows := back["ev001"].Rows
	if len(rows) != 1 {
		t.Fatalf("rows = %d, queria só a row com source", len(rows))
	}
	if rows[0].Key != us || rows[0].Source != "Hello" || rows[0].Target != "Olá" {
		t.Fatalf("row 0: %+v", rows[0])
	}
	if rows[0].Text["jp"] != "こんにちは" {
		t.Fatalf("row 0 referência: %+v", rows[0].Text)
	}
}

// A metadata sem row_count no DTO sai com a contagem real das rows.
func TestV4StampsRowCount(t *testing.T) {
	c, _, _ := v4Collection(t)
	raw, err := json.JSONFormatter{}.MarshalOptions(c, formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var probe map[string]struct {
		Metadata struct {
			RowCount int `json:"row_count"`
		} `json:"metadata"`
	}
	if err := encodingjson.Unmarshal(raw, &probe); err != nil {
		t.Fatalf("probe: %v", err)
	}
	for id, e := range probe {
		if e.Metadata.RowCount != 1 {
			t.Fatalf("%s: row_count=%d, queria 1 (row sem source não conta)", id, e.Metadata.RowCount)
		}
	}
}

// v4 com key que não é gtk1 é ERRO.
func TestV4RejectsMalformedKey(t *testing.T) {
	raw := []byte(`{"ev001":{"metadata":{"key":"ffx/ev001","id":"ev001","format_version":4,"source_lang":"us","target_lang":"br"},"rows":[{"index":0,"key":"0a75a91375b27d44#1","source":"Hello"}]}}`)
	if _, err := (json.JSONFormatter{}).Unmarshal(raw); err == nil || !strings.Contains(err.Error(), "gtk1") {
		t.Fatalf("esperava erro de gtk1, veio: %v", err)
	}
}

// A v3 continua lida com a SourceKey intacta: nada de reinterpretar legado
// como gtk1.
func TestV4DoesNotReinterpretLegacyKey(t *testing.T) {
	legacy := "0a75a91375b27d44#1|ev001"
	raw := []byte(`{"ev001":{"metadata":{"key":"ffx/ev001","id":"ev001","format_version":3,"source_lang":"us","target_lang":"br"},"rows":[{"index":0,"key":"` + legacy + `","source":"Hello"}]}}`)
	c, err := json.JSONFormatter{}.Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal v3: %v", err)
	}
	if got := c["ev001"].Rows[0].Key; got != legacy {
		t.Fatalf("chave legada mudou: %q != %q", got, legacy)
	}
}
