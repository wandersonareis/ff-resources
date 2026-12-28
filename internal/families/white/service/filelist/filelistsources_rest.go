package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"path/filepath"
	"sort"
	"strings"
)

// PartSources devolve (com cache por part) o índice das fontes do white bin.
// Sem o jogo instalado o índice é VAZIO: o app segue funcionando só com
// data/partN.
func PartSources(env *common.Env, p parts.Part) *core.SourceIndex {
	st := stateFor(env)
	key := p.ID() + "|" + env.GameRoot(p.ID())
	st.sourcesMu.Lock()
	defer st.sourcesMu.Unlock()
	if s, ok := st.sourcesCache[key]; ok {
		return s
	}
	s := BuildSourceIndex(env, p)
	st.sourcesCache[key] = s
	return s
}

// BuildSourceIndex varre os índices da part e mapeia cada arquivo indexado
// para a sua fonte (o white bin que o declara).
//
// A ordem dos índices decide quem ganha quando dois declaram o mesmo
// caminho: os de ZONA vêm antes dos globais (a mesma regra da união de zona
// em ZoneNodes) e, dentro da zona, o índice "u" (inglês) vem antes do "c".
func BuildSourceIndex(env *common.Env, p parts.Part) *core.SourceIndex {
	if env.GameRoot(p.ID()) == "" {
		return &core.SourceIndex{
			Units:     map[string]map[string]core.UnitSource{},
			ByVariant: map[string]map[string]map[string]core.UnitSource{},
		}
	}
	return BuildSourceIndexFromIndexes(env, p, DiscoverPart(env, p).Indexes)
}

// SortedSourceIndexes aplica a ordem de precedência das fontes: zonas antes
// dos globais e, dentro do grupo, "u" antes de "c".
func SortedSourceIndexes(env *common.Env, p parts.Part, indexes []*core.FilelistIndex) []*core.FilelistIndex {
	out := append([]*core.FilelistIndex(nil), indexes...)
	sort.SliceStable(out, func(i, j int) bool {
		zi, zj := core.ZoneOfIndex(out[i]) != "", core.ZoneOfIndex(out[j]) != ""
		if zi != zj {
			return zi
		}
		return core.IndexLanguageRank(env, p, out[i]) < core.IndexLanguageRank(env, p, out[j])
	})
	return out
}

// BuildSourceIndexFromIndexes monta o índice unidade→idioma→fonte a partir
// dos índices já descobertos (vivo ou backup).
func BuildSourceIndexFromIndexes(env *common.Env, p parts.Part, indexes []*core.FilelistIndex) *core.SourceIndex {
	idx := &core.SourceIndex{
		Units:     map[string]map[string]core.UnitSource{},
		ByVariant: map[string]map[string]map[string]core.UnitSource{},
	}
	for _, ix := range SortedSourceIndexes(env, p, indexes) {
		if ix.Container == "" {
			continue
		}
		variant := core.IndexVariant(env, p, ix)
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
func BuildFileSources(env *common.Env, p parts.Part, indexes []*core.FilelistIndex) map[string]core.UnitSource {
	return buildFileSources(env, p, indexes, "")
}

// BuildFileSourcesVariant mapeia o caminho interno para a fonte do filelist de
// áudio indicado. variant vazio = visão neutra/padrão (todas as fontes).
func BuildFileSourcesVariant(env *common.Env, p parts.Part, indexes []*core.FilelistIndex, variant string) map[string]core.UnitSource {
	return buildFileSources(env, p, indexes, variant)
}

func buildFileSources(env *common.Env, p parts.Part, indexes []*core.FilelistIndex, variant string) map[string]core.UnitSource {
	out := map[string]core.UnitSource{}
	for _, ix := range SortedSourceIndexes(env, p, indexes) {
		if ix.Container == "" {
			continue
		}
		if variant != "" && !strings.EqualFold(core.IndexVariant(env, p, ix), variant) {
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
				Variant: core.IndexVariant(env, p, ix),
			}
		}
	}
	return out
}
