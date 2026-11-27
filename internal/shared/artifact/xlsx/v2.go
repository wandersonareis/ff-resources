package xlsx

import (
	"fmt"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
)

// marshalV2 grava a gramática NOVA: source/target booleanos (uma declaração de
// cada) e a tradução como linha própria do idioma alvo.
func marshalV2(c dto.Collection, opts formatters.Options) ([]byte, error) {
	if opts.Source() == opts.Target() {
		return nil, fmt.Errorf("xlsx: source e target são o mesmo idioma (%q)", opts.Source())
	}
	return encode(tabular.HeaderV2, tabular.BuildV2(c, opts))
}

// unmarshalV2 lê a gramática nova.
func unmarshalV2(rows []tabular.Row, opts formatters.Options) (dto.Collection, error) {
	return tabular.ParseV2(rows, opts)
}
