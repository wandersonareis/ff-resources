package text

// PLATAFORMA NO IMPORT v4: artefatos multi podem trazer linhas de várias
// plataformas e a reservada "common" (mesma identidade entre plataformas,
// mesmo xxh64). A plataforma ATIVA (config/UI) manda:
//
//   - só linhas dela e de "common" entram;
//   - common só aplica quando a MESMA identidade (tudo menos platform) existe
//     na árvore pristine da ativa com o MESMO xxh64; hash diferente é
//     conflito e identidade ausente é pulo com aviso;
//   - nunca se escolhe outra plataforma por ausência de linhas, nem se confia
//     no metadata.platform (que pode ser multi ou vazio).
//
// O legado (v1/v2/v3, sem gtk1) não passa por aqui: continua no caminho
// SourceKey/ID.

import (
	"sort"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// PlatformCommon é a plataforma reservada das linhas idênticas entre
// plataformas.
const PlatformCommon = "common"

// ActiveImportPlatform devolve a plataforma ativa na IDENTIDADE do artefato
// ("steam"/"ps3"/"x360"): o Steam é "steam" mesmo com win32 no filesystem.
func ActiveImportPlatform(env *common.Env) string {
	return common.ArtifactPlatform(env.Platform())
}

// normalizeArtifactPlatform unifica o vocabulário de plataforma do gtk1:
// "win32"/"pc"/"windows" (legado) são o mesmo que "steam". Vazio continua
// vazio (chave antiga sem plataforma) e "common" é preservado.
func normalizeArtifactPlatform(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	if p == "" || p == PlatformCommon {
		return p
	}
	return common.NormalizeArtifactPlatform(p)
}

// platformMatchesActive diz se a plataforma da linha é a ativa.
func platformMatchesActive(active, p string) bool {
	return normalizeArtifactPlatform(p) == normalizeArtifactPlatform(active)
}

// platformCoverage conta as linhas gtk1 de UM artefato por plataforma.
type platformCoverage struct {
	active    string
	present   map[string]int
	applied   map[string]int
	conflicts map[string]int
	skipped   map[string]int
}

func newPlatformCoverage(active string) *platformCoverage {
	return &platformCoverage{
		active:    normalizeArtifactPlatform(active),
		present:   map[string]int{},
		applied:   map[string]int{},
		conflicts: map[string]int{},
		skipped:   map[string]int{},
	}
}

// coverageFor devolve (criando) a cobertura do artefato no acumulador.
func (a *textImportAccumulator) coverageFor(file string) *platformCoverage {
	env := a.env
	if a.platformRows == nil {
		a.platformRows = map[string]*platformCoverage{}
	}
	cov := a.platformRows[file]
	if cov == nil {
		active := a.platform
		if active == "" {
			active = ActiveImportPlatform(env)
		}
		cov = newPlatformCoverage(active)
		a.platformRows[file] = cov
	}
	return cov
}

// mergePlatformCoverage soma a cobertura de dois resumos (bulk por áudio).
func mergePlatformCoverage(dst, src []dto.ImportPlatformCoverage) []dto.ImportPlatformCoverage {
	if len(src) == 0 {
		return dst
	}
	idx := make(map[string]int, len(dst))
	for i, e := range dst {
		idx[e.Platform] = i
	}
	for _, e := range src {
		if i, ok := idx[e.Platform]; ok {
			dst[i].Rows += e.Rows
			dst[i].Applied += e.Applied
			dst[i].Conflicts += e.Conflicts
			dst[i].Skipped += e.Skipped
			continue
		}
		idx[e.Platform] = len(dst)
		dst = append(dst, e)
	}
	return dst
}

// platformsIn monta a lista estável das plataformas presentes.
func (c *platformCoverage) platformsIn() string {
	names := make([]string, 0, len(c.present))
	for p, n := range c.present {
		if n == 0 {
			continue
		}
		if p == "" {
			names = append(names, "(vazia)")
			continue
		}
		names = append(names, p)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

// unreachable diz que o artefato não tem linha da plataforma ativa nem
// linha common alguma: o import precisa falhar explicitamente em vez de
// escolher outra. Linhas common que existem no artefato mas não têm
// identidade/hash no pristine ativo são puladas (é seguro ignorá-las: não se
// aplica a chave ausente nem se troca de plataforma); não derrubam o escopo.
func (c *platformCoverage) unreachable() bool {
	return c.present[c.active] == 0 && c.present[PlatformCommon] == 0
}

// mixedTextKeyScopes devolve os escopos (jogo|versão|part) distintos das rows
// gtk1 do artefato. Mais de um é mistura incompatível no mesmo arquivo.
func mixedTextKeyScopes(c dto.Collection) []string {
	seen := map[string]bool{}
	for _, entry := range c {
		for _, row := range entry.Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				continue
			}
			seen[strings.Join([]string{k.Title, k.Version, k.Part}, "|")] = true
		}
	}
	out := make([]string, 0, len(seen))
	for scope := range seen {
		out = append(out, scope)
	}
	sort.Strings(out)
	return out
}

// mixedTextKeyGameVersions devolve os escopos (title|version) das rows gtk1:
// o import multi pode misturar parts, mas nunca jogos/versões.
func mixedTextKeyGameVersions(c dto.Collection) []string {
	seen := map[string]bool{}
	for _, entry := range c {
		for _, row := range entry.Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				continue
			}
			seen[k.Title+"|"+k.Version] = true
		}
	}
	out := make([]string, 0, len(seen))
	for gv := range seen {
		out = append(out, gv)
	}
	sort.Strings(out)
	return out
}

// commonRowState decide o destino de uma row common contra o pristine da
// plataforma ativa: "apply" (identidade existe e hash igual), "conflict"
// (identidade existe, hash diferente) ou "missing" (identidade ausente).
func commonRowState(row textImportRow, content *core.UnitContent, primaryLang string) string {
	if row.gtk == nil {
		return "apply"
	}
	name := row.key
	if row.index < 0 || row.index >= len(content.IDs) || content.IDs[row.index] != name {
		return "missing"
	}
	locale := row.gtk.Locale
	if row.gtk.HasPair() && locale == *row.gtk.Dst {
		locale = *row.gtk.Src
	}
	if textkey.CanonicalLocale(locale) != textkey.CanonicalLocale(primaryLang) {
		return "missing"
	}
	if textkey.ContentHash(content.Orig[name]) != row.gtk.XXH64 {
		return "conflict"
	}
	return "apply"
}

// platformCoverageSummary agrega a cobertura dos artefatos no DTO do resumo:
// plataforma ativa primeiro, common depois e as demais em ordem.
func platformCoverageSummary(covs map[string]*platformCoverage) (string, []dto.ImportPlatformCoverage) {
	active := ""
	agg := map[string]*dto.ImportPlatformCoverage{}
	for _, cov := range covs {
		active = cov.active
		names := map[string]bool{}
		for name := range cov.present {
			names[name] = true
		}
		for name := range cov.applied {
			names[name] = true
		}
		for name := range cov.conflicts {
			names[name] = true
		}
		for name := range cov.skipped {
			names[name] = true
		}
		for name := range names {
			e := agg[name]
			if e == nil {
				e = &dto.ImportPlatformCoverage{Platform: name, Common: name == PlatformCommon}
				agg[name] = e
			}
			e.Rows += cov.present[name]
			e.Applied += cov.applied[name]
			e.Conflicts += cov.conflicts[name]
			e.Skipped += cov.skipped[name]
		}
	}
	out := make([]dto.ImportPlatformCoverage, 0, len(agg))
	for _, e := range agg {
		out = append(out, *e)
	}
	sort.Slice(out, func(i, j int) bool {
		rank := func(p string) int {
			switch {
			case p == active:
				return 0
			case p == PlatformCommon:
				return 1
			default:
				return 2
			}
		}
		if rank(out[i].Platform) != rank(out[j].Platform) {
			return rank(out[i].Platform) < rank(out[j].Platform)
		}
		return out[i].Platform < out[j].Platform
	})
	return active, out
}
