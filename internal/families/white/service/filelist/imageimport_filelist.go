package filelist

import (
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"path/filepath"
	"strings"
	"sync"
)

// imageContainerIndex mapeia o caminho canônico (minúsculo) do container para
// o caminho como o filelist o conhece. É o lookup do diretório do lote.
//
// O índice cobre TODOS os filelists da part — os em disco (inclusive a cópia
// extraída em data/partN/filelist) e os embutidos nos white bins. Sem ele o
// import não saberia que "vfx/.../veffs.us.win32.xfv" é um arquivo real do
// jogo: o mesmo basename aparece em dezenas de pastas diferentes.
var (
	imageContainersMu    sync.Mutex
	imageContainersCache = map[string]map[string]string{}
)

// ImageContainerIndexFor devolve o mapa caminho (minúsculo) → caminho canônico.
func ImageContainerIndexFor(part string) map[string]string {
	part = config.NormalizePart(part)
	dataRoot, _ := config.DataRoot("data")
	key := part + "|" + config.GameRoot(part) + "|" + dataRoot + "|" + config.CommonPartRoot(part)
	imageContainersMu.Lock()
	if m, ok := imageContainersCache[key]; ok {
		imageContainersMu.Unlock()
		return m
	}
	imageContainersMu.Unlock()

	m := buildImageContainerIndex(part)

	imageContainersMu.Lock()
	imageContainersCache[key] = m
	imageContainersMu.Unlock()
	return m
}

// InvalidateImageContainerIndex limpa o índice de containers da part.
func InvalidateImageContainerIndex(part string) {
	part = config.NormalizePart(part)
	imageContainersMu.Lock()
	for k := range imageContainersCache {
		if strings.HasPrefix(k, part+"|") {
			delete(imageContainersCache, k)
		}
	}
	imageContainersMu.Unlock()
}

func buildImageContainerIndex(part string) map[string]string {
	p := parts.Get(part)
	out := map[string]string{}
	add := func(zone, entryPath string) {
		rel := strings.TrimPrefix(filepath.ToSlash(core.FilelistDataPath(zone, entryPath)), "/")
		if rel == "" {
			return
		}
		kind, container := core.ImageDataKind(rel)
		if kind == "" || !container {
			return
		}
		key := strings.ToLower(rel)
		if _, exists := out[key]; !exists {
			out[key] = rel
		}
	}

	disc := DiscoverPart(p)
	indexed := map[string]bool{}
	for _, idx := range disc.Indexes {
		if idx == nil || idx.Coll == nil {
			continue
		}
		if idx.Path != "" {
			indexed[strings.ToLower(idx.Path)] = true
		}
		zone := core.ZoneOfIndex(idx)
		for _, e := range IndexEntries(p, idx, nil) {
			add(zone, e.Path)
		}
	}
	// Raízes que não entraram na cadeia de white bins (ex.: índice extraído
	// em data/partN/filelist sem o bin par): lê direto do disco.
	for _, root := range disc.Roots {
		if root.Path == "" || indexed[strings.ToLower(root.Path)] {
			continue
		}
		idx, err := EmbeddedRoot(p, root.Path)
		if err != nil || idx == nil || idx.Coll == nil {
			continue
		}
		indexed[strings.ToLower(root.Path)] = true
		zone := core.ZoneOfIndex(idx)
		for _, e := range IndexEntries(p, idx, nil) {
			add(zone, e.Path)
		}
	}
	return out
}
