package common

import (
	"ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

// ArtifactOptions devolve o perfil de serialização do FFX para uma chamada:
// fonte `us`, alvo `br`, identidade posicional, ordem por índice, dedup
// ligado e a trava de escrita do jogo. A lista de idiomas é o filtro pedido
// pelo chamador (nil/vazio = todos).
func ArtifactOptions(langs []string) formatters.Options {
	return formatters.Options{
		SourceLang:          DefaultLocalization,
		TargetLang:          DefaultTargetLocalization,
		TargetLanguageName:  TranslationLanguage,
		Languages:           langs,
		Identity:            dto.IdentityIndex,
		Ordered:             true,
		StrictSource:        true,
		CheckWrite:          CheckWritablePath,
		ReservedKeyPrefixes: []string{"ffx", "ffx2", "lastmiss", "eternalcalm"},
		// Guarda de app das ferramentas avulsas (separar/unir, dedupe):
		// artefato cuja Metadata.Key não começa com um destes é de
		// outro app e é ignorado. O conversor limpa o campo.
		ArtifactKeyPrefixes: []string{"ffx", "ffx2", "lastmiss", "eternalcalm"},
		Platform:            CurrentPlatform().String(),
	}
}

// TextArtifactOptions é o perfil de ESCRITA do export de texto: o
// ArtifactOptions com o hook gtk1 da versão (common.TextRowKey), para a
// chave da row sair da identidade lógica e não da SourceKey legada.
func TextArtifactOptions(version GameVersion, langs []string) formatters.Options {
	opts := ArtifactOptions(langs)
	opts.RowKey = TextRowKey(version)
	return opts
}
