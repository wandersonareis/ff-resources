package core

import (
	"ffresources/internal/families/white/profile/config"
	"path/filepath"
)

// TranslatedTextSubdir é a pasta, dentro de mods/, dos artefatos de texto.
const TranslatedTextSubdir = "translated/text"

// TranslatedTextBaseRoot devolve a raiz de TEXTOS traduzidos:
// <mods>/translated/text. Cada part tem a sua subpasta (translated/text/<part>);
// a varredura do lote é SOMENTE dentro dela e NÃO é recursiva.
func TranslatedTextBaseRoot() string {
	mods, err := config.DataRoot("mods")
	if err != nil {
		return ""
	}
	return filepath.Join(mods, filepath.FromSlash(TranslatedTextSubdir))
}
