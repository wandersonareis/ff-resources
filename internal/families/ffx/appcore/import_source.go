package appcore

import (
	"maps"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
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
	if hasGTK1Rows(art) {
		return reconcileByGTK1(target, art)
	}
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
			maps.Copy(clone, r.Text)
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

// gtk1Wanted é uma row de artefato v4 pendente de aplicação no alvo.
type gtk1Wanted struct {
	order  uint64
	text   string
	source string
}

// hasGTK1Rows diz se o artefato usa a chave gtk1 (v4).
func hasGTK1Rows(c dto.Collection) bool {
	for _, entry := range c {
		for _, r := range entry.Rows {
			if _, err := textkey.Parse(strings.TrimSpace(r.Key)); err == nil {
				return true
			}
		}
	}
	return false
}

// reconcileByGTK1 é o casamento por gtk1 do artefato v4: a identidade portátil
// é o XXH64 do texto-fonte + Name da chave, e a Order desempata repetições (o
// índice da outra plataforma não identifica nada). A guarda de Source é a
// mesma do caminho legado: texto-fonte divergente no alvo não é sobrescrito.
func reconcileByGTK1(target, art dto.Collection) (dto.Collection, int) {
	identityOf := func(hashHex, raw string) string { return hashHex + "\x00" + raw }

	wanted := map[string]map[string][]gtk1Wanted{} // id -> identidade -> pendentes
	for id, entry := range art {
		for _, r := range entry.Rows {
			if r.Target == "" {
				continue
			}
			key, err := textkey.Parse(strings.TrimSpace(r.Key))
			if err != nil {
				continue
			}
			src := r.Source
			if src == "" {
				src = r.Text[common.DefaultLocalization]
			}
			if src == "" {
				continue
			}
			if wanted[id] == nil {
				wanted[id] = map[string][]gtk1Wanted{}
			}
			identity := identityOf(key.XXH64, key.Raw)
			wanted[id][identity] = append(wanted[id][identity],
				gtk1Wanted{order: key.Order, text: r.Target, source: src})
		}
	}
	if len(wanted) == 0 {
		return target, 0
	}

	out := make(dto.Collection, len(target))
	matched := 0
	for id, entry := range target {
		rows := make([]dto.TextRow, len(entry.Rows))
		copy(rows, entry.Rows)
		positions := map[string][]int{}
		for i, r := range rows {
			src := r.Text[common.DefaultLocalization]
			if src == "" {
				continue
			}
			identity := identityOf(textkey.ContentHash(src), r.Name)
			positions[identity] = append(positions[identity], i)
		}
		for identity, pend := range wanted[id] {
			sort.SliceStable(pend, func(a, b int) bool { return pend[a].order < pend[b].order })
			slots := positions[identity]
			for j, p := range pend {
				if j >= len(slots) {
					break
				}
				i := slots[j]
				if rows[i].Text[common.DefaultLocalization] != p.source {
					continue
				}
				clone := make(map[string]string, len(rows[i].Text)+1)
				maps.Copy(clone, rows[i].Text)
				clone[common.DefaultLocalization] = p.text
				rows[i].Text = clone
				rows[i].Target = ""
				matched++
			}
		}
		entry.Rows = rows
		out[id] = entry
	}
	return out, matched
}
