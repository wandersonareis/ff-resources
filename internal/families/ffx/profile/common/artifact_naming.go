package common

import (
	formatters "ffresources/internal/shared/artifact"
)

func ArtifactLanguageSuffix() (string, error) {
	return formatters.LanguagePairSuffix(DefaultLocalization, DefaultTargetLocalization)
}

// LegacyArtifactInfo preenche o par de idiomas padrão quando o artefato não o
// declara. A versão do formato é PRESERVADA: o import a usa para distinguir a
// identidade gtk1 (v4) do caminho legado da SourceKey, e um artefato v4 não
// pode virar "legado" só por não declarar idiomas.
func LegacyArtifactInfo(info formatters.DocumentInfo) formatters.DocumentInfo {
	if info.Declared {
		return info
	}
	return formatters.DocumentInfo{
		FormatVersion: info.FormatVersion,
		SourceLang:    DefaultLocalization,
		TargetLang:    LegacyTargetLocalization,
	}
}
