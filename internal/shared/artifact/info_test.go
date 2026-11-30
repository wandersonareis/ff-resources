package formatters_test

import (
	"testing"

	formatters "ffresources/internal/shared/artifact"
	_ "ffresources/internal/shared/artifact/csv"
	_ "ffresources/internal/shared/artifact/json"
	_ "ffresources/internal/shared/artifact/po"
	_ "ffresources/internal/shared/artifact/strings"
	_ "ffresources/internal/shared/artifact/xlsx"
	"ffresources/internal/shared/dto"
)

func infoCollection() dto.Collection {
	return dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "ffx/ev001", ID: "ev001"},
			Rows: []dto.TextRow{{
				Index:  0,
				Text:   map[string]string{"us": "Hello"},
				Source: "Hello",
				Target: "Ola",
			}},
		},
	}
}

func TestUnmarshalInfoV2Formats(t *testing.T) {
	opts := formatters.DefaultOptions()
	for _, name := range []string{"json", "strings", "csv", "xlsx", "po"} {
		t.Run(name, func(t *testing.T) {
			f, ok := formatters.Get(name)
			if !ok {
				t.Fatalf("formatter %s não registrado", name)
			}
			om, ok := f.(formatters.OptionsMarshaler)
			if !ok {
				t.Fatalf("formatter %s não suporta MarshalOptions", name)
			}
			raw, err := om.MarshalOptions(infoCollection(), opts)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			c, info, err := formatters.UnmarshalInfo(f, raw, opts)
			if err != nil {
				t.Fatalf("unmarshal info: %v", err)
			}
			if len(c) != 1 {
				t.Fatalf("collection = %+v", c)
			}
			if !info.Declared || info.SourceLang != "us" || info.TargetLang != "br" {
				t.Fatalf("info = %+v", info)
			}
		})
	}
}

func TestUnmarshalInfoLegacyJSON(t *testing.T) {
	f, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	raw := []byte(`{"ev001":{"metadata":{"key":"ffx/ev001","id":"ev001"},"rows":[{"index":0,"text":{"us":"Hello"},"source":"Hello","target":"Ola"}]}}`)
	c, info, err := formatters.UnmarshalInfo(f, raw, formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("unmarshal info: %v", err)
	}
	if len(c) != 1 {
		t.Fatalf("collection = %+v", c)
	}
	if info.Declared || info.SourceLang != "" || info.TargetLang != "" {
		t.Fatalf("info legacy = %+v", info)
	}
}
