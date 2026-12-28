package common

import (
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

func artifactOptionsFor(platform Platform, checkWrite func(string) error, langs []string) formatters.Options {
	return formatters.Options{
		SourceLang:          DefaultLocalization,
		TargetLang:          DefaultTargetLocalization,
		TargetLanguageName:  TranslationLanguage,
		Languages:           langs,
		Identity:            dto.IdentityIndex,
		Ordered:             true,
		StrictSource:        true,
		CheckWrite:          checkWrite,
		ReservedKeyPrefixes: []string{"ffx", "ffx2", "lastmiss", "eternalcalm"},
		ArtifactKeyPrefixes: []string{"ffx", "ffx2", "lastmiss", "eternalcalm"},
		Platform:            platform.String(),
	}
}
