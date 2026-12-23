package encoding

// Aceitação de BYTES por jogo/idioma: a identidade de uma tag de par é
// (classe, B1, B2) e as tabelas variam por JOGO (FF131/2/3) e pelo codepage do
// idioma. HasTag valida num codec JÁ montado; AcceptsTag/ExpectedPairs
// consultam as tabelas puras (sem Prepare), para validar um artefato antes de
// aplicar a tradução.

import (
	"sort"
	"strings"

	"ffresources/internal/families/white/codecs/ztr/encoding/tags"
)

// AcceptsTag informa se o par (classe, b1, b2) existe nas tabelas do
// jogo/idioma. lang é o idioma FÍSICO do arquivo (us, jp, ch, kr…): o codepage
// sai dele. Classe fora das classes de par devolve false.
func AcceptsTag(game GameCode, lang, class string, b1, b2 byte) bool {
	tables, cls, ok := tagTables(game, lang, class)
	if !ok {
		return false
	}
	for _, list := range tagLists(tables) {
		for _, tag := range list {
			if tag.Class == cls && tag.B1 == b1 && tag.B2 == b2 {
				return true
			}
		}
	}
	// {RAW:81:40} legado: o par é um controle nomeado ({TEXT_U3000}) e não
	// vive nas listas de Tag, mas continua aceito na classe RAW.
	if cls == ClassRaw {
		for _, pc := range tables.PairControls {
			if pc.B1 == b1 && pc.B2 == b2 {
				return true
			}
		}
	}
	return false
}

// ExpectedPairs devolve os pares que o jogo/idioma conhece para a classe,
// ordenados por byte (RAW inclui os controles de par nomeados). É o "esperado"
// do diagnóstico de bytes estrangeiros.
func ExpectedPairs(game GameCode, lang, class string) []Tag {
	tables, cls, ok := tagTables(game, lang, class)
	if !ok {
		return nil
	}
	var out []Tag
	for _, list := range tagLists(tables) {
		for _, tag := range list {
			if tag.Class == cls {
				out = append(out, tag)
			}
		}
	}
	if cls == ClassRaw {
		for _, pc := range tables.PairControls {
			out = append(out, Tag{Class: ClassRaw, B1: pc.B1, B2: pc.B2, Name: strings.Trim(pc.Value, "{}")})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].B1 != out[j].B1 {
			return out[i].B1 < out[j].B1
		}
		if out[i].B2 != out[j].B2 {
			return out[i].B2 < out[j].B2
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// tagTables resolve (jogo, idioma, classe) nas tabelas puras.
func tagTables(game GameCode, lang, class string) (*tags.Tables, tags.Class, bool) {
	cp, ok := CodepageForLanguage(lang)
	if !ok {
		return nil, "", false
	}
	tables, err := tags.For(game, cp)
	if err != nil {
		return nil, "", false
	}
	cls, ok := tagClassOf(strings.ToUpper(strings.TrimSpace(class)))
	if !ok {
		return nil, "", false
	}
	return tables, cls, true
}

// tagLists devolve todas as listas de tags de par da tabela (as mesmas que o
// TextCodec indexa).
func tagLists(tables *tags.Tables) [][]Tag {
	return [][]Tag{
		tables.Colors, tables.Icons, tables.Buttons, tables.Specials,
		tables.Raw, tables.RawExtra,
	}
}
