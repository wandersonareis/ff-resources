package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"path/filepath"
	"strings"
)

// imageContainerIndex mapeia o caminho canônico (minúsculo) do container para
// o caminho como o filelist o conhece. É o lookup do diretório do lote.
//
// O índice cobre TODOS os filelists da part — os em disco (inclusive a cópia
// extraída em data/partN/filelist) e os embutidos nos white bins. Sem ele o
// import não saberia que "vfx/.../veffs.us.win32.xfv" é um arquivo real do
// jogo: o mesmo basename aparece em dezenas de pastas diferentes.
// ImageContainerIndexFor devolve o mapa caminho (minúsculo) → caminho canônico.
func ImageContainerIndexFor(env *common.Env, part string) map[string]string {
	part = common.NormalizePartID(part)
	dataRoot, _ := env.DataRoot("data")
	st := stateFor(env)
	key := part + "|" + env.GameRoot(part) + "|" + dataRoot + "|" + env.CommonPartRoot(part)
	st.imageContainersMu.Lock()
	if m, ok := st.imageContainersCache[key]; ok {
		st.imageContainersMu.Unlock()
		return m
	}
	st.imageContainersMu.Unlock()

	m := buildImageContainerIndex(env, part)

	st.imageContainersMu.Lock()
	st.imageContainersCache[key] = m
	st.imageContainersMu.Unlock()
	return m
}

// InvalidateImageContainerIndex limpa o índice de containers da part.
func InvalidateImageContainerIndex(env *common.Env, part string) {
	if env != nil {
		env.ResetStores()
	}
}

func buildImageContainerIndex(env *common.Env, part string) map[string]string {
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

	disc := DiscoverPart(env, p)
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
		idx, err := EmbeddedRoot(env, p, root.Path)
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
