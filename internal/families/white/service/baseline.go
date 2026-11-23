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
//	baselineCompress: the import writes to mods/ ("Comprimir"). The pristine is
//	  the validated filelist first, with data/partN as fallback. Without a valid
//	  game folder there is no filelist source, so data is used.
//	baselineInsertOnly: the import only inserts into the filelist ("Inserir").
//	  The target MUST come from the filelist; there is no data fallback.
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

// resolveBaseline chooses the target bytes for a rel path according to the
// destination policy. It returns the effective source even on error so callers
// can decide warning vs. error (data = warning for text, error for images).
func resolveBaseline(part, rel string, mode baselineMode) (string, []byte, error) {
	part = config.NormalizePart(part)
	if mode == baselineInsertOnly {
		if !gameFolderValid(part) {
			return dto.ValidationSourceFilelist, nil, fmt.Errorf(
				"filelist: instalação do jogo não configurada/válida para %s", part)
		}
		raw, err := readFilelistBytes(part, rel)
		return dto.ValidationSourceFilelist, raw, err
	}

	if gameFolderValid(part) {
		if raw, err := readFilelistBytes(part, rel); err == nil {
			return dto.ValidationSourceFilelist, raw, nil
		}
	}
	raw, err := readDataOnlyFile(part, rel)
	return dto.ValidationSourceData, raw, err
}

// resolveBaselineTextUnit resolves a text unit for the chosen destination.
func resolveBaselineTextUnit(part, unitID string, mode baselineMode) (string, *TextUnit, error) {
	part = config.NormalizePart(part)
	if mode == baselineInsertOnly {
		if !gameFolderValid(part) {
			return dto.ValidationSourceFilelist, nil, fmt.Errorf(
				"filelist: instalação do jogo não configurada/válida para %s", part)
		}
		u, err := resolveFilelistTextUnitStrict(part, unitID)
		return dto.ValidationSourceFilelist, u, err
	}

	if gameFolderValid(part) {
		if u, err := resolveFilelistTextUnitStrict(part, unitID); err == nil {
			return dto.ValidationSourceFilelist, u, nil
		}
	}
	u, err := resolveTextUnitSource(part, unitID, dto.ValidationSourceData)
	return dto.ValidationSourceData, u, err
}

// resolveFilelistTextUnitStrict resolves a unit from the filelist/white bin
// only. Unlike resolveValidatedTextUnit it never falls back to data/.
func resolveFilelistTextUnitStrict(part, id string) (*TextUnit, error) {
	p := parts.Get(part)
	dir, base, err := UnitScope(id)
	if err != nil {
		return nil, err
	}
	src := PartSources(p).UnitsOf(id)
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
