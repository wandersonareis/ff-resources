package filelist

import (
	"sync"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
)

// state agrupa todos os caches derivados de uma árvore do filelist. Vive no
// Env (StoreFor): cada contexto/sessão tem os seus.
type state struct {
	filelistMu    sync.Mutex
	filelistCache map[string]*fl.Collection

	embeddedMu    sync.Mutex
	embeddedCache map[string]*fl.Collection

	binsMu    sync.Mutex
	binsCache map[string]map[string]string

	sourcesMu    sync.Mutex
	sourcesCache map[string]*core.SourceIndex

	imageFileIndexMu    sync.Mutex
	imageFileIndexCache map[string]map[string]core.ImageFile

	imageContainersMu    sync.Mutex
	imageContainersCache map[string]map[string]string

	baselineMu    sync.Mutex
	baselineCache map[string]*baselineView

	audioVariantsMu    sync.Mutex
	audioVariantsCache map[string][]string

	audioMembershipMu    sync.Mutex
	audioMembershipCache map[string]map[string][]string

	warnedMu      sync.Mutex
	warnedSources map[string]bool
}

func stateFor(env *common.Env) *state {
	return common.StoreFor(env, "white.filelist.state", func() *state {
		return &state{
			filelistCache:        map[string]*fl.Collection{},
			embeddedCache:        map[string]*fl.Collection{},
			binsCache:            map[string]map[string]string{},
			sourcesCache:         map[string]*core.SourceIndex{},
			imageFileIndexCache:  map[string]map[string]core.ImageFile{},
			imageContainersCache: map[string]map[string]string{},
			baselineCache:        map[string]*baselineView{},
			audioVariantsCache:   map[string][]string{},
			audioMembershipCache: map[string]map[string][]string{},
			warnedSources:        map[string]bool{},
		}
	})
}
