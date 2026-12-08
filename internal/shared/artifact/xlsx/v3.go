package xlsx

import (
	"fmt"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
)

// marshalV3 grava a gramática v3: v2 + a coluna row_key no fim (a chave
// estável do texto-fonte, preenchida no export por builders.AssignSourceKeys).
func marshalV3(c dto.Collection, opts formatters.Options) ([]byte, error) {
	if opts.Source() == opts.Target() {
		return nil, fmt.Errorf("xlsx: source e target são o mesmo idioma (%q)", opts.Source())
	}
	return encode(tabular.HeaderV3, tabular.BuildV3(c, opts))
}

// unmarshalV3 lê a gramática v3.
func unmarshalV3(rows []tabular.Row, opts formatters.Options) (dto.Collection, error) {
	c, _, err := tabular.ParseV3Info(rows, opts)
	return c, err
}

func unmarshalV3Info(rows []tabular.Row, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	return tabular.ParseV3Info(rows, opts)
}
