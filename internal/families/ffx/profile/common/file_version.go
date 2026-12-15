package common

import (
	"path/filepath"
	"strings"
)

// StripVersionSuffix remove o sufixo de versão do nome, se presente.
func StripVersionSuffix(fileName string) string {
	ext := filepath.Ext(fileName)
	base := strings.TrimSuffix(fileName, ext)
	for _, s := range []string{"_eternalcalm", "_lastmiss", "_ffx2", "_ffx"} {
		if before, ok := strings.CutSuffix(base, s); ok {
			base = before
			break
		}
	}
	return base + ext
}

// WithVersionSuffixFor é a variante explícita, sem ler o estado global.
// Idempotente: normaliza qualquer sufixo existente para gv.
func WithVersionSuffixFor(fileName string, gv GameVersion) string {
	base := StripVersionSuffix(fileName)
	suffix := gv.Suffix()
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext) + suffix + ext
}
