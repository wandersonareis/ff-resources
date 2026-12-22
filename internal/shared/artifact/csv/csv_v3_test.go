package csv

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
)

func v3KeyCollection() dto.Collection {
	return dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "ffx/events/ev001/ev001.bin", ID: "ev001"},
			Rows: []dto.TextRow{{
				Index:  0,
				Key:    "0a75a91375b27d44#1|ev001",
				Text:   map[string]string{"us": "Hello", "sp": "Hola"},
				Source: "Hello",
				Target: "Ola",
			}},
		},
	}
}

// A v3 grava a chave estável da row na ÚLTIMA coluna (row_key) e a releitura
// devolve o mesmo Key: é a identidade portátil entre plataformas.
func TestV3WritesAndReadsRowKey(t *testing.T) {
	opts := formatters.DefaultOptions()
	opts.WriteVersion = formatters.Version3
	raw, err := NewCSVFormatter().MarshalOptions(v3KeyCollection(), opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if lines[0] != strings.Join(tabular.HeaderV3, ",") {
		t.Fatalf("header = %q", lines[0])
	}
	fields := strings.Split(lines[1], ",")
	if len(fields) != tabular.ColCountV3 {
		t.Fatalf("colunas = %d, queria %d", len(fields), tabular.ColCountV3)
	}
	if got := fields[tabular.ColRowKey]; got != "0a75a91375b27d44#1|ev001" {
		t.Fatalf("row_key = %q", got)
	}
	// Uma declaração por linha (source na do us, target na do br).
	var sourceDecl, targetDecl string
	for _, line := range lines[1:] {
		f := strings.Split(line, ",")
		switch f[tabular.ColLang] {
		case "us":
			sourceDecl = f[tabular.ColV2Source]
		case "br":
			targetDecl = f[tabular.ColV2Target]
		}
	}
	if sourceDecl != "true" || targetDecl != "true" {
		t.Fatalf("declarações source/target = %q/%q", sourceDecl, targetDecl)
	}

	back, err := NewCSVFormatter().Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	row := back["ev001"].Rows[0]
	if row.Key != "0a75a91375b27d44#1|ev001" {
		t.Fatalf("Key perdida no round-trip: %q", row.Key)
	}
	if row.Source != "Hello" || row.Target != "Ola" {
		t.Fatalf("par source/target: %+v", row)
	}
}

// Arquivo v2 (sem row_key) continua legível: a chave fica vazia e o
// casamento do import cai no posicional.
func TestV3ReadsV2WithoutRowKey(t *testing.T) {
	raw := strings.Join([]string{
		strings.Join(tabular.HeaderV2, ","),
		"ffx/events/ev001/ev001.bin,ev001,,0,us,,Hello,false,true,false",
		"ffx/events/ev001/ev001.bin,ev001,,0,br,,Ola,false,false,true",
	}, "\n")
	back, err := NewCSVFormatter().Unmarshal([]byte(raw))
	if err != nil {
		t.Fatalf("unmarshal v2: %v", err)
	}
	row := back["ev001"].Rows[0]
	if row.Key != "" {
		t.Fatalf("v2 não tem chave: %q", row.Key)
	}
	if row.Target != "Ola" || row.Source != "Hello" {
		t.Fatalf("row: %+v", row)
	}
}

// Arquivo v1 (source/target como TEXTO na linha do idioma fonte) continua
// legível: o par vira Source/Target e a chave fica vazia.
func TestV3ReadsV1Header(t *testing.T) {
	raw := strings.Join([]string{
		strings.Join(tabular.HeaderV1, ","),
		"ffx/events/ev001/ev001.bin,ev001,,0,us,,Hello,Hello,Ola,false",
	}, "\n")
	back, err := NewCSVFormatter().Unmarshal([]byte(raw))
	if err != nil {
		t.Fatalf("unmarshal v1: %v", err)
	}
	row := back["ev001"].Rows[0]
	if row.Key != "" {
		t.Fatalf("v1 não tem chave: %q", row.Key)
	}
	if row.Source != "Hello" || row.Target != "Ola" {
		t.Fatalf("par v1: %+v", row)
	}
}

// A gramática é escolhida pelo HEADER, nunca pelo valor das células: um
// texto "true" na coluna source do v1 não faz o arquivo virar v2.
func TestDetectGrammarFromHeaderNotValues(t *testing.T) {
	for _, tc := range []struct {
		header []string
		want   tabular.Version
	}{
		{tabular.HeaderV1, tabular.V1},
		{tabular.HeaderV2, tabular.V2},
		{tabular.HeaderV3, tabular.V3},
	} {
		got, err := tabular.Detect(append([]string{}, tc.header...))
		if err != nil {
			t.Fatalf("detect %v: %v", tc.want, err)
		}
		if got != tc.want {
			t.Fatalf("detect = %v, queria %v", got, tc.want)
		}
	}
}
