// Package xlsx implementa o formato XLSX (Excel) para exportação/importação
// dos arquivos de localização. Usa github.com/xuri/excelize/v2.
//
// A gramática (headers, detecção v1/v2, projeção e parse) vive no pacote
// tabular, compartilhado com o CSV. Este arquivo é só o CODEC: células Excel ↔
// [][]string / []tabular.Row, mais estilos/larguras/proteção. As versões ficam
// em v1.go (antiga, só leitura) e v2.go (nova, a única gravada).
package xlsx

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"ffresources/internal/shared/artifact/tabular"

	"github.com/xuri/excelize/v2"
)

// extensionXLSX é a extensão produzida pelo formatter XLSX.
const extensionXLSX = ".xlsx"

// Mensagem da validação das colunas de metadata (A–F): aparece quando alguém
// digita em metadata com a planilha desprotegida.
const (
	metadataEditErrorTitle = "Edição não permitida"
	metadataEditErrorMsg   = "Não altere os valores desta coluna."
)

// xlsxWidthMax é o teto das colunas calculadas (texto que passa disso fica
// com a linha quebrada pelo WrapText da coluna text).
const xlsxWidthMax = 80

// xlsxWidthBase é a largura inicial (e mínima) de TODAS as colunas.
var xlsxWidthBase = 10

// xlsxWidths rastreia a largura (em CARACTERES — runes, não bytes) de cada
// coluna: todas começam em xlsxWidthBase e crescem até o maior texto observado,
// clampado no teto.
type xlsxWidths struct {
	current []int
	caps    []int
}

// newXlsxWidths semeia todas as colunas com xlsxWidthBase.
func newXlsxWidths(n int) *xlsxWidths {
	w := &xlsxWidths{
		current: make([]int, n),
		caps:    make([]int, n),
	}
	for i := range n {
		w.current[i] = xlsxWidthBase
		w.caps[i] = xlsxWidthMax
	}
	return w
}

// observe registra um texto: se é o maior da coluna (e respeita o teto), a
// largura da coluna sobe para ele.
func (w *xlsxWidths) observe(col int, text string) {
	if col < 0 || col >= len(w.current) {
		return
	}
	n := utf8.RuneCountInString(text)
	if n <= w.current[col] {
		return
	}
	if n > w.caps[col] {
		n = w.caps[col]
	}
	w.current[col] = n
}

// encode escreve o header e as linhas de dados na planilha, com estilos,
// larguras calculadas, autofilter, freeze e proteção da metadata.
func encode(headers []string, rows [][]string) ([]byte, error) {
	f := excelize.NewFile()
	sheet := "Sheet1"
	f.SetSheetName(f.GetSheetName(0), sheet)

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		return nil, err
	}

	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	widths := newXlsxWidths(len(headers))

	textStyle, err := f.NewStyle(&excelize.Style{
		Alignment:  &excelize.Alignment{WrapText: true, Vertical: "top"},
		Protection: &excelize.Protection{Locked: false},
	})
	if err != nil {
		return nil, err
	}
	editableStyle, err := f.NewStyle(&excelize.Style{
		Alignment:  &excelize.Alignment{Vertical: "top"},
		Protection: &excelize.Protection{Locked: false},
	})
	if err != nil {
		return nil, err
	}

	// As colunas mudam com a gramática (v1/v2/v3 têm 10/11 colunas; v4 só
	// key,text,divergent): o estilo é resolvido PELO NOME do header, nunca
	// por posição fixa.
	indexCol, textCol := -1, -1
	editable := map[int]bool{}
	for i, h := range headers {
		switch strings.TrimSpace(h) {
		case "index":
			indexCol = i
		case "text":
			textCol = i
			editable[i] = true
		case "divergent", "source", "target":
			editable[i] = true
		}
	}

	rowIdx := 2
	for _, rec := range rows {
		for i, v := range rec {
			cell, _ := excelize.CoordinatesToCellName(i+1, rowIdx)
			if i == indexCol {
				if n, aerr := strconv.Atoi(strings.TrimSpace(v)); aerr == nil {
					f.SetCellValue(sheet, cell, n)
					widths.observe(i, v)
					continue
				}
			}
			f.SetCellValue(sheet, cell, v)
			widths.observe(i, v)
		}
		rowIdx++
	}

	for i, w := range widths.current {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, float64(w))
	}

	if rowIdx > 2 {
		last := rowIdx - 1
		for i := range headers {
			col, _ := excelize.ColumnNumberToName(i + 1)
			from := col + "2"
			to := fmt.Sprintf("%s%d", col, last)
			switch {
			case i == textCol:
				// text: quebra de linha e edição liberada.
				f.SetCellStyle(sheet, from, to, textStyle)
			case editable[i]:
				// divergent/source/target: edição liberada.
				f.SetCellStyle(sheet, from, to, editableStyle)
			}
		}
		endCell, _ := excelize.CoordinatesToCellName(len(headers), last)
		f.AutoFilter(sheet, "A1:"+endCell, []excelize.AutoFilterOptions{})
		f.SetPanes(sheet, &excelize.Panes{
			Freeze:      true,
			YSplit:      1,
			TopLeftCell: "A2",
		})
	}

	// Metadata são as colunas ANTES do primeiro campo editável (o prefixo do
	// header): A–F na v1/v2/v3, só A na v4.
	firstEditable := len(headers)
	for i := range headers {
		if editable[i] {
			firstEditable = i
			break
		}
	}
	if err := protectMetadataColumns(f, sheet, firstEditable); err != nil {
		return nil, err
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// decode separa o header das linhas de dados da primeira aba, preservando a
// linha física de cada registro (header = 1).
func decode(data []byte) (header []string, rows []tabular.Row, err error) {
	f, err := excelize.OpenReader(strings.NewReader(string(data)))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open XLSX: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, nil, nil
	}
	sheet := sheets[0]
	raw, err := f.GetRows(sheet)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read rows: %w", err)
	}
	if len(raw) == 0 {
		return nil, nil, nil
	}
	header = raw[0]
	for i, rec := range raw[1:] {
		rows = append(rows, tabular.Row{Fields: rec, Line: i + 2})
	}
	return header, rows, nil
}

// protectMetadataColumns trava as lockedColumns primeiras colunas (metadata,
// header incluso) contra edição ERRADA — o alvo é o acidente, não a
// segurança: a planilha é protegida SEM senha. Célula travada é o PADRÃO do
// xlsx; só text/divergent/source/target saem dos marshallers com
// Protection{Locked: false}.
func protectMetadataColumns(f *excelize.File, sheet string, lockedColumns int) error {
	if err := f.ProtectSheet(sheet, &excelize.SheetProtectionOptions{
		SelectLockedCells:   true,
		SelectUnlockedCells: true,
		AutoFilter:          true,
		Sort:                true,
	}); err != nil {
		return err
	}

	endCol, _ := excelize.ColumnNumberToName(lockedColumns)
	dv := excelize.NewDataValidation(true)
	dv.Sqref = "A:" + endCol
	dv.Type = "custom"
	dv.Formula1 = "FALSE"
	dv.SetError(excelize.DataValidationErrorStyleStop, metadataEditErrorTitle, metadataEditErrorMsg)
	return f.AddDataValidation(sheet, dv)
}
