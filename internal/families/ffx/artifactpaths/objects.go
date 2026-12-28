// Caminho do artefato de objects: naming é do núcleo compartilhado
// (shared/artifact.ArtifactNameSpec) — esta fachada só traduz a chave para
// a base física e resolve a raiz. A serialização é do JSONFormatter
// (formatter.go/shared.go) e a gravação da camada de arquivo padronizada
// (formatters.NewWriter).
package artifactpaths

import (
	"ffresources/internal/families/ffx/profile/common"
)

// ObjectsJSONPath resolve o caminho do JSON de um arquivo de objetos em
// exports/: <chave>_all_localizations<par>[_<versão>]_<plat>.json (chave =
// basename sem extensão).
func ObjectsJSONPath(env *common.Env, key string, version common.GameVersion) (string, error) {
	return canonicalPath(env, "", "", key, nil, version)
}

func ObjectsJSONReadPath(env *common.Env, key string, version common.GameVersion) (string, error) {
	return readCandidate(env, "", "", key, nil, version)
}
