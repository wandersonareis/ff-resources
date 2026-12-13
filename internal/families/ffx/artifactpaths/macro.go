// Caminho do artefato do dicionário de macros: naming é do núcleo
// compartilhado (shared/artifact.ArtifactNameSpec) — esta fachada só fixa a
// subpasta macrodic/ (organização, não plataforma) e a base canônica. A
// serialização é do JSONFormatter (formatter.go/shared.go) e a gravação da
// camada de arquivo padronizada (formatters.NewWriter).
package artifactpaths

import (
	"fmt"
	"path/filepath"

	"ffresources/internal/families/ffx/profile/common"
)

// macroSubdir é a subpasta dos artefatos do dicionário dentro de exports/.
const macroSubdir = "macrodic"

// legacyMacroJSONFileName é o nome antigo do JSON do dicionário de macros
// em exports/macrodic, mantido apenas como fallback de leitura.
const legacyMacroJSONFileName = "macro_dictionary_all_localizations.json"

func MacroJSONPath(version common.GameVersion) (string, error) {
	return canonicalPath(macroSubdir, "", "macro_dictionary", nil, version)
}

func DefaultMacroJSONPath(version common.GameVersion) (string, error) {
	dir := filepath.Join(common.ModsExportsDir(), macroSubdir)
	if !common.IsPathExists(dir) {
		return "", fmt.Errorf("macro exports directory not found: %s", dir)
	}
	path, err := readCandidate(macroSubdir, "", "macro_dictionary", nil, version)
	if err != nil {
		return "", err
	}
	if common.IsPathExists(path) {
		return path, nil
	}
	// Último fallback: o nome legado pré-par-de-idiomas (só com versão),
	// na pasta antiga da plataforma ou na flat.
	for _, d := range []string{dir, filepath.Join(common.ModsExportsDir(), platformSegment(), macroSubdir)} {
		legacy := filepath.Join(d, common.WithVersionSuffixFor(legacyMacroJSONFileName, version))
		if common.IsPathExists(legacy) {
			return legacy, nil
		}
	}
	return "", fmt.Errorf("macro dictionary JSON file not found: %s", path)
}
