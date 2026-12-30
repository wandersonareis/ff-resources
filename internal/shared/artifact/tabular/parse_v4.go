package tabular

// v4: uma linha por (row, idioma) com a chave gtk1 na primeira coluna e o
// texto literal na segunda. O gtk1 carrega path/order/hash/raw/locale/par, então
// a leitura agrupa as linhas pela chave SEM locale/hash/par (as linhas de
// idioma da mesma row compartilham o resto) e remonta a row do DTO: o idioma
// source vira Text/Source, o dst vira Target e os demais viram referências.

import (
	"fmt"
	"sort"
	"strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// maxInt é o maior int da plataforma (order do gtk1 é uint64).
const maxInt = int(^uint(0) >> 1)

// v4Coord é a identidade de uma row na v4: tudo da chave menos locale, xxh64 e
// par (que variam entre as linhas de idioma da mesma row).
type v4Coord struct {
	title    string
	version  string
	platform string
	part     string
	path     string
	variant  string
	raw      string
	order    uint64
}

func v4CoordOf(k textkey.Key) v4Coord {
	return v4Coord{
		title:    k.Title,
		version:  k.Version,
		platform: k.Platform,
		part:     k.Part,
		path:     k.Path,
		variant:  k.Variant,
		raw:      k.Raw,
		order:    k.Order,
	}
}

// v4Line é uma linha de dados v4 já decodificada.
type v4Line struct {
	key       textkey.Key
	text      string
	divergent bool
	line      int
}

// ParseV4 reconstrói a Collection da gramática v4.
func ParseV4(rows []Row, opts formatters.Options) (dto.Collection, error) {
	c, _, err := ParseV4Info(rows, opts)
	return c, err
}

// ParseV4Info é ParseV4 devolvendo o DocumentInfo (versão 4 e o par declarado
// pelo gtk1, quando houver). Linha sem key ou com key que não é gtk1 é ERRO:
// v4 malformada não pode ser reinterpretada como legado.
func ParseV4Info(rows []Row, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	info := formatters.DocumentInfo{FormatVersion: int(V4)}
	groups := make(map[v4Coord][]v4Line)
	var order []v4Coord
	pairSrc, pairDst := "", ""
	for _, r := range rows {
		if len(r.Fields) == 0 {
			continue
		}
		if len(r.Fields) < 2 {
			return nil, formatters.DocumentInfo{}, fmt.Errorf("linha %d: v4 exige as colunas key,text", r.Line)
		}
		raw := strings.TrimSpace(r.Fields[ColV4Key])
		if raw == "" {
			return nil, formatters.DocumentInfo{}, fmt.Errorf("linha %d: v4 sem a chave gtk1", r.Line)
		}
		k, err := textkey.Parse(raw)
		if err != nil {
			return nil, formatters.DocumentInfo{}, fmt.Errorf("linha %d: chave v4 não é gtk1: %w", r.Line, err)
		}
		if k.HasPair() {
			src, dst := *k.Src, *k.Dst
			if pairSrc == "" {
				pairSrc, pairDst = src, dst
			} else if pairSrc != src || pairDst != dst {
				return nil, formatters.DocumentInfo{}, fmt.Errorf(
					"linha %d: par src/dst inconsistente (%s→%s e %s→%s)", r.Line, pairSrc, pairDst, src, dst)
			}
		}
		if info.Platform == "" {
			info.Platform = k.Platform
		}
		divergent := len(r.Fields) > ColV4Divergent && strings.TrimSpace(r.Fields[ColV4Divergent]) == "true"
		coord := v4CoordOf(k)
		if _, ok := groups[coord]; !ok {
			order = append(order, coord)
		}
		groups[coord] = append(groups[coord], v4Line{key: k, text: r.Fields[ColV4Text], divergent: divergent, line: r.Line})
	}

	type entryScope struct {
		part    string
		variant string
		path    string
	}
	entries := make(map[entryScope]*dto.FileEntry)
	for _, coord := range order {
		if coord.order > uint64(maxInt) {
			return nil, formatters.DocumentInfo{}, fmt.Errorf("order %d da chave gtk1 não cabe em int", coord.order)
		}
		row := dto.TextRow{
			Index: int(coord.order),
			Name:  coord.raw,
			Text:  make(map[string]string),
			Hash:  make(map[string]string),
		}
		seen := make(map[string]bool, len(groups[coord]))
		sourceKey, targetKey, firstKey := "", "", ""
		for _, ln := range groups[coord] {
			locale := ln.key.Locale
			if seen[locale] {
				return nil, formatters.DocumentInfo{}, fmt.Errorf(
					"linha %d: lang %q repetido na row %q[%d]", ln.line, locale, coord.path, coord.order)
			}
			seen[locale] = true
			if ln.divergent {
				row.Divergent = true
			}
			switch {
			case ln.key.HasPair() && locale == *ln.key.Src:
				row.Text[locale] = ln.text
				row.Source = ln.text
				row.Hash[locale] = ln.key.XXH64
				sourceKey = ln.key.String()
			case ln.key.HasPair() && locale == *ln.key.Dst:
				row.Target = ln.text
				row.Hash[locale] = ln.key.XXH64
				targetKey = ln.key.String()
				row.SetArtifactLine(ln.line)
			default:
				row.Text[locale] = ln.text
				row.Hash[locale] = ln.key.XXH64
				if firstKey == "" {
					firstKey = ln.key.String()
				}
			}
		}
		// A chave da row é a do lado source; sem source, a do target.
		switch {
		case sourceKey != "":
			row.Key = sourceKey
		case targetKey != "":
			row.Key = targetKey
		default:
			row.Key = firstKey
		}
		// A chave da Collection separa (part, variante, path): o mesmo path de
		// unidade em parts/variantes diferentes é uma entrada distinta, mas as
		// rows de plataformas diferentes do mesmo escopo ficam juntas.
		scope := entryScope{part: coord.part, variant: coord.variant, path: coord.path}
		entry := entries[scope]
		if entry == nil {
			entry = &dto.FileEntry{Metadata: dto.Metadata{Key: coord.path}}
			entries[scope] = entry
		}
		entry.Rows = append(entry.Rows, row)
	}

	scopes := make([]entryScope, 0, len(entries))
	for scope := range entries {
		scopes = append(scopes, scope)
	}
	sort.Slice(scopes, func(i, j int) bool {
		if scopes[i].part != scopes[j].part {
			return scopes[i].part < scopes[j].part
		}
		if scopes[i].variant != scopes[j].variant {
			return scopes[i].variant < scopes[j].variant
		}
		return scopes[i].path < scopes[j].path
	})
	c := make(dto.Collection, len(entries))
	used := make(map[string]bool, len(entries))
	for _, scope := range scopes {
		path := scope.path
		entry := entries[scope]
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		entry.Metadata = entry.Metadata.WithRowCount(len(entry.Rows))
		id := entryIDFromPath(path)
		entry.Metadata.ID = id
		key := id
		if used[key] {
			// Mesmo basename em outro path/part/variante: a chave da Collection
			// vira o escopo completo (part[_variante]/path) para não fundir.
			key = scopeExportKey(scope.part, scope.variant, path)
			for used[key] {
				key += "#"
			}
		}
		used[key] = true
		c[key] = *entry
	}
	if pairSrc != "" {
		info.SourceLang, info.TargetLang = pairSrc, pairDst
		info.Declared = true
	}
	return c, info, nil
}

// scopeExportKey é a chave única de fallback de uma entrada v4 quando o id
// (basename) colide: "part"]_variant[/path".
func scopeExportKey(part, variant, path string) string {
	prefix := strings.TrimSpace(part)
	if variant = strings.TrimSpace(variant); variant != "" {
		if prefix == "" {
			prefix = "_" + variant
		} else {
			prefix += "_" + variant
		}
	}
	if prefix == "" {
		return path
	}
	return prefix + "/" + path
}

// entryIDFromPath deriva o id da entrada do path do gtk1: basename sem
// extensão (a mesma convenção da coluna id da v3). Path vazio vira "artifact".
func entryIDFromPath(path string) string {
	p := strings.ReplaceAll(strings.TrimSpace(path), "\\", "/")
	p = strings.TrimSuffix(p, "/")
	if i := strings.LastIndex(p, "/"); i >= 0 {
		p = p[i+1:]
	}
	if i := strings.LastIndex(p, "."); i > 0 {
		p = p[:i]
	}
	if p == "" {
		return "artifact"
	}
	return p
}
