package reader_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/reader"
	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/datastore"
	"ffresources/testdata/fixtures"
)

// TestMacrodicAllLanguagesLoadedPerPlatform confere, por PLATAFORMA e VERSÃO
// (FFX/FFX-2), que o encoding (reader.InitializeInternals: charsets +
// macrodic) carrega todos os idiomas do macrodic existentes nas fontes da
// plataforma: o data/<plataforma> ∪ data/common quando ali há qualquer
// macrodic válido (usa SÓ o data, sem completar com container); sem nada em
// data, cai para o container (.vbf do Steam/NSW, .psarc do PS3/PS4) com a
// lista completa de idiomas suportados.
//
// É o teste que revela se alguma plataforma deixa idioma de fora: cada
// localização suportada com macrodic na fonte escolhida tem de aparecer nos
// macros publicados no datastore. Sem fonte (data e container) para a
// plataforma, o subteste PULA (regra do repo: teste não falha por fixture
// ausente).
//
// No NSW isso também cobre o macrodic dividido: uspc/jppc/… em data/common e
// chpc/krpc em data/nsw; no PS3/PS4 o common cobre uspc/jppc/… do FFX.
func TestMacrodicAllLanguagesLoadedPerPlatform(t *testing.T) {
	dataBase := macrodicDataBaseDir()
	roots := macrodicContainerRoots()
	locs := common.SupportedLanguageCodes() // ch, de, fr, it, jp, kr, sp, us

	// Índice de containers é caro (abre os arquivos dos containers): só é
	// aberto quando o data não tem macrodic nenhum para a plataforma/versão.
	indexes := map[common.Platform]*populate.Index{}
	indexErrs := map[common.Platform]error{}
	openIndex := func(platform common.Platform) *populate.Index {
		if ix, ok := indexes[platform]; ok {
			return ix
		}
		ix, err := populate.BuildIndex(common.NewEnv(common.EnvConfig{Platform: platform}), platform, roots, nil)
		if err != nil {
			indexErrs[platform] = err
		} else {
			indexes[platform] = ix
		}
		return ix
	}
	defer func() {
		for _, ix := range indexes {
			ix.Close()
		}
	}()

	tested := 0
	for _, platform := range common.ConfigurablePlatforms() {
		for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
			name := platform.String() + "/" + version.String()
			t.Run(name, func(t *testing.T) {
				base := t.TempDir()
				rootDir := filepath.Join(base, "platform") // data/<plataforma>
				commonDir := filepath.Join(base, "common") // data/common
				expected := map[string]string{}            // loc -> fonte

				// 1) Data: árvore da plataforma primeiro, common depois. Havendo
				// QUALQUER macrodic válido em data, é a única fonte (valida o
				// que existe lá; não completa com container).
				if dataBase != "" {
					for _, loc := range locs {
						rel := macrodicRel(version, loc)
						if src := filepath.Join(dataBase, platform.String(), filepath.FromSlash(rel)); fileExists(src) {
							copyMacrodicFixture(t, src, filepath.Join(rootDir, filepath.FromSlash(rel)))
							expected[loc] = "data"
							continue
						}
						if src := filepath.Join(dataBase, "common", filepath.FromSlash(rel)); fileExists(src) {
							copyMacrodicFixture(t, src, filepath.Join(commonDir, filepath.FromSlash(rel)))
							expected[loc] = "common"
						}
					}
				}

				// 2) Container: fallback só quando não há nada em data, com a
				// lista completa dos idiomas suportados.
				if len(expected) == 0 {
					if ix := openIndex(platform); ix != nil {
						for _, loc := range locs {
							rel := macrodicRel(version, loc)
							ref, ok := ix.Lookup(rel)
							if !ok {
								continue
							}
							data, err := ref.Read()
							if err != nil {
								t.Fatalf("lendo %s do container %s: %v", rel, platform, err)
							}
							writeMacrodicFile(t, filepath.Join(rootDir, filepath.FromSlash(rel)), data)
							expected[loc] = "container"
						}
					}
				}

				if len(expected) == 0 {
					reason := "sem fontes de macrodic"
					if err := indexErrs[platform]; err != nil {
						reason += " (" + err.Error() + ")"
					}
					t.Skipf("%s: nenhum idioma com macrodic em data nem no container", reason)
				}

				env := common.NewEnv(common.EnvConfig{
					Root:          rootDir,
					DataCommonDir: commonDir,
					Platform:      platform,
					Version:       version,
					ModsEnabled:   false,
				})
				t.Cleanup(ffxencoding.ClearAllCharMaps)
				if err := reader.InitializeInternals(env, version); err != nil {
					t.Fatalf("InitializeInternals (%s): %v", name, err)
				}

				// Idiomas com conteúdo publicado no datastore (macros).
				wantLocs := make([]string, 0, len(expected))
				for loc := range expected {
					wantLocs = append(wantLocs, loc)
				}
				sort.Strings(wantLocs)
				loaded := map[string]bool{}
				datastore.StoreFor(env).GetMacros(version).ForEach(func(_ int, obj datastore.IGlobalLocalizedMacroStringObject) {
					for _, loc := range wantLocs {
						if loaded[loc] {
							continue
						}
						if content, ok := obj.GetLocalizedContent(loc); ok && content != nil && !content.IsEmpty() {
							loaded[loc] = true
						}
					}
				})

				loadedLocs := make([]string, 0, len(wantLocs))
				missing := make([]string, 0)
				for _, loc := range wantLocs {
					if loaded[loc] {
						loadedLocs = append(loadedLocs, loc)
						continue
					}
					missing = append(missing, loc+" ("+expected[loc]+")")
				}
				t.Logf("%s: idiomas do macrodic existentes=%v carregados=%v",
					name, formatMacrodicSources(expected), loadedLocs)

				if len(missing) > 0 {
					t.Errorf("%s: o encoding não carregou %d idioma(s) do macrodic: %s",
						name, len(missing), strings.Join(missing, ", "))
				}
				tested++
			})
		}
	}
	if tested == 0 {
		t.Skip("nenhuma plataforma com macrodic em data/ ou container (fontes indisponíveis)")
	}
}

// macrodicRel é o caminho canônico do dicionário de macros de uma localização.
func macrodicRel(version common.GameVersion, loc string) string {
	return filepath.ToSlash(filepath.Join(
		common.GetLocalizationRootForVersion(version, loc), "menu", "macrodic.dcp"))
}

// macrodicDataBaseDir é a raiz data/ viva do app (a que tem pastas de
// plataforma: steam/ps3/ps4/nsw ou common), testando os candidatos de
// fixtures.AppDataDirs em ordem.
func macrodicDataBaseDir() string {
	candidates := append([]string{}, fixtures.AppDataDirs()...)
	if r := fixtures.Root(); r != "" {
		candidates = append(candidates, r)
	}
	for _, dir := range candidates {
		for _, p := range common.ConfigurablePlatforms() {
			if st, err := os.Stat(filepath.Join(dir, p.String())); err == nil && st.IsDir() {
				return dir
			}
		}
		if st, err := os.Stat(filepath.Join(dir, "common")); err == nil && st.IsDir() {
			return dir
		}
	}
	return ""
}

// macrodicContainerRoots reúne as raízes onde os containers podem morar:
// env (FFX_CONTAINER_ROOT/FFX_GAME_EXE), configs dos apps (GameExeLocation e
// Locations) e o cache do fixtures (testdata/test.config.json, só leitura).
func macrodicContainerRoots() []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		key := strings.ToLower(filepath.Clean(p))
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, filepath.Clean(p))
	}
	for _, name := range []string{"FFX_CONTAINER_ROOT", "FFX_GAME_EXE"} {
		if v := strings.TrimSpace(os.Getenv(name)); v != "" {
			add(v)
			add(filepath.Join(v, "data"))
		}
	}
	for _, dataDir := range fixtures.AppDataDirs() {
		raw, err := os.ReadFile(filepath.Join(filepath.Dir(dataDir), "config", "config.json"))
		if err != nil {
			continue
		}
		var cfg struct {
			Locations       map[string]string `json:"Locations"`
			GameExeLocation string            `json:"GameExeLocation"`
		}
		if json.Unmarshal(raw, &cfg) != nil {
			continue
		}
		for _, loc := range cfg.Locations {
			add(loc)
		}
		if exe := strings.TrimSpace(cfg.GameExeLocation); exe != "" {
			add(exe)
			add(filepath.Dir(exe))
		}
	}
	// Cache do fixtures (read-only): guarda raízes descobertas de Steam/PS3/
	// PS4/NSW em execuções anteriores.
	if raw, err := os.ReadFile(fixtures.TestConfigPath()); err == nil {
		var cache struct {
			ContainerRoots []string `json:"ContainerRoots"`
		}
		if json.Unmarshal(raw, &cache) == nil {
			for _, r := range cache.ContainerRoots {
				add(r)
			}
		}
	}
	return out
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func copyMacrodicFixture(t *testing.T, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("lendo %s: %v", src, err)
	}
	writeMacrodicFile(t, dst, data)
}

func writeMacrodicFile(t *testing.T, dst string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// formatMacrodicSources devolve "loc:fonte" ordenado por loc (para o log).
func formatMacrodicSources(expected map[string]string) []string {
	locs := make([]string, 0, len(expected))
	for loc := range expected {
		locs = append(locs, loc)
	}
	sort.Strings(locs)
	out := make([]string, 0, len(locs))
	for _, loc := range locs {
		out = append(out, loc+":"+expected[loc])
	}
	return out
}
