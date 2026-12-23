// Package json implementa o formato JSON usado na exportação/importação dos
// arquivos de localização.
//
// v4 (o que o app ESCREVE): formato portátil entre plataformas. O `metadata`
// declara `format_version`, `source_lang`, `target_lang` e `platform`
// (informativa); a row carrega `key` (gtk1), `source` e `target` literais, e o
// `index` é só dica. v3 (lido por compatibilidade): mesmo shape com a
// SourceKey legada na `key`. v2 (lido): a tradução vive no próprio `text`, no
// idioma alvo. v1 (legado): `source`/`target` como campos de conteúdo da row e
// `metadata` sem declaração.
package json

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

// extensionJSON é a extensão produzida pelos formatters JSON.
const extensionJSON = ".json"

const (
	// formatVersion é a versão que o app ESCREVE (v4: formato portátil com
	// identidade gtk1 na `key` da row).
	formatVersion = 4
	// formatVersionV3 é a gramática anterior (SourceKey legada), ainda lida.
	formatVersionV3 = 3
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

// detectVersion escolhe a gramática pelo `metadata` de cada entrada. v2, v3 e
// v4 exigem a declaração completa e consistente; v1 não declara. Entradas de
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
	sawV1 := false
	versions := map[int]bool{}
	for _, e := range probe {
		if e.Metadata.FormatVersion == nil {
			sawV1 = true
			continue
		}
		v := *e.Metadata.FormatVersion
		switch v {
		case formatVersionV2, formatVersionV3, formatVersion:
			versions[v] = true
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
	if len(versions) > 1 {
		list := make([]int, 0, len(versions))
		for v := range versions {
			list = append(list, v)
		}
		sort.Ints(list)
		return versionInfo{}, fmt.Errorf("json: entradas v%d e v%d misturadas", list[0], list[1])
	}
	if len(versions) == 1 && sawV1 {
		v := 0
		for got := range versions {
			v = got
		}
		return versionInfo{}, fmt.Errorf("json: entradas v1 e v%d misturadas", v)
	}
	for v := range versions {
		info.Version = v
	}
	if info.SourceLang != "" && info.SourceLang == info.TargetLang {
		return versionInfo{}, fmt.Errorf("json: source_lang e target_lang são o mesmo idioma (%q)", info.SourceLang)
	}
	return info, nil
}

// MarshalNoDedup serializa SEM o dedup de conteúdo: na v4 todo texto já é
// literal (o artefato é autocontido); a função mantém o contrato do menu.
func MarshalNoDedup(c dto.Collection) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.DisableDedup = true
	return marshalV4(c, opts)
}

// MarshalNoDedupLangs é MarshalNoDedup com o filtro de idiomas (nil/vazio =
// todos). Na v4 o par source/target é sempre escrito; o filtro só se aplica
// aos idiomas de referência.
func MarshalNoDedupLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	opts.DisableDedup = true
	return marshalV4(c, opts)
}
