package macrodic

import (
	"path/filepath"
	"sort"

	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/profile/common"
	"fmt"
)

// DefaultFirstLocalizations returns the default localization followed by the
// remaining supported localizations in sorted order, so the default is always
// read first and the others populate afterwards.
func DefaultFirstLocalizations() []string {
	keys := make([]string, 0, len(common.SupportedLanguages))
	for loc := range common.SupportedLanguages {
		if loc == common.DefaultLocalization {
			continue
		}
		keys = append(keys, loc)
	}
	sort.Strings(keys)
	return append([]string{common.DefaultLocalization}, keys...)
}

// ReadMacroDictionaryContainers reads the macro dictionary binary of the default
// localization first, then populates with the other available localizations.
// A missing default file is an error; other missing files are skipped.
func ReadMacroDictionaryContainers(version common.GameVersion) (map[string]*MacroDictionaryBinaryFile, error) {
	return ReadMacroDictionaryContainersFrom(version, common.SourcePreferred)
}

// ReadMacroDictionaryContainersFrom é ReadMacroDictionaryContainers lendo da
// árvore indicada. SourceData entrega o macrodic pristine de data/ (coluna
// Original); o chamador NÃO deve publicar no datastore.
func ReadMacroDictionaryContainersFrom(version common.GameVersion, src common.FileSource) (map[string]*MacroDictionaryBinaryFile, error) {
	if err := ffxencoding.EnsureAllCharsetsLoaded(version); err != nil {
		return nil, fmt.Errorf("charset maps not loaded: %w", err)
	}
	result := make(map[string]*MacroDictionaryBinaryFile)
	for _, loc := range DefaultFirstLocalizations() {
		path := filepath.Join(common.GetLocalizationRootForVersion(version, loc), "menu", "macrodic.dcp")
		accessor, err := common.NewFileAccessorFrom(path, src)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve macro dictionary file: %w", err)
		}
		data, err := accessor.ReadBytes()
		if err != nil || len(data) == 0 {
			if loc == common.DefaultLocalization {
				return nil, fmt.Errorf("default macro dictionary not found: %s (%s)", path, src)
			}
			common.LogVerbose("Skipping missing macro dictionary for localization: %s", loc)
			continue
		}
		c, err := NewMacroDictionaryBinaryFileFromBytes(data, loc, version)
		if err != nil {
			return nil, fmt.Errorf("failed to parse macro dictionary for localization %s: %w", loc, err)
		}
		result[loc] = c
	}
	return result, nil
}

// MacroRelPath devolve o caminho relativo do binário do dicionário de macros
// (mesmo para todas as localizações — cada uma tem o seu sob a raiz dela).
func MacroRelPath() string {
	return filepath.Join("menu", "macrodic.dcp")
}

// SortedLocalizationKeys returns the sorted localization keys of the given
// containers for deterministic export output.
func SortedLocalizationKeys(containers map[string]*MacroDictionaryBinaryFile) []string {
	keys := make([]string, 0, len(containers))
	for loc := range containers {
		keys = append(keys, loc)
	}
	sort.Strings(keys)
	return keys
}

// PublishMacroDictionaryContainers publishes every given container into the
// datastore, default localization first, so MCR lookups resolve for all
// available languages.
func PublishMacroDictionaryContainers(containers map[string]*MacroDictionaryBinaryFile) {
	for _, loc := range DefaultFirstLocalizations() {
		if c, ok := containers[loc]; ok && c != nil {
			_ = c.PublishStrings()
		}
	}
}

// SaveMacroDictionaryBinaries grava o container do idioma PADRÃO (`us`) no
// caminho mods/ da plataforma. O dicionário é reconstruído inteiro para
// preservar os chunks, mas só o container `us` é editado pelo import/apply
// (o PT-BR vive no slot `us`); os demais idiomas são referência de leitura.
// O destino segue a fonte pristine (nome/caixa reais) e um container sem
// fonte `us` não é criado.
func SaveMacroDictionaryBinaries(containers map[string]*MacroDictionaryBinaryFile) error {
	c := containers[common.DefaultLocalization]
	if c == nil || len(c.Bytes) == 0 {
		common.LogVerbose("macro: container %s ausente; nada gravado", common.DefaultLocalization)
		return nil
	}
	rel := filepath.Join(
		common.GetLocalizationRootForVersion(c.Version, common.DefaultLocalization),
		MacroRelPath())
	path, ok := common.ModsPathForSource(rel)
	if !ok {
		common.LogWarning("macro: binário %s/%s ausente na fonte da plataforma; nada gravado",
			common.DefaultLocalization, MacroRelPath())
		return nil
	}
	if err := common.WriteBytesToFile(path, c.Bytes); err != nil {
		return fmt.Errorf("failed to write macro dictionary binary for localization %s: %w", common.DefaultLocalization, err)
	}
	common.LogVerbose("Wrote macro dictionary binary: %s (%d bytes)", path, len(c.Bytes))
	return nil
}
