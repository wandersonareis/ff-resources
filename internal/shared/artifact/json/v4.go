package json

// v4 é o formato portátil ATUAL: o mesmo shape da v3 (metadata + row com
// key/name/index/source/target/text/character/kind), com `format_version: 4` e
// a `key` da row carregando a chave genérica de texto gtk1
// (internal/shared/textkey) em vez da SourceKey legada.
//
// O par source/target continua no arquivo para humanos/editores; o gtk1 já
// carrega o par (src/dst) na própria chave. A leitura da v3 e anteriores não
// muda: só a v4 é validada como gtk1.

import (
	"fmt"
	"strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// marshalV4 grava a gramática atual (v4): identidade gtk1 na `key` da row e
// row_count conferido com as rows lógicas (a metadata do DTO pode vir sem a
// contagem; o artefato nunca sai inconsistente).
func marshalV4(c dto.Collection, opts formatters.Options) ([]byte, error) {
	normalized := make(dto.Collection, len(c))
	for id, entry := range c {
		entry.Metadata = entry.Metadata.WithRowCount(len(entry.Rows))
		normalized[id] = entry
	}
	return marshalPortable(normalized, opts, formatVersion, func(entry dto.FileEntry, row dto.TextRow) (string, error) {
		return formatters.KeyForRow(entry, row, formatters.RowAnchorLocale(row, opts), opts)
	})
}

// unmarshalV4 lê a v4 e valida que toda `key` declarada é gtk1. Row sem key
// continua tolerada (o import cai no posicional, como na v3), mas uma chave
// presente e inválida é ERRO: v4 malformada não pode virar SourceKey.
func unmarshalV4(data []byte, opts formatters.Options, info versionInfo) (dto.Collection, error) {
	c, err := unmarshalPortable(data, opts, info)
	if err != nil {
		return nil, err
	}
	for _, id := range c.SortedKeys() {
		for _, row := range c[id].Rows {
			if strings.TrimSpace(row.Key) == "" {
				continue
			}
			if _, err := textkey.Parse(row.Key); err != nil {
				return nil, fmt.Errorf("json: chave da row %s[%d] não é gtk1 (v4): %w", id, row.Index, err)
			}
		}
	}
	return c, nil
}
