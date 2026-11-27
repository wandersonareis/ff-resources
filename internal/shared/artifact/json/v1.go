package json

import (
	"encoding/json"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	logging "ffresources/internal/shared/logging"
)

// marshalV1 é a gramática ANTIGA: `source`/`target` são campos de conteúdo da
// row e os textos de jogo (incluindo o fonte) vivem em `text`. O export não a
// usa mais (grava só v2); fica para fixtures/testes de compatibilidade.
func marshalV1(c dto.Collection, opts formatters.Options) ([]byte, error) {
	filter := langSet(opts.Languages)
	seen := make(map[string]string) // hashHex bare -> texto (só fonte)
	ordered := make(map[string]dto.FileEntry, len(c))
	for _, k := range c.SortedKeys() {
		entry := c[k]
		rows := make([]dto.TextRow, 0, len(entry.Rows))
		for _, row := range entry.Rows {
			r := dto.TextRow{Index: row.Index, Key: row.Key, Character: row.Character, Kind: row.Kind, Name: row.Name}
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
			r.Source = row.Source
			r.Target = row.Target
			if t := r.Text[opts.Source()]; opts.DedupEnabled() && !row.Divergent && hash.IsDedupEligible(t) {
				if h, _ := hash.Strip(r.Hash[opts.Source()]); h != "" {
					if _, ok := seen[h]; ok {
						r.Text[opts.Source()] = hash.Prefix(h)
					} else {
						seen[h] = t
					}
				}
			}
			rows = append(rows, r)
		}
		dto.SortRowsBy(rows, opts.IdentityOf())
		entry.Rows = rows
		ordered[k] = entry
	}
	return marshalNoEscape(ordered)
}

// unmarshalV1 lê a gramática antiga. O hash é ponteiro opaco: refs "$hash" são
// resolvidas pela tabela do próprio arquivo; literal diferente sob o mesmo hash
// vira Divergent.
func unmarshalV1(data []byte, opts formatters.Options) (dto.Collection, error) {
	var c dto.Collection
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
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
			t := row.Text[opts.Source()]
			ref, isRef := hash.Strip(t)
			if isRef && ref == row.Hash[opts.Source()] {
				continue
			}
			if own := row.Hash[opts.Source()]; own != "" && t != "" {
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
			t := row.Text[opts.Source()]
			ref, isRef := hash.Strip(t)
			if !isRef || ref != row.Hash[opts.Source()] {
				continue
			}
			if v, ok := table[ref]; ok {
				row.Text[opts.Source()] = v
			} else {
				logging.Verbose("orphan dedup reference %q kept as-is", t)
			}
		}
		c[k] = entry
	}
	for k, entry := range c {
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		c[k] = entry
	}
	return c, nil
}
