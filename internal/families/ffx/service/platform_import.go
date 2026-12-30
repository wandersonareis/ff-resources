package services

// PLATAFORMA NO IMPORT v4 do FFX: o artefato pode trazer linhas de várias
// plataformas e a reservada "common" (mesma identidade entre plataformas,
// mesmo xxh64). A plataforma ATIVA (config/UI) manda:
//
//   - só linhas dela e de "common" entram;
//   - common só aplica quando a MESMA identidade (path/order/raw/variant/
//     locale) existe no pristine da ativa com o MESMO xxh64; hash diferente
//     é conflito e identidade ausente é pulo com aviso;
//   - nunca se escolhe outra plataforma por ausência de linhas, nem se
//     confia no metadata.platform (que pode ser multi ou vazio).
//
// O legado (v1/v2/v3, sem gtk1) não passa por aqui: continua no caminho
// SourceKey.

import (
	"fmt"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// PlatformCommon é a plataforma reservada das linhas idênticas entre
// plataformas.
const PlatformCommon = "common"

// importActivePlatform devolve a plataforma ativa do import no vocabulário do
// gtk1 (vem do contexto/snapshot da operação).
func importActivePlatform(env *common.Env) string {
	return normalizeArtifactPlatform(env.Platform().String())
}

// normalizeArtifactPlatform unifica o vocabulário de plataforma do gtk1:
// "win32"/"pc" são o mesmo que "steam".
func normalizeArtifactPlatform(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	switch p {
	case "win32", "pc":
		return "steam"
	}
	return p
}

// gtk1PlatformOf devolve a plataforma normalizada da chave gtk1 da row (""
// quando a chave não é gtk1: legado).
func gtk1PlatformOf(row dto.TextRow) string {
	key, err := textkey.Parse(strings.TrimSpace(row.Key))
	if err != nil {
		return ""
	}
	return normalizeArtifactPlatform(key.Platform)
}

// platformCoverage acumula a cobertura de UM artefato por plataforma.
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
	return strings.Join(names, ", ")
}

// unreachable diz que o artefato não tem linha da plataforma ativa nem
// linha common alguma: o import precisa falhar explicitamente em vez de
// escolher outra. Linhas common presentes que não casam com o pristine ativo
// são puladas com aviso (seguro ignorar; nunca troca de plataforma).
func (c *platformCoverage) unreachable() bool {
	return c.present[c.active] == 0 && c.present[PlatformCommon] == 0
}

// mixedTextKeyScopes devolve os escopos (title|version|part) distintos das
// rows gtk1 do artefato. Mais de um é mistura incompatível no mesmo arquivo
// (ffx com ffx2, por exemplo).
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

// gtk1Identity é a identidade de uma row gtk1 para o casamento common: tudo
// menos platform e xxh64 (que são o que se compara à parte).
type gtk1Identity struct {
	path    string
	variant string
	locale  string
	order   uint64
	raw     string
}

// identityOf normaliza a chave para o lado SOURCE do par (o pristine é `us`)
// e descarta platform/xxh64.
func identityOf(key textkey.Key) gtk1Identity {
	locale := key.Locale
	if key.HasPair() && locale == *key.Dst {
		locale = *key.Src
	}
	return gtk1Identity{
		path:    key.Path,
		variant: key.Variant,
		locale:  textkey.CanonicalLocale(locale),
		order:   key.Order,
		raw:     key.Raw,
	}
}

// pristineGTK1Index indexa o pristine ativo pela identidade gtk1 → xxh64.
func pristineGTK1Index(env *common.Env, orig *dto.FileEntry, version common.GameVersion) map[gtk1Identity]string {
	idx := make(map[gtk1Identity]string, len(orig.Rows))
	for _, r := range orig.Rows {
		k, err := env.TextRowKeyOf(version, *orig, r, common.DefaultLocalization)
		if err != nil {
			continue
		}
		idx[identityOf(k)] = k.XXH64
	}
	return idx
}

// filterImportRowsByPlatform aplica a regra de plataforma às rows de UMA
// entrada: devolve a entrada só com as rows da ativa e as common aplicáveis,
// acumula a cobertura e reporta common conflitante/ausente em issues.
func filterImportRowsByPlatform(env *common.Env, imp dto.FileEntry, orig *dto.FileEntry, version common.GameVersion, cov *platformCoverage) (dto.FileEntry, []dto.ImportRowIssue) {
	rows := make([]dto.TextRow, 0, len(imp.Rows))
	var issues []dto.ImportRowIssue
	var pristine map[gtk1Identity]string
	pristineBuilt := false

	// Identidades que já vêm da plataforma ativa: a row common equivalente é
	// redundante e não entra (a ativa vence, como no import por unidade).
	activeIdentities := map[gtk1Identity]bool{}
	for _, r := range imp.Rows {
		key, err := textkey.Parse(strings.TrimSpace(r.Key))
		if err != nil || normalizeArtifactPlatform(key.Platform) != cov.active {
			continue
		}
		activeIdentities[identityOf(key)] = true
	}

	for _, r := range imp.Rows {
		key, err := textkey.Parse(strings.TrimSpace(r.Key))
		if err != nil {
			rows = append(rows, r) // legado v1/v2/v3: caminho SourceKey
			continue
		}
		platform := normalizeArtifactPlatform(key.Platform)
		cov.present[platform]++

		switch {
		case platform == PlatformCommon:
			if !pristineBuilt {
				pristine = nil
				if orig != nil {
					pristine = pristineGTK1Index(env, orig, version)
				}
				pristineBuilt = true
			}
			stored, found := pristine[identityOf(key)]
			switch {
			case found && stored == key.XXH64:
				if activeIdentities[identityOf(key)] {
					cov.skipped[platform]++
					continue
				}
				rows = append(rows, r)
			case found:
				cov.conflicts[platform]++
				issues = append(issues, platformRowIssue(imp.Metadata.ID, r,
					"common: xxh64 diferente do pristine da plataforma ativa"))
			default:
				cov.skipped[platform]++
				issues = append(issues, platformRowIssue(imp.Metadata.ID, r,
					"common: identidade ausente no pristine da plataforma ativa"))
			}
		case platform == cov.active:
			rows = append(rows, r)
		default:
			cov.skipped[platform]++
		}
	}
	imp.Rows = rows
	return imp, issues
}

// platformRowIssue espelha uma row recusada pela regra de plataforma no
// resumo (o mesmo shape das demais rows puladas).
func platformRowIssue(id string, row dto.TextRow, reason string) dto.ImportRowIssue {
	return dto.ImportRowIssue{
		ID:     id,
		Key:    row.Key,
		Index:  row.Index,
		Hash:   sourceHash(row),
		Text:   truncateRowIssue(importText(row)),
		Reason: reason,
	}
}

// platformCoverageSummary agrega a cobertura no DTO do resumo: plataforma
// ativa primeiro, common depois e as demais em ordem.
func platformCoverageSummary(cov *platformCoverage) (string, []dto.ImportPlatformCoverage) {
	names := map[string]bool{}
	for _, m := range []map[string]int{cov.present, cov.applied, cov.conflicts, cov.skipped} {
		for name := range m {
			names[name] = true
		}
	}
	out := make([]dto.ImportPlatformCoverage, 0, len(names))
	for name := range names {
		out = append(out, dto.ImportPlatformCoverage{
			Platform:  name,
			Common:    name == PlatformCommon,
			Rows:      cov.present[name],
			Applied:   cov.applied[name],
			Conflicts: cov.conflicts[name],
			Skipped:   cov.skipped[name],
		})
	}
	sort.Slice(out, func(i, j int) bool {
		rank := func(p string) int {
			switch {
			case p == cov.active:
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
	return cov.active, out
}

// platformUnreachableError é a mensagem da regra 3: nenhuma linha da ativa
// nem common aplicável, listando o que o artefato traz.
func platformUnreachableError(file string, cov *platformCoverage) string {
	return fmt.Sprintf(
		"%s: nenhuma linha da plataforma ativa %s nem common aplicável; plataformas no artefato: %s",
		file, cov.active, cov.platformsIn())
}
