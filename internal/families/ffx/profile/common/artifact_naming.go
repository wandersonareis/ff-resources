package common

import (
	formatters "ffresources/internal/shared/artifact"
)

func ArtifactLanguageSuffix() (string, error) {
	return formatters.LanguagePairSuffix(DefaultLocalization, DefaultTargetLocalization)
}

func LegacyArtifactInfo(info formatters.DocumentInfo) formatters.DocumentInfo {
	if info.Declared {
		return info
	}
	return formatters.DocumentInfo{SourceLang: DefaultLocalization, TargetLang: LegacyTargetLocalization}
}
