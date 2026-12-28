package core

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"path/filepath"
	"strings"
)

// SourceVariantForPath infere a fonte pelo diretório pai. Nunca usa o sufixo
// do nome do arquivo (que é idioma do texto, não áudio).
func SourceVariantForPath(env *common.Env, part, path string) string {
	part = common.NormalizePartID(part)
	p := parts.Get(part)
	variants := append([]string{SourceNeutral}, p.Siglas(env.Platform())...)
	for _, variant := range variants {
		root := TranslatedTextRootVariant(env, part, variant)
		if root != "" && IsUnderRoot(root, path) {
			return variant
		}
		modsRoot, err := PartRootVariantPath(env, "mods", part, variant)
		if err == nil && IsUnderRoot(modsRoot, path) {
			return variant
		}
	}
	return SourceNeutral
}

func IsUnderRoot(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	return rel != ".." && !strings.HasPrefix(rel, "../")
}
