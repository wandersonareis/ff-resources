package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"strings"
)

func ImageFileIndexFor(env *common.Env, p parts.Part) map[string]core.ImageFile {
	st := stateFor(env)
	key := p.ID() + "|" + env.GameRoot(p.ID())
	st.imageFileIndexMu.Lock()
	if m, ok := st.imageFileIndexCache[key]; ok {
		st.imageFileIndexMu.Unlock()
		return m
	}
	st.imageFileIndexMu.Unlock()

	m := map[string]core.ImageFile{}
	for _, idx := range DiscoverPart(env, p).Indexes {
		if idx.Container == "" {
			continue
		}
		zone := core.ZoneOfIndex(idx)
		for _, e := range IndexEntries(p, idx, nil) {
			rel := strings.ToLower(core.FilelistDataPath(zone, e.Path))
			if _, exists := m[rel]; exists {
				continue
			}
			m[rel] = core.ImageFile{
				Part:  p.ID(),
				Rel:   rel,
				Bin:   idx.Container,
				Coll:  idx.Coll,
				VPath: e.Path,
			}
		}
	}

	st.imageFileIndexMu.Lock()
	st.imageFileIndexCache[key] = m
	st.imageFileIndexMu.Unlock()
	return m
}

func InvalidateImageFileIndex(env *common.Env, part string) {
	if env != nil {
		env.ResetStores()
	}
}
