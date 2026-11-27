// Package csv implementa o formato CSV (RFC 4180) para exportação/importação
// dos arquivos de localização. É um formato tabular amplamente suportado por
// planilhas (Excel, LibreOffice, Google Sheets).
//
// A gramática (headers, detecção v1/v2, projeção e parse) vive no pacote
// tabular, compartilhado com o XLSX. Este arquivo é só o CODEC: texto CSV ↔
// [][]string / []tabular.Row. As versões ficam em v1.go (antiga, só leitura) e
// v2.go (nova, a única gravada).
package csv

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"

	"ffresources/internal/shared/artifact/tabular"
)

// extensionCSV é a extensão produzida pelo formatter CSV.
const extensionCSV = ".csv"

// ExtensionCSV retorna a extensão produzida pelo formatter CSV.
func ExtensionCSV() string {
	return extensionCSV
}

// encode escreve o header e as linhas de dados no CSV (LF, RFC 4180).
func encode(headers []string, rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Comma = ','
	writer.UseCRLF = false // LF padrão; planilhas leem ambos

	if err := writer.Write(headers); err != nil {
		return nil, err
	}
	for _, record := range rows {
		if err := writer.Write(record); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// decode separa o header das linhas de dados, preservando a linha física de
// cada registro para o diagnóstico do import.
func decode(data []byte) (header []string, rows []tabular.Row, err error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = ','
	reader.LazyQuotes = true // mais tolerante
	reader.TrimLeadingSpace = true

	var records [][]string
	var lines []int
	for {
		rec, rerr := reader.Read()
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return nil, nil, fmt.Errorf("failed to parse CSV: %w", rerr)
		}
		records = append(records, rec)
		line := 0
		if len(rec) > 0 {
			line, _ = reader.FieldPos(0)
		}
		lines = append(lines, line)
	}
	if len(records) == 0 {
		return nil, nil, nil
	}
	header = records[0]
	for i, rec := range records[1:] {
		rows = append(rows, tabular.Row{Fields: rec, Line: lines[i+1]})
	}
	return header, rows, nil
}
