package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
	"fmt"
	"strings"
)

// resolveBaselineTextUnit resolves a text unit for the chosen destination. A
// visão de baseline escolhe o backup ou o estado atual por caminho; data/ só
// entra quando a unidade não está no filelist.
func resolveBaselineTextUnit(env *common.Env, part, unitID string, _ core.BaselineMode, variant ...string) (string, *core.TextUnit, error) {
	part = common.NormalizePartID(part)
	v := ""
	if len(variant) > 0 {
		v = strings.ToLower(strings.TrimSpace(variant[0]))
	}
	var flErr error
	if u, err := filelist.ResolveFilelistTextUnitBaselineVariant(env, part, unitID, v); err == nil {
		return dto.ValidationSourceFilelist, u, nil
	} else {
		flErr = err
	}
	u, dataErr := resolveTextUnitSource(env, part, unitID, dto.ValidationSourceData)
	if dataErr == nil {
		return dto.ValidationSourceData, u, nil
	}
	return "", nil, fmt.Errorf(
		"%s: não encontrado no filelist (%v) nem em data/partN (%v)", unitID, flErr, dataErr)
}

// textUnitFromFilelist reports whether the unit's primary source is the white
// bin (as opposed to an on-disk data/partN source).
func textUnitFromFilelist(u *core.TextUnit) bool {
	if u == nil {
		return false
	}
	src, ok := u.Sources[u.PrimaryLang]
	return ok && src.Source.Bin != ""
}

// textOverlayMods says whether the text reader should overlay mods/partN on
// the pristine. Filelist sources follow the editor; insert-only and data
// sources must not read mods.
func textOverlayMods(source string, u *core.TextUnit) bool {
	switch source {
	case dto.ValidationSourceFilelist:
		return true
	case core.ValidationSourceCompress:
		return textUnitFromFilelist(u)
	default:
		return false
	}
}
