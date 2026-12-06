// Package textsearch concentra as funções PURAS de busca textual usadas
// pelos índices de conteúdo: dobra case/acento e recorte de snippet.
package textsearch

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// SnippetContext é o raio (em runes) de contexto antes/depois do hit.
const SnippetContext = 80

// Fold devolve a forma de matching: minúsculas sem diacríticos
// ("difícil" -> "dificil", "coração" -> "coracao").
func Fold(s string) string {
	folded, _ := FoldOffsets(s)
	return folded
}

// FoldOffsets devolve o texto dobrado e, para cada rune dobrado, o índice do
// rune ORIGINAL de onde veio.
func FoldOffsets(s string) (string, []int32) {
	runes := []rune(s)
	var folded strings.Builder
	origins := make([]int32, 0, len(runes))
	for origIndex, r := range runes {
		for _, d := range norm.NFD.String(string(r)) {
			if unicode.Is(unicode.Mn, d) {
				continue
			}
			folded.WriteRune(unicode.ToLower(d))
			origins = append(origins, int32(origIndex))
		}
	}
	return folded.String(), origins
}

// Snippet recorta o texto ORIGINAL em volta do primeiro match da query (já
// dobrada) e devolve antes/hit/depois com a caixa e os acentos originais.
func Snippet(original, query string) (before, hit, after string) {
	if original == "" || query == "" {
		return "", "", ""
	}
	folded, origins := FoldOffsets(original)
	pos := strings.Index(folded, query)
	if pos < 0 {
		return "", "", ""
	}
	foldedRuneStart := utf8.RuneCountInString(folded[:pos])
	queryRunes := utf8.RuneCountInString(query)
	if foldedRuneStart >= len(origins) || foldedRuneStart+queryRunes > len(origins) {
		return "", "", ""
	}
	origRunes := []rune(original)
	hitStart := int(origins[foldedRuneStart])
	hitEnd := hitStart + 1
	if last := foldedRuneStart + queryRunes - 1; last > foldedRuneStart {
		hitEnd = int(origins[last]) + 1
	}
	if hitEnd > len(origRunes) {
		hitEnd = len(origRunes)
	}
	start := hitStart - SnippetContext
	if start < 0 {
		start = 0
	}
	tail := hitEnd + SnippetContext
	if tail > len(origRunes) {
		tail = len(origRunes)
	}
	before = string(origRunes[start:hitStart])
	if start > 0 {
		before = "…" + before
	}
	hit = string(origRunes[hitStart:hitEnd])
	after = string(origRunes[hitEnd:tail])
	if tail < len(origRunes) {
		after += "…"
	}
	return before, hit, after
}
