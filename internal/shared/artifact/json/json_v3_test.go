package json_test

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

func v3Collection() dto.Collection {
	return dto.Collection{
		"dome0100": {
			Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/do/dome0100/dome0100.bin", ID: "dome0100"},
			Rows: []dto.TextRow{
				{Index: 2, Key: hash.Sum64Hex("Are the Trials ahead?") + "#0", Source: "Are the Trials ahead?", Target: "O Teste está à frente?"},
				{Index: 3, Key: hash.Sum64Hex("Sensor") + "#0|desc", Name: "desc", Source: "Sensor", Target: "Sensor (PT)", Character: "Tidus", Kind: "weapon"},
			},
		},
	}
}

func TestV3WritesKeySourceTarget(t *testing.T) {
	opts := formatters.Options{SourceLang: "us", TargetLang: "br", Platform: "steam", WriteVersion: formatters.Version3}
	raw, err := json.JSONFormatter{}.MarshalOptions(v3Collection(), opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	out := string(raw)
	for _, want := range []string{
		`"format_version": 3`,
		`"source_lang": "us"`,
		`"target_lang": "br"`,
		`"platform": "steam"`,
		`"key": "`,
		`"source": "Are the Trials ahead?"`,
		`"target": "O Teste está à frente?"`,
		`"name": "desc"`,
		`"character": "Tidus"`,
		`"kind": "weapon"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("faltou %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, `"text":`) || strings.Contains(out, `"hash":`) {
		t.Fatalf("v3 não carrega text/hash:\n%s", out)
	}

	back, err := json.JSONFormatter{}.UnmarshalOptions(raw, opts)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	rows := back["dome0100"].Rows
	if len(rows) != 2 {
		t.Fatalf("rows = %d", len(rows))
	}
	if rows[0].Key == "" || rows[0].Source != "Are the Trials ahead?" || rows[0].Target != "O Teste está à frente?" {
		t.Fatalf("row 0: %+v", rows[0])
	}
	if got := rows[0].Text["us"]; got != "Are the Trials ahead?" {
		t.Fatalf("Text[us] = %q", got)
	}
	if got := rows[0].Hash["us"]; got != hash.Sum64Hex("Are the Trials ahead?") {
		t.Fatalf("Hash[us] = %q", got)
	}
	if rows[1].Name != "desc" || rows[1].Character != "Tidus" || rows[1].Kind != "weapon" {
		t.Fatalf("row 1 contexto: %+v", rows[1])
	}
}

func TestV3PairIsAlwaysWritten(t *testing.T) {
	opts := formatters.Options{SourceLang: "us", TargetLang: "br", Languages: []string{"sp"}}
	raw, err := json.JSONFormatter{}.MarshalOptions(v3Collection(), opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	out := string(raw)
	if !strings.Contains(out, `"source": "Are the Trials ahead?"`) || !strings.Contains(out, `"target": "O Teste está à frente?"`) {
		t.Fatalf("v3 sempre escreve o par source/target:\n%s", out)
	}
	if strings.Contains(out, `"sp"`) {
		t.Fatalf("v3 não carrega idiomas de referência:\n%s", out)
	}
}

func TestV3StrictSource(t *testing.T) {
	opts := formatters.Options{SourceLang: "us", TargetLang: "br", Platform: "ps3"}
	raw, err := json.JSONFormatter{}.MarshalOptions(v3Collection(), opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	read := opts
	read.SourceLang = "jp"
	read.StrictSource = true
	if _, err := (json.JSONFormatter{}).UnmarshalOptions(raw, read); err == nil {
		t.Fatal("StrictSource deveria rejeitar source us")
	}
	read.StrictSource = false
	if _, err := (json.JSONFormatter{}).UnmarshalOptions(raw, read); err != nil {
		t.Fatalf("sem StrictSource deveria aceitar: %v", err)
	}
}

func TestV3ReadsV1AndV2(t *testing.T) {
	v1 := []byte(`{"ev001":{"metadata":{"key":"ffx/ev001","id":"ev001"},"rows":[{"index":0,"text":{"us":"Hello"},"source":"Hello","target":"Ola"}]}}`)
	c, err := json.JSONFormatter{}.Unmarshal(v1)
	if err != nil {
		t.Fatalf("v1: %v", err)
	}
	if c["ev001"].Rows[0].Target != "Ola" {
		t.Fatalf("v1 target: %+v", c["ev001"].Rows[0])
	}

	v2 := []byte(`{"ev001":{"metadata":{"key":"ffx/ev001","id":"ev001","format_version":2,"source_lang":"us","target_lang":"br"},"rows":[{"index":0,"text":{"us":"Hello","br":"Ola"}}]}}`)
	c, err = json.JSONFormatter{}.Unmarshal(v2)
	if err != nil {
		t.Fatalf("v2: %v", err)
	}
	if c["ev001"].Rows[0].Target != "Ola" {
		t.Fatalf("v2 target: %+v", c["ev001"].Rows[0])
	}
}

func TestV3FutureVersionRejected(t *testing.T) {
	raw := []byte(`{"ev001":{"metadata":{"key":"ffx/ev001","id":"ev001","format_version":5,"source_lang":"us","target_lang":"br"},"rows":[]}}`)
	if _, err := (json.JSONFormatter{}).Unmarshal(raw); err == nil || !strings.Contains(err.Error(), "não suportada") {
		t.Fatalf("esperava erro de versão, veio: %v", err)
	}
}

func TestV3MixedWithV2Rejected(t *testing.T) {
	raw := []byte(`{"a":{"metadata":{"key":"ffx/a","id":"a","format_version":2,"source_lang":"us","target_lang":"br"},"rows":[]},"b":{"metadata":{"key":"ffx/b","id":"b","format_version":3,"source_lang":"us","target_lang":"br"},"rows":[]}}`)
	if _, err := (json.JSONFormatter{}).Unmarshal(raw); err == nil || !strings.Contains(err.Error(), "misturadas") {
		t.Fatalf("esperava erro de mistura v2/v3, veio: %v", err)
	}
}
