package appcore

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// reconcileBySource reescreve o lote do artefato na identidade do binário
// ALVO: cada row do alvo recebe o Target do artefato cuja CHAVE estável
// (hash do texto-fonte `us` + ocorrência, ver common.SourceKey) casa e cujo
// Source (texto-fonte) coincide com o texto atual do alvo.
//
// É a chave da reutilização de tradução entre plataformas e revisões
// (Steam x PS3), onde o índice/ordem das rows muda: o import posicional
// (Index+Name) casaria a linha errada, enquanto o hash do texto-fonte é
// estável. O artefato v3 já traz a chave em Key; artefatos v2 (sem chave)
// têm a chave recalculada aqui pela MESMA função do export.
//
// Devolve a Collection no formato do alvo (Index/Name do alvo e Text[us] já
// com o texto a aplicar) e o número de rows casadas. 0 = nenhum casamento;
// o chamador mantém o casamento posicional original.
//
// A guarda de Source evita o pior caso de um hash coincidente: se o texto
// fonte do alvo difere do Source do artefato, a tradução NÃO é aplicada
// (a row fica para revisão manual).
func reconcileBySource(target, art dto.Collection) (dto.Collection, int) {
	targets := map[string]string{} // chave -> texto alvo
	sources := map[string]string{} // chave -> texto fonte (guarda)
	for _, id := range art.SortedKeys() {
		counts := make(map[string]int, len(art[id].Rows))
		for _, r := range art[id].Rows {
			src := r.Source
			if src == "" {
				src = r.Text[common.DefaultLocalization]
			}
			key := r.Key
			if key == "" {
				key = common.SourceKey(src, r.Name, counts)
			}
			if key == "" || r.Target == "" {
				continue
			}
			targets[key] = r.Target
			if src != "" {
				sources[key] = src
			}
		}
	}
	if len(targets) == 0 {
		return target, 0
	}

	out := make(dto.Collection, len(target))
	matched := 0
	for id, entry := range target {
		rows := make([]dto.TextRow, len(entry.Rows))
		copy(rows, entry.Rows)
		// A ocorrência conta TODAS as rows do alvo (com fonte), casadas ou
		// não: é a mesma numeração do pristine inteiro usada no export.
		counts := make(map[string]int, len(rows))
		for i := range rows {
			r := &rows[i]
			key := common.SourceKey(r.Text[common.DefaultLocalization], r.Name, counts)
			text, ok := targets[key]
			if !ok || text == "" {
				continue
			}
			if src := sources[key]; src != "" && r.Text[common.DefaultLocalization] != src {
				continue // fonte divergente: fica para revisão manual
			}
			clone := make(map[string]string, len(r.Text)+1)
			for k, v := range r.Text {
				clone[k] = v
			}
			clone[common.DefaultLocalization] = text
			r.Text = clone
			r.Target = ""
			matched++
		}
		entry.Rows = rows
		out[id] = entry
	}
	return out, matched
}
