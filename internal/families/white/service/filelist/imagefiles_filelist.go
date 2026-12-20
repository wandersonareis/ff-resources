package filelist

import (
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"strings"
	"sync"
)

// imageFileIndex mapeia o caminho relativo a data/partN -> fonte (white bin).
// É construído uma vez por part e reutilizado nas prévias/expansões.
var (
	imageFileIndexMu    sync.Mutex
	imageFileIndexCache = map[string]map[string]core.ImageFile{}
)

func ImageFileIndexFor(p parts.Part) map[string]core.ImageFile {
	key := p.ID() + "|" + config.GameRoot(p.ID())
	imageFileIndexMu.Lock()
	if m, ok := imageFileIndexCache[key]; ok {
		imageFileIndexMu.Unlock()
		return m
	}
	imageFileIndexMu.Unlock()

	m := map[string]core.ImageFile{}
	for _, idx := range DiscoverPart(p).Indexes {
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

	imageFileIndexMu.Lock()
	imageFileIndexCache[key] = m
	imageFileIndexMu.Unlock()
	return m
}

func InvalidateImageFileIndex(part string) {
	part = config.NormalizePart(part)
	imageFileIndexMu.Lock()
	for k := range imageFileIndexCache {
		if strings.HasPrefix(k, part+"|") {
			delete(imageFileIndexCache, k)
		}
	}
	imageFileIndexMu.Unlock()
	invalidateAudioCaches()
	core.InvalidateYkd(part)
}
