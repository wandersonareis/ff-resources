package event

import (
	"path/filepath"
	"sync"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/models"
)

type eventStampState struct {
	mu     sync.Mutex
	stamps map[common.GameVersion]map[string]common.FileStamp
}

func stampsFor(env *common.Env) *eventStampState {
	return common.StoreFor(env, "ffx.event.stamps", func() *eventStampState {
		return &eventStampState{stamps: map[common.GameVersion]map[string]common.FileStamp{}}
	})
}

func eventStampRelPath(version common.GameVersion, eventID string) (string, error) {
	rel, err := EventRelPath(eventID)
	if err != nil {
		return "", err
	}
	return filepath.Join(common.GetLocalizationRootForVersion(version, common.DefaultLocalization), rel), nil
}

func ClearEventStamps(env *common.Env, version common.GameVersion) {
	st := stampsFor(env)
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.stamps, version)
}

func ClearAllEventStamps(env *common.Env) {
	st := stampsFor(env)
	st.mu.Lock()
	defer st.mu.Unlock()
	st.stamps = map[common.GameVersion]map[string]common.FileStamp{}
}

func StampEvent(env *common.Env, version common.GameVersion, eventID string) {
	st := stampsFor(env)
	st.mu.Lock()
	defer st.mu.Unlock()
	m := st.stamps[version]
	if m == nil {
		m = map[string]common.FileStamp{}
		st.stamps[version] = m
	}
	rel, err := eventStampRelPath(version, eventID)
	if err != nil {
		return
	}
	if stamp, ok := env.StampFile(rel); ok {
		m[eventID] = stamp
	} else {
		delete(m, eventID)
	}
}

func stampAllEvents(env *common.Env, version common.GameVersion, eventIDs []string) {
	for _, id := range eventIDs {
		StampEvent(env, version, id)
	}
}

func EnsureAllEventsFresh(env *common.Env, version common.GameVersion, eventIDs []string) bool {
	st := stampsFor(env)
	st.mu.Lock()
	var ids []string
	if len(eventIDs) == 0 {
		for id := range st.stamps[version] {
			ids = append(ids, id)
		}
	} else {
		ids = eventIDs
	}
	st.mu.Unlock()

	any := false
	for _, id := range ids {
		if EnsureEventFresh(env, version, id) {
			any = true
		}
	}
	return any
}

func EnsureEventFresh(env *common.Env, version common.GameVersion, eventID string) bool {
	st := stampsFor(env)
	st.mu.Lock()
	stored, watched := st.stamps[version][eventID]
	st.mu.Unlock()
	if !watched {
		return false
	}

	rel, err := eventStampRelPath(version, eventID)
	if err != nil {
		return false
	}
	current, exists := env.StampFile(rel)
	if exists && current == stored {
		return false
	}
	if !exists && stored == (common.FileStamp{}) {
		return false
	}

	common.LogVerbose("[event] %s: binário mudou no disco - recarregando", eventID)
	eventFile, rerr := ReadCompleteEventFile(env, models.NewEventFileInfo(eventID, version))
	StampEvent(env, version, eventID)
	if rerr != nil {
		common.LogWarning("[event] %s: recarga falhou (store mantém o anterior): %v", eventID, rerr)
		return false
	}
	if eventFile == nil {
		common.LogVerbose("[event] %s: recarga sem conteúdo - store mantém o anterior", eventID)
		return false
	}
	return true
}
