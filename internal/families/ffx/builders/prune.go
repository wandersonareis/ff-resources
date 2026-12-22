package builders

import (
	"fmt"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// PrunedRow é uma linha (ou um idioma de uma linha) removida no save por não
// existir no original. O texto vai COMPLETO para o log — é o que permite
// reconhecer uma tradução que estava numa linha com ponteiro errado antes de
// confirmar a exclusão.
type PrunedRow struct {
	Index int               `json:"index"`
	Name  string            `json:"name"`
	Text  map[string]string `json:"text,omitempty"`
	// Langs são os idiomas cujo texto foi removido (vazio = a linha inteira).
	Langs []string `json:"langs,omitempty"`
}

// TextOf devolve o texto da localização pedida (vazio quando não houver).
func (p PrunedRow) TextOf(loc string) string {
	if p.Text == nil {
		return ""
	}
	return p.Text[loc]
}

// sampleText devolve o texto de exibição do relatório: o da localização
// pedida quando existir, senão o primeiro idioma removido (ordem estável).
func (p PrunedRow) SampleText(loc string) string {
	if text := p.TextOf(loc); text != "" {
		return text
	}
	langs := make([]string, 0, len(p.Text))
	for lang := range p.Text {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	for _, lang := range langs {
		if text := p.Text[lang]; text != "" {
			return text
		}
	}
	return ""
}

// PruneNotInOriginal remove de `c` o que não existe no `original` da MESMA
// entrada (id), POR IDIOMA:
//
//   - linha (Index, Name) que o original não tem → sai inteira;
//   - linha que o original tem só em alguns idiomas → mantém a linha e
//     remove os textos dos idiomas que o original não tem (o caso do
//     macrodic traduzido com "simplified" só no idioma que não o tem);
//   - se sobrar linha sem nenhum texto, ela vira placeholder (o rebuild grava
//     entrada zero, preservando a posição).
//
// Casamento: row COM chave estável (SourceKey do pristine, carimbada na
// exibição) casa por IDENTIDADE — o índice físico é resolvido aqui pelo
// pristine local e chave sem par local é podada (nunca aplicada na posição
// chutada). Sem chave em nenhuma row do payload, vale o posicional
// (Index, Name) de sempre (artefatos legados).
//
// Guarda: as rows do original são intocáveis. Se uma entrada do payload não
// contiver alguma linha exigida do original — no modo por chave, só as com
// slot `us` (as só de referência não são linhas físicas do target) — ou
// ficar com menos rows que o exigido, a poda aborta com erro: o binário não
// suporta linhas a menos que o original (a tradução parcial completa com as
// linhas originais).
func PruneNotInOriginal(c, original dto.Collection) (dto.Collection, map[string][]PrunedRow, error) {
	out := make(dto.Collection, len(c))
	pruned := make(map[string][]PrunedRow)

	for id, entry := range c {
		orig, ok := original[id]
		if !ok {
			// Sem original (arquivo só em mods ou fora de data/): nada a
			// comparar — mantém a entrada como veio.
			out[id] = entry
			continue
		}

		originalRows := make(map[string]dto.TextRow, len(orig.Rows))
		for _, r := range orig.Rows {
			originalRows[rowIdentity(r)] = r
		}

		// Chaves estáveis do original (mesma contagem da exibição/export):
		// identidade → row do pristine, para o casamento por chave.
		origByKey := make(map[string]dto.TextRow, len(orig.Rows))
		origKeyOf := make(map[string]string, len(orig.Rows))
		{
			counts := make(map[string]int, len(orig.Rows))
			for _, r := range orig.Rows {
				if k := common.SourceKey(r.Text[common.DefaultLocalization], r.Name, counts); k != "" {
					origByKey[k] = r
					origKeyOf[rowIdentity(r)] = k
				}
			}
		}
		// Índice gtk1 (row de exibição/export v4): a identidade PORTÁTIL
		// (hash do texto-fonte + Name + Order) casa o payload mesmo quando a
		// plataforma/path da chave diferem da árvore local.
		origByGTK1 := make(map[gtk1RowIdentity]dto.TextRow, len(orig.Rows))
		for _, r := range orig.Rows {
			origByGTK1[gtk1IdentityOfRow(r)] = r
		}
		anyKey := false
		for _, r := range entry.Rows {
			if r.Key != "" {
				anyKey = true
				break
			}
		}

		keep := make([]dto.TextRow, 0, len(entry.Rows))
		foundOriginal := make(map[string]bool, len(orig.Rows))
		var dropped []PrunedRow
		for _, r := range entry.Rows {
			var origRow dto.TextRow
			var hasRow bool
			foundID := ""
			if r.Key != "" {
				// Por identidade: resolve a coordenada física pelo pristine
				// local. Sem par local, a row é podada — nunca posicional.
				orow, ok := origByKey[r.Key]
				if !ok {
					if ident, isGTK1 := gtk1IdentityOfKey(r.Key); isGTK1 {
						orow, ok = origByGTK1[ident]
					}
				}
				if ok {
					origRow = orow
					hasRow = true
					foundID = rowIdentity(orow)
					r.Index = orow.Index
					r.Name = orow.Name
				}
			} else {
				origRow, hasRow = originalRows[rowIdentity(r)]
				foundID = rowIdentity(r)
			}
			if !hasRow {
				dropped = append(dropped, PrunedRow{
					Index: r.Index,
					Name:  r.Name,
					Text:  r.Text,
					Langs: sortedLangs(r.Text),
				})
				continue
			}
			foundOriginal[foundID] = true

			// A linha existe no original: mantém, limpando os idiomas cujo
			// texto o original não tem. Sem limpeza, o ponteiro errado de um
			// idioma seria regravado no rebuild.
			kept := make(map[string]string, len(r.Text))
			lost := make(map[string]string)
			for lang, text := range r.Text {
				if text == "" {
					continue
				}
				if origRow.Text[lang] == "" {
					lost[lang] = text
					continue
				}
				kept[lang] = text
			}
			if len(lost) > 0 {
				dropped = append(dropped, PrunedRow{
					Index: r.Index,
					Name:  r.Name,
					Text:  lost,
					Langs: sortedLangs(lost),
				})
			}
			if len(kept) > 0 || len(r.Text) == 0 {
				r.Text = kept
			} else {
				// Tudo que a linha tinha era texto sem par: fica só a posição.
				r.Text = map[string]string{}
			}
			keep = append(keep, r)
		}

		// Exigidas: no modo por chave, só as rows do original COM identidade
		// (texto `us` não-vazio — as só de referência não têm slot no target);
		// sem nenhuma chave no payload, todas (comportamento anterior).
		required := originalRows
		if anyKey {
			required = make(map[string]dto.TextRow, len(origByKey))
			for ident := range origKeyOf {
				required[ident] = originalRows[ident]
			}
		}
		missing := 0
		for ident := range required {
			if !foundOriginal[ident] {
				missing++
			}
		}
		if missing > 0 {
			return nil, nil, fmt.Errorf(
				"entrada %q: %d linha(s) do original não estão no rascunho — o binário não aceita menos linhas que o original (%d)",
				id, missing, len(orig.Rows),
			)
		}
		if len(keep) < len(required) {
			return nil, nil, fmt.Errorf(
				"entrada %q: rascunho com %d linha(s) e o original tem %d — o binário não aceita menos linhas que o original",
				id, len(keep), len(required),
			)
		}

		if len(dropped) > 0 {
			sort.Slice(dropped, func(a, b int) bool {
				if dropped[a].Index != dropped[b].Index {
					return dropped[a].Index < dropped[b].Index
				}
				return dropped[a].Name < dropped[b].Name
			})
			pruned[id] = dropped
		}
		entry.Rows = keep
		entry.Metadata = entry.Metadata.WithRowCount(len(keep))
		out[id] = entry
	}
	return out, pruned, nil
}

// rowIdentity é a chave de casamento do display: (Index, Name).
func rowIdentity(r dto.TextRow) string {
	return fmt.Sprintf("%d\x00%s", r.Index, r.Name)
}

// gtk1RowIdentity é a parte PORTÁTIL da chave gtk1 no casamento da poda: o
// XXH64 do texto-fonte, o Name e a Order. Plataforma, path e variant ficam de
// fora (mudam entre árvores); a Order desempata repetições do mesmo conteúdo.
type gtk1RowIdentity struct {
	hash  string
	raw   string
	order uint64
}

// gtk1IdentityOfKey lê a identidade de uma chave gtk1 textual.
func gtk1IdentityOfKey(key string) (gtk1RowIdentity, bool) {
	k, err := textkey.Parse(strings.TrimSpace(key))
	if err != nil {
		return gtk1RowIdentity{}, false
	}
	return gtk1RowIdentity{hash: k.XXH64, raw: k.Raw, order: k.Order}, true
}

// gtk1IdentityOfRow monta a identidade que a row do pristine teria na chave
// gtk1 de exibição: hash do `us` (vazio incluso), Name e Index intrínseco.
func gtk1IdentityOfRow(r dto.TextRow) gtk1RowIdentity {
	order := r.Index
	if order < 0 {
		order = 0
	}
	return gtk1RowIdentity{
		hash:  textkey.ContentHash(r.Text[common.DefaultLocalization]),
		raw:   r.Name,
		order: uint64(order),
	}
}

// sortedLangs devolve os idiomas com texto não-vazio, em ordem estável.
func sortedLangs(text map[string]string) []string {
	langs := make([]string, 0, len(text))
	for lang, value := range text {
		if value == "" {
			continue
		}
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	return langs
}
