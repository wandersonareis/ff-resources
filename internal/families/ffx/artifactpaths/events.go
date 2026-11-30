// Caminho do artefato de events: naming é decisão do CHAMADOR — os
// helpers aqui resolvem o caminho canônico .json; a serialização é do
// JSONFormatter (formatter.go/shared.go) e a gravação da camada de
// arquivo padronizada (formatters.NewWriter).
package artifactpaths

import (
	"fmt"
	"path/filepath"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// EventsJSONPath resolve o caminho canônico .json de events em edits/.
// Uma entrada → event_<id>_all_localizations_US_BR.json; várias →
// events_all_localizations_US_BR.json.
func eventsJSONFileName(keys []string, langSuffix string) string {
	if len(keys) == 1 {
		return "event_" + keys[0] + "_all_localizations" + langSuffix + ".json"
	}
	return "events_all_localizations" + langSuffix + ".json"
}

func EventsJSONPath(c dto.Collection, version common.GameVersion) (string, error) {
	editsPath := filepath.Join(common.GameFilesRoot, common.ModsFolder, "edits")
	if err := common.EnsurePathExists(editsPath); err != nil {
		return "", fmt.Errorf("error creating edits directory: %w", err)
	}
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	fileName := eventsJSONFileName(c.SortedKeys(), langSuffix)
	return filepath.Join(editsPath, common.WithVersionSuffixFor(fileName, version)), nil
}

func EventsJSONReadPath(c dto.Collection, version common.GameVersion) (string, error) {
	newPath, err := EventsJSONPath(c, version)
	if err != nil {
		return "", err
	}
	legacyName := eventsJSONFileName(c.SortedKeys(), "")
	legacyPath := filepath.Join(filepath.Dir(newPath), common.WithVersionSuffixFor(legacyName, version))
	if common.IsPathExists(legacyPath) && !common.IsPathExists(newPath) {
		return legacyPath, nil
	}
	return newPath, nil
}

func DefaultEventsJSONPath(version common.GameVersion) (string, error) {
	editsPath := filepath.Join(common.GameFilesRoot, common.ModsFolder, "edits")
	if !common.IsPathExists(editsPath) {
		return "", fmt.Errorf("edits directory not found: %s", editsPath)
	}
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	newName := "events_all_localizations" + langSuffix + ".json"
	newPath := filepath.Join(editsPath, common.WithVersionSuffixFor(newName, version))
	if common.IsPathExists(newPath) {
		return newPath, nil
	}
	legacyPath := filepath.Join(editsPath, common.WithVersionSuffixFor("events_all_localizations.json", version))
	if common.IsPathExists(legacyPath) {
		return legacyPath, nil
	}
	return "", fmt.Errorf("events JSON file not found: %s", newPath)
}
