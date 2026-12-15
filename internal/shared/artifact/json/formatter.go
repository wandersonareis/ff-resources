// JSONFormatter e JSONNoDedupFormatter são os ÚNICOS formatters JSON do pacote.
// O export grava SEMPRE v3 (metadata + key/source/target); a leitura aceita
// v1, v2 e v3, escolhidas por metadata.format_version. Ambos se registram no
// registry pelas chaves "json" e "json-no-dedup".
package json

import (
	"ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

// JSONFormatter serializa/deserializa a Collection no formato JSON de artefato.
type JSONFormatter struct{}

// Extension retorna a extensão produzida por este formatter.
func (JSONFormatter) Extension() string {
	return extensionJSON
}

// Marshal organiza a Collection pronta no JSON de saída (todos os idiomas).
func (JSONFormatter) Marshal(c dto.Collection) ([]byte, error) {
	return marshalV3(c, formatters.DefaultOptions())
}

// MarshalLangs organiza a Collection pronta contendo só os idiomas pedidos
// (nil/vazio = todos). No v3 o par source/target é sempre escrito.
func (JSONFormatter) MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	return marshalV3(c, opts)
}

// MarshalOptions serializa com o perfil neutro (idiomas, identidade, dedup).
// WriteVersion=2 grava a gramática v2 (só as ferramentas avulsas pedem;
// o export e o conversor nunca setam).
func (JSONFormatter) MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return marshalByOpts(c, opts)
}

func marshalByOpts(c dto.Collection, opts formatters.Options) ([]byte, error) {
	if opts.WriteVersion == 2 {
		return marshalV2(c, opts)
	}
	return marshalV3(c, opts)
}

// Unmarshal parseia o JSON de volta para a Collection (DTO).
func (JSONFormatter) Unmarshal(data []byte) (dto.Collection, error) {
	return (JSONFormatter{}).UnmarshalOptions(data, formatters.DefaultOptions())
}

// UnmarshalOptions parseia respeitando o idioma fonte e a identidade. A versão
// é escolhida pelo metadata.format_version.
func (JSONFormatter) UnmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
	info, err := detectVersion(data)
	if err != nil {
		return nil, err
	}
	switch {
	case info.Version >= formatVersion:
		return unmarshalV3(data, opts, info)
	case info.Version == formatVersionV2:
		return unmarshalV2(data, opts, info)
	default:
		return unmarshalV1(data, opts)
	}
}

func (JSONFormatter) UnmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	info, err := detectVersion(data)
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	switch {
	case info.Version >= formatVersion:
		c, err := unmarshalV3(data, opts, info)
		if err != nil {
			return nil, formatters.DocumentInfo{}, err
		}
		return c, documentInfoOf(info), nil
	case info.Version == formatVersionV2:
		c, err := unmarshalV2(data, opts, info)
		if err != nil {
			return nil, formatters.DocumentInfo{}, err
		}
		return c, documentInfoOf(info), nil
	default:
		c, err := unmarshalV1(data, opts)
		if err != nil {
			return nil, formatters.DocumentInfo{}, err
		}
		// v1 não declara par, mas a versão detectada é 1 — o detector
		// não devolve "sem versão" para um arquivo que ele leu.
		return c, formatters.DocumentInfo{FormatVersion: 1}, nil
	}
}

func documentInfoOf(info versionInfo) formatters.DocumentInfo {
	return formatters.DocumentInfo{
		FormatVersion: info.Version,
		SourceLang:    info.SourceLang,
		TargetLang:    info.TargetLang,
		Platform:      info.Platform,
		Declared:      true,
	}
}

// JSONNoDedupFormatter serializa SEM o dedup de conteúdo.
type JSONNoDedupFormatter struct{}

// Extension retorna a extensão produzida por este formatter.
func (JSONNoDedupFormatter) Extension() string {
	return extensionJSON
}

// Marshal serializa SEM dedup (no v3 o texto já é literal, todos os idiomas).
func (JSONNoDedupFormatter) Marshal(c dto.Collection) ([]byte, error) {
	return MarshalNoDedup(c)
}

// MarshalLangs serializa SEM dedup, só com os idiomas pedidos.
func (JSONNoDedupFormatter) MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	return MarshalNoDedupLangs(c, langs)
}

// MarshalOptions serializa SEM dedup, com o perfil neutro.
func (JSONNoDedupFormatter) MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	opts.DisableDedup = true
	return marshalByOpts(c, opts)
}

// Unmarshal parseia o JSON de volta para a Collection (DTO).
func (JSONNoDedupFormatter) Unmarshal(data []byte) (dto.Collection, error) {
	return (JSONFormatter{}).Unmarshal(data)
}

// UnmarshalOptions parseia respeitando o idioma fonte e a identidade.
func (JSONNoDedupFormatter) UnmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
	return (JSONFormatter{}).UnmarshalOptions(data, opts)
}

func (JSONNoDedupFormatter) UnmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	return (JSONFormatter{}).UnmarshalOptionsInfo(data, opts)
}

func init() {
	formatters.Register("json", JSONFormatter{})
	formatters.Register("json-no-dedup", JSONNoDedupFormatter{})
}
