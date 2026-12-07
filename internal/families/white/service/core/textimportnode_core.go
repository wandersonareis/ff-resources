package core

import (
	"ffresources/internal/shared/dto"
	"strings"
)

func TextNodeRowName(row dto.TextRow) string {
	if n := strings.TrimSpace(row.Name); n != "" {
		return n
	}
	return strings.TrimSpace(row.Key)
}
