package filelist

import (
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
)

var (
	sourcesMu    sync.Mutex
	sourcesCache = map[string]*core.SourceIndex{}
)

// PartSources devolve (com cache por part) o índice das fontes do white bin.
// Sem o jogo instalado o índice é VAZIO: o app segue funcionando só com
// data/partN.
func PartSources(p parts.Part) *core.SourceIndex {
	key := p.ID() + "|" + config.GameRoot(p.ID())
	sourcesMu.Lock()
	defer sourcesMu.Unlock()
	if s, ok := sourcesCache[key]; ok {
		return s
	}
	s := BuildSourceIndex(p)
	sourcesCache[key] = s
	return s
}

// BuildSourceIndex varre os índices da part e mapeia cada arquivo indexado
// para a sua fonte (o white bin que o declara).
//
// A ordem dos índices decide quem ganha quando dois declaram o mesmo
// caminho: os de ZONA vêm antes dos globais (a mesma regra da união de zona
// em ZoneNodes) e, dentro da zona, o índice "u" (inglês) vem antes do "c".
func BuildSourceIndex(p parts.Part) *core.SourceIndex {
	if config.GameRoot(p.ID()) == "" {
		return &core.SourceIndex{
			Units:     map[string]map[string]core.UnitSource{},
			ByVariant: map[string]map[string]map[string]core.UnitSource{},
		}
	}
	return BuildSourceIndexFromIndexes(p, DiscoverPart(p).Indexes)
}

// SortedSourceIndexes aplica a ordem de precedência das fontes: zonas antes
// dos globais e, dentro do grupo, "u" antes de "c".
func SortedSourceIndexes(p parts.Part, indexes []*core.FilelistIndex) []*core.FilelistIndex {
	out := append([]*core.FilelistIndex(nil), indexes...)
	sort.SliceStable(out, func(i, j int) bool {
		zi, zj := core.ZoneOfIndex(out[i]) != "", core.ZoneOfIndex(out[j]) != ""
		if zi != zj {
			return zi
		}
		return core.IndexLanguageRank(p, out[i]) < core.IndexLanguageRank(p, out[j])
	})
	return out
}

// BuildSourceIndexFromIndexes monta o índice unidade→idioma→fonte a partir
// dos índices já descobertos (vivo ou backup).
func BuildSourceIndexFromIndexes(p parts.Part, indexes []*core.FilelistIndex) *core.SourceIndex {
	idx := &core.SourceIndex{
		Units:     map[string]map[string]core.UnitSource{},
		ByVariant: map[string]map[string]map[string]core.UnitSource{},
	}
	for _, ix := range SortedSourceIndexes(p, indexes) {
		if ix.Container == "" {
			continue
		}
		variant := core.IndexVariant(p, ix)
		zone := core.ZoneOfIndex(ix)
		for _, e := range IndexEntries(p, ix, nil) {
			dataPath := core.FilelistDataPath(zone, e.Path)
			unitID, lang, ok := core.FilelistUnitID(dataPath)
			if !ok {
				continue
			}
			src := core.UnitSource{
				Rel:     dataPath,
				Bin:     ix.Container,
				Coll:    ix.Coll,
				VPath:   e.Path,
				Variant: variant,
			}
			langs := idx.Units[unitID]
			if langs == nil {
				langs = map[string]core.UnitSource{}
				idx.Units[unitID] = langs
			}
			// Units mantém a precedência histórica (u antes de c, zonas antes
			// dos globais); não deixa a variante explícita mudar o editor.
			if _, exists := langs[lang]; !exists {
				langs[lang] = src
			}
			if variant == "" {
				continue
			}
			byVar := idx.ByVariant[unitID]
			if byVar == nil {
				byVar = map[string]map[string]core.UnitSource{}
				idx.ByVariant[unitID] = byVar
			}
			byLang := byVar[variant]
			if byLang == nil {
				byLang = map[string]core.UnitSource{}
				byVar[variant] = byLang
			}
			if _, exists := byLang[lang]; !exists {
				byLang[lang] = src
			}
		}
	}
	return idx
}

// BuildFileSources mapeia o caminho interno (relativo a data/partN) para a
// fonte no white bin. Cobre TODOS os arquivos indexados, não só unidades de
// texto — é o que imagens e binários prontos usam.
func BuildFileSources(p parts.Part, indexes []*core.FilelistIndex) map[string]core.UnitSource {
	return buildFileSources(p, indexes, "")
}

// BuildFileSourcesVariant mapeia o caminho interno para a fonte do filelist de
// áudio indicado. variant vazio = visão neutra/padrão (todas as fontes).
func BuildFileSourcesVariant(p parts.Part, indexes []*core.FilelistIndex, variant string) map[string]core.UnitSource {
	return buildFileSources(p, indexes, variant)
}

func buildFileSources(p parts.Part, indexes []*core.FilelistIndex, variant string) map[string]core.UnitSource {
	out := map[string]core.UnitSource{}
	for _, ix := range SortedSourceIndexes(p, indexes) {
		if ix.Container == "" {
			continue
		}
		if variant != "" && !strings.EqualFold(core.IndexVariant(p, ix), variant) {
			continue
		}
		zone := core.ZoneOfIndex(ix)
		for _, e := range IndexEntries(p, ix, nil) {
			dataPath := core.FilelistDataPath(zone, e.Path)
			key := strings.ToLower(filepath.ToSlash(dataPath))
			if key == "" {
				continue
			}
			if _, exists := out[key]; exists {
				continue
			}
			out[key] = core.UnitSource{
				Rel:     dataPath,
				Bin:     ix.Container,
				Coll:    ix.Coll,
				VPath:   e.Path,
				Variant: core.IndexVariant(p, ix),
			}
		}
	}
	return out
}
