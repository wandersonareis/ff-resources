package json

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

func v2Collection() dto.Collection {
	return dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "ffx/ev001", ID: "ev001"},
			Rows: []dto.TextRow{{
				Index:  0,
				Text:   map[string]string{"us": "Hello", "sp": "Hola"},
				Source: "Hello",
				Target: "Ola",
			}},
		},
	}
}

func TestV2WritesMetadataAndTargetInText(t *testing.T) {
	raw, err := MarshalV2(v2Collection(), formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	out := string(raw)
	for _, want := range []string{
		`"format_version": 2`,
		`"source_lang": "us"`,
		`"target_lang": "br"`,
		`"br": "Ola"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("faltou %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, `"source":`) || strings.Contains(out, `"target":`) {
		t.Fatalf("v2 não pode ter source/target de conteúdo:\n%s", out)
	}

	back, err := JSONFormatter{}.Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	row := back["ev001"].Rows[0]
	if row.Text["us"] != "Hello" || row.Source != "Hello" {
		t.Fatalf("fonte: %+v", row)
	}
	if row.Target != "Ola" {
		t.Fatalf("target=%q", row.Target)
	}
	if _, ok := row.Text["br"]; ok {
		t.Fatalf("alvo não pode entrar em Text: %+v", row.Text)
	}
	if row.Text["sp"] != "Hola" {
		t.Fatalf("referência sp perdida: %+v", row.Text)
	}
}

func TestV1SourceTargetContentStillReads(t *testing.T) {
	raw := []byte(`{"ev001":{"metadata":{"key":"ffx/ev001","id":"ev001"},"rows":[{"index":0,"text":{"us":"Hello"},"source":"Hello","target":"Ola"}]}}`)
	c, err := JSONFormatter{}.Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal v1: %v", err)
	}
	row := c["ev001"].Rows[0]
	if row.Source != "Hello" || row.Target != "Ola" {
		t.Fatalf("v1 source/target: %+v", row)
	}
}

func TestV2StrictSourceMismatch(t *testing.T) {
	opts := formatters.DefaultOptions()
	raw, err := MarshalV2(v2Collection(), opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	read := opts
	read.SourceLang = "jp"
	read.StrictSource = true
	if _, err := (JSONFormatter{}).UnmarshalOptions(raw, read); err == nil {
		t.Fatal("StrictSource deveria rejeitar source declarado us")
	}
	if _, err := (JSONFormatter{}).UnmarshalOptions(raw, opts); err != nil {
		t.Fatalf("sem StrictSource deveria aceitar: %v", err)
	}
}

func TestV2FutureVersionRejected(t *testing.T) {
	raw := []byte(`{"ev001":{"metadata":{"key":"ffx/ev001","id":"ev001","format_version":4,"source_lang":"us","target_lang":"br"},"rows":[]}}`)
	if _, err := (JSONFormatter{}).Unmarshal(raw); err == nil || !strings.Contains(err.Error(), "não suportada") {
		t.Fatalf("esperava erro de versão, veio: %v", err)
	}
}

func TestV2MixedEntriesRejected(t *testing.T) {
	raw := []byte(`{"a":{"metadata":{"key":"ffx/a","id":"a","format_version":2,"source_lang":"us","target_lang":"br"},"rows":[]},"b":{"metadata":{"key":"ffx/b","id":"b"},"rows":[]}}`)
	if _, err := (JSONFormatter{}).Unmarshal(raw); err == nil || !strings.Contains(err.Error(), "misturadas") {
		t.Fatalf("esperava erro de mistura v1/v2, veio: %v", err)
	}
}

func TestV2TargetFollowsSourceFilter(t *testing.T) {
	opts := formatters.DefaultOptions()
	opts.Languages = []string{"sp"}
	raw, err := MarshalV2(v2Collection(), opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	out := string(raw)
	if strings.Contains(out, "Ola") {
		t.Fatalf("alvo não pode sair sem o fonte:\n%s", out)
	}
	if !strings.Contains(out, `"sp"`) {
		t.Fatalf("referência sp deveria sair:\n%s", out)
	}
}
