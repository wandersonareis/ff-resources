package xlsx

import (
	"bytes"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"

	"github.com/xuri/excelize/v2"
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

// O header gravado é o v3 (row_key no fim) e a célula carrega a chave da row;
// a releitura devolve o mesmo Key.
func TestV3WritesAndReadsRowKey(t *testing.T) {
	opts := formatters.DefaultOptions()
	opts.WriteVersion = formatters.Version3
	raw, err := NewXLSXFormatter().MarshalOptions(v3KeyCollection(), opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer book.Close()
	rows, err := book.GetRows(book.GetSheetName(0))
	if err != nil {
		t.Fatalf("rows: %v", err)
	}
	if len(rows) < 2 {
		t.Fatalf("linhas = %d", len(rows))
	}
	if len(rows[0]) != tabular.ColCountV3 {
		t.Fatalf("header com %d colunas, queria %d: %v", len(rows[0]), tabular.ColCountV3, rows[0])
	}
	for i, want := range tabular.HeaderV3 {
		if rows[0][i] != want {
			t.Fatalf("header[%d] = %q, queria %q", i, rows[0][i], want)
		}
	}
	if got := rows[1][tabular.ColRowKey]; got != "0a75a91375b27d44#1|ev001" {
		t.Fatalf("row_key = %q", got)
	}

	back, err := NewXLSXFormatter().Unmarshal(raw)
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

// Planilha v2 (header sem row_key) continua legível: chave vazia, casamento
// posicional no import.
func TestV3ReadsV2WithoutRowKey(t *testing.T) {
	raw := manualV2Workbook(t, [][]string{
		{"ffx/events/ev001/ev001.bin", "ev001", "", "0", "us", "", "Hello", "false", "true", "false"},
		{"ffx/events/ev001/ev001.bin", "ev001", "", "0", "br", "", "Ola", "false", "false", "true"},
	})
	back, err := NewXLSXFormatter().Unmarshal(raw)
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

// Planilha v1 (source/target de TEXTO na linha do idioma fonte) continua
// legível.
func TestV3ReadsV1Header(t *testing.T) {
	raw := manualWorkbookWithHeader(t, tabular.HeaderV1, []string{
		"ffx/events/ev001/ev001.bin", "ev001", "", "0", "us", "", "Hello", "Hello", "Ola", "false",
	})
	back, err := NewXLSXFormatter().Unmarshal(raw)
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

// manualWorkbookWithHeader monta uma planilha com o header indicado e UMA
// linha de dados (o formato é escolhido pelo header).
func manualWorkbookWithHeader(t *testing.T, header, row []string) []byte {
	t.Helper()
	f := excelize.NewFile()
	sheet := "Sheet1"
	f.SetSheetName(f.GetSheetName(0), sheet)
	for i, h := range header {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	for c, v := range row {
		cell, _ := excelize.CoordinatesToCellName(c+1, 2)
		f.SetCellValue(sheet, cell, v)
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	return buf.Bytes()
}
