package service

import (
	"path/filepath"
	"sort"
	"strings"
	"sync"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
)

// FONTES dos bytes de uma unidade de texto.
//
// O app guarda em data/partN só o que foi extraído (os .ztr e os arquivos
// traduzidos). O FILELIST, porém, tem TODOS os arquivos do jogo: cada um
// deles mora num WHITE BIN, endereçado pelo índice que o descreve. Quando o
// arquivo não está em data/partN, os bytes saem do white bin — lidos sob
// demanda, sem gravar nada em disco.

// UnitSource diz de onde vêm os bytes de um arquivo de uma unidade.
type UnitSource struct {
	// Root: quando não é vazio, o arquivo está em <root>/<rel> (data/partN).
	Root string
	// Rel: caminho do arquivo relativo a data/partN — é o mesmo caminho do
	// mod em mods/partN.
	Rel string
	// Bin: quando não é vazio, o arquivo está no white bin (coll + vpath).
	Bin   string
	Coll  *fl.Collection
	VPath string
	// Variant é a sigla real do filelist de áudio (u/c/a/v).
	Variant string
}

// IsDisk diz se a fonte é um arquivo em disco (data/partN).
func (s UnitSource) IsDisk() bool { return s.Root != "" }

// SourceIndex é o mapa unidade -> idioma -> fonte, montado a partir dos
// índices da part.
type SourceIndex struct {
	// Units é a visão NEUTRA/PADRÃO (editor/busca): unidade -> idioma do texto
	// -> fonte, com a precedência histórica u antes de c.
	Units map[string]map[string]UnitSource
	// ByVariant é a visão por ÁUDIO: unidade -> sigla -> idioma do texto ->
	// fonte. Usada pelo import/insert quando a variante é explícita.
	ByVariant map[string]map[string]map[string]UnitSource
}

var (
	sourcesMu    sync.Mutex
	sourcesCache = map[string]*SourceIndex{}
)

// PartSources devolve (com cache por part) o índice das fontes do white bin.
// Sem o jogo instalado o índice é VAZIO: o app segue funcionando só com
// data/partN.
func PartSources(p parts.Part) *SourceIndex {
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
func BuildSourceIndex(p parts.Part) *SourceIndex {
	if config.GameRoot(p.ID()) == "" {
		return &SourceIndex{
			Units:     map[string]map[string]UnitSource{},
			ByVariant: map[string]map[string]map[string]UnitSource{},
		}
	}
	return BuildSourceIndexFromIndexes(p, DiscoverPart(p).Indexes)
}

// SortedSourceIndexes aplica a ordem de precedência das fontes: zonas antes
// dos globais e, dentro do grupo, "u" antes de "c".
func SortedSourceIndexes(p parts.Part, indexes []*FilelistIndex) []*FilelistIndex {
	out := append([]*FilelistIndex(nil), indexes...)
	sort.SliceStable(out, func(i, j int) bool {
		zi, zj := ZoneOfIndex(out[i]) != "", ZoneOfIndex(out[j]) != ""
		if zi != zj {
			return zi
		}
		return IndexLanguageRank(p, out[i]) < IndexLanguageRank(p, out[j])
	})
	return out
}

// BuildSourceIndexFromIndexes monta o índice unidade→idioma→fonte a partir
// dos índices já descobertos (vivo ou backup).
func BuildSourceIndexFromIndexes(p parts.Part, indexes []*FilelistIndex) *SourceIndex {
	idx := &SourceIndex{
		Units:     map[string]map[string]UnitSource{},
		ByVariant: map[string]map[string]map[string]UnitSource{},
	}
	for _, ix := range SortedSourceIndexes(p, indexes) {
		if ix.Container == "" {
			continue
		}
		variant := IndexVariant(p, ix)
		zone := ZoneOfIndex(ix)
		for _, e := range IndexEntries(p, ix, nil) {
			dataPath := FilelistDataPath(zone, e.Path)
			unitID, lang, ok := FilelistUnitID(dataPath)
			if !ok {
				continue
			}
			src := UnitSource{
				Rel:     dataPath,
				Bin:     ix.Container,
				Coll:    ix.Coll,
				VPath:   e.Path,
				Variant: variant,
			}
			langs := idx.Units[unitID]
			if langs == nil {
				langs = map[string]UnitSource{}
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
				byVar = map[string]map[string]UnitSource{}
				idx.ByVariant[unitID] = byVar
			}
			byLang := byVar[variant]
			if byLang == nil {
				byLang = map[string]UnitSource{}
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
func BuildFileSources(p parts.Part, indexes []*FilelistIndex) map[string]UnitSource {
	return buildFileSources(p, indexes, "")
}

// BuildFileSourcesVariant mapeia o caminho interno para a fonte do filelist de
// áudio indicado. variant vazio = visão neutra/padrão (todas as fontes).
func BuildFileSourcesVariant(p parts.Part, indexes []*FilelistIndex, variant string) map[string]UnitSource {
	return buildFileSources(p, indexes, variant)
}

func buildFileSources(p parts.Part, indexes []*FilelistIndex, variant string) map[string]UnitSource {
	out := map[string]UnitSource{}
	for _, ix := range SortedSourceIndexes(p, indexes) {
		if ix.Container == "" {
			continue
		}
		if variant != "" && !strings.EqualFold(IndexVariant(p, ix), variant) {
			continue
		}
		zone := ZoneOfIndex(ix)
		for _, e := range IndexEntries(p, ix, nil) {
			dataPath := FilelistDataPath(zone, e.Path)
			key := strings.ToLower(filepath.ToSlash(dataPath))
			if key == "" {
				continue
			}
			if _, exists := out[key]; exists {
				continue
			}
			out[key] = UnitSource{
				Rel:     dataPath,
				Bin:     ix.Container,
				Coll:    ix.Coll,
				VPath:   e.Path,
				Variant: IndexVariant(p, ix),
			}
		}
	}
	return out
}

// UnitsOf devolve as fontes de uma unidade (idioma -> fonte).
func (s *SourceIndex) UnitsOf(id string) map[string]UnitSource {
	if s == nil {
		return nil
	}
	return s.Units[id]
}

// UnitsOfVariant devolve as fontes de uma unidade para um alvo de áudio.
// variant vazio cai na visão neutra/padrão.
func (s *SourceIndex) UnitsOfVariant(id, variant string) map[string]UnitSource {
	if s == nil {
		return nil
	}
	if variant == "" {
		return s.Units[id]
	}
	if byVar := s.ByVariant[id]; byVar != nil {
		if byLang := byVar[variant]; len(byLang) > 0 {
			return byLang
		}
	}
	return nil
}

// ZoneOfIndex devolve a zona de um índice (pelo nome do arquivo: "z000"),
// ou "" quando o índice é global.
func ZoneOfIndex(idx *FilelistIndex) string {
	if idx == nil {
		return ""
	}
	return common.ZoneIDOf(IndexNameOf(idx))
}

// IndexLanguageRank ordena os índices pela região: "u" (inglês) primeiro,
// depois "c" (japonês), depois o resto.
//
// p é a part: a convenção do par muda (part1/2 = "u"/"c", part3 = "a"/"v").
func IndexLanguageRank(p parts.Part, idx *FilelistIndex) int {
	switch p.LanguageOf(IndexNameOf(idx)) {
	case common.LangU:
		return 0
	case common.LangC:
		return 1
	default:
		return 2
	}
}
