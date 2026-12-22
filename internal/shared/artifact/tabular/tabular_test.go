package tabular

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

func targetCollection(source, target string) dto.Collection {
	return dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "part1/txtres/ev001/txtres", ID: "ev001"},
			Rows: []dto.TextRow{{
				Index:  0,
				Text:   map[string]string{"us": "Hello", "sp": "Hola"},
				Source: source,
				Target: target,
			}},
		},
	}
}

func TestDetect(t *testing.T) {
	if v, err := Detect(HeaderV1); err != nil || v != V1 {
		t.Fatalf("v1: v=%v err=%v", v, err)
	}
	if v, err := Detect(HeaderV2); err != nil || v != V2 {
		t.Fatalf("v2: v=%v err=%v", v, err)
	}
	if v, err := Detect(append(append([]string{}, HeaderV2...), "extra")); err != nil || v != V2 {
		t.Fatalf("v2 com coluna extra: v=%v err=%v", v, err)
	}
	if v, err := Detect(HeaderV4); err != nil || v != V4 {
		t.Fatalf("v4: v=%v err=%v", v, err)
	}
	if v, err := Detect(HeaderV4[:2]); err != nil || v != V4 {
		t.Fatalf("v4 sem divergent: v=%v err=%v", v, err)
	}
	if v, err := Detect(append(append([]string{}, HeaderV4...), "extra")); err != nil || v != V4 {
		t.Fatalf("v4 com coluna extra: v=%v err=%v", v, err)
	}
	if _, err := Detect([]string{"key", "outra"}); err == nil {
		t.Fatal("key/outra não é v4 nem v1/v2/v3: deveria falhar")
	}
	if _, err := Detect([]string{"key"}); err == nil {
		t.Fatal("header curto deveria falhar")
	}
}

func TestBuildV2DeclaresOnceAndEmitsTargetLast(t *testing.T) {
	opts := formatters.DefaultOptions()
	rows := BuildV2(targetCollection("Hello", "Ola"), opts)
	if len(rows) != 3 {
		t.Fatalf("rows=%d, queria sp+us+br: %+v", len(rows), rows)
	}
	if rows[0][ColLang] != "sp" || rows[1][ColLang] != "us" || rows[2][ColLang] != "br" {
		t.Fatalf("ordem = %s,%s,%s", rows[0][ColLang], rows[1][ColLang], rows[2][ColLang])
	}
	if rows[1][ColV2Source] != "true" || rows[1][ColV2Target] != "false" {
		t.Fatalf("us deveria declarar source=true: %v", rows[1])
	}
	if rows[2][ColV2Target] != "true" || rows[2][ColV2Source] != "false" {
		t.Fatalf("br deveria declarar target=true: %v", rows[2])
	}
	if rows[2][ColText] != "Ola" {
		t.Fatalf("alvo = %q", rows[2][ColText])
	}
	if want := hash.Prefix(hash.Sum64Hex("Ola")); rows[2][ColHash] != want {
		t.Fatalf("hash do alvo = %q, queria %q", rows[2][ColHash], want)
	}
	// Apenas uma declaração de cada.
	src, trg := 0, 0
	for _, r := range rows {
		if r[ColV2Source] == "true" {
			src++
		}
		if r[ColV2Target] == "true" {
			trg++
		}
	}
	if src != 1 || trg != 1 {
		t.Fatalf("declarações source=%d target=%d", src, trg)
	}
}

func TestBuildV2EmitsSourceDeclarationForTargetOnlyRow(t *testing.T) {
	opts := formatters.DefaultOptions()
	c := dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "part1/txtres/ev001/txtres", ID: "ev001"},
			Rows:     []dto.TextRow{{Index: 0, Target: "Só tradução"}},
		},
	}
	raw := BuildV2(c, opts)
	rows := make([]Row, len(raw))
	for i, f := range raw {
		rows[i] = Row{Fields: f, Line: i + 2}
	}
	parsed, err := ParseV2(rows, opts)
	if err != nil {
		t.Fatalf("ParseV2: %v", err)
	}
	row := parsed["ev001"].Rows[0]
	if row.Target != "Só tradução" {
		t.Fatalf("target=%q", row.Target)
	}
	if row.Source != "" {
		t.Fatalf("fonte deveria ficar vazia: %+v", row)
	}
}

func TestParseV2MovesTargetOutOfText(t *testing.T) {
	opts := formatters.DefaultOptions()
	raw := BuildV2(targetCollection("Hello", "Ola"), opts)
	rows := make([]Row, len(raw))
	for i, f := range raw {
		rows[i] = Row{Fields: f, Line: i + 2}
	}
	c, err := ParseV2(rows, opts)
	if err != nil {
		t.Fatalf("ParseV2: %v", err)
	}
	row := c["ev001"].Rows[0]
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

func TestParseV2RejectsDuplicateDeclarations(t *testing.T) {
	opts := formatters.DefaultOptions()
	raw := BuildV2(targetCollection("Hello", "Ola"), opts)
	for i := range raw {
		if raw[i][ColLang] == "sp" {
			raw[i][ColV2Source] = "true"
		}
	}
	rows := make([]Row, len(raw))
	for i, f := range raw {
		rows[i] = Row{Fields: f, Line: i + 2}
	}
	if _, err := ParseV2(rows, opts); err == nil || !strings.Contains(err.Error(), "source=true") {
		t.Fatalf("esperava erro de source=true duplicado, veio: %v", err)
	}
}

func TestParseV2RejectsDuplicateLang(t *testing.T) {
	opts := formatters.DefaultOptions()
	raw := BuildV2(targetCollection("Hello", "Ola"), opts)
	for i := range raw {
		if raw[i][ColLang] == "sp" {
			raw[i][ColLang] = "us"
		}
	}
	rows := make([]Row, len(raw))
	for i, f := range raw {
		rows[i] = Row{Fields: f, Line: i + 2}
	}
	if _, err := ParseV2(rows, opts); err == nil || !strings.Contains(err.Error(), "repetido") {
		t.Fatalf("esperava erro de lang repetido, veio: %v", err)
	}
}

func TestParseV2StrictSource(t *testing.T) {
	writeOpts := formatters.DefaultOptions()
	writeOpts.SourceLang = "jp"
	raw := BuildV2(dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "part1/txtres/ev001/txtres", ID: "ev001"},
			Rows: []dto.TextRow{{
				Index: 0, Text: map[string]string{"jp": "Hello"}, Source: "Hello", Target: "Ola",
			}},
		},
	}, writeOpts)

	rows := make([]Row, len(raw))
	for i, f := range raw {
		rows[i] = Row{Fields: f, Line: i + 2}
	}
	readOpts := formatters.DefaultOptions()
	readOpts.SourceLang = "us"
	readOpts.StrictSource = true
	if _, err := ParseV2(rows, readOpts); err == nil || !strings.Contains(err.Error(), "source=\"jp\"") {
		t.Fatalf("esperava erro de StrictSource, veio: %v", err)
	}
	if _, err := ParseV2(rows, formatters.DefaultOptions()); err != nil {
		t.Fatalf("sem StrictSource deveria aceitar: %v", err)
	}
}
