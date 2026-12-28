package common

import (
	"path/filepath"
	"strings"
)

// SourceLocation é o retrato da fonte de um caminho relativo ao GameFilesRoot.
type SourceLocation struct {
	// Rel é o caminho relativo ao GameFilesRoot com a caixa REAL.
	Rel string
	// Path é o caminho absoluto do solto no disco ("" para entrada do PSARC
	// e para o overlay do .vbf).
	Path string
	// Exists informa se a fonte contém o arquivo.
	Exists bool
	// Psarc marca Rel vindo de uma entrada do PSARC.
	Psarc bool
}

// normalizeRel normaliza um caminho relativo do jogo para o formato do app:
// separador "/", sem barra inicial, limpo.
func normalizeRel(rel string) string {
	rel = strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	rel = strings.TrimPrefix(rel, "/")
	rel = filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel)))
	if rel == "." || rel == "" || strings.HasPrefix(rel, "../") {
		return ""
	}
	return rel
}
