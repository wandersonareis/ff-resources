package pointedtext

import (
	"fmt"
	"strings"

	"ffresources/internal/shared/dto"
)

// matchResult é o pareamento de UM binário com UM artefato.
type matchResult struct {
	Compatible bool
	Rows       int
	UnitKeys   []string
	ByUnit     map[string]map[string]string // unidade do registro → ID ZTR → Target
	Gtk        []dto.PointedTextGtkInfo
	Reason     string
}

// matchBinaryArtifact casa o binário com todas as unidades do artefato.
func matchBinaryArtifact(b *binaryInfo, a *artifactInfo) matchResult {
	if a == nil {
		return matchResult{Reason: "nenhum texto informado"}
	}
	return matchUnits(b, a, a.Units)
}

// matchUnits casa o binário com o subconjunto de unidades informado (o scan
// usa o índice unidade → unidades para não varrer o artefato inteiro por
// binário).
func matchUnits(b *binaryInfo, a *artifactInfo, units []artifactUnit) matchResult {
	res := matchResult{ByUnit: map[string]map[string]string{}}
	seen := map[string]int{}
	unitKeys := map[string]bool{}
	hadUnitPathMatch := false
	for _, u := range units {
		rowHadUnitPath := false
		for _, rec := range b.Records {
			if !strings.EqualFold(unitKey(rec.Unit), unitKey(u.Unit)) {
				continue
			}
			rowHadUnitPath = true
			if u.Part != "" && !strings.EqualFold(u.Part, b.Part) {
				continue
			}
			if u.Variant != "" && b.Variant != "" && !strings.EqualFold(u.Variant, b.Variant) {
				continue
			}
			chosen := map[string]artifactRow{}
			for _, row := range u.Rows {
				if row.Target == "" || row.ID == "" {
					continue
				}
				if !platformAccepts(b.Platform, row) {
					continue
				}
				if existing, ok := chosen[row.ID]; ok {
					if rowPriority(b.Platform, existing) >= rowPriority(b.Platform, row) {
						continue
					}
				}
				chosen[row.ID] = row
			}
			if len(chosen) == 0 {
				continue
			}
			if res.ByUnit[rec.Unit] == nil {
				res.ByUnit[rec.Unit] = map[string]string{}
			}
			ids := make([]string, 0, len(chosen))
			for id := range chosen {
				ids = append(ids, id)
			}
			sortStrings(ids)
			for _, id := range ids {
				row := chosen[id]
				res.ByUnit[rec.Unit][id] = row.Target
				res.Rows++
				if row.GTK != nil {
					res.Gtk = mergeGtkInfo(res.Gtk, seen, gtkInfoFromKey(*row.GTK))
				} else {
					li := dto.PointedTextGtkInfo{Part: u.Part, Variant: u.Variant, Platform: a.Platform}
					li.Label = gtkLabel(li)
					res.Gtk = mergeGtkInfo(res.Gtk, seen, li)
				}
			}
			unitKeys[u.Key] = true
		}
		if rowHadUnitPath {
			hadUnitPathMatch = true
		}
	}
	keys := make([]string, 0, len(unitKeys))
	for k := range unitKeys {
		keys = append(keys, k)
	}
	sortStrings(keys)
	res.UnitKeys = keys
	res.Compatible = res.Rows > 0
	if !res.Compatible {
		switch {
		case len(a.Units) == 0:
			res.Reason = "artefato sem linhas de texto aplicáveis"
		case hadUnitPathMatch:
			res.Reason = fmt.Sprintf("texto %s tem a unidade do binário, mas nenhuma linha aplicável (parte/variante/plataforma)", a.Name)
		default:
			res.Reason = fmt.Sprintf("texto %s não tem unidade compatível com %s", a.Name, b.Name)
		}
	}
	return res
}

// platformAccepts diz se a linha pode ser aplicada ao binário pela plataforma.
// Linha legada (sem gtk1) passa; gtk1 de plataforma desconhecida da linha ou
// do binário passa (a plataforma do binário só é conhecida se estiver no
// caminho); common passa sempre.
func platformAccepts(binaryPlatform string, row artifactRow) bool {
	if row.GTK == nil || row.Platform == "" || row.Platform == "common" {
		return true
	}
	if binaryPlatform == "" {
		return true
	}
	return row.Platform == binaryPlatform
}

// rowPriority resolve a linha vencedora quando o mesmo ID ZTR aparece em mais
// de uma linha (ex.: common + plataforma específica): a específica da
// plataforma do binário vence, depois legado/plataforma desconhecida, depois
// common.
func rowPriority(binaryPlatform string, row artifactRow) int {
	if row.GTK == nil || row.Platform == "" || binaryPlatform == "" {
		return 2
	}
	if row.Platform == binaryPlatform {
		return 3
	}
	if row.Platform == "common" {
		return 1
	}
	return 0
}

// gtkVersionsPlatforms agrega as versões (part no FF13) e plataformas da GTK
// casada — somente informação na tela.
func gtkVersionsPlatforms(gtk []dto.PointedTextGtkInfo) (versions, platforms []string) {
	for _, g := range gtk {
		v := g.Part
		if v == "" {
			v = g.Version
		}
		addUnique(&versions, strings.ToLower(v))
		addUnique(&platforms, strings.ToLower(g.Platform))
	}
	return versions, platforms
}
