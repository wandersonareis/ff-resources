// Package json implementa o formato JSON usado na exportação/importação dos
// arquivos de localização.
//
// v3 (o que o app ESCREVE): formato portátil entre plataformas. O `metadata`
// declara `format_version`, `source_lang`, `target_lang` e `platform`
// (informativa); a row carrega `key` (hash do `us` + ocorrência), `source` e
// `target` literais, e o `index` é só dica. v2 (lido por compatibilidade):
// a tradução vive no próprio `text`, no idioma alvo. v1 (legado): `source`/
// `target` como campos de conteúdo da row e `metadata` sem declaração.
package json

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

// extensionJSON é a extensão produzida pelos formatters JSON.
const extensionJSON = ".json"

// ExtensionJSON retorna a extensão produzida pelos formatters JSON.
func ExtensionJSON() string {
	return extensionJSON
}

const (
	// formatVersion é a versão que o app ESCREVE (formato portátil).
	formatVersion = 3
	// formatVersionV2 é a gramática anterior (text/hash + dedup), ainda lida.
	formatVersionV2 = 2
)

// marshalNoEscape serializa v com indentação de 2 espaços e sem escapar HTML
// (`&`, `<`, `>` saem literais).
func marshalNoEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// langSet normaliza o filtro de idiomas (nil = todos).
func langSet(langs []string) map[string]bool {
	if len(langs) == 0 {
		return nil
	}
	set := make(map[string]bool, len(langs))
	for _, l := range langs {
		if l = strings.TrimSpace(l); l != "" {
			set[l] = true
		}
	}
	return set
}

// versionInfo é o resultado da detecção de versão do documento JSON.
type versionInfo struct {
	Version    int
	SourceLang string
	TargetLang string
	Platform   string
}

// detectVersion escolhe a gramática pelo `metadata` de cada entrada. v2 e v3
// exigem a declaração completa e consistente; v1 não declara. Entradas de
// versões diferentes no mesmo arquivo são erro.
func detectVersion(data []byte) (versionInfo, error) {
	var probe map[string]struct {
		Metadata struct {
			FormatVersion *int   `json:"format_version"`
			SourceLang    string `json:"source_lang"`
			TargetLang    string `json:"target_lang"`
			Platform      string `json:"platform"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return versionInfo{}, err
	}
	info := versionInfo{Version: 1}
	sawV1, sawV2, sawV3 := false, false, false
	for _, e := range probe {
		if e.Metadata.FormatVersion == nil {
			sawV1 = true
			continue
		}
		v := *e.Metadata.FormatVersion
		switch v {
		case formatVersionV2:
			sawV2 = true
		case formatVersion:
			sawV3 = true
		default:
			return versionInfo{}, fmt.Errorf("json: versão de formato %d não suportada (máximo %d)", v, formatVersion)
		}
		if e.Metadata.SourceLang == "" || e.Metadata.TargetLang == "" {
			return versionInfo{}, fmt.Errorf("json: bloco v%d sem source_lang/target_lang", v)
		}
		if info.SourceLang == "" {
			info.SourceLang = e.Metadata.SourceLang
			info.TargetLang = e.Metadata.TargetLang
			info.Platform = e.Metadata.Platform
		} else if info.SourceLang != e.Metadata.SourceLang || info.TargetLang != e.Metadata.TargetLang {
			return versionInfo{}, fmt.Errorf("json: declaração source_lang/target_lang inconsistente entre entradas")
		}
	}
	if sawV2 && sawV3 {
		return versionInfo{}, fmt.Errorf("json: entradas v2 e v3 misturadas")
	}
	if (sawV2 || sawV3) && sawV1 {
		return versionInfo{}, fmt.Errorf("json: entradas v1 e v2/v3 misturadas")
	}
	switch {
	case sawV3:
		info.Version = formatVersion
	case sawV2:
		info.Version = formatVersionV2
	}
	if info.SourceLang != "" && info.SourceLang == info.TargetLang {
		return versionInfo{}, fmt.Errorf("json: source_lang e target_lang são o mesmo idioma (%q)", info.SourceLang)
	}
	return info, nil
}

// MarshalOptions serializa com o perfil neutro (idiomas, identidade, dedup).
func MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return marshalV3(c, opts)
}

// MarshalNoDedup serializa SEM o dedup de conteúdo: no v3 todo texto já é
// literal (o artefato é autocontido); a função mantém o contrato do menu.
func MarshalNoDedup(c dto.Collection) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.DisableDedup = true
	return marshalV3(c, opts)
}

// MarshalNoDedupLangs é MarshalNoDedup com o filtro de idiomas (nil/vazio =
// todos). No v3 o par source/target é sempre escrito; o filtro só se aplica
// aos idiomas de referência, que o v3 não carrega.
func MarshalNoDedupLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	opts.DisableDedup = true
	return marshalV3(c, opts)
}
