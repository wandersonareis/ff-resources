package tabular

import (
	"sort"
	"strconv"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

// BuildV1 devolve as linhas de DADOS (sem header) da gramática antiga: uma por
// (row, idioma), com source/target de TEXTO na linha do idioma fonte.
func BuildV1(c dto.Collection, opts formatters.Options) [][]string {
	seen := make(map[string]string) // hashHex bare -> texto (só idioma fonte)
	out := make([][]string, 0)
	for _, k := range c.SortedKeys() {
		entry := c[k]
		key, id := EntryColumns(entry, k)
		for _, row := range opts.SortedRows(entry.Rows) {
			name := formatters.RowIdentityName(row, opts)
			source := formatters.RowSourceText(row, opts)
			if source == "" && row.Target == "" {
				continue // sem o idioma-fonte a row não existe no artefato
			}
			for _, lang := range rowLangsV1(row, opts) {
				if source == "" && lang != opts.Source() {
					continue // referências não saem sem o idioma-fonte
				}
				text := row.Text[lang]
				if text == "" && !formatters.HasSourceTarget(row, lang, opts) {
					continue
				}
				h := row.Hash[lang]
				if h == "" {
					h = hash.Sum64Hex(text)
				}
				value := text
				if opts.DedupEnabled() && lang == opts.Source() && !row.Divergent && hash.IsDedupEligible(text) {
					if _, dup := seen[h]; dup {
						value = hash.Prefix(h)
					} else {
						seen[h] = text
					}
				}
				divergent := "false"
				if row.Divergent {
					divergent = "true"
				}
				source, target := formatters.SourceTarget(row, lang, opts)
				out = append(out, []string{
					key, id, name, strconv.Itoa(row.Index), lang,
					hash.Prefix(h), value, source, target, divergent,
				})
			}
		}
	}
	return out
}

// BuildV2 devolve as linhas de DADOS (sem header) da gramática nova. Cada row
// emite o fonte e as referências em ordem alfabética e, por último, a linha do
// alvo (sempre literal). O primeiro fonte emitido leva source=true e o primeiro
// alvo leva target=true (declaração do arquivo); as demais linhas ficam false.
func BuildV2(c dto.Collection, opts formatters.Options) [][]string {
	return buildRows(c, opts, false)
}

// BuildV3 é a v2 + a coluna row_key no fim de cada linha (a chave estável da
// row, preenchida no export por builders.AssignSourceKeys).
func BuildV3(c dto.Collection, opts formatters.Options) [][]string {
	return buildRows(c, opts, true)
}

func buildRows(c dto.Collection, opts formatters.Options, withKey bool) [][]string {
	seen := make(map[string]string) // hashHex bare -> texto (só idioma fonte)
	out := make([][]string, 0)
	sourceAllowed := opts.Includes(opts.Source())
	// v3 sempre grava o par source/target (a chave e a referência precisam
	// dele); o filtro de idiomas corta só as referências extras.
	includeSource := sourceAllowed || withKey
	sourceDeclared, targetDeclared := false, false
	for _, k := range c.SortedKeys() {
		entry := c[k]
		key, id := EntryColumns(entry, k)
		for _, row := range opts.SortedRows(entry.Rows) {
			name := formatters.RowIdentityName(row, opts)
			src := formatters.RowSourceText(row, opts)
			if src == "" && row.Target == "" {
				continue // sem o idioma-fonte a row não existe no artefato
			}
			langs := make([]string, 0)
			if src != "" {
				langs = rowLangsV2(row, opts)
			}
			// O fonte é emitido quando há texto OU quando há alvo (mesmo com
			// original vazio): a linha do fonte é a declaração source=true e o
			// alvo precisa dela para existir no arquivo.
			if includeSource && (src != "" || row.Target != "") {
				langs = append(langs, opts.Source())
				sort.Strings(langs)
			}
			for _, lang := range langs {
				if lang == opts.Source() {
					h := row.Hash[lang]
					if h == "" {
						h = hash.Sum64Hex(src)
					}
					value := src
					if opts.DedupEnabled() && !row.Divergent && hash.IsDedupEligible(src) {
						if _, dup := seen[h]; dup {
							value = hash.Prefix(h)
						} else {
							seen[h] = src
						}
					}
					divergent := "false"
					if row.Divergent {
						divergent = "true"
					}
					isSource := "false"
					if !sourceDeclared {
						isSource = "true"
						sourceDeclared = true
					}
					out = append(out, withRowKey([]string{
						key, id, name, strconv.Itoa(row.Index), lang,
						hash.Prefix(h), value, divergent, isSource, "false",
					}, row.Key, withKey))
					continue
				}
				text := row.Text[lang]
				if text == "" {
					continue
				}
				h := row.Hash[lang]
				if h == "" {
					h = hash.Sum64Hex(text)
				}
				out = append(out, withRowKey([]string{
					key, id, name, strconv.Itoa(row.Index), lang,
					hash.Prefix(h), text, "false", "false", "false",
				}, row.Key, withKey))
			}
			if includeSource && row.Target != "" {
				th := hash.Sum64Hex(row.Target)
				isTarget := "false"
				if !targetDeclared {
					isTarget = "true"
					targetDeclared = true
				}
				out = append(out, withRowKey([]string{
					key, id, name, strconv.Itoa(row.Index), opts.Target(),
					hash.Prefix(th), row.Target, "false", "false", isTarget,
				}, row.Key, withKey))
			}
		}
	}
	return out
}

// withRowKey acrescenta a coluna row_key (v3) à linha de dados.
func withRowKey(rec []string, key string, withKey bool) []string {
	if !withKey {
		return rec
	}
	return append(rec, key)
}

// BuildV4 devolve as linhas de DADOS da gramática v4: uma por (row, idioma),
// com a chave gtk1 daquele idioma e o texto LITERAL (sem dedup "$hash" — o
// gtk1 já carrega o hash). A ordem por row é a da v3: idiomas de jogo em ordem
// alfabética (o fonte incluído quando tem texto) e o alvo por último. A linha
// do fonte só sai com texto; sem fonte, a do alvo carrega a chave do alvo.
func BuildV4(c dto.Collection, opts formatters.Options) ([][]string, error) {
	out := make([][]string, 0)
	for _, k := range c.SortedKeys() {
		entry := c[k]
		for _, row := range opts.SortedRows(entry.Rows) {
			source := formatters.RowSourceText(row, opts)
			if source == "" && row.Target == "" {
				continue // sem o idioma-fonte a row não existe no artefato
			}
			langs := make([]string, 0)
			if source != "" {
				langs = rowLangsV2(row, opts)
				langs = append(langs, opts.Source())
				sort.Strings(langs)
			}
			for _, lang := range langs {
				text := row.Text[lang]
				if lang == opts.Source() {
					text = source
				}
				if text == "" {
					continue
				}
				key, err := formatters.KeyForRow(entry, row, lang, opts)
				if err != nil {
					return nil, err
				}
				out = append(out, []string{key, text, boolText(row.Divergent)})
			}
			if row.Target != "" && opts.Target() != opts.Source() {
				key, err := formatters.KeyForRow(entry, row, opts.Target(), opts)
				if err != nil {
					return nil, err
				}
				out = append(out, []string{key, row.Target, boolText(row.Divergent)})
			}
		}
	}
	return out, nil
}

// boolText é o "true"/"false" das colunas booleanas.
func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
