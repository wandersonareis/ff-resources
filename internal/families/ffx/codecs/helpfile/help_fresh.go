package helpfile

import (
	"path/filepath"
	"sync"

	"ffresources/internal/families/ffx/profile/common"
)

type helpStampState struct {
	mu     sync.Mutex
	stamps map[common.GameVersion]map[string]common.FileStamp
}

func helpStampsFor(env *common.Env) *helpStampState {
	return common.StoreFor(env, "ffx.helpfile.stamps", func() *helpStampState {
		return &helpStampState{stamps: map[common.GameVersion]map[string]common.FileStamp{}}
	})
}

func helpStampRelPath(version common.GameVersion, name string) string {
	return filepath.Join(
		common.GetLocalizationRootForVersion(version, common.DefaultLocalization),
		HelpRelPath(name),
	)
}

func stampPanel(env *common.Env, version common.GameVersion, name string) {
	st := helpStampsFor(env)
	st.mu.Lock()
	defer st.mu.Unlock()
	m := st.stamps[version]
	if m == nil {
		m = map[string]common.FileStamp{}
		st.stamps[version] = m
	}
	if stamp, ok := env.StampFile(helpStampRelPath(version, name)); ok {
		m[name] = stamp
	} else {
		delete(m, name)
	}
}

func StampAllPanels(env *common.Env, version common.GameVersion, names []string) {
	for _, name := range names {
		stampPanel(env, version, name)
	}
}

func EnsureHelpFresh(env *common.Env, version common.GameVersion) bool {
	if !HasHelp(env, version) {
		_ = EnsureHelpLoaded(env, version)
		return false
	}

	changed := false
	for _, entry := range HelpEntries {
		if GetHelp(env, version, entry.Name) == nil {
			continue
		}
		st := helpStampsFor(env)
		st.mu.Lock()
		stored, watched := st.stamps[version][entry.Name]
		st.mu.Unlock()
		if !watched {
			continue
		}
		current, exists := env.StampFile(helpStampRelPath(version, entry.Name))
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

	common.LogVerbose("[helpfile] %s: binário mudou no disco - recarregando painéis", version)
	ClearHelp(env, version)
	if err := EnsureHelpLoaded(env, version); err != nil {
		common.LogWarning("[helpfile] recarga falhou (store mantém o anterior): %v", err)
		return false
	}
	return true
}
