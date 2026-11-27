package xlsx

import (
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
)

// marshalV1 é a gramática ANTIGA (source/target de texto). O export não a usa
// mais (grava só v2); fica para fixtures/testes de compatibilidade.
func marshalV1(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return encode(tabular.HeaderV1, tabular.BuildV1(c, opts))
}

// unmarshalV1 lê a gramática antiga.
func unmarshalV1(rows []tabular.Row, opts formatters.Options) (dto.Collection, error) {
	return tabular.ParseV1(rows, opts)
}
