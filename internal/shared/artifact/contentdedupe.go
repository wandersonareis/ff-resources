package formatters

// Dedupe de CONTEÚDO v2 sobre uma Collection já deduplicada por plataforma:
// cada escopo (title+version+part) tem o seu ContentPool, indexado por
// (locale canônico, xxh64) — jogos, versões e parts nunca compartilham pool.
// As chaves não são reduzidas: o pool interna o texto e valida colisões de
// hash; os formatters que suportam refs (`$hash` em .strings/CSV/XLSX) são
// quem colapsa o literal repetido na serialização.

import (
	"fmt"
	"sort"
	"strings"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

// ContentDedupeStats resume o passe de dedupe de conteúdo.
type ContentDedupeStats struct {
	// UniqueContents é o total de tuplas (locale, hash) no pool.
	UniqueContents int
	// Refs é o número de ocorrências que viraram referência ao pool.
	Refs int
	// Literals é o número de primeiras ocorrências literais.
	Literals int
}

// DedupeContentCollection passa o ContentPool v2 em cada row da Collection.
// step é chamado uma vez por row processada (para o progresso); pode ser nil.
func DedupeContentCollection(c dto.Collection, sourceLang, targetLang string, step func()) (ContentDedupeStats, []string) {
	var st ContentDedupeStats
	var warnings []string
	source := textkey.CanonicalLocale(sourceLang)
	target := textkey.CanonicalLocale(targetLang)
	type scope struct{ title, version, part string }
	pools := map[scope]*textkey.ContentPool{}
	for _, ek := range c.SortedKeys() {
		for _, row := range c[ek].Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				if step != nil {
					step()
				}
				continue
			}
			sc := scope{title: k.Title, version: k.Version, part: k.Part}
			pool := pools[sc]
			if pool == nil {
				pool = textkey.NewContentPool()
				pools[sc] = pool
			}
			texts := map[string]string{}
			if row.Source != "" {
				texts[source] = row.Source
			}
			if row.Target != "" {
				texts[target] = row.Target
			}
			for lang, text := range row.Text {
				if text == "" {
					continue
				}
				texts[textkey.CanonicalLocale(lang)] = text
			}
			for lang, text := range texts {
				h := hash.Sum64Hex(text)
				cell, ierr := pool.Intern(lang, h, text)
				if ierr != nil {
					warnings = append(warnings, fmt.Sprintf("%s: %v", k.String(), ierr))
					continue
				}
				if cell.IsRef() {
					st.Refs++
				} else {
					st.Literals++
				}
			}
			if step != nil {
				step()
			}
		}
	}
	keys := make([]scope, 0, len(pools))
	for k := range pools {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].title != keys[j].title {
			return keys[i].title < keys[j].title
		}
		if keys[i].version != keys[j].version {
			return keys[i].version < keys[j].version
		}
		return keys[i].part < keys[j].part
	})
	for _, k := range keys {
		st.UniqueContents += pools[k].Len()
	}
	return st, warnings
}
