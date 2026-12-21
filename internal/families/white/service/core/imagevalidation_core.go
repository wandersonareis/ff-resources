package core

import (
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/shared/dataoverlay"
	"ffresources/internal/shared/dto"
	"os"
	"strings"
)

// ImageItemRoot devolve a pasta base do DDS do item.
func ImageItemRoot(part string, item dto.ImageValidateItem) string {
	if root := strings.TrimSpace(item.Root); root != "" {
		return root
	}
	if v, err := NormalizeImageVariant(part, item.Variant); err == nil && v != "" {
		return TranslatedImagesRootVariant(part, v)
	}
	return TranslatedImagesRoot(part)
}

// ReadDataOnlyFile lê um caminho interno de data/partN (plataforma primeiro,
// common como complemento).
func ReadDataOnlyFile(part, rel string) ([]byte, error) {
	roots := config.DataReadRoots(part)
	if len(roots) == 0 {
		return nil, os.ErrNotExist
	}
	data, _, err := dataoverlay.New(roots...).ReadFile(rel)
	return data, err
}
