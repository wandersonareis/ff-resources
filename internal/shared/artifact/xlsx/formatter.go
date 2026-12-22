// XLSXFormatter e XLSXFormatterNoDedup: os formatters do pacote no registry
// (chaves "xlsx" e "xlsx-no-dedup"). O export grava SEMPRE v4 (key gtk1,
// text, divergent); a leitura aceita v1, v2, v3 e v4, escolhidas pelo header
// (tabular.Detect). O byte-level vive em xlsx.go/v1.go/v2.go/v3.go/v4.go e a
// gramática compartilhada com o CSV em tabular.
package xlsx

import (
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
)

// XLSXFormatter formata a Collection textual para XLSX.
type XLSXFormatter struct{}

// NewXLSXFormatter constrói o formatter XLSX.
func NewXLSXFormatter() XLSXFormatter {
	return XLSXFormatter{}
}

// Extension retorna a extensão produzida por este formatter.
func (XLSXFormatter) Extension() string {
	return extensionXLSX
}

// Marshal organiza a Collection pronta no XLSX de saída (todos os idiomas).
func (XLSXFormatter) Marshal(c dto.Collection) ([]byte, error) {
	return marshalV4(c, formatters.DefaultOptions())
}

// MarshalLangs organiza a Collection pronta contendo só os idiomas pedidos.
func (XLSXFormatter) MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	return marshalV4(c, opts)
}

// MarshalOptions serializa com o perfil neutro (idiomas, identidade, dedup).
// WriteVersion=2 grava a gramática v2 (só as ferramentas avulsas pedem).
func (XLSXFormatter) MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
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

// Unmarshal parseia o XLSX de volta para a Collection (DTO).
func (XLSXFormatter) Unmarshal(data []byte) (dto.Collection, error) {
	return (XLSXFormatter{}).UnmarshalOptions(data, formatters.DefaultOptions())
}

// UnmarshalOptions parseia respeitando a identidade e o idioma fonte. A versão
// é escolhida pelo HEADER (nunca pelo valor das células).
func (XLSXFormatter) UnmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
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

func (XLSXFormatter) UnmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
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

// XLSXFormatterNoDedup serializa SEM dedup (no v3 o texto já é literal).
type XLSXFormatterNoDedup struct{}

// Extension retorna a extensão produzida por este formatter.
func (XLSXFormatterNoDedup) Extension() string {
	return extensionXLSX
}

// Marshal serializa SEM dedup (todo texto literal, todos os idiomas).
func (XLSXFormatterNoDedup) Marshal(c dto.Collection) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.DisableDedup = true
	return marshalV4(c, opts)
}

// MarshalLangs serializa SEM dedup, só com os idiomas pedidos.
func (XLSXFormatterNoDedup) MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	opts.DisableDedup = true
	return marshalV4(c, opts)
}

// MarshalOptions serializa SEM dedup, com o perfil neutro.
func (XLSXFormatterNoDedup) MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	opts.DisableDedup = true
	return marshalByOpts(c, opts)
}

// Unmarshal parseia o XLSX de volta para a Collection (DTO).
func (XLSXFormatterNoDedup) Unmarshal(data []byte) (dto.Collection, error) {
	return NewXLSXFormatter().Unmarshal(data)
}

// UnmarshalOptions parseia respeitando o idioma fonte e a identidade.
func (XLSXFormatterNoDedup) UnmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
	return NewXLSXFormatter().UnmarshalOptions(data, opts)
}

func (XLSXFormatterNoDedup) UnmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	return NewXLSXFormatter().UnmarshalOptionsInfo(data, opts)
}

func init() {
	formatters.Register("xlsx", NewXLSXFormatter())
	formatters.Register("xlsx-no-dedup", XLSXFormatterNoDedup{})
}
