package core

import (
	"path/filepath"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/profile/common"
)

// TranslatedImagesSubdir é a pasta, dentro de mods/, das imagens traduzidas.
const TranslatedImagesSubdir = "translated/images"

// TranslatedImagesRoot devolve a raiz de imagens traduzidas da part:
// <mods>/translated/images/<part> (raiz NEUTRA: somente leitura de legado).
func TranslatedImagesRoot(env *common.Env, part string) string {
	part = common.NormalizePartID(part)
	base := TranslatedImagesBaseRoot(env)
	if base == "" {
		return ""
	}
	return filepath.Join(base, part)
}

// TranslatedImagesBaseRoot devolve <mods>/translated/images, o pai das raízes
// por variante de áudio (<part>_<sigla>).
func TranslatedImagesBaseRoot(env *common.Env) string {
	mods, err := env.DataRoot("mods")
	if err != nil {
		return ""
	}
	return filepath.Join(mods, filepath.FromSlash(TranslatedImagesSubdir))
}

// GTEXDDSFormat traduz o formato GTEX para o vocabulário do header DDS.
func GTEXDDSFormat(f imgbcore.GTEXFormat) imagery.DDSFormat {
	switch f {
	case imgbcore.GTEXFormatDXT1:
		return imagery.DDSFormatDXT1
	case imgbcore.GTEXFormatDXT3:
		return imagery.DDSFormatDXT3
	case imgbcore.GTEXFormatDXT5:
		return imagery.DDSFormatDXT5
	case imgbcore.GTEXFormatRGB:
		return imagery.DDSFormatRGB
	case imgbcore.GTEXFormatRGBA:
		return imagery.DDSFormatRGBA
	default:
		return imagery.DDSFormatUnknown
	}
}
