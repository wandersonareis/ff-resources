package tabular

import (
	"sort"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

// EntryColumns devolve a coluna key (metadata.key completa) e a coluna id
// (metadata.ID, com fallback para a chave da Collection) de uma entrada.
func EntryColumns(entry dto.FileEntry, mapKey string) (key, id string) {
	key = entry.Metadata.Key
	id = entry.Metadata.ID
	if id == "" {
		id = mapKey
	}
	return key, id
}

// rowLangsV1 devolve os idiomas da row com texto, ordenados e filtrados. A
// linha do idioma fonte entra também quando só há source/target (row sem texto
// no original mas com tradução em mods) — o target precisa chegar ao import.
func rowLangsV1(row dto.TextRow, opts formatters.Options) []string {
	langs := make([]string, 0, len(row.Text))
	for lang, text := range row.Text {
		if text == "" {
			continue
		}
		if !opts.Includes(lang) {
			continue
		}
		langs = append(langs, lang)
	}
	if formatters.HasSourceTarget(row, opts.Source(), opts) && opts.Includes(opts.Source()) {
		found := false
		for _, l := range langs {
			if l == opts.Source() {
				found = true
				break
			}
		}
		if !found {
			langs = append(langs, opts.Source())
		}
	}
	sort.Strings(langs)
	return langs
}

// rowLangsV2 devolve os idiomas de REFERÊNCIA da row: os idiomas de jogo com
// texto, exceto o fonte e o alvo. O fonte entra na posição alfabética dele no
// chamador; o alvo é emitido por último. Excluir o alvo evita duas linhas com o
// mesmo lang quando o código do alvo coincide com um idioma de jogo (o alvo
// vence).
func rowLangsV2(row dto.TextRow, opts formatters.Options) []string {
	langs := make([]string, 0, len(row.Text))
	for lang, text := range row.Text {
		if lang == opts.Source() || lang == opts.Target() || text == "" {
			continue
		}
		if !opts.Includes(lang) {
			continue
		}
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	return langs
}
