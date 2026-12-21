package text

// BUSCA do FF13.
//
// Conteúdo: índice em memória por part, montado a partir da fonte VALIDADA do
// filelist (com fallback para data/partN) e do overlay de mods/. Só o idioma
// "us" entra, como no editor.
//
// Nome/caminho: inventário do filelist inteiro (todos os índices), para achar
// arquivos que nem foram extraídos em /data. O resultado carrega o id do nó
// (`leaf`) e root/path para a revelação preguiçosa na árvore.
//
// O índice é construído uma vez por part (com aquecimento em background) e
// invalidado em toda escrita do app.

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"path"
	"sort"
	"strings"
	"sync"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/textsearch"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

// TextSearchMinQueryRunes é o mínimo para consultar o índice de conteúdo.
const TextSearchMinQueryRunes = 2

// MaxSearchFiles limita quantos ARQUIVOS entram no payload (rows ilimitadas).
var MaxSearchFiles = 100

type searchRow struct {
	index    int
	name     string
	dataFold string
	modsFold string
	dataOrig string
	modsOrig string
}

type searchFile struct {
	kind string
	id   string
	rows []searchRow
}

// filelistEntry é um arquivo do inventário do filelist.
type filelistEntry struct {
	Leaf     string // id do nó na árvore
	Label    string // nome do arquivo
	DataPath string // caminho relativo a data/partN
	Kind     string
	ID       string
	Root     string // root do índice (para revelar)
	Path     string // caminho dentro do índice
}

type searchSlot struct {
	once    sync.Once
	files   []searchFile
	entries []filelistEntry
	err     error
	invErr  error
}

var searchCache = struct {
	sync.Mutex
	byPart map[string]*searchSlot
}{byPart: map[string]*searchSlot{}}

func searchCacheKey(part string) string {
	dataRoot, _ := config.DataRoot("data")
	modsRoot, _ := config.DataRoot("mods")
	return part + "|" + config.GameRoot(part) + "|" + dataRoot + "|" + config.CommonPartRoot(part) + "|" + modsRoot
}

func searchSlotFor(part string) *searchSlot {
	key := searchCacheKey(part)
	searchCache.Lock()
	defer searchCache.Unlock()
	slot := searchCache.byPart[key]
	if slot == nil {
		slot = &searchSlot{}
		searchCache.byPart[key] = slot
	}
	return slot
}

// InvalidateTextSearch descarta o índice da part (chamado em toda escrita).
func InvalidateTextSearch(part string) {
	part = config.NormalizePart(part)
	prefix := part + "|"
	searchCache.Lock()
	for key := range searchCache.byPart {
		if strings.HasPrefix(key, prefix) {
			delete(searchCache.byPart, key)
		}
	}
	searchCache.Unlock()
}

func (s *TextService) textSearchSlot(part string) (*searchSlot, error) {
	slot := searchSlotFor(part)
	slot.once.Do(func() {
		slot.files, slot.err = buildSearchContent(part)
		slot.entries, slot.invErr = buildFilelistInventory(part)
	})
	if slot.err != nil {
		key := searchCacheKey(part)
		searchCache.Lock()
		if searchCache.byPart[key] == slot {
			delete(searchCache.byPart, key)
		}
		searchCache.Unlock()
		return nil, slot.err
	}
	return slot, nil
}

// WarmTextSearch pré-constrói o índice em background (mount da aba).
func (s *TextService) WarmTextSearch(part string) {
	part = config.NormalizePart(part)
	go func() {
		_, _ = s.textSearchSlot(part)
	}()
}

// SearchTextEntries busca conteúdo + nome/caminho do filelist.
func (s *TextService) SearchTextEntries(part, query string) (response common.TextSearchResponse, retErr error) {
	part = config.NormalizePart(part)
	op := logging.StartLongOperation("text.search", core.TextOperationFields(part, "text", "search", "query", nil))
	defer func() { op.Finish(retErr, core.CountsFromTextSearch(response)) }()
	query = strings.TrimSpace(query)
	out := common.TextSearchResponse{Results: []common.TextSearchResult{}}
	if len([]rune(query)) < TextSearchMinQueryRunes {
		return out, nil
	}
	slot, err := s.textSearchSlot(part)
	if err != nil {
		return out, err
	}
	foldQuery := textsearch.Fold(query)

	byUnit := make(map[string]filelistEntry, 64)
	for _, entry := range slot.entries {
		if entry.Kind != "" && entry.Kind != "images" && entry.ID != "" {
			if _, ok := byUnit[entry.ID]; !ok {
				byUnit[entry.ID] = entry
			}
		}
	}

	covered := map[string]bool{}
	for _, file := range slot.files {
		result := common.TextSearchResult{Kind: file.kind, ID: file.id}
		if entry, ok := byUnit[file.id]; ok {
			result.Leaf = entry.Leaf
			result.FilelistRoot = entry.Root
			result.FilelistPath = entry.Path
		}
		for _, row := range file.rows {
			match := common.TextSearchMatch{Index: row.index, Name: row.name}
			match.Data = strings.Contains(row.dataFold, foldQuery)
			match.Mods = strings.Contains(row.modsFold, foldQuery)
			if !match.Data && !match.Mods {
				continue
			}
			if len(out.Results) < MaxSearchFiles {
				orig := row.dataOrig
				if match.Mods {
					orig = row.modsOrig
				}
				match.SnippetBefore, match.SnippetHit, match.SnippetAfter =
					textsearch.Snippet(orig, foldQuery)
			}
			result.Rows = append(result.Rows, match)
		}
		if len(result.Rows) == 0 {
			continue
		}
		out.TotalFiles++
		out.TotalRows += len(result.Rows)
		covered[file.kind+"|"+file.id] = true
		if result.Leaf != "" {
			covered[result.Leaf] = true
		}
		if len(out.Results) >= MaxSearchFiles {
			out.Truncated = true
			continue
		}
		sort.Slice(result.Rows, func(a, b int) bool {
			if result.Rows[a].Index != result.Rows[b].Index {
				return result.Rows[a].Index < result.Rows[b].Index
			}
			return result.Rows[a].Name < result.Rows[b].Name
		})
		out.Results = append(out.Results, result)
	}

	// Nome/caminho no filelist (inclui arquivos que o app não abre).
	for _, entry := range slot.entries {
		if covered[entry.Kind+"|"+entry.ID] || covered[entry.Leaf] {
			continue
		}
		if !strings.Contains(textsearch.Fold(entry.DataPath), foldQuery) &&
			!strings.Contains(textsearch.Fold(entry.Label), foldQuery) {
			continue
		}
		out.TotalFiles++
		covered[entry.Leaf] = true
		if len(out.Results) >= MaxSearchFiles {
			out.Truncated = true
			continue
		}
		out.Results = append(out.Results, common.TextSearchResult{
			Kind: entry.Kind, ID: entry.ID, Rows: []common.TextSearchMatch{},
			Leaf: entry.Leaf, Label: entry.Label, Filelist: true,
			FilelistRoot: entry.Root, FilelistPath: entry.Path,
		})
	}
	return out, nil
}

// buildSearchContent indexa as unidades de texto do filelist/data + mods.
func buildSearchContent(part string) ([]searchFile, error) {
	p := parts.Get(part)
	source := config.DefaultLanguage()
	ids := map[string]bool{}
	for id, langs := range filelist.PartSources(p).Units {
		if _, ok := langs[source]; ok {
			ids[id] = true
		}
	}
	roots := config.DataReadRoots(part)
	if len(roots) == 0 {
		return nil, nil
	}
	if summaries, serr := ScanTextUnitsRoots(roots, p); serr == nil {
		for _, summary := range summaries {
			for _, lang := range summary.Langs {
				if strings.EqualFold(lang, source) {
					ids[summary.ID] = true
					break
				}
			}
		}
	}
	ordered := make([]string, 0, len(ids))
	for id := range ids {
		ordered = append(ordered, id)
	}
	sort.Strings(ordered)

	out := make([]searchFile, len(ordered))
	core.RunFileWorkers(len(ordered), func(i int) {
		id := ordered[i]
		unit, uerr := resolveTextUnitSource(part, id, dto.ValidationSourceFilelist)
		if uerr != nil {
			return
		}
		content, cerr := loadTextContent(part, unit, true)
		if cerr != nil {
			return
		}
		rows := make([]searchRow, 0, len(content.IDs))
		for index, key := range content.IDs {
			orig := content.Orig[key]
			cur := content.Cur[key]
			if orig == "" && cur == "" {
				continue
			}
			mods := ""
			if cur != "" && cur != orig {
				mods = cur
			}
			rows = append(rows, searchRow{
				index: index, name: key,
				dataFold: textsearch.Fold(orig), modsFold: textsearch.Fold(mods),
				dataOrig: orig, modsOrig: mods,
			})
		}
		if len(rows) == 0 {
			return
		}
		out[i] = searchFile{kind: p.TextKind(id), id: id, rows: rows}
	})
	filtered := out[:0]
	for _, file := range out {
		if len(file.rows) > 0 {
			filtered = append(filtered, file)
		}
	}
	return filtered, nil
}

// buildFilelistInventory percorre todos os índices e monta os caminhos.
func buildFilelistInventory(part string) ([]filelistEntry, error) {
	p := parts.Get(part)
	disc := filelist.DiscoverPart(p)
	roots := filelist.PruneKeyOnlyRoots(disc)
	seen := map[string]bool{}
	out := make([]filelistEntry, 0)
	zones := map[string]bool{}

	walkTree := func(rootKey, leafPrefix, zone string, skipZoneDir bool, tree *filelist.TreeNode) {
		var walk func(node *filelist.TreeNode, dir string)
		walk = func(node *filelist.TreeNode, dir string) {
			names := make([]string, 0, len(node.Children))
			for _, child := range node.Children {
				names = append(names, child.Name)
			}
			sort.Slice(names, func(i, j int) bool {
				return strings.ToLower(names[i]) < strings.ToLower(names[j])
			})
			for _, name := range names {
				child := node.Children[strings.ToLower(name)]
				if child == nil {
					continue
				}
				childPath := filelist.JoinIndexPath(dir, child.Name)
				if child.IsDir {
					if skipZoneDir && dir == "" && strings.EqualFold(child.Name, "zone") {
						continue
					}
					walk(child, childPath)
					continue
				}
				dataPath := core.FilelistDataPath(zone, childPath)
				key := bulkKey(dataPath)
				if seen[key] {
					continue
				}
				entry, ok := classifyFilelistEntry(p, rootKey, leafPrefix, childPath, dataPath, child.Size)
				if !ok {
					continue
				}
				seen[key] = true
				out = append(out, entry)
			}
		}
		walk(tree, "")
	}

	for _, root := range roots {
		if root.Group == "zone" && p.ZoneAsTopLevel() {
			zone := strings.ToLower(strings.TrimSpace(root.Zone))
			if zone == "" || zones[zone] {
				continue
			}
			zones[zone] = true
			tree := filelist.BuildIndexTree(filelist.ZoneEntries(p, disc, zone))
			walkTree("zone:"+zone, "filelist:zone:"+zone+"|", zone, false, tree)
			continue
		}
		idx, err := filelist.EmbeddedRoot(p, root.Path)
		if err != nil || idx == nil || idx.Coll == nil {
			continue
		}
		tree := filelist.BuildIndexTree(filelist.IndexEntries(p, idx, nil))
		walkTree(root.Path, "filelist:"+root.Path+"|", core.ZoneOfIndex(idx), p.ZoneAsTopLevel(), tree)
	}
	return out, nil
}

// classifyFilelistEntry decide o tipo do arquivo e o id do nó alvo.
func classifyFilelistEntry(
	p parts.Part,
	rootKey, leafPrefix, indexPath, dataPath string,
	size uint32,
) (filelistEntry, bool) {
	name := path.Base(indexPath)
	leaf := leafPrefix + indexPath
	entry := filelistEntry{
		Leaf: leaf, Label: name, DataPath: dataPath,
		Root: rootKey, Path: indexPath,
	}
	if unitID, lang, ok := core.FilelistUnitID(dataPath); ok {
		if lang != "" && !strings.EqualFold(lang, "us") {
			return filelistEntry{}, false
		}
		entry.Kind = p.TextKind(unitID)
		entry.ID = unitID
		return entry, true
	}
	ref := core.EncodeImageRef(core.ImageRef{
		Source:   "filelist",
		Root:     rootKey,
		Path:     indexPath,
		Platform: core.ImagePlatformOf(name),
	})
	if core.IsResidentFaceImage(dataPath) && size > 8 {
		entry.Kind = "images"
		entry.ID = ref
		return entry, true
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".dds", ".png":
		entry.Kind = "images"
		entry.ID = ref
		return entry, true
	case ".xgr", ".xfv", ".bin", ".trb", ".wpd", ".wdb", ".xwb", ".xwp", ".grs":
		ref := core.EncodeImageRef(core.ImageRef{
			Source:   "filelist",
			Root:     rootKey,
			Path:     indexPath,
			Payload:  core.ImagePairPath(dataPath),
			Platform: core.ImagePlatformOf(name),
		})
		entry.Kind = "images"
		entry.ID = ref
		entry.Leaf = "imagecontainer:" + ref
		return entry, true
	}
	return entry, true // arquivo fora do escopo: só revela na árvore
}
