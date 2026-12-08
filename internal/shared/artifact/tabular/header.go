// Package tabular centraliza a gramática tabular compartilhada por CSV e XLSX
// (v1 e v2): headers, detecção de versão, projeção de registros e parse para o
// DTO. Os codecs de cada formato só cuidam do transporte (texto CSV ou células
// XLSX); nenhum deles repete a gramática.
package tabular

import (
	"fmt"
	"strings"
)

// Version identifica a gramática do artefato tabular.
type Version int

const (
	// V1 é a gramática antiga: source/target são colunas de TEXTO na linha do
	// idioma fonte.
	V1 Version = 1
	// V2 é a gramática nova: source/target são BOOLEANOS que declaram os
	// idiomas; a tradução é uma linha própria do idioma alvo.
	V2 Version = 2
	// V3 é a v2 + a coluna `row_key` no fim (chave estável do texto-fonte,
	// hash do `us` + ocorrência). O app grava v3; v1/v2 continuam legíveis.
	V3 Version = 3
)

// HeaderV1 é o header da gramática antiga (source/target de texto no meio).
var HeaderV1 = []string{
	"key", "id", "name", "index", "lang", "hash", "text", "source", "target", "divergent",
}

// HeaderV2 é o header da gramática nova (source/target booleanos no fim).
var HeaderV2 = []string{
	"key", "id", "name", "index", "lang", "hash", "text", "divergent", "source", "target",
}

// HeaderV3 é a v2 + a chave da row no FIM (colunas extras já eram toleradas
// pelo leitor v2; a coluna nova é o único acréscimo).
var HeaderV3 = []string{
	"key", "id", "name", "index", "lang", "hash", "text", "divergent", "source", "target", "row_key",
}

// Índices comuns às duas versões.
const (
	ColKey   = 0
	ColID    = 1
	ColName  = 2
	ColIndex = 3
	ColLang  = 4
	ColHash  = 5
	ColText  = 6

	// V1
	ColV1Source    = 7
	ColV1Target    = 8
	ColV1Divergent = 9

	// V2
	ColV2Divergent = 7
	ColV2Source    = 8
	ColV2Target    = 9

	// ColCount é o número de colunas da gramática v1/v2.
	ColCount = 10
	// ColRowKey é a coluna extra da v3 (row_key no fim).
	ColRowKey = 10
	// ColCountV3 é o número de colunas da v3.
	ColCountV3 = 11
)

// Header devolve o header da versão.
func Header(v Version) []string {
	switch v {
	case V3:
		return HeaderV3
	case V2:
		return HeaderV2
	default:
		return HeaderV1
	}
}

// Detect escolhe a gramática pelo header (nomes E ordem), nunca pelo valor das
// células: source/target são texto no v1 e boolean no v2, então o valor é
// ambíguo (um texto legítimo "true"/"false" no v1 seria lido como v2). Colunas
// extras depois das 10 conhecidas são toleradas: um leitor v2 lê um arquivo v3
// ignorando a coluna row_key.
func Detect(header []string) (Version, error) {
	if len(header) < ColCount {
		return 0, fmt.Errorf("invalid header: expected at least %d columns, got %d", ColCount, len(header))
	}
	if len(header) >= ColCountV3 && headerMatches(header, HeaderV3) {
		return V3, nil
	}
	if headerMatches(header, HeaderV2) {
		return V2, nil
	}
	if headerMatches(header, HeaderV1) {
		return V1, nil
	}
	return 0, fmt.Errorf("invalid header: expected the v1, v2 or v3 columns")
}

func headerMatches(got, want []string) bool {
	for i := 0; i < len(want); i++ {
		if strings.TrimSpace(got[i]) != want[i] {
			return false
		}
	}
	return true
}
