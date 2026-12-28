package macrodic

import (
	"path/filepath"
	"sync"

	"ffresources/internal/families/ffx/profile/common"
)

type macroStampState struct {
	mu     sync.Mutex
	stamps map[common.GameVersion]map[string]common.FileStamp
}

func macroStampsFor(env *common.Env) *macroStampState {
	return common.StoreFor(env, "ffx.macrodic.stamps", func() *macroStampState {
		return &macroStampState{stamps: map[common.GameVersion]map[string]common.FileStamp{}}
	})
}

func macroStampPath(version common.GameVersion, loc string) string {
	return filepath.Join(common.GetLocalizationRootForVersion(version, loc), "menu", "macrodic.dcp")
}

func StampMacros(env *common.Env, version common.GameVersion, loc string) {
	st := macroStampsFor(env)
	st.mu.Lock()
	defer st.mu.Unlock()
	m := st.stamps[version]
	if m == nil {
		m = map[string]common.FileStamp{}
		st.stamps[version] = m
	}
	if stamp, ok := env.StampFile(macroStampPath(version, loc)); ok {
		m[loc] = stamp
	} else {
		delete(m, loc)
	}
}

func EnsureMacrosFresh(env *common.Env, version common.GameVersion) bool {
	changed := false
	for _, loc := range DefaultFirstLocalizations() {
		st := macroStampsFor(env)
		st.mu.Lock()
		stored, watched := st.stamps[version][loc]
		st.mu.Unlock()
		if !watched {
			continue
		}
		current, exists := env.StampFile(macroStampPath(version, loc))
		if !exists && stored == (common.FileStamp{}) {
			continue
		}
		if exists && current == stored {
			continue
		}
		changed = true
		break
	}
	if !changed {
		return false
	}

	common.LogVerbose("[macrodic] %s: binário mudou no disco - república os macros", version)
	for _, loc := range DefaultFirstLocalizations() {
		c := NewMacroDictionaryBinaryFile(env, loc, version)
		if err := c.LoadFromBinary(); err != nil {
			common.LogVerbose("[macrodic] pular %s: %v", loc, err)
			StampMacros(env, version, loc)
			continue
		}
		if err := c.PublishStrings(); err != nil {
			common.LogVerbose("[macrodic] %s: república falhou: %v", loc, err)
		}
		StampMacros(env, version, loc)
	}
	return true
}
