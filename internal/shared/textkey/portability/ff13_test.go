package portability_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	flcodec "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/codecs/ztr"
	ztenc "ffresources/internal/families/white/codecs/ztr/encoding"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/textkey"
)

func ff13Label(p common.Platform) string {
	switch p {
	case common.PlatformPS3:
		return "ps3"
	case common.PlatformX360:
		return "x360"
	default:
		return "steam"
	}
}

func gameCodeOf(part string) ztenc.GameCode {
	switch part {
	case "part2":
		return ztenc.FF132
	case "part3":
		return ztenc.FF133
	default:
		return ztenc.FF131
	}
}

func stripPlatformToken(name string) string {
	for _, tok := range []string{".win32", ".ps3", ".x360"} {
		name = strings.ReplaceAll(name, tok, "")
	}
	return name
}

func isWhiteOrFilelist(name string) bool {
	n := strings.ToLower(name)
	return strings.HasPrefix(n, "white") || strings.HasPrefix(n, "filelist") || strings.Contains(n, ".white.")
}

func unitOf(dataPath string) (unit, lang string, ok bool) {
	dir, file := core.SplitRel(dataPath)
	if !core.IsTextExt(file) {
		return "", "", false
	}
	base, lang := core.ParseUnitFileName(stripPlatformToken(file))
	return core.UnitID(dir, base), lang, true
}

// runFF13 lê todas as fontes do FF13 pelos helpers do projeto (filelists,
// white bins, codecs ZTR), monta as chaves gtk1 e roda o pipeline por part.
func runFF13(t *testing.T, cfg runConfig, log *rawLog, cache *lineCache) *gameReport {
	t.Helper()
	data, err := os.ReadFile(cfg.ff13Config)
	if err != nil {
		log.printf("FF13: config %s: %v (jogo pulado)\n", cfg.ff13Config, err)
		return nil
	}
	tmpConfig := filepath.Join(cfg.tmpBase, "ff13.config.json")
	if err := os.WriteFile(tmpConfig, data, 0o644); err != nil {
		t.Fatalf("copiando config do FF13: %v", err)
	}
	// O config REAL nunca é tocado: a execução usa uma cópia temporária.
	t.Setenv("FF_RESOURCES_CONFIG", tmpConfig)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(cfg.tmpBase, "ff13data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(cfg.tmpBase, "ff13mods"))
	for _, dir := range []string{filepath.Join(cfg.tmpBase, "ff13data"), filepath.Join(cfg.tmpBase, "ff13mods")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("criando %s: %v", dir, err)
		}
	}

	partList := []string{"part1", "part2", "part3"}
	platformList := []common.Platform{common.PlatformWin32, common.PlatformPS3, common.PlatformX360}
	platformNames := []string{"win32", "ps3", "x360"}
	labels := map[string]string{"win32": "steam", "ps3": "ps3", "x360": "x360"}
	rep := &gameReport{
		Title:          "FF13",
		Origin:         "win32",
		PlatformOrder:  platformNames,
		PlatformLabels: labels,
	}

	dicts := map[string]*textkey.Dictionary{}
	for _, platform := range platformNames {
		dicts[platform] = textkey.NewDictionary()
	}
	hashes := map[string]map[string]map[string]struct{}{}
	for _, part := range partList {
		for _, platform := range platformList {
			src := collectFF13Source(t, cfg, part, platform, dicts[platform.String()], hashes, cache, log)
			rep.Sources = append(rep.Sources, src)
		}
	}
	if err := cache.CloseWriters(); err != nil {
		t.Fatalf("descarregando cache: %v", err)
	}
	rep.PlatformDictionaries = map[string]dictionaryStat{}
	for _, platform := range platformNames {
		rep.PlatformDictionaries[platform] = dictionaryStat{Keys: dicts[platform].Len(), Pool: dicts[platform].Pool().Len()}
		log.printf("FF13/%s: dicionário %d chaves, %d conteúdos no pool\n",
			platform, dicts[platform].Len(), dicts[platform].Pool().Len())
	}
	dicts = nil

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
		rep.HashPairs = append(rep.HashPairs, hashPairsFor(unit, platformNames, byPlatform)...)
	}
	rep.Hashes = map[string]int{}
	for platform, set := range global {
		rep.Hashes[platform] = len(set)
	}
	sortHashPairs(rep.HashPairs)
	hashes = nil
	global = nil

	for _, part := range partList {
		spec := unitSpec{
			game:              "FF13",
			unit:              part,
			platforms:         platformNames,
			origin:            "win32",
			labels:            labels,
			normalizedVariant: part == "part3",
		}
		unitRep := processUnit(t, spec, cache, log)
		rep.Units = append(rep.Units, unitRep)
		rep.Content.add(unitRep.Content)
		rep.Divergence.add(unitRep.Divergence)
	}
	return rep
}

// collectFF13Source lê uma fonte (part × plataforma) e alimenta o dicionário da
// plataforma, o cache e os conjuntos de hashes.
func collectFF13Source(t *testing.T, cfg runConfig, part string, platform common.Platform, dict *textkey.Dictionary, hashes map[string]map[string]map[string]struct{}, cache *lineCache, log *rawLog) sourceReport {
	t.Helper()
	start := time.Now()
	p := parts.Get(part)
	st := sourceReport{Game: "FF13", Unit: part, Platform: platform.String(), Label: ff13Label(platform)}
	env := config.LoadEnvForPlatformPart(platform.String(), part)
	root := ""
	if part == "part3" && platform == common.PlatformX360 {
		root = strings.TrimSpace(cfg.part3X360)
	}
	if root == "" {
		root = env.GameRootFor(part, platform.String())
	}
	st.Root = root
	if strings.TrimSpace(root) == "" {
		st.Note = "raiz ausente no config/dump"
		return st
	}
	discs := config.ResolveDiscosFor(p.ID(), root, platform)
	if len(discs) == 0 {
		discs = []string{root}
	}
	st.Discs = len(discs)

	// Descoberta por disco: variantes de áudio reais da plataforma.
	type discInfo struct {
		root string
		d    filelist.PartDiscovery
	}
	discoveries := make([]discInfo, 0, len(discs))
	variantSeen := map[string]bool{}
	for _, discRoot := range discs {
		d := filelist.DiscoverPartAt(env, p, discRoot)
		discoveries = append(discoveries, discInfo{root: discRoot, d: d})
		for _, r := range d.Roots {
			if v := strings.ToLower(strings.TrimSpace(r.Variant)); v != "" {
				variantSeen[v] = true
			}
		}
	}
	var variants []string
	for _, s := range p.Siglas(platform) {
		if variantSeen[s] {
			variants = append(variants, s)
		}
	}
	var extra []string
	for v := range variantSeen {
		found := false
		for _, s := range variants {
			if s == v {
				found = true
				break
			}
		}
		if !found {
			extra = append(extra, v)
		}
	}
	sort.Strings(extra)
	variants = append(variants, extra...)
	if len(variants) == 0 {
		variants = append([]string{}, p.Siglas(platform)...)
	}
	st.Variants = variants

	type codecKey struct {
		game ztenc.GameCode
		cp   ztenc.Codepage
	}
	codecs := map[codecKey]*ztenc.TextCodec{}
	codecFor := func(lang string) (*ztenc.TextCodec, error) {
		cp := core.CodepageOf(lang)
		k := codecKey{game: gameCodeOf(part), cp: cp}
		if c, ok := codecs[k]; ok {
			return c, nil
		}
		if err := ztenc.PrepareTextCodec(k.game, cp); err != nil {
			return nil, err
		}
		c, err := ztenc.TextCodecFor(k.game, cp)
		if err == nil {
			codecs[k] = c
		}
		return c, err
	}

	if hashes[part] == nil {
		hashes[part] = map[string]map[string]struct{}{}
	}
	if hashes[part][platform.String()] == nil {
		hashes[part][platform.String()] = map[string]struct{}{}
	}

	seenEntry := map[string]bool{}
	for di, info := range discoveries {
		for _, idx := range info.d.Indexes {
			if idx == nil || idx.Coll == nil || idx.Container == "" {
				continue
			}
			zone := core.ZoneOfIndex(idx)
			indexVariant := core.IndexVariant(env, p, idx)
			targets := []string{indexVariant}
			if indexVariant == "" {
				targets = variants
			}
			for ci := range idx.Coll.Chunks {
				for ei := range idx.Coll.Chunks[ci].Entries {
					ep := flcodec.EntryPath(idx.Coll.Chunks[ci].Entries[ei].FileInfo)
					dataPath := core.FilelistDataPath(zone, ep)
					unit, lang, ok := unitOf(dataPath)
					if !ok {
						continue
					}
					_, file := core.SplitRel(dataPath)
					if isWhiteOrFilelist(file) {
						continue
					}
					if lang == "" {
						st.Skipped++
						continue
					}
					// A mesma entrada pode aparecer em mais de um índice
					// (discos, áudio): processa uma vez por (disco, caminho,
					// variante).
					entryKey := fmt.Sprintf("%d|%s|%s", di, dataPath, indexVariant)
					if seenEntry[entryKey] {
						continue
					}
					seenEntry[entryKey] = true
					raw, err := core.ReadSource(core.UnitSource{Bin: idx.Container, Coll: idx.Coll, VPath: ep})
					if err != nil {
						st.ReadErr++
						continue
					}
					textBytes := raw
					if strings.HasSuffix(strings.ToLower(dataPath), ".bin") {
						f, werr := wpd.Read(raw)
						if werr != nil {
							// .bin que não é WPD: binário não-texto.
							st.BinNonText++
							continue
						}
						nz := 0
						var zdata []byte
						for _, r := range f.Header.Records {
							if strings.EqualFold(r.Extension, "ztr") {
								nz++
								if zdata == nil {
									if d2, ok2 := f.ExtractRecord(r.Name, r.Extension); ok2 {
										zdata = d2
									}
								}
							}
						}
						if nz == 0 || zdata == nil {
							st.NoZTR++
							continue
						}
						if nz > 1 {
							st.WPDMulti++
						}
						textBytes = zdata
					}
					zf, perr := ztr.Read(textBytes)
					if perr != nil {
						st.ParseErr++
						continue
					}
					st.Files++
					tc, cerr := codecFor(lang)
					var decoded []string
					if cerr == nil {
						decoded, cerr = tc.DecodeLines(zf.Lines)
					}
					if cerr != nil {
						decoded = make([]string, len(zf.Lines))
						for i := range zf.Lines {
							if cerr == nil && tc != nil {
								if s, derr := tc.DecodeLine(zf.Lines[i]); derr == nil {
									decoded[i] = s
									continue
								}
							}
							decoded[i] = string(zf.Lines[i])
							st.DecodeBad++
						}
					}
					loc := textkey.CanonicalLocale(lang)
					if len(zf.IDs) < len(zf.Lines) {
						st.IDShort += len(zf.Lines) - len(zf.IDs)
					}
					for i, rawID := range zf.IDs {
						text := ""
						if i < len(decoded) {
							text = decoded[i]
						}
						for _, v := range targets {
							key := textkey.Key{
								Title:    "FF13",
								Version:  "hd",
								Platform: platform.String(),
								Part:     part,
								Locale:   loc,
								Path:     unit,
								Variant:  v,
								Order:    uint64(i),
								XXH64:    textkey.ContentHash(text),
								Raw:      rawID,
							}
							checkKey(t, key)
							if _, derr := dict.Add(key, text); derr != nil {
								t.Fatalf("FF13/%s/%s/%s/%d: dicionário: %v", part, platform, unit, i, derr)
							}
							if got, derr := dict.Resolve(key, key.Locale); derr != nil || got != text {
								t.Fatalf("FF13/%s/%s/%s/%d: Resolve(%q) = %q, %v; texto original não resolvido",
									part, platform, unit, i, key.Locale, got, derr)
							}
							if werr := cache.write(part, platform.String(), key, text); werr != nil {
								t.Fatalf("cache: %v", werr)
							}
							hashes[part][platform.String()][key.XXH64] = struct{}{}
							st.Lines++
						}
					}
				}
			}
		}
	}
	st.Elapsed = time.Since(start).Seconds()
	st.Note = fmt.Sprintf("%d discos, variantes %v", len(discs), variants)
	log.printf("FF13/%s/%s: %d arquivos, %d linhas, %d puladas sem idioma, %d leitura, %d parse, %d decode, %d .bin não-texto, %d sem ZTR, %d WPD multi, %d IDs a menos em %.1fs\n",
		part, platform, st.Files, st.Lines, st.Skipped, st.ReadErr, st.ParseErr, st.DecodeBad,
		st.BinNonText, st.NoZTR, st.WPDMulti, st.IDShort, st.Elapsed)
	return st
}

// normalizedVariantPairs repete o agrupamento de identidades do levantamento
// com a sigla de áudio normalizada para o idioma (a/v → u no part3) e conta os
// pares cujo conjunto de hashes diverge. Não altera as chaves do teste
// principal: é só diagnóstico.
func normalizedVariantPairs(t *testing.T, spec unitSpec, cache *lineCache) map[string]int {
	t.Helper()
	type ident struct {
		Locale string
		Path   string
		Raw    string
		Order  uint64
	}
	groups := map[ident]map[string]map[string]struct{}{}
	for _, platform := range spec.platforms {
		if _, err := cache.read(spec.unit, platform, func(k textkey.Key, _ string) error {
			id := ident{Locale: k.Locale, Path: k.Path, Raw: k.Raw, Order: k.Order}
			if groups[id] == nil {
				groups[id] = map[string]map[string]struct{}{}
			}
			if groups[id][k.Platform] == nil {
				groups[id][k.Platform] = map[string]struct{}{}
			}
			groups[id][k.Platform][k.XXH64] = struct{}{}
			return nil
		}); err != nil {
			t.Fatalf("diagnóstico de variante %s/%s: %v", spec.unit, platform, err)
		}
	}
	out := map[string]int{}
	for _, perPlatform := range groups {
		for i, a := range spec.platforms {
			if perPlatform[a] == nil {
				continue
			}
			for _, b := range spec.platforms[i+1:] {
				if perPlatform[b] == nil {
					continue
				}
				if !sameHashSet(perPlatform[a], perPlatform[b]) {
					out[labelOf(spec.labels, a)+"→"+labelOf(spec.labels, b)]++
				}
			}
		}
	}
	return out
}
