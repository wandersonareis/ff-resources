package core

import (
	"strings"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// TextNodeRowName devolve a chave CRUA da row para casar com o ZTR: o ID
// bruto do campo raw quando a row já é gtk1 (artefato v4), senão o Name/Key
// legados. O raw é o único campo que regrava o binário (ApplyTexts), então a
// reconciliação nova (gtk1) nunca perde o ID antigo.
func TextNodeRowName(row dto.TextRow) string {
	if k, err := textkey.Parse(strings.TrimSpace(row.Key)); err == nil {
		if raw := strings.TrimSpace(k.Raw); raw != "" {
			return raw
		}
	}
	if n := strings.TrimSpace(row.Name); n != "" {
		return n
	}
	return strings.TrimSpace(row.Key)
}
