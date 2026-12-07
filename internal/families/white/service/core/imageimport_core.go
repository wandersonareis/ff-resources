package core

import (
	"path/filepath"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/profile/config"
)

// TranslatedImagesSubdir é a pasta, dentro de mods/, das imagens traduzidas.
const TranslatedImagesSubdir = "translated/images"

// TranslatedImagesRoot devolve a raiz de imagens traduzidas da part:
// <mods>/translated/images/<part>.
func TranslatedImagesRoot(part string) string {
	part = config.NormalizePart(part)
	mods, err := config.DataRoot("mods")
	if err != nil {
		return ""
	}
	return filepath.Join(mods, filepath.FromSlash(TranslatedImagesSubdir), part)
}

// GTEXDDSFormat traduz o formato GTEX para o vocabulário do header DDS.
func GTEXDDSFormat(f imgbcore.GTEXFormat) imagery.DDSFormat {
	switch f {
	case imgbcore.GTEXFormatDXT1, imgbcore.GTEXFormatLegacyDXT1:
		return imagery.DDSFormatDXT1
	case imgbcore.GTEXFormatDXT3, imgbcore.GTEXFormatLegacyDXT3:
		return imagery.DDSFormatDXT3
	case imgbcore.GTEXFormatDXT5, imgbcore.GTEXFormatLegacyDXT5:
		return imagery.DDSFormatDXT5
	case imgbcore.GTEXFormatRGB:
		return imagery.DDSFormatRGB
	case imgbcore.GTEXFormatRGBA:
		return imagery.DDSFormatRGBA
	default:
		return imagery.DDSFormatUnknown
	}
}
