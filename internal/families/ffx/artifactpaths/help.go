// Caminho do artefato de help: naming é do núcleo compartilhado
// (shared/artifact.ArtifactNameSpec) — esta fachada só traduz prefixo/base
// e resolve a raiz. A serialização é do JSONFormatter (formatter.go/
// shared.go) e a gravação da camada de arquivo padronizada
// (formatters.NewWriter).
package artifactpaths

import (
	"ffresources/internal/families/ffx/profile/common"
)

// HelpJSONPath resolve o caminho do artefato JSON único de help em
// exports/ (padrão dos demais kinds): [<prefix>]help_all_localizations
// <par>[_<versão>]_<plat>.json. prefix não vazio marca a origem do artefato
// (a seleção completa da árvore) sem colidir com o canônico.
func HelpJSONPath(env *common.Env, version common.GameVersion, prefix string) (string, error) {
	return canonicalPath(env, "", prefix, "help", nil, version)
}

func HelpJSONReadPath(env *common.Env, version common.GameVersion, prefix string) (string, error) {
	return readCandidate(env, "", prefix, "help", nil, version)
}
