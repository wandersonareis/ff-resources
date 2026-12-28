package portability_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/eventtable"
	"ffresources/internal/families/ffx/codecs/helpfile"
	"ffresources/internal/families/ffx/codecs/lockit"
	"ffresources/internal/families/ffx/codecs/objectsfile"
	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
	ffxservice "ffresources/internal/families/ffx/service"
	"ffresources/internal/shared/progress"
	"ffresources/internal/shared/textkey"
)

const helperEnv = "TEXTKEY_HELPER"

var (
	ffxPlatforms     = []common.Platform{common.PlatformSteam, common.PlatformPS3, common.PlatformPS4, common.PlatformNSW}
	ffxPlatformNames = []string{"steam", "ps3", "ps4", "nsw"}
	ffxLabels        = map[string]string{"steam": "steam", "ps3": "ps3", "ps4": "ps4", "nsw": "nsw"}
	ffxVersions      = []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2, common.GameVersionLastMiss, common.GameVersionEternalCalm}
	ffxKinds         = []string{
		ffxservice.KindEvents, ffxservice.KindObjects, ffxservice.KindMacro,
		ffxservice.KindLockit, ffxservice.KindHelp,
		ffxservice.KindBattleText, ffxservice.KindCloud,
		ffxservice.KindTutorial, ffxservice.KindMenuMain,
	}
)

// ffxLocations é o subconjunto do config.json do app que interessa.
type ffxLocations struct {
	Locations map[string]string `json:"Locations"`
}

func loadFFXLocations(path string) (map[string]string, error) {
	var raw ffxLocations
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	return raw.Locations, nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// isTextServable filtra o que o app serve como TEXTO (o matcher dos readers).
func isTextServable(rel string) bool {
	lower := strings.ToLower(strings.ReplaceAll(rel, "\\", "/"))
	if strings.HasSuffix(lower, ".dds.phyre") {
		return false
	}
	return ffxservice.IsServableRel(rel)
}

// prepareFFXTree devolve a raiz da árvore de texto da plataforma. Steam usa a
// árvore já extraída do config; PS3/PS4/NSW têm os arquivos de texto
// materializados dos containers pelo índice do populate (mesmos caminhos
// internos e bytes do app), fora do worktree.
func prepareFFXTree(t *testing.T, cfg runConfig, platform common.Platform, locs map[string]string, log *rawLog) (string, sourceReport) {
	t.Helper()
	rep := sourceReport{Game: "FFX", Platform: platform.String(), Label: platform.String()}
	if platform == common.PlatformSteam {
		root := strings.TrimSpace(locs["SteamGameFilesLocation"])
		rep.Root = root
		if root == "" {
			rep.Note = "SteamGameFilesLocation vazio"
		}
		return root, rep
	}
	dest := filepath.Join(cfg.tmpBase, "ffx_tree_"+platform.String())
	marker := filepath.Join(dest, ".done")
	if data, err := os.ReadFile(marker); err == nil {
		rep.Root = dest
		rep.Note = "árvore temporária reaproveitada (" + strings.TrimSpace(string(data)) + ")"
		return dest, rep
	}
	var root string
	var loose []string
	switch platform {
	case common.PlatformPS3:
		root = common.EffectiveRoot(locs["PS3GameFilesLocation"], platform)
		loose = []string{root}
	case common.PlatformPS4:
		root = strings.TrimSpace(locs["PS4GameFilesLocation"])
	case common.PlatformNSW:
		root = cfg.nswDump
		if !strings.EqualFold(filepath.Base(filepath.Clean(root)), "romfs") {
			if romfs := filepath.Join(root, "romfs"); dirExists(romfs) {
				root = romfs
			}
		}
	}
	if strings.TrimSpace(root) == "" {
		rep.Note = "raiz vazia no config/dump"
		return "", rep
	}
	rep.Root = dest
	rep.Note = "materializada de " + root
	log.printf("FFX/%s: materializando texto de %s em %s\n", platform, root, dest)
	env := common.NewEnv(common.EnvConfig{Root: root, Platform: platform})
	ix, err := populate.BuildIndex(env, platform, []string{root}, loose)
	if err != nil {
		rep.Note += fmt.Sprintf(" (erro no índice: %v)", err)
		return "", rep
	}
	defer ix.Close()
	if err := os.RemoveAll(dest); err != nil {
		t.Fatalf("limpando %s: %v", dest, err)
	}
	keys := ix.Keys()
	sort.Strings(keys)
	written, bytes := 0, int64(0)
	skipped := 0
	for _, rel := range keys {
		if !isTextServable(rel) {
			continue
		}
		ref, ok := ix.Lookup(rel)
		if !ok {
			skipped++
			continue
		}
		data, rerr := ref.Read()
		if rerr != nil {
			skipped++
			log.printf("FFX/%s: pulando %s: %v\n", platform, rel, rerr)
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("criando %s: %v", filepath.Dir(target), err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatalf("gravando %s: %v", target, err)
		}
		written++
		bytes += int64(len(data))
	}
	summary := fmt.Sprintf("%d arquivos, %d bytes", written, bytes)
	if err := os.WriteFile(marker, []byte(summary+"\n"), 0o644); err != nil {
		t.Fatalf("gravando marcador: %v", err)
	}
	rep.Files = written
	rep.Note += fmt.Sprintf(" (%s, %d pulados)", summary, skipped)
	return dest, rep
}

// realRelPath devolve o caminho REAL (caixa do disco) de rel sob root, como o
// ResolvePathCI do app. Sem resolução, devolve rel.
func realRelPath(root, rel string) string {
	rel = filepath.ToSlash(rel)
	cur := root
	var out []string
	for _, part := range strings.Split(rel, "/") {
		if part == "" || part == "." {
			continue
		}
		entries, err := os.ReadDir(cur)
		if err != nil {
			return rel
		}
		found := ""
		for _, e := range entries {
			if strings.EqualFold(e.Name(), part) {
				found = e.Name()
				break
			}
		}
		if found == "" {
			return rel
		}
		out = append(out, found)
		cur = filepath.Join(cur, found)
	}
	return strings.Join(out, "/")
}

// pathFor monta o caminho interno REAL (relativo ao GameFilesRoot) do arquivo
// que guarda a linha (kind, id, locale).
func pathFor(root string, version common.GameVersion, kind, id, loc string, cache map[string]string) string {
	locRoot := common.GetLocalizationRootForVersion(version, loc)
	var requested string
	switch kind {
	case ffxservice.KindEvents:
		if rel, err := event.EventRelPath(id); err == nil {
			requested = filepath.ToSlash(filepath.Join(locRoot, rel))
		}
	case ffxservice.KindBattleText, ffxservice.KindCloud, ffxservice.KindTutorial, ffxservice.KindMenuMain:
		if rel, ok := eventtable.RelPath(kind, id); ok {
			requested = filepath.ToSlash(filepath.Join(locRoot, rel))
		}
	case ffxservice.KindHelp:
		requested = filepath.ToSlash(helpfile.HelpPathForVersion(version, loc, id))
	case ffxservice.KindLockit:
		if l, ok := lockit.LayoutForID(version, id); ok {
			requested = l.RelPath(loc)
		}
	case ffxservice.KindObjects:
		for _, l := range objectsfile.FileLayouts {
			if l.Version == version && strings.TrimSuffix(l.FileName, filepath.Ext(l.FileName)) == id {
				requested = filepath.ToSlash(filepath.Join(locRoot, l.PatternPath()))
				break
			}
		}
	case ffxservice.KindMacro:
		requested = filepath.ToSlash(filepath.Join(locRoot, "menu", "macrodic.dcp"))
	}
	if requested == "" {
		return ""
	}
	if real, ok := cache[requested]; ok {
		return real
	}
	real := realRelPath(root, requested)
	cache[requested] = real
	return real
}

// runFFX lê todas as fontes do FFX, monta as chaves gtk1, os dicionários por
// plataforma e roda o pipeline por versão.
func runFFX(t *testing.T, cfg runConfig, log *rawLog, cache *lineCache) *gameReport {
	t.Helper()
	locs, err := loadFFXLocations(cfg.ffxConfig)
	if err != nil {
		log.printf("FFX: config %s: %v (jogo pulado)\n", cfg.ffxConfig, err)
		return nil
	}
	if strings.TrimSpace(locs["SteamGameFilesLocation"]) == "" {
		log.printf("FFX: SteamGameFilesLocation vazio em %s (jogo pulado)\n", cfg.ffxConfig)
		return nil
	}
	rep := &gameReport{
		Title:                "FFX",
		Origin:               "steam",
		PlatformOrder:        ffxPlatformNames,
		PlatformLabels:       ffxLabels,
		PlatformDictionaries: map[string]dictionaryStat{},
	}

	// Filtro de leitura para diagnóstico/reprodução (não muda a ordem nem a
	// configuração do dedupe): ex. TEXTKEY_PORTABILITY_READ_PLATFORMS=ps3.
	readFilter := map[string]bool{}
	for _, name := range strings.Split(os.Getenv("TEXTKEY_PORTABILITY_READ_PLATFORMS"), ",") {
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
			readFilter[name] = true
		}
	}
	for _, platform := range ffxPlatforms {
		if len(readFilter) > 0 && !readFilter[platform.String()] {
			rep.Sources = append(rep.Sources, sourceReport{Game: "FFX", Platform: platform.String(), Note: "leitura desligada por TEXTKEY_PORTABILITY_READ_PLATFORMS"})
			continue
		}
		src := runFFXPlatformHelper(t, cfg, platform)
		log.printf("FFX/%s: %d linhas, %d chaves únicas, %d conteúdos no pool (processo próprio)\n",
			platform, src.Lines, src.Keys, src.Pool)
		if src.Keys > 0 || src.Pool > 0 {
			rep.PlatformDictionaries[src.Platform] = dictionaryStat{Keys: src.Keys, Pool: src.Pool}
		}
		rep.Sources = append(rep.Sources, src)
	}

	// Hashes por unidade/plataforma direto do cache (o filho não devolve os
	// conjuntos): serve às contagens de únicos e ao cruzamento do levantamento.
	hashes := map[string]map[string]map[string]struct{}{}
	for _, version := range ffxVersions {
		unit := version.String()
		hashes[unit] = map[string]map[string]struct{}{}
		for _, platform := range ffxPlatforms {
			set := map[string]struct{}{}
			if _, err := cache.read(unit, platform.String(), func(k textkey.Key, _ string) error {
				set[k.XXH64] = struct{}{}
				return nil
			}); err != nil {
				t.Fatalf("lendo cache %s/%s: %v", unit, platform, err)
			}
			hashes[unit][platform.String()] = set
		}
	}
	rep.UnitHashes = map[string]map[string]int{}
	global := map[string]map[string]struct{}{}
	for unit, byPlatform := range hashes {
		rep.UnitHashes[unit] = map[string]int{}
		for platform, set := range byPlatform {
			rep.UnitHashes[unit][platform] = len(set)
			if global[platform] == nil {
				global[platform] = map[string]struct{}{}
			}
			for h := range set {
				global[platform][h] = struct{}{}
			}
		}
	}
	rep.Hashes = map[string]int{}
	for platform, set := range global {
		rep.Hashes[platform] = len(set)
	}
	rep.HashPairs = hashPairs(ffxPlatformNames, global)
	sortHashPairs(rep.HashPairs)
	hashes = nil
	global = nil

	for _, version := range ffxVersions {
		spec := unitSpec{
			game:      "FFX",
			unit:      version.String(),
			platforms: ffxPlatformNames,
			origin:    "steam",
			labels:    ffxLabels,
		}
		unitRep := processUnit(t, spec, cache, log)
		rep.Units = append(rep.Units, unitRep)
		rep.Content.add(unitRep.Content)
		rep.Divergence.add(unitRep.Divergence)
	}
	return rep
}

// TestFFXReadHelper é o processo-filho que lê UMA plataforma do FFX. O estado
// global dos readers do FFX não é resetável entre plataformas na mesma
// execução (a contagem muda se duas plataformas são lidas no mesmo processo),
// então a leitura roda em processo próprio: o mesmo padrão do levantamento de
// referência.
func TestFFXReadHelper(t *testing.T) {
	if os.Getenv(helperEnv) != "ffx-read" {
		t.Skip("helper de leitura do FFX: invocado pelo TestPlatformPortability")
	}
	cfg := loadRunConfig(t)
	platform := common.ParsePlatform(os.Getenv("TEXTKEY_HELPER_PLATFORM"))
	log := newRawLog(t, filepath.Join(cfg.tmpBase, "ffx_"+platform.String()+"_helper.log"))
	defer log.Close()
	cache := newLineCache(filepath.Join(cfg.tmpBase, "cache"))
	defer cache.Close()
	locs, err := loadFFXLocations(cfg.ffxConfig)
	if err != nil {
		t.Fatalf("config do FFX: %v", err)
	}
	src := readFFXPlatform(t, cfg, locs, platform, log, cache)
	if err := cache.CloseWriters(); err != nil {
		t.Fatalf("descarregando cache: %v", err)
	}
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("marshal das estatísticas: %v", err)
	}
	if err := os.WriteFile(ffxStatsPath(cfg, platform), data, 0o644); err != nil {
		t.Fatalf("gravando estatísticas: %v", err)
	}
}

func ffxStatsPath(cfg runConfig, platform common.Platform) string {
	return filepath.Join(cfg.tmpBase, "ffx_"+platform.String()+".stats.json")
}

// runFFXPlatformHelper executa a leitura de uma plataforma em processo próprio
// e devolve as estatísticas gravadas pelo filho.
func runFFXPlatformHelper(t *testing.T, cfg runConfig, platform common.Platform) sourceReport {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestFFXReadHelper$", "-test.count=1")
	cmd.Env = append(os.Environ(), helperEnv+"=ffx-read", "TEXTKEY_HELPER_PLATFORM="+platform.String())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("leitura do FFX/%s no processo-filho: %v\n%s", platform, err, out)
	}
	data, err := os.ReadFile(ffxStatsPath(cfg, platform))
	if err != nil {
		t.Fatalf("estatísticas do FFX/%s: %v\n%s", platform, err, out)
	}
	var src sourceReport
	if err := json.Unmarshal(data, &src); err != nil {
		t.Fatalf("estatísticas do FFX/%s: %v", platform, err)
	}
	return src
}

// readFFXPlatform lê UMA plataforma do FFX: dicionário da plataforma (todas as
// versões) e cache das linhas gtk1.
func readFFXPlatform(t *testing.T, cfg runConfig, locs map[string]string, platform common.Platform, log *rawLog, cache *lineCache) sourceReport {
	t.Helper()
	root, src := prepareFFXTree(t, cfg, platform, locs, log)
	if root == "" {
		return src
	}
	mods := filepath.Join(cfg.tmpBase, "mods_empty")
	if err := os.MkdirAll(mods, 0o755); err != nil {
		t.Fatalf("criando %s: %v", mods, err)
	}
	env := common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    platform,
		ModsEnabled: false,
		ModsRoot:    mods,
	})

	dict := textkey.NewDictionary()
	pathCache := map[string]string{}
	start := time.Now()
	for _, version := range ffxVersions {
		svc := ffxservice.NewMetadataServiceForEnv(env.WithVersion(version), nil)
		unit := version.String()
		for _, kind := range ffxKinds {
			ids, lerr := svc.ListEntries(kind, version)
			if lerr != nil {
				src.ReadErr++
				log.printf("FFX/%s/%s/%s: list: %v\n", platform, version, kind, lerr)
				continue
			}
			if len(ids) == 0 {
				continue
			}
			idList := make([]string, 0, len(ids))
			for _, e := range ids {
				idList = append(idList, e.ID)
			}
			coll, cerr := svc.GetCollection(kind, version, idList, progress.Nop())
			if cerr != nil {
				src.ReadErr++
				log.printf("FFX/%s/%s/%s: collection: %v\n", platform, version, kind, cerr)
				continue
			}
			for _, id := range coll.SortedKeys() {
				entry := coll[id]
				for _, row := range entry.Rows {
					for loc, text := range row.Text {
						if text == "" {
							continue
						}
						key := textkey.Key{
							Title:    "FFX",
							Version:  unit,
							Platform: platform.String(),
							Locale:   textkey.CanonicalLocale(loc),
							Path:     pathFor(root, version, kind, id, loc, pathCache),
							Order:    uint64(row.Index),
							XXH64:    textkey.ContentHash(text),
							Raw:      row.Name,
						}
						checkKey(t, key)
						if _, derr := dict.Add(key, text); derr != nil {
							t.Fatalf("FFX/%s/%s/%s/%s: dicionário: %v", platform, version, kind, id, derr)
						}
						if got, derr := dict.Resolve(key, key.Locale); derr != nil || got != text {
							t.Fatalf("FFX/%s/%s/%s/%s: Resolve(%q) = %q, %v; texto original não resolvido",
								platform, version, kind, id, key.Locale, got, derr)
						}
						if werr := cache.write(unit, platform.String(), key, text); werr != nil {
							t.Fatalf("cache: %v", werr)
						}
						src.Lines++
					}
				}
			}
		}
	}
	src.Keys = dict.Len()
	src.Pool = dict.Pool().Len()
	src.Elapsed = time.Since(start).Seconds()
	log.printf("FFX/%s: %d linhas, %d chaves únicas, %d conteúdos no pool em %.1fs\n",
		platform, src.Lines, src.Keys, src.Pool, src.Elapsed)
	return src
}

// checkKey valida a chave e o round-trip Parse(String(k)) == k.
func checkKey(t *testing.T, key textkey.Key) {
	t.Helper()
	if err := key.Validate(); err != nil {
		t.Fatalf("chave inválida %q: %v", key.String(), err)
	}
	parsed, err := textkey.Parse(key.String())
	if err != nil {
		t.Fatalf("Parse(String(k)) falhou para %q: %v", key.String(), err)
	}
	if parsed != key {
		t.Fatalf("Parse(String(k)) != k:\n  k      %#v\n  parse  %#v", key, parsed)
	}
}
