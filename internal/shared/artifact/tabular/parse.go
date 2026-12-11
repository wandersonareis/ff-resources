package tabular

import (
	"fmt"
	"strconv"
	"strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

// Row é uma linha de dados já decodificada do transporte (CSV/XLSX), com a
// linha FÍSICA do artefato (1-based) para o diagnóstico do import.
type Row struct {
	Fields []string
	Line   int
}

// ParseV1 reconstrói a Collection da gramática antiga: source/target vêm das
// colunas de texto (preenchidas na linha do idioma fonte).
func ParseV1(rows []Row, opts formatters.Options) (dto.Collection, error) {
	c := make(dto.Collection)
	table := make(map[string]string) // hashHex bare -> texto canonical (fonte)

	// Primeira passada: definições canônicas do idioma fonte.
	for _, r := range rows {
		if len(r.Fields) < ColCount {
			continue
		}
		lang := r.Fields[ColLang]
		hashHex, _ := hash.Strip(r.Fields[ColHash])
		text := r.Fields[ColText]
		divergent := r.Fields[ColV1Divergent] == "true"
		if lang == opts.Source() && !divergent && text != "" && !hash.IsRef(text) {
			if _, exists := table[hashHex]; !exists {
				table[hashHex] = text
			}
		}
	}

	// Segunda passada: constrói a Collection mesclando os idiomas da row.
	for _, r := range rows {
		if len(r.Fields) < ColCount {
			continue
		}
		rec := r.Fields
		key := strings.TrimSpace(rec[ColKey])
		if key == "" {
			return nil, fmt.Errorf("linha sem metadata.key (re-exporte o arquivo no formato atual)")
		}
		id := rec[ColID]
		name := rec[ColName]
		index, _ := strconv.Atoi(rec[ColIndex])
		lang := rec[ColLang]
		hashHex, hasPrefix := hash.Strip(rec[ColHash])
		if !hasPrefix && hashHex != "" {
			return nil, fmt.Errorf("hash %q sem prefixo $ (re-exporte o arquivo no formato atual)", rec[ColHash])
		}
		text := rec[ColText]
		source := rec[ColV1Source]
		target := rec[ColV1Target]
		divergent := rec[ColV1Divergent] == "true"
		if text == "" && source == "" && target == "" {
			continue
		}
		if refHash, isRef := hash.Strip(text); isRef {
			if canonical, ok := table[refHash]; ok {
				text = canonical
			}
		}

		entry, ok := c[id]
		if !ok {
			entry = dto.FileEntry{
				Metadata: dto.Metadata{Key: key, ID: id},
				Rows:     make([]dto.TextRow, 0),
			}
		}

		hashMap := make(map[string]string)
		textMap := make(map[string]string)
		for i := range entry.Rows {
			if formatters.RowMatches(entry.Rows[i], index, name, opts) {
				hashMap = entry.Rows[i].Hash
				textMap = entry.Rows[i].Text
				break
			}
		}
		if hashMap == nil {
			hashMap = make(map[string]string)
		}
		if textMap == nil {
			textMap = make(map[string]string)
		}
		hashMap[lang] = hashHex
		textMap[lang] = text

		row := dto.TextRow{
			Index:     index,
			Name:      name,
			Hash:      hashMap,
			Text:      textMap,
			Divergent: divergent,
			Source:    source,
			Target:    target,
		}
		if opts.IdentityOf() == dto.IdentityKey {
			row.Key = name
		}
		row.SetArtifactLine(r.Line)
		entry.Rows = replaceRow(entry.Rows, row, opts)
		c[id] = entry
	}
	for k, entry := range c {
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		c[k] = entry
	}
	return c, nil
}

// ParseV2 reconstrói a Collection da gramática nova: os booleanos source/target
// de no máximo uma linha declaram os idiomas; a linha do fonte preenche
// Text/Source e a do alvo preenche Target (nunca Text).
func ParseV2(rows []Row, opts formatters.Options) (dto.Collection, error) {
	c, _, err := ParseV2Info(rows, opts)
	return c, err
}

func ParseV2Info(rows []Row, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	return parseV2Info(rows, opts, false)
}

// ParseV3 reconstrói a Collection da gramática v3 (v2 + coluna row_key).
func ParseV3(rows []Row, opts formatters.Options) (dto.Collection, error) {
	c, _, err := ParseV3Info(rows, opts)
	return c, err
}

func ParseV3Info(rows []Row, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	return parseV2Info(rows, opts, true)
}

func parseV2Info(rows []Row, opts formatters.Options, withKey bool) (dto.Collection, formatters.DocumentInfo, error) {
	version := V2
	if withKey {
		version = V3
	}
	srcLang, trgLang := "", ""
	srcCount, trgCount := 0, 0
	for _, r := range rows {
		if len(r.Fields) < ColCount {
			continue
		}
		if r.Fields[ColV2Source] == "true" {
			srcCount++
			if srcLang == "" {
				srcLang = r.Fields[ColLang]
			}
		}
		if r.Fields[ColV2Target] == "true" {
			trgCount++
			if trgLang == "" {
				trgLang = r.Fields[ColLang]
			}
		}
	}
	if srcCount > 1 {
		return nil, formatters.DocumentInfo{}, fmt.Errorf("mais de uma linha source=true; corrija manualmente")
	}
	if trgCount > 1 {
		return nil, formatters.DocumentInfo{}, fmt.Errorf("mais de uma linha target=true; corrija manualmente")
	}
	if srcLang != "" && trgLang != "" && srcLang == trgLang {
		return nil, formatters.DocumentInfo{}, fmt.Errorf("source e target são o mesmo idioma (%q)", srcLang)
	}
	if opts.StrictSource && srcLang != "" && !formatters.AliasSource(opts.Source(), srcLang) {
		return nil, formatters.DocumentInfo{}, fmt.Errorf("artefato declara source=%q, incompatível com source=%q da config (re-exporte)", srcLang, opts.Source())
	}

	// Definições canônicas do idioma fonte (para resolver refs "$hash").
	table := make(map[string]string)
	for _, r := range rows {
		if len(r.Fields) < ColCount || srcLang == "" || r.Fields[ColLang] != srcLang {
			continue
		}
		hashHex, _ := hash.Strip(r.Fields[ColHash])
		text := r.Fields[ColText]
		if r.Fields[ColV2Divergent] == "true" || text == "" || hash.IsRef(text) {
			continue
		}
		if _, exists := table[hashHex]; !exists {
			table[hashHex] = text
		}
	}

	c := make(dto.Collection)
	seenLangs := make(map[string]map[string]bool)
	for _, r := range rows {
		if len(r.Fields) < ColCount {
			continue
		}
		rec := r.Fields
		key := strings.TrimSpace(rec[ColKey])
		if key == "" {
			return nil, formatters.DocumentInfo{}, fmt.Errorf("linha sem metadata.key (re-exporte o arquivo no formato atual)")
		}
		id := rec[ColID]
		name := rec[ColName]
		index, _ := strconv.Atoi(rec[ColIndex])
		lang := rec[ColLang]
		hashHex, hasPrefix := hash.Strip(rec[ColHash])
		if !hasPrefix && hashHex != "" {
			return nil, formatters.DocumentInfo{}, fmt.Errorf("hash %q sem prefixo $ (re-exporte o arquivo no formato atual)", rec[ColHash])
		}
		text := rec[ColText]
		if refHash, isRef := hash.Strip(text); isRef {
			if canonical, ok := table[refHash]; ok {
				text = canonical
			}
		}

		// Um lang por row: duas linhas do mesmo idioma são ambíguas. A chave
		// segue a MESMA identidade do RowMatches (Key ou Index+Name).
		rowKey := id + "\x00" + name
		if opts.IdentityOf() != dto.IdentityKey {
			rowKey += "\x00" + strconv.Itoa(index)
		}
		if seenLangs[rowKey] == nil {
			seenLangs[rowKey] = make(map[string]bool)
		}
		if seenLangs[rowKey][lang] {
			return nil, formatters.DocumentInfo{}, fmt.Errorf("lang %q repetido na row %s[%d] (corrija manualmente)", lang, name, index)
		}
		seenLangs[rowKey][lang] = true

		entry, ok := c[id]
		if !ok {
			entry = dto.FileEntry{
				Metadata: dto.Metadata{Key: key, ID: id},
				Rows:     make([]dto.TextRow, 0),
			}
		}

		var hashMap, textMap map[string]string
		var source, target, rowKeyValue string
		var divergent bool
		for i := range entry.Rows {
			if formatters.RowMatches(entry.Rows[i], index, name, opts) {
				hashMap = entry.Rows[i].Hash
				textMap = entry.Rows[i].Text
				source = entry.Rows[i].Source
				target = entry.Rows[i].Target
				divergent = entry.Rows[i].Divergent
				rowKeyValue = entry.Rows[i].Key
				break
			}
		}
		if withKey && len(rec) > ColRowKey {
			if k := strings.TrimSpace(rec[ColRowKey]); k != "" {
				rowKeyValue = k
			}
		}
		if hashMap == nil {
			hashMap = make(map[string]string)
		}
		if textMap == nil {
			textMap = make(map[string]string)
		}

		row := dto.TextRow{
			Index:     index,
			Name:      name,
			Hash:      hashMap,
			Text:      textMap,
			Source:    source,
			Target:    target,
			Divergent: divergent,
		}
		if opts.IdentityOf() == dto.IdentityKey {
			row.Key = name
			if rowKeyValue != "" {
				row.Key = rowKeyValue
			}
		} else {
			row.Key = rowKeyValue
		}
		switch {
		case srcLang != "" && lang == srcLang:
			row.Text[srcLang] = text
			row.Source = text
			row.Hash[lang] = hashHex
			row.Divergent = rec[ColV2Divergent] == "true"
		case trgLang != "" && lang == trgLang:
			row.Target = text
			row.Hash[lang] = hashHex
		default:
			row.Text[lang] = text
			row.Hash[lang] = hashHex
		}
		row.SetArtifactLine(r.Line)
		entry.Rows = replaceRow(entry.Rows, row, opts)
		c[id] = entry
	}
	for k, entry := range c {
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		c[k] = entry
	}
	return c, formatters.DocumentInfo{
		FormatVersion: int(version),
		SourceLang:    srcLang,
		TargetLang:    trgLang,
		Declared:      srcLang != "" && trgLang != "",
	}, nil
}

// replaceRow remove a row de mesma identidade e insere a nova, reordenando.
func replaceRow(rows []dto.TextRow, row dto.TextRow, opts formatters.Options) []dto.TextRow {
	out := make([]dto.TextRow, 0, len(rows)+1)
	for i := range rows {
		if !formatters.RowMatches(rows[i], row.Index, row.Name, opts) {
			out = append(out, rows[i])
		}
	}
	out = append(out, row)
	dto.SortRowsBy(out, opts.IdentityOf())
	return out
}
