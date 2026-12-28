// Caminho do artefato de events: naming é decisão do núcleo compartilhado
// (shared/artifact.ArtifactNameSpec) — esta fachada só traduz a Collection
// para base/escopo ("event_<id>" numa entrada; "events" no bulk) e resolve
// a raiz. A serialização é do JSONFormatter (formatter.go/shared.go) e a
// gravação da camada de arquivo padronizada (formatters.NewWriter).
package artifactpaths

import (
	"fmt"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// eventsScope traduz as chaves da Collection para base/escopo da spec:
// uma entrada → event_<id>; várias (ou nenhuma) → events (bulk).
func eventsScope(keys []string) (base string, ids []string) {
	if len(keys) == 1 {
		return "event", keys
	}
	return "events", nil
}

func EventsJSONReadPath(env *common.Env, c dto.Collection, version common.GameVersion) (string, error) {
	base, ids := eventsScope(c.SortedKeys())
	return readCandidate(env, "", "", base, ids, version)
}

func DefaultEventsJSONPath(env *common.Env, version common.GameVersion) (string, error) {
	exportsPath := env.ModsExportsDir()
	if !common.IsPathExists(exportsPath) {
		return "", fmt.Errorf("exports directory not found: %s", exportsPath)
	}
	path, err := readCandidate(env, "", "", "events", nil, version)
	if err != nil {
		return "", err
	}
	if !common.IsPathExists(path) {
		return "", fmt.Errorf("events JSON file not found: %s", path)
	}
	return path, nil
}
