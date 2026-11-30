// Caminho do artefato de objects: naming é decisão do CHAMADOR — o helper
// aqui resolve o caminho canônico .json; a serialização é do JSONFormatter
// (formatter.go/shared.go) e a gravação da camada de arquivo padronizada
// (formatters.NewWriter).
package artifactpaths

import (
	"fmt"
	"path/filepath"

	"ffresources/internal/families/ffx/profile/common"
)

// ObjectsJSONPath resolve o caminho do JSON de um arquivo de objetos em
// edits/: <chave>_all_localizations.json (chave = basename sem extensão).
func ObjectsJSONPath(key string, version common.GameVersion) (string, error) {
	editsPath := filepath.Join(common.GameFilesRoot, common.ModsFolder, "edits")
	if err := common.EnsurePathExists(editsPath); err != nil {
		return "", fmt.Errorf("error creating edits directory: %w", err)
	}
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	name := key + "_all_localizations" + langSuffix + ".json"
	return filepath.Join(editsPath, common.WithVersionSuffixFor(name, version)), nil
}

func ObjectsJSONReadPath(key string, version common.GameVersion) (string, error) {
	newPath, err := ObjectsJSONPath(key, version)
	if err != nil {
		return "", err
	}
	legacyPath := filepath.Join(filepath.Dir(newPath), common.WithVersionSuffixFor(key+"_all_localizations.json", version))
	if common.IsPathExists(legacyPath) && !common.IsPathExists(newPath) {
		return legacyPath, nil
	}
	return newPath, nil
}
