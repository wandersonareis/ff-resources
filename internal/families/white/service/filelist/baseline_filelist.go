package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	"fmt"
	"strings"
)

// GameFolderValid is the cheap check used to decide whether the filelist is a
// candidate source. The UI uses ValidateGameRoot/useInsertAvailability for the
// full validation (and to disable Insert).
func GameFolderValid(env *common.Env, part string) bool {
	return strings.TrimSpace(env.GameRoot(common.NormalizePartID(part))) != ""
}

func InsertAvailable(part string) bool {
	v := (FilelistService{}).ValidateGameRoot(part)
	return v.Configured && v.OK
}

// readFilelistBytes extracts a path from the filelist/white bin in memory.
// ImageFileIndexFor covers every indexed entry (including .ztr/.bin text
// containers and image payloads), so this is the single strict lookup.
func readFilelistBytes(env *common.Env, part, rel string) ([]byte, error) {
	part = common.NormalizePartID(part)
	key := core.NormalizeImageRel(rel)
	if key == "" {
		return nil, fmt.Errorf("filelist: caminho vazio")
	}
	f, ok := ImageFileIndexFor(env, parts.Get(part))[key]
	if !ok || !f.Exists() {
		return nil, fmt.Errorf("filelist: %s não encontrado", rel)
	}
	return f.Read()
}

// ResolveBaseline chooses the target bytes for a rel path. A visão de baseline
// já decide, POR CAMINHO, entre backup pristine e filelist atual; data/ é o
// fallback quando o caminho não está no filelist.
func ResolveBaseline(env *common.Env, part, rel string, _ core.BaselineMode, variant ...string) (string, []byte, error) {
	part = common.NormalizePartID(part)
	v := ""
	if len(variant) > 0 {
		v = strings.ToLower(strings.TrimSpace(variant[0]))
	}
	var flErr error
	if raw, err := ReadBaselineFilelistBytesVariant(env, part, rel, v); err == nil {
		return dto.ValidationSourceFilelist, raw, nil
	} else {
		flErr = err
	}
	raw, dataErr := core.ReadDataOnlyFile(env, part, rel)
	if dataErr == nil {
		return dto.ValidationSourceData, raw, nil
	}
	return "", nil, fmt.Errorf(
		"%s: não encontrado no filelist (%v) nem em data/partN (%v)", rel, flErr, dataErr)
}

// ResolveFilelistTextUnitStrict resolves a unit from the filelist/white bin
// only. Unlike resolveValidatedTextUnit it never falls back to data/.
func ResolveFilelistTextUnitStrict(env *common.Env, part, id string) (*core.TextUnit, error) {
	return ResolveFilelistTextUnitFrom(env, part, id, PartSources(env, parts.Get(part)))
}

func ResolveFilelistTextUnitBaselineVariant(env *common.Env, part, id, variant string) (*core.TextUnit, error) {
	return ResolveFilelistTextUnitFrom(env, part, id, BaselineSourcesVariant(env, part, variant), variant)
}

func ResolveFilelistTextUnitFrom(env *common.Env, part, id string, sources *core.SourceIndex, variant ...string) (*core.TextUnit, error) {
	v := ""
	if len(variant) > 0 {
		v = variant[0]
	}
	return ResolveFilelistTextUnitFromSource(part, id, sources, v, env.DefaultLanguage())
}

// ResolveFilelistTextUnitFromSource é ResolveFilelistTextUnitFrom com o
// idioma fonte explícito (o export multi lê a config uma vez por export, não
// uma vez por unidade).
func ResolveFilelistTextUnitFromSource(part, id string, sources *core.SourceIndex, variant, sourceLang string) (*core.TextUnit, error) {
	p := parts.Get(part)
	dir, base, err := core.UnitScope(id)
	if err != nil {
		return nil, err
	}
	src := sources.UnitsOfVariant(id, variant)
	if len(src) == 0 {
		return nil, fmt.Errorf("filelist: unidade %s não encontrada", id)
	}
	files := make(map[string]core.UnitFile, len(src))
	for lang, s := range src {
		files[lang] = core.UnitFile{
			Rel:       s.Rel,
			Container: core.ContainerOfExt(s.Rel),
			Source:    s,
		}
	}
	return core.BuildResolvedUnitSource(id, dir, base, files, p, sourceLang)
}
