package xlsx

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"

	"github.com/xuri/excelize/v2"
)

func v2TargetCollection() dto.Collection {
	return dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "part1/txtres/ev001/txtres", ID: "ev001"},
			Rows: []dto.TextRow{{
				Index:  0,
				Text:   map[string]string{"us": "Hello", "sp": "Hola"},
				Source: "Hello",
				Target: "Ola",
			}},
		},
	}
}

func manualV2Workbook(t *testing.T, rows [][]string) []byte {
	t.Helper()
	f := excelize.NewFile()
	sheet := "Sheet1"
	f.SetSheetName(f.GetSheetName(0), sheet)
	for i, h := range tabular.HeaderV2 {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	for r, row := range rows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			f.SetCellValue(sheet, cell, v)
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	return buf.Bytes()
}

func TestV2RoundTripTargetLine(t *testing.T) {
	opts := formatters.DefaultOptions()
	opts.WriteVersion = formatters.Version2
	raw, err := NewXLSXFormatter().MarshalOptions(v2TargetCollection(), opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got, err := NewXLSXFormatter().Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	row := got["ev001"].Rows[0]
	if row.Text["us"] != "Hello" || row.Source != "Hello" {
		t.Fatalf("fonte: %+v", row)
	}
	if row.Target != "Ola" {
		t.Fatalf("target=%q", row.Target)
	}
	if _, ok := row.Text["br"]; ok {
		t.Fatalf("alvo não pode entrar em Text: %+v", row.Text)
	}
}

func TestV2RejectsDuplicateDeclarations(t *testing.T) {
	raw := manualV2Workbook(t, [][]string{
		{"part1/ev001", "ev001", "", "0", "us", "", "Hello", "false", "true", "false"},
		{"part1/ev001", "ev001", "", "0", "sp", "", "Hola", "false", "true", "false"},
		{"part1/ev001", "ev001", "", "0", "br", "", "Ola", "false", "false", "true"},
	})
	if _, err := NewXLSXFormatter().Unmarshal(raw); err == nil ||
		!strings.Contains(err.Error(), "source=true") {
		t.Fatalf("esperava erro de source=true duplicado, veio: %v", err)
	}
}

func TestV2StrictSourceMismatch(t *testing.T) {
	writeOpts := formatters.DefaultOptions()
	writeOpts.SourceLang = "jp"
	c := dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "part1/txtres/ev001/txtres", ID: "ev001"},
			Rows: []dto.TextRow{{
				Index: 0, Text: map[string]string{"jp": "Hello"}, Source: "Hello", Target: "Ola",
			}},
		},
	}
	raw, err := marshalV2(c, writeOpts)
	if err != nil {
		t.Fatalf("marshalV2: %v", err)
	}
	readOpts := formatters.DefaultOptions()
	readOpts.SourceLang = "us"
	readOpts.StrictSource = true
	if _, err := (XLSXFormatter{}).UnmarshalOptions(raw, readOpts); err == nil ||
		!strings.Contains(err.Error(), `source="jp"`) {
		t.Fatalf("esperava erro de StrictSource, veio: %v", err)
	}
	if _, err := (XLSXFormatter{}).UnmarshalOptions(raw, formatters.DefaultOptions()); err != nil {
		t.Fatalf("sem StrictSource deveria aceitar: %v", err)
	}
}

func TestV1RoundTripStillReads(t *testing.T) {
	opts := formatters.DefaultOptions()
	raw, err := marshalV1(v2TargetCollection(), opts)
	if err != nil {
		t.Fatalf("marshalV1: %v", err)
	}
	got, err := NewXLSXFormatter().Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal v1: %v", err)
	}
	row := got["ev001"].Rows[0]
	if row.Source != "Hello" || row.Target != "Ola" {
		t.Fatalf("v1 source/target: %+v", row)
	}
	if row.Text["us"] != "Hello" {
		t.Fatalf("v1 text: %+v", row.Text)
	}
}
