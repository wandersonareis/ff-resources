package services

import (
	"sync"
	"sync/atomic"

	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// serviceState agrupa TODO o estado derivado de uma árvore de gamefiles.
// Vive no registrador de stores do common.Env (StoreFor): cada contexto de
// operação tem o seu, e nada aqui é compartilhado entre contextos.
type serviceState struct {
	viewLoadMu sync.RWMutex

	dedupViewMu         sync.Mutex
	dedupViewCache      map[string]rawView
	dedupViewBuildMu    sync.Mutex
	dedupViewGeneration atomic.Uint64

	readyMu       sync.Mutex
	readyVersions map[common.GameVersion]error

	eventsStateMu sync.Mutex
	eventsStates  map[string]*eventsLoadState

	preloadMu         sync.Mutex
	preloadedVersions map[string]bool
	treeGeneration    atomic.Int64

	originalMu    sync.Mutex
	originalCache map[string]originalValue
	originalMacro map[common.GameVersion]dto.Collection

	refOriginalsMu    sync.Mutex
	refOriginalsCache map[string]map[string]map[string]string

	textSearchMu        sync.Mutex
	textSearchByVersion map[common.GameVersion]*textSearchIndexSlot

	vbfArchMu   sync.Mutex
	vbfArchives map[string]*vbf.Archive

	vbfSessionMu sync.Mutex
	vbfSessions  map[string]*vbfSession

	vbfSyncMu   sync.Mutex
	vbfSyncSeen map[string]string

	vbfImageDedupMu   sync.Mutex
	vbfImageByArchive map[string]map[string]openedVbfImage
}

func newServiceState() *serviceState {
	return &serviceState{
		dedupViewCache:      map[string]rawView{},
		readyVersions:       map[common.GameVersion]error{},
		eventsStates:        map[string]*eventsLoadState{},
		preloadedVersions:   map[string]bool{},
		originalCache:       map[string]originalValue{},
		originalMacro:       map[common.GameVersion]dto.Collection{},
		refOriginalsCache:   map[string]map[string]map[string]string{},
		textSearchByVersion: map[common.GameVersion]*textSearchIndexSlot{},
		vbfArchives:         map[string]*vbf.Archive{},
		vbfSessions:         map[string]*vbfSession{},
		vbfSyncSeen:         map[string]string{},
		vbfImageByArchive:   map[string]map[string]openedVbfImage{},
	}
}

// stateFor devolve o estado de serviço ligado ao contexto.
func stateFor(env *common.Env) *serviceState {
	return common.StoreFor(env, "ffx.service.state", newServiceState)
}
