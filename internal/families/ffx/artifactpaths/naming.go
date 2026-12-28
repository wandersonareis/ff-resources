// Tradução FFX da convenção compartilhada de nomes de artefato
// (shared/artifact.ArtifactNameSpec): a fachada só resolve raiz, base física
// por kind, qualificador de versão do jogo e a plataforma ativa — o FORMATO
// do nome é do núcleo compartilhado, idêntico nos apps. A pasta é a única
// exports/ (ModsExportsDir, sem subpasta de plataforma) e a plataforma vai
// no nome, por último: events_all_localizations_US_BR_ffx_ps3.json.
//
// Os caminhos de LEITURA mantêm a cadeia de fallback para os layouts
// anteriores à uniformização, nesta ordem: canônico novo → flat sem
// plataforma (com/sem par de idiomas) → pasta antiga <plataforma>/
// (com/sem par). Artefato antigo continua legível mesmo sem a migração
// de layout ter rodado.
package artifactpaths

import (
	"fmt"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	formatters "ffresources/internal/shared/artifact"
)

// platformSegment é o segmento de plataforma ativo já normalizado pela
// convenção compartilhada (o FFX usa steam/ps3/ps4/nsw; nada a mapear).
func platformSegment(env *common.Env) string {
	seg, err := formatters.PlatformSegment(env.Platform().String())
	if err != nil {
		return env.Platform().String()
	}
	return seg
}

func versionQualifier(version common.GameVersion) string {
	return strings.TrimPrefix(version.Suffix(), "_")
}

// artifactSpec monta a spec canônica FFX: base física, escopo e versão do
// jogo como qualificador; a plataforma entra por último (no núcleo).
func artifactSpec(env *common.Env, prefix, base string, ids []string, langSuffix string, version common.GameVersion) formatters.ArtifactNameSpec {
	return formatters.ArtifactNameSpec{
		Prefix:     prefix,
		Base:       base,
		IDs:        ids,
		LangSuffix: langSuffix,
		Qualifiers: []string{versionQualifier(version)},
		Platform:   platformSegment(env),
	}
}

// CanonicalExportPath é a fachada exportada da tradução FFX: monta a spec
// (base física + escopo + versão) e resolve o caminho canônico novo. É o
// ponto único que service/export_paths.go usa para os artefatos por escopo
// (bulk de tabelas, subconjuntos) sem reconstruir nome na mão.
func CanonicalExportPath(env *common.Env, subdir, prefix, base string, ids []string, version common.GameVersion) (string, error) {
	return canonicalPath(env, subdir, prefix, base, ids, version)
}

// canonicalPath resolve (e cria) o caminho do artefato no layout novo:
// <exports>/<subdir>/<nome canônico>. subdir vazio = direto em exports/.
func canonicalPath(env *common.Env, subdir, prefix, base string, ids []string, version common.GameVersion) (string, error) {
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	path, err := formatters.ResolveExportPath(env.ModsExportsDir(), subdir,
		artifactSpec(env, prefix, base, ids, langSuffix, version))
	if err != nil {
		return "", err
	}
	if err := common.EnsurePathExists(filepath.Dir(path)); err != nil {
		return "", fmt.Errorf("error creating exports directory: %w", err)
	}
	return path, nil
}

// legacyFileName monta o nome nos moldes antigos (sem plataforma):
// <prefix><base><escopo>_all_localizations<lang>[_<versão>].json —
// o formato que os fallbacks de leitura ainda precisam reconhecer.
func legacyFileName(prefix, base string, ids []string, langSuffix string, version common.GameVersion) (string, error) {
	scope, err := formatters.ScopeSegment(ids)
	if err != nil {
		return "", err
	}
	name := prefix + base + scope + "_all_localizations" + langSuffix
	if version.String() != "" {
		name += "_" + versionQualifier(version)
	}
	return name + ".json", nil
}

// readCandidate devolve o primeiro caminho existente da cadeia de leitura
// (canônico novo primeiro) ou o canônico quando nenhum existe — o chamador
// decide o erro a partir dele.
func readCandidate(env *common.Env, subdir, prefix, base string, ids []string, version common.GameVersion) (string, error) {
	canonical, err := canonicalPath(env, subdir, prefix, base, ids, version)
	if err != nil {
		return "", err
	}
	if common.IsPathExists(canonical) {
		return canonical, nil
	}
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	root := env.ModsExportsDir()
	legacyDir := filepath.Join(root, platformSegment(env))
	if subdir != "" {
		legacyDir = filepath.Join(legacyDir, subdir)
	}
	flatDir := root
	if subdir != "" {
		flatDir = filepath.Join(root, subdir)
	}
	for _, dir := range []string{flatDir, legacyDir} {
		for _, ls := range []string{langSuffix, ""} {
			name, lerr := legacyFileName(prefix, base, ids, ls, version)
			if lerr != nil {
				return "", lerr
			}
			cand := filepath.Join(dir, name)
			if common.IsPathExists(cand) {
				return cand, nil
			}
		}
	}
	return canonical, nil
}
