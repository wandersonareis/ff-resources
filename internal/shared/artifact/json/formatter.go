// JSONFormatter e JSONNoDedupFormatter são os ÚNICOS formatters JSON do pacote.
// O export grava SEMPRE v2 (metadata + alvo no text); a leitura aceita v1 e v2,
// escolhidas por metadata.format_version. Ambos se registram no registry pelas
// chaves "json" e "json-no-dedup".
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
	return marshalV2(c, formatters.DefaultOptions())
}

// MarshalLangs organiza a Collection pronta contendo só os idiomas pedidos
// (nil/vazio = todos).
func (JSONFormatter) MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	return marshalV2(c, opts)
}

// MarshalOptions serializa com o perfil neutro (idiomas, identidade, dedup).
func (JSONFormatter) MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return marshalV2(c, opts)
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
	if info.Version >= formatVersion {
		return unmarshalV2(data, opts, info)
	}
	return unmarshalV1(data, opts)
}

func (JSONFormatter) UnmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	info, err := detectVersion(data)
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	if info.Version >= formatVersion {
		c, err := unmarshalV2(data, opts, info)
		if err != nil {
			return nil, formatters.DocumentInfo{}, err
		}
		return c, formatters.DocumentInfo{
			FormatVersion: info.Version,
			SourceLang:    info.SourceLang,
			TargetLang:    info.TargetLang,
			Declared:      true,
		}, nil
	}
	c, err := unmarshalV1(data, opts)
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	return c, formatters.DocumentInfo{}, nil
}

// JSONNoDedupFormatter serializa SEM o dedup de conteúdo.
type JSONNoDedupFormatter struct{}

// Extension retorna a extensão produzida por este formatter.
func (JSONNoDedupFormatter) Extension() string {
	return extensionJSON
}

// Marshal serializa SEM dedup (todo texto literal, todos os idiomas).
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
	return marshalV2(c, opts)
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
