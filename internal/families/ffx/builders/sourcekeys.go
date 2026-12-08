package builders

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// AssignSourceKeys preenche row.Key com a chave estável do texto-fonte
// (`common.SourceKey`): hash do `us` + ocorrência por (hash, name) no
// ARQUIVO COMPLETO, na ordem atual das rows.
//
// A chamada acontece no export, DEPOIS de ProjectSourceTarget/applySourceTexts
// (o Source precisa estar preenchido) e ANTES de filterExportRows: o filtro
// remove rows em branco, mas a ocorrência das rows com texto não muda — a
// chave de um subconjunto continua a do arquivo inteiro.
//
// O mapa de ocorrências é por entrada (arquivo): a mesma frase em arquivos
// diferentes tem a mesma chave-base, mas cada arquivo conta a sua ocorrência.
// Row sem fonte (vazia ou só com tradução) fica sem chave e cai no casamento
// posicional do import.
func AssignSourceKeys(c dto.Collection) dto.Collection {
	out := make(dto.Collection, len(c))
	for id, entry := range c {
		counts := make(map[string]int, len(entry.Rows))
		rows := make([]dto.TextRow, len(entry.Rows))
		for i, r := range entry.Rows {
			nr := r
			src := r.Source
			if src == "" {
				src = r.Text[common.DefaultLocalization]
			}
			nr.Key = common.SourceKey(src, r.Name, counts)
			rows[i] = nr
		}
		e := entry
		e.Rows = rows
		out[id] = e
	}
	return out
}
