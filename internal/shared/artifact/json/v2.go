package json

import (
	"encoding/json"
	"fmt"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	logging "ffresources/internal/shared/logging"
)

// jsonEntry é a entrada do artefato v2. A metadata declara a versão e o par
// source/target; a row NÃO tem campos de conteúdo source/target.
type jsonEntry struct {
	Metadata jsonMetadata           `json:"metadata"`
	Rows     []dto.TextRow          `json:"rows"`
	Refs     map[string]dto.RefLink `json:"refs,omitempty"`
}

// jsonMetadata é a metadata do artefato v2: os campos neutros do DTO mais a
// declaração do formato (sem tocar em dto.Metadata).
type jsonMetadata struct {
	dto.Metadata
	FormatVersion int    `json:"format_version,omitempty"`
	SourceLang    string `json:"source_lang,omitempty"`
	TargetLang    string `json:"target_lang,omitempty"`
}

// MarshalV2 é o writer da gramática v2 (metadata + text/hash + dedup),
// mantido para testes/fixtures de compatibilidade. O APP GRAVA v3; use
// Marshal/MarshalOptions para o formato atual.
func MarshalV2(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return marshalV2(c, opts)
}

// marshalV2 grava o formato novo: a tradução entra no próprio `text`, no
// idioma alvo (sempre literal), e o `metadata` declara source_lang/target_lang.
func marshalV2(c dto.Collection, opts formatters.Options) ([]byte, error) {
	sourceLang, targetLang := opts.Source(), opts.Target()
	if sourceLang == targetLang {
		return nil, fmt.Errorf("json: source e target são o mesmo idioma (%q)", sourceLang)
	}
	filter := langSet(opts.Languages)
	seen := make(map[string]string) // hashHex bare -> texto (só fonte)
	sourceAllowed := opts.Includes(sourceLang)

	ordered := make(map[string]jsonEntry, len(c))
	for _, k := range c.SortedKeys() {
		entry := c[k]
		rows := make([]dto.TextRow, 0, len(entry.Rows))
		for _, row := range entry.Rows {
			sourceText := row.Source
			if sourceText == "" {
				sourceText = row.Text[sourceLang]
			}
			if sourceText == "" && row.Target == "" {
				continue // sem o idioma-fonte a row não existe no artefato
			}
			r := dto.TextRow{Index: row.Index, Key: row.Key, Character: row.Character, Kind: row.Kind, Name: row.Name}
			if sourceText != "" {
				if row.Hash != nil {
					r.Hash = make(map[string]string, len(row.Hash))
					for lang, h := range row.Hash {
						if filter != nil && !filter[lang] {
							continue
						}
						r.Hash[lang] = hash.Prefix(h)
					}
				}
				if row.Text != nil {
					r.Text = make(map[string]string, len(row.Text))
					for lang, t := range row.Text {
						if filter != nil && !filter[lang] {
							continue
						}
						r.Text[lang] = t
					}
				}
				// O fonte pode viver em row.Source quando Text não o traz.
				if sourceAllowed && row.Source != "" {
					if r.Text == nil {
						r.Text = make(map[string]string)
					}
					if _, ok := r.Text[sourceLang]; !ok {
						r.Text[sourceLang] = row.Source
					}
					if r.Hash == nil {
						r.Hash = make(map[string]string)
					}
					if _, ok := r.Hash[sourceLang]; !ok {
						r.Hash[sourceLang] = hash.Prefix(hash.Sum64Hex(row.Source))
					}
				}
				// Dedup só no idioma fonte.
				if t := r.Text[sourceLang]; opts.DedupEnabled() && !row.Divergent && hash.IsDedupEligible(t) {
					if h, _ := hash.Strip(r.Hash[sourceLang]); h != "" {
						if _, ok := seen[h]; ok {
							r.Text[sourceLang] = hash.Prefix(h)
						} else {
							seen[h] = t
						}
					}
				}
			}
			// Alvo no mapa de textos, sempre literal (nunca vira ref).
			if sourceAllowed && row.Target != "" {
				if r.Text == nil {
					r.Text = make(map[string]string)
				}
				if r.Hash == nil {
					r.Hash = make(map[string]string)
				}
				r.Text[targetLang] = row.Target
				r.Hash[targetLang] = hash.Prefix(hash.Sum64Hex(row.Target))
			}
			rows = append(rows, r)
		}
		dto.SortRowsBy(rows, opts.IdentityOf())
		entry.Metadata = entry.Metadata.WithRowCount(len(rows))
		entry.Rows = rows
		ordered[k] = jsonEntry{
			Metadata: jsonMetadata{
				Metadata:      entry.Metadata,
				FormatVersion: formatVersionV2,
				SourceLang:    sourceLang,
				TargetLang:    targetLang,
			},
			Rows: rows,
			Refs: entry.Refs,
		}
	}
	return marshalNoEscape(ordered)
}

// unmarshalV2 lê o formato novo: `text[target_lang]` vira Target e sai de
// Text; `text[source_lang]` vira Source/Text[source]; os demais idiomas ficam
// em Text. O dedup do source é resolvido pela tabela do arquivo.
func unmarshalV2(data []byte, opts formatters.Options, info versionInfo) (dto.Collection, error) {
	if opts.StrictSource && !formatters.AliasSource(opts.Source(), info.SourceLang) {
		return nil, fmt.Errorf("json: artefato declara source_lang=%q, incompatível com source=%q da config (re-exporte)", info.SourceLang, opts.Source())
	}
	var c dto.Collection
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	sourceLang, targetLang := info.SourceLang, info.TargetLang
	table := make(map[string]string)
	for _, k := range c.SortedKeys() {
		entry := c[k]
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		for i := range entry.Rows {
			row := &entry.Rows[i]
			for lang, h := range row.Hash {
				bare, _ := hash.Strip(h)
				row.Hash[lang] = bare
			}
			if targetLang != "" {
				if target, ok := row.Text[targetLang]; ok {
					row.Target = target
					delete(row.Text, targetLang)
				}
			}
			t := row.Text[sourceLang]
			ref, isRef := hash.Strip(t)
			if isRef && ref == row.Hash[sourceLang] {
				continue
			}
			if own := row.Hash[sourceLang]; own != "" && t != "" {
				if canonical, exists := table[own]; !exists {
					table[own] = t
				} else if canonical != t {
					row.Divergent = true
				}
			}
		}
		c[k] = entry
	}
	for _, k := range c.SortedKeys() {
		entry := c[k]
		for i := range entry.Rows {
			row := &entry.Rows[i]
			t := row.Text[sourceLang]
			ref, isRef := hash.Strip(t)
			if isRef && ref == row.Hash[sourceLang] {
				if v, ok := table[ref]; ok {
					row.Text[sourceLang] = v
				} else {
					logging.Verbose("json: orphan dedup reference %q kept as-is", t)
				}
			}
			row.Source = row.Text[sourceLang]
		}
		c[k] = entry
	}
	for k, entry := range c {
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		c[k] = entry
	}
	return c, nil
}
