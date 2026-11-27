// Package json implementa o formato JSON usado na exportação/importação dos
// arquivos de localização.
//
// v2 (o que o app ESCREVE): o `metadata` declara `format_version`, `source_lang`
// e `target_lang`; a row não tem `source`/`target` de conteúdo — a tradução vive
// no próprio `text`, no idioma alvo (sempre literal). O equivalente ao header
// por bloco do `.strings` v2.
//
// v1 (o parser LÊ, ninguém escreve mais): `source`/`target` como campos de
// conteúdo da row e `metadata` sem a declaração. Artefatos antigos continuam
// importando.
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

// formatVersion é a versão do formato que o app ESCREVE.
const formatVersion = 2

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
}

// detectVersion escolhe a gramática pelo `metadata` de cada entrada. v2 exige
// a declaração completa e consistente; entradas v1 e v2 misturadas são erro.
func detectVersion(data []byte) (versionInfo, error) {
	var probe map[string]struct {
		Metadata struct {
			FormatVersion *int   `json:"format_version"`
			SourceLang    string `json:"source_lang"`
			TargetLang    string `json:"target_lang"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return versionInfo{}, err
	}
	info := versionInfo{Version: 1}
	sawV2, sawV1 := false, false
	for _, e := range probe {
		if e.Metadata.FormatVersion == nil {
			sawV1 = true
			continue
		}
		v := *e.Metadata.FormatVersion
		if v != formatVersion {
			return versionInfo{}, fmt.Errorf("json: versão de formato %d não suportada (máximo %d)", v, formatVersion)
		}
		if e.Metadata.SourceLang == "" || e.Metadata.TargetLang == "" {
			return versionInfo{}, fmt.Errorf("json: bloco v%d sem source_lang/target_lang", v)
		}
		sawV2 = true
		if info.SourceLang == "" {
			info.SourceLang = e.Metadata.SourceLang
			info.TargetLang = e.Metadata.TargetLang
		} else if info.SourceLang != e.Metadata.SourceLang || info.TargetLang != e.Metadata.TargetLang {
			return versionInfo{}, fmt.Errorf("json: declaração source_lang/target_lang inconsistente entre entradas")
		}
	}
	if sawV2 && sawV1 {
		return versionInfo{}, fmt.Errorf("json: entradas v1 e v2 misturadas")
	}
	if sawV2 {
		info.Version = formatVersion
		if info.SourceLang == info.TargetLang {
			return versionInfo{}, fmt.Errorf("json: source_lang e target_lang são o mesmo idioma (%q)", info.SourceLang)
		}
	}
	return info, nil
}

// MarshalOptions serializa com o perfil neutro (idiomas, identidade, dedup).
func MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return marshalV2(c, opts)
}

// MarshalNoDedup serializa SEM o dedup de conteúdo: todo texto sai literal,
// inclusive repetições (não colapsam em ref "$hash"). É a direção "dupe/resolve"
// do menu/CLI.
func MarshalNoDedup(c dto.Collection) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.DisableDedup = true
	return marshalV2(c, opts)
}

// MarshalNoDedupLangs é MarshalNoDedup com o filtro de idiomas (nil/vazio =
// todos).
func MarshalNoDedupLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	opts.DisableDedup = true
	return marshalV2(c, opts)
}
