package core

import (
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/shared/dto"
	"os"
	"path/filepath"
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

// ReadDataOnlyFile lê um caminho interno SOMENTE de data/partN.
func ReadDataOnlyFile(part, rel string) ([]byte, error) {
	dir, err := config.PartRoot("data", part)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
}
