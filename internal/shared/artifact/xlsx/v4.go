package xlsx

import (
	"fmt"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
)

// marshalV4 grava a gramática v4: o header mínimo key,text,divergent e uma
// linha por (row, idioma) com a chave gtk1 (ver tabular.HeaderV4).
func marshalV4(c dto.Collection, opts formatters.Options) ([]byte, error) {
	if opts.Source() == opts.Target() {
		return nil, fmt.Errorf("xlsx: source e target são o mesmo idioma (%q)", opts.Source())
	}
	rows, err := tabular.BuildV4(c, opts)
	if err != nil {
		return nil, err
	}
	return encode(tabular.HeaderV4, rows)
}

// unmarshalV4 lê a gramática v4.
func unmarshalV4(rows []tabular.Row, opts formatters.Options) (dto.Collection, error) {
	return tabular.ParseV4(rows, opts)
}

func unmarshalV4Info(rows []tabular.Row, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	return tabular.ParseV4Info(rows, opts)
}
