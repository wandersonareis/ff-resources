// CSVFormatter e CSVFormatterNoDedup: os formatters do pacote no registry
// (chaves "csv" e "csv-no-dedup"). O export grava SEMPRE v4 (key gtk1, text,
// divergent); a leitura aceita v1, v2, v3 e v4, escolhidas pelo header
// (tabular.Detect). O byte-level vive em csv.go/v1.go/v2.go/v3.go/v4.go e a
// gramática compartilhada com o XLSX em tabular.
package csv

import (
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
)

// CSVFormatter formata a Collection textual para CSV.
type CSVFormatter struct{}

// NewCSVFormatter constrói o formatter CSV.
func NewCSVFormatter() CSVFormatter {
	return CSVFormatter{}
}

// Extension retorna a extensão produzida por este formatter.
func (CSVFormatter) Extension() string {
	return extensionCSV
}

// Marshal organiza a Collection pronta no CSV de saída (todos os idiomas).
func (CSVFormatter) Marshal(c dto.Collection) ([]byte, error) {
	return marshalV4(c, formatters.DefaultOptions())
}

// MarshalLangs organiza a Collection pronta contendo só os idiomas pedidos
// (nil/vazio = todos).
func (CSVFormatter) MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	return marshalV4(c, opts)
}

// MarshalOptions serializa com o perfil neutro (idiomas, identidade, dedup).
// A gramática é explícita: Version2/Version3 gravam as antigas (só as
// ferramentas avulsas pedem) e o default/VersionCurrent grava a v4.
func (CSVFormatter) MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return marshalByOpts(c, opts)
}

func marshalByOpts(c dto.Collection, opts formatters.Options) ([]byte, error) {
	switch opts.WriteVersion {
	case formatters.Version2:
		return marshalV2(c, opts)
	case formatters.Version3:
		return marshalV3(c, opts)
	default:
		return marshalV4(c, opts)
	}
}

// Unmarshal parseia o CSV de volta para a Collection (DTO), no modo
// posicional padrão.
func (CSVFormatter) Unmarshal(data []byte) (dto.Collection, error) {
	return (CSVFormatter{}).UnmarshalOptions(data, formatters.DefaultOptions())
}

// UnmarshalOptions parseia respeitando a identidade e o idioma fonte. A versão
// é escolhida pelo HEADER (nunca pelo valor das células).
func (CSVFormatter) UnmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
	header, rows, err := decode(data)
	if err != nil {
		return nil, err
	}
	if header == nil {
		return dto.Collection{}, nil
	}
	v, err := tabular.Detect(header)
	if err != nil {
		return nil, err
	}
	switch v {
	case tabular.V4:
		return unmarshalV4(rows, opts)
	case tabular.V3:
		return unmarshalV3(rows, opts)
	case tabular.V2:
		return unmarshalV2(rows, opts)
	default:
		return unmarshalV1(rows, opts)
	}
}

func (CSVFormatter) UnmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	header, rows, err := decode(data)
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	if header == nil {
		return dto.Collection{}, formatters.DocumentInfo{}, nil
	}
	v, err := tabular.Detect(header)
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	switch v {
	case tabular.V4:
		return unmarshalV4Info(rows, opts)
	case tabular.V3:
		return unmarshalV3Info(rows, opts)
	case tabular.V2:
		return unmarshalV2Info(rows, opts)
	default:
		c, err := unmarshalV1(rows, opts)
		if err != nil {
			return nil, formatters.DocumentInfo{}, err
		}
		return c, formatters.DocumentInfo{FormatVersion: int(tabular.V1)}, nil
	}
}

// CSVFormatterNoDedup serializa SEM dedup (no v3 o texto já é literal).
type CSVFormatterNoDedup struct{}

// Extension retorna a extensão produzida por este formatter.
func (CSVFormatterNoDedup) Extension() string {
	return extensionCSV
}

// Marshal serializa SEM dedup (todo texto literal, todos os idiomas).
func (CSVFormatterNoDedup) Marshal(c dto.Collection) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.DisableDedup = true
	return marshalV4(c, opts)
}

// MarshalLangs serializa SEM dedup, só com os idiomas pedidos.
func (CSVFormatterNoDedup) MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	opts.DisableDedup = true
	return marshalV4(c, opts)
}

// MarshalOptions serializa SEM dedup, com o perfil neutro.
func (CSVFormatterNoDedup) MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	opts.DisableDedup = true
	return marshalByOpts(c, opts)
}

// Unmarshal parseia o CSV de volta para a Collection (DTO).
func (CSVFormatterNoDedup) Unmarshal(data []byte) (dto.Collection, error) {
	return NewCSVFormatter().Unmarshal(data)
}

// UnmarshalOptions parseia respeitando o idioma fonte e a identidade.
func (CSVFormatterNoDedup) UnmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
	return NewCSVFormatter().UnmarshalOptions(data, opts)
}

func (CSVFormatterNoDedup) UnmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	return NewCSVFormatter().UnmarshalOptionsInfo(data, opts)
}

func init() {
	formatters.Register("csv", NewCSVFormatter())
	formatters.Register("csv-no-dedup", CSVFormatterNoDedup{})
}
