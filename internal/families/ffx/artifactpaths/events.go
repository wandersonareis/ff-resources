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

// EventsJSONPath resolve o caminho canônico .json de events em exports/.
// Uma entrada → event_<id>_all_localizations_US_BR_<versão>_<plat>.json;
// várias → events_all_localizations_US_BR_<versão>_<plat>.json.
func EventsJSONPath(c dto.Collection, version common.GameVersion) (string, error) {
	base, ids := eventsScope(c.SortedKeys())
	return canonicalPath("", "", base, ids, version)
}

func EventsJSONReadPath(c dto.Collection, version common.GameVersion) (string, error) {
	base, ids := eventsScope(c.SortedKeys())
	return readCandidate("", "", base, ids, version)
}

func DefaultEventsJSONPath(version common.GameVersion) (string, error) {
	exportsPath := common.ModsExportsDir()
	if !common.IsPathExists(exportsPath) {
		return "", fmt.Errorf("exports directory not found: %s", exportsPath)
	}
	path, err := readCandidate("", "", "events", nil, version)
	if err != nil {
		return "", err
	}
	if !common.IsPathExists(path) {
		return "", fmt.Errorf("events JSON file not found: %s", path)
	}
	return path, nil
}
