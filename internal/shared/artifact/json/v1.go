package json

import (
	"encoding/json"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	logging "ffresources/internal/shared/logging"
)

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
