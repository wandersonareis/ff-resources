// Caminho do artefato do dicionário de macros: naming é decisão do
// CHAMADOR — os helpers aqui resolvem o caminho canônico .json; a
// serialização é do JSONFormatter (formatter.go/shared.go) e a gravação
// da camada de arquivo padronizada (formatters.NewWriter).
package artifactpaths

import (
	"fmt"
	"path/filepath"

	"ffresources/internal/families/ffx/profile/common"
)

// legacyMacroJSONFileName é o nome antigo do JSON do dicionário de macros em
// edits/macrodic, mantido apenas como fallback de leitura.
const legacyMacroJSONFileName = "macro_dictionary_all_localizations.json"

func macroJSONFileName(langSuffix string) string {
	return "macro_dictionary_all_localizations" + langSuffix + ".json"
}

func macroEditsPath() (string, error) {
	path := filepath.Join(common.GameFilesRoot, common.ModsFolder, "edits", "macrodic")
	if err := common.EnsurePathExists(path); err != nil {
		return "", fmt.Errorf("error creating macro edits directory: %w", err)
	}
	return path, nil
}

func MacroJSONPath(version common.GameVersion) (string, error) {
	dir, err := macroEditsPath()
	if err != nil {
		return "", err
	}
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, common.WithVersionSuffixFor(macroJSONFileName(langSuffix), version)), nil
}

func DefaultMacroJSONPath(version common.GameVersion) (string, error) {
	dir := filepath.Join(common.GameFilesRoot, common.ModsFolder, "edits", "macrodic")
	if !common.IsPathExists(dir) {
		return "", fmt.Errorf("macro edits directory not found: %s", dir)
	}
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	newPath := filepath.Join(dir, common.WithVersionSuffixFor(macroJSONFileName(langSuffix), version))
	if common.IsPathExists(newPath) {
		return newPath, nil
	}
	legacyPath := filepath.Join(dir, common.WithVersionSuffixFor(legacyMacroJSONFileName, version))
	if common.IsPathExists(legacyPath) {
		return legacyPath, nil
	}
	return "", fmt.Errorf("macro dictionary JSON file not found: %s", newPath)
}
