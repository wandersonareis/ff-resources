// Caminho do artefato de help: naming é decisão do CHAMADOR — o helper
// aqui resolve o caminho canônico .json; a serialização é do JSONFormatter
// (formatter.go/shared.go) e a gravação da camada de arquivo padronizada
// (formatters.NewWriter).
package artifactpaths

import (
	"fmt"
	"path/filepath"

	"ffresources/internal/families/ffx/profile/common"
)

// HelpJSONPath resolve o caminho do artefato JSON único de help em
// mods/exports (padrão dos demais kinds): [<prefix>]help_all_localizations
// [_<versão>].json. prefix não vazio marca a origem do artefato (a
// seleção completa da árvore) sem colidir com o canônico.
func HelpJSONPath(version common.GameVersion, prefix string) (string, error) {
	exportsPath := common.ModsExportsDir()
	if err := common.EnsurePathExists(exportsPath); err != nil {
		return "", fmt.Errorf("error creating exports directory: %w", err)
	}
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	name := prefix + "help_all_localizations" + langSuffix + ".json"
	return filepath.Join(exportsPath, common.WithVersionSuffixFor(name, version)), nil
}

func HelpJSONReadPath(version common.GameVersion, prefix string) (string, error) {
	newPath, err := HelpJSONPath(version, prefix)
	if err != nil {
		return "", err
	}
	legacyPath := filepath.Join(filepath.Dir(newPath), common.WithVersionSuffixFor(prefix+"help_all_localizations.json", version))
	if common.IsPathExists(legacyPath) && !common.IsPathExists(newPath) {
		return legacyPath, nil
	}
	return newPath, nil
}
