package service

import (
	"fmt"
	"strings"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/shared/dto"
)

// Baseline modes for an import:
//
//	baselineCompress: the import writes to mods/ ("Comprimir"). The baseline is
//	  the per-path filelist view (backup pristine for clean paths, current
//	  filelist for externally changed paths), with data/partN as fallback.
//	baselineInsertOnly: the import inserts into the filelist ("Inserir"). The
//	  same per-path view applies; there is no requirement to be the factory
//	  original, because external mods are expected.
type baselineMode int

const (
	baselineCompress baselineMode = iota
	baselineInsertOnly
)

// Internal validation sources. The public DTO still uses data/filelist; these
// two distinguish the two baseline policies for validators that need it.
const (
	validationSourceCompress   = "compress"
	validationSourceInsertOnly = "insert_only"
)

func baselineModeFor(writeMods, insertFilelist bool) baselineMode {
	if !writeMods && insertFilelist {
		return baselineInsertOnly
	}
	return baselineCompress
}

func validationSourceFor(writeMods, insertFilelist bool) string {
	if baselineModeFor(writeMods, insertFilelist) == baselineInsertOnly {
		return validationSourceInsertOnly
	}
	return validationSourceCompress
}

// gameFolderValid is the cheap check used to decide whether the filelist is a
// candidate source. The UI uses ValidateGameRoot/useInsertAvailability for the
// full validation (and to disable Insert).
func gameFolderValid(part string) bool {
	return strings.TrimSpace(config.GameRoot(config.NormalizePart(part))) != ""
}

func insertAvailable(part string) bool {
	v := (Service{}).ValidateGameRoot(part)
	return v.Configured && v.OK
}

// readFilelistBytes extracts a path from the filelist/white bin in memory.
// ImageFileIndexFor covers every indexed entry (including .ztr/.bin text
// containers and image payloads), so this is the single strict lookup.
func readFilelistBytes(part, rel string) ([]byte, error) {
	part = config.NormalizePart(part)
	key := normalizeImageRel(rel)
	if key == "" {
		return nil, fmt.Errorf("filelist: caminho vazio")
	}
	f, ok := ImageFileIndexFor(parts.Get(part))[key]
	if !ok || !f.Exists() {
		return nil, fmt.Errorf("filelist: %s não encontrado", rel)
	}
	return f.Read()
}

// resolveBaseline chooses the target bytes for a rel path. A visão de baseline
// já decide, POR CAMINHO, entre backup pristine e filelist atual; data/ é o
// fallback quando o caminho não está no filelist.
func resolveBaseline(part, rel string, _ baselineMode, variant ...string) (string, []byte, error) {
	part = config.NormalizePart(part)
	v := ""
	if len(variant) > 0 {
		v = strings.ToLower(strings.TrimSpace(variant[0]))
	}
	var flErr error
	if raw, err := ReadBaselineFilelistBytesVariant(part, rel, v); err == nil {
		return dto.ValidationSourceFilelist, raw, nil
	} else {
		flErr = err
	}
	raw, dataErr := readDataOnlyFile(part, rel)
	if dataErr == nil {
		return dto.ValidationSourceData, raw, nil
	}
	return "", nil, fmt.Errorf(
		"%s: não encontrado no filelist (%v) nem em data/partN (%v)", rel, flErr, dataErr)
}

// resolveBaselineTextUnit resolves a text unit for the chosen destination. A
// visão de baseline escolhe o backup ou o estado atual por caminho; data/ só
// entra quando a unidade não está no filelist.
func resolveBaselineTextUnit(part, unitID string, _ baselineMode, variant ...string) (string, *TextUnit, error) {
	part = config.NormalizePart(part)
	v := ""
	if len(variant) > 0 {
		v = strings.ToLower(strings.TrimSpace(variant[0]))
	}
	var flErr error
	if u, err := resolveFilelistTextUnitBaselineVariant(part, unitID, v); err == nil {
		return dto.ValidationSourceFilelist, u, nil
	} else {
		flErr = err
	}
	u, dataErr := resolveTextUnitSource(part, unitID, dto.ValidationSourceData)
	if dataErr == nil {
		return dto.ValidationSourceData, u, nil
	}
	return "", nil, fmt.Errorf(
		"%s: não encontrado no filelist (%v) nem em data/partN (%v)", unitID, flErr, dataErr)
}

// resolveFilelistTextUnitStrict resolves a unit from the filelist/white bin
// only. Unlike resolveValidatedTextUnit it never falls back to data/.
func resolveFilelistTextUnitStrict(part, id string) (*TextUnit, error) {
	return resolveFilelistTextUnitFrom(part, id, PartSources(parts.Get(part)))
}

// resolveFilelistTextUnitBaseline usa a visão de baseline por caminho.
func resolveFilelistTextUnitBaseline(part, id string) (*TextUnit, error) {
	return resolveFilelistTextUnitBaselineVariant(part, id, "")
}

func resolveFilelistTextUnitBaselineVariant(part, id, variant string) (*TextUnit, error) {
	return resolveFilelistTextUnitFrom(part, id, BaselineSourcesVariant(part, variant), variant)
}

func resolveFilelistTextUnitFrom(part, id string, sources *SourceIndex, variant ...string) (*TextUnit, error) {
	p := parts.Get(part)
	dir, base, err := UnitScope(id)
	if err != nil {
		return nil, err
	}
	v := ""
	if len(variant) > 0 {
		v = variant[0]
	}
	src := sources.UnitsOfVariant(id, v)
	if len(src) == 0 {
		return nil, fmt.Errorf("filelist: unidade %s não encontrada", id)
	}
	files := make(map[string]UnitFile, len(src))
	for lang, s := range src {
		files[lang] = UnitFile{
			Rel:       s.Rel,
			Container: ContainerOfExt(s.Rel),
			Source:    s,
		}
	}
	return buildResolvedUnit(id, dir, base, files, p)
}

// textUnitFromFilelist reports whether the unit's primary source is the white
// bin (as opposed to an on-disk data/partN source).
func textUnitFromFilelist(u *TextUnit) bool {
	if u == nil {
		return false
	}
	src, ok := u.Sources[u.PrimaryLang]
	return ok && src.Source.Bin != ""
}

// textOverlayMods says whether the text reader should overlay mods/partN on
// the pristine. Filelist sources follow the editor; insert-only and data
// sources must not read mods.
func textOverlayMods(source string, u *TextUnit) bool {
	switch source {
	case dto.ValidationSourceFilelist:
		return true
	case validationSourceCompress:
		return textUnitFromFilelist(u)
	default:
		return false
	}
}
