package appcore

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// reconcileBySource reescreve o lote do artefato na identidade do binário
// ALVO: cada row do alvo recebe o Target do artefato cujo Hash[us] casa e
// cujo Source (texto-fonte) coincide com o texto atual do alvo.
//
// É a chave da reutilização de tradução entre plataformas e revisões
// (Steam x PS3), onde o índice/ordem das rows muda: o import posicional
// (Index+Name) casaria a linha errada, enquanto o hash do texto-fonte é
// estável. O formato v2 já carrega Target separado e o hash/source da linha
// fonte, então nada no artefato precisa mudar.
//
// Devolve a Collection no formato do alvo (Index/Name do alvo e Text[us] já
// com o texto a aplicar) e o número de rows casadas. 0 = nenhum casamento;
// o chamador mantém o casamento posicional original.
//
// A guarda de Source evita o pior caso de um hash coincidente: se o texto
// fonte do alvo difere do Source do artefato, a tradução NÃO é aplicada
// (a row fica para revisão manual).
func reconcileBySource(target, art dto.Collection) (dto.Collection, int) {
	targets := map[string]string{} // hash -> texto alvo
	sources := map[string]string{} // hash -> texto fonte (guarda)
	for _, id := range art.SortedKeys() {
		for _, r := range art[id].Rows {
			h := bareHash(r.Hash[common.DefaultLocalization])
			if h == "" || r.Target == "" {
				continue
			}
			targets[h] = r.Target
			if s := r.Source; s != "" {
				sources[h] = s
			} else if s := r.Text[common.DefaultLocalization]; s != "" {
				sources[h] = s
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
		for i := range rows {
			r := &rows[i]
			h := bareHash(r.Hash[common.DefaultLocalization])
			text, ok := targets[h]
			if !ok || text == "" {
				continue
			}
			if src := sources[h]; src != "" && r.Text[common.DefaultLocalization] != src {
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
