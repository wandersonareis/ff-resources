package json

import (
	"encoding/json"
	"fmt"
	"sort"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

// v3 é o formato PORTÁTIL entre plataformas/revisões. A identidade da row é
// a `key` (hash do texto-fonte `us` + ocorrência, ver
// ffx/profile/common.SourceKey); `source` e `target` são literais e o
// `index` é só uma dica de posição — o import de v3 casa por chave e nunca
// usa o índice como identidade.
//
// Diferente do v2, não há dedup `$hash`: o artefato é autocontido (o source
// de cada row é o texto completo). O `metadata` declara o par source/target,
// a versão do formato e a plataforma de origem (informativa).

type v3Row struct {
	Key       string            `json:"key,omitempty"`
	Name      string            `json:"name,omitempty"`
	Index     int               `json:"index,omitempty"`
	Source    string            `json:"source"`
	Target    string            `json:"target,omitempty"`
	Text      map[string]string `json:"text,omitempty"` // idiomas de referência (não fonte/alvo)
	Character string            `json:"character,omitempty"`
	Kind      string            `json:"kind,omitempty"`
}

type v3Metadata struct {
	dto.Metadata
	FormatVersion int    `json:"format_version"`
	SourceLang    string `json:"source_lang"`
	TargetLang    string `json:"target_lang"`
	Platform      string `json:"platform,omitempty"`
}

type v3Entry struct {
	Metadata v3Metadata `json:"metadata"`
	Rows     []v3Row    `json:"rows"`
}

// marshalV3 grava o formato portátil legado: rows na ordem do pristine
// (`opts` já ordena por Index no FFX), com a chave SourceKey atribuída pelo
// export (builders.AssignSourceKeys). Rows sem chave (fonte vazia/artefato
// manual) saem sem `key` e o import cai no posicional só quando o pristine
// não está disponível. Só a escrita explícita de versão antiga passa aqui.
func marshalV3(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return marshalPortable(c, opts, formatVersionV3, func(_ dto.FileEntry, row dto.TextRow) (string, error) {
		return row.Key, nil
	})
}

// marshalPortable é o motor das gramáticas portáteis: o shape da row/entrada é
// o mesmo da v3 em todas elas; o que muda é a versão declarada e a chave.
func marshalPortable(c dto.Collection, opts formatters.Options, version int, keyOf func(dto.FileEntry, dto.TextRow) (string, error)) ([]byte, error) {
	sourceLang, targetLang := opts.Source(), opts.Target()
	if sourceLang == targetLang {
		return nil, fmt.Errorf("json: source e target são o mesmo idioma (%q)", sourceLang)
	}
	ordered := make(map[string]v3Entry, len(c))
	for _, k := range c.SortedKeys() {
		entry := c[k]
		rows := make([]v3Row, 0, len(entry.Rows))
		for _, row := range opts.SortedRows(entry.Rows) {
			source := row.Source
			if source == "" {
				source = row.Text[sourceLang]
			}
			target := row.Target
			if target == "" {
				target = row.Text[targetLang]
			}
			// sem o idioma-fonte a row não existe; referências nunca viram fonte
			if source == "" && target == "" {
				continue
			}
			key, err := keyOf(entry, row)
			if err != nil {
				return nil, err
			}
			var extra map[string]string
			if source != "" {
				for lang, t := range row.Text {
					if lang == sourceLang || lang == targetLang || t == "" || !opts.Includes(lang) {
						continue
					}
					if extra == nil {
						extra = make(map[string]string)
					}
					extra[lang] = t
				}
			}
			rows = append(rows, v3Row{
				Key:       key,
				Name:      row.Name,
				Index:     row.Index,
				Source:    source,
				Target:    target,
				Text:      extra,
				Character: row.Character,
				Kind:      row.Kind,
			})
		}
		entry.Metadata = entry.Metadata.WithRowCount(len(rows))
		ordered[k] = v3Entry{
			Metadata: v3Metadata{
				Metadata:      entry.Metadata,
				FormatVersion: version,
				SourceLang:    sourceLang,
				TargetLang:    targetLang,
				Platform:      opts.Platform,
			},
			Rows: rows,
		}
	}
	return marshalNoEscape(ordered)
}

// unmarshalV3 lê o formato portátil legado (v3): a `key` é a SourceKey antiga
// e volta intacta no DTO, sem nenhuma interpretação gtk1.
func unmarshalV3(data []byte, opts formatters.Options, info versionInfo) (dto.Collection, error) {
	return unmarshalPortable(data, opts, info)
}

// unmarshalPortable lê o formato portátil. `source` preenche Text/Source/Hash[us]
// (o hash é recalculado do texto — o artefato não carrega `hash`); `target`
// preenche Target, o único texto que o import aplica. A ordem das rows é a
// do arquivo: a ocorrência das chaves depende dela.
func unmarshalPortable(data []byte, opts formatters.Options, info versionInfo) (dto.Collection, error) {
	if opts.StrictSource && !formatters.AliasSource(opts.Source(), info.SourceLang) {
		return nil, fmt.Errorf("json: artefato declara source_lang=%q, incompatível com source=%q da config (re-exporte)", info.SourceLang, opts.Source())
	}
	var raw map[string]v3Entry
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	sourceLang := info.SourceLang
	if sourceLang == "" {
		sourceLang = opts.Source()
	}
	c := make(dto.Collection, len(raw))
	for _, id := range sortedKeys(raw) {
		entry := raw[id]
		rows := make([]dto.TextRow, 0, len(entry.Rows))
		for _, vr := range entry.Rows {
			text := make(map[string]string)
			row := dto.TextRow{
				Index:     vr.Index,
				Key:       vr.Key,
				Name:      vr.Name,
				Character: vr.Character,
				Kind:      vr.Kind,
				Source:    vr.Source,
				Target:    vr.Target,
				Text:      text,
			}
			if vr.Source != "" {
				text[sourceLang] = vr.Source
				row.Hash = map[string]string{sourceLang: hash.Sum64Hex(vr.Source)}
			}
			for lang, t := range vr.Text {
				if lang == sourceLang || t == "" {
					continue
				}
				if row.Text == nil {
					row.Text = make(map[string]string)
				}
				row.Text[lang] = t
				if row.Hash == nil {
					row.Hash = make(map[string]string)
				}
				row.Hash[lang] = hash.Sum64Hex(t)
			}
			rows = append(rows, row)
		}
		entry.Metadata.Metadata = entry.Metadata.Metadata.WithRowCount(len(rows))
		c[id] = dto.FileEntry{Metadata: entry.Metadata.Metadata, Rows: rows}
	}
	for k, entry := range c {
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		c[k] = entry
	}
	return c, nil
}

func sortedKeys(m map[string]v3Entry) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
