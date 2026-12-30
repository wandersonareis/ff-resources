//go:build release

package export

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	whitetext "ffresources/internal/families/white/service/text"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// gateFormats são todos os formatos de texto do registry: o gate de release
// faz export multi → releitura → tradução → preview → import multi em CADA um.
var gateFormats = []string{"json", "strings", "csv", "xlsx", "po"}

type gateScopeKey struct {
	part    string
	variant string
}

type gateTextKey struct {
	part    string
	variant string
	raw     string
}

// TestReleaseGateFF13MultiImportAllFormats exercita o contrato funcional do
// export/import multi-escopo do FF13 em todos os formatos, com todas as
// plataformas × parts × variantes de áudio e o mesmo path de unidade em parts
// diferentes (o caso que colidiu no parser .strings/PO/tabular). Roda só no
// gate de release (`-tags release`): é mais lento e completo que os testes de
// build.
func TestReleaseGateFF13MultiImportAllFormats(t *testing.T) {
	const unitID = "txtres/resident/book/txtres"

	for _, format := range gateFormats {
		t.Run(format, func(t *testing.T) {
			root := t.TempDir()
			dataRoot := filepath.Join(root, "data")
			modsRoot := filepath.Join(root, "mods")
			exportsRoot := filepath.Join(modsRoot, "exports")

			selPlatforms := []string{"win32", "ps3", "x360"}
			selParts := []string{"part1", "part2", "part3"}
			for _, platform := range selPlatforms {
				sub := common.DataSubdir(common.ParsePlatform(platform))
				artifactPlat := common.ArtifactPlatform(common.ParsePlatform(platform))
				for _, part := range selParts {
					// Mesmo path de unidade em todas as parts/plataformas; idShared
					// é igual entre plataformas (vira common) e idSpec é divergente
					// por plataforma (fica específico de cada uma).
					texts := []string{
						"shared-" + part,
						"specific-" + artifactPlat + "-" + part,
					}
					dst := filepath.Join(dataRoot, sub, part, unitID+"_us.ztr")
					if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(dst, testZtrBlob(t, []string{"idShared", "idSpec"}, texts), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}

			env := common.NewEnv(common.EnvConfig{
				Platform:        common.PlatformWin32,
				Part:            "part1",
				DataBaseRaw:     dataRoot,
				ModsBaseRaw:     modsRoot,
				ExportsRoot:     exportsRoot,
				EnableMods:      true,
				DefaultLanguage: "us",
				TargetLanguage:  "br",
				GameRoots:       map[string]string{},
			})
			envFn := func() *common.Env { return env }

			expSvc := NewExportService(nil)
			expSvc.SetEnvProvider(envFn)
			expRes, err := expSvc.ExportMultiText(MultiExportRequest{
				Parts:      selParts,
				Platforms:  selPlatforms,
				AudioLangs: []string{"en", "ja"},
				Format:     format,
			})
			if err != nil {
				t.Fatalf("export multi (%s): %v", format, err)
			}
			if len(expRes.Files) != 1 {
				t.Fatalf("arquivos exportados = %v, quer 1 (resident)", expRes.Files)
			}

			textRoot := filepath.Join(modsRoot, "translated", "text")
			if err := os.MkdirAll(textRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			artifactPath := filepath.Join(textRoot, filepath.Base(expRes.Files[0]))
			raw, err := os.ReadFile(expRes.Files[0])
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(artifactPath, raw, 0o644); err != nil {
				t.Fatal(err)
			}

			fm, ok := formatters.Get(format)
			if !ok {
				t.Fatalf("formatter %s não registrado", format)
			}
			opts := ArtifactOptions(env, nil)
			parsed, err := formatters.NewReader(fm, artifactPath, opts).Read()
			if err != nil {
				t.Fatalf("releitura do artefato (%s): %v", format, err)
			}

			// Variantes por part/plataforma que o export realmente produz (e o
			// import multi consome via Part.Siglas).
			variantsFor := func(part string, platform string) []string {
				p := common.ParsePlatform(platform)
				out := make([]string, 0, 2)
				seen := map[string]bool{}
				for _, lang := range []string{audioEnglish, audioJapanese} {
					v := audioSigla(part, platform, lang)
					if !seen[v] {
						seen[v] = true
						out = append(out, v)
					}
				}
				got := parts.Get(part).Siglas(p)
				sort.Strings(got)
				want := append([]string(nil), out...)
				sort.Strings(want)
				if strings.Join(got, ",") != strings.Join(want, ",") {
					t.Fatalf("variantes divergentes em %s/%s: export=%v import=%v", part, platform, want, got)
				}
				return want
			}

			// Conta as rows por (part, variante): a row compartilhada vira UMA
			// row common (ou específica quando só uma plataforma tem a variante)
			// e a divergente fica uma por plataforma daquela variante. Qualquer
			// fusão indevida entre parts/variantes altera estes totais.
			platformsPerScope := map[gateScopeKey]int{}
			for _, platform := range selPlatforms {
				for _, part := range selParts {
					for _, variant := range variantsFor(part, platform) {
						platformsPerScope[gateScopeKey{part: part, variant: variant}]++
					}
				}
			}
			expectedRows := map[gateScopeKey]int{}
			for key, count := range platformsPerScope {
				expectedRows[key] = 1 + count
			}
			gotRows := map[gateScopeKey]int{}
			for _, entry := range parsed {
				for _, row := range entry.Rows {
					k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
					if kerr != nil {
						t.Fatalf("%s: chave da row não é gtk1: %q (%v)", format, row.Key, kerr)
					}
					gotRows[gateScopeKey{part: k.Part, variant: k.Variant}]++
				}
			}
			if len(gotRows) != len(expectedRows) {
				t.Fatalf("%s: escopos part/variante = %v, quer %v", format, gotRows, expectedRows)
			}
			for key, want := range expectedRows {
				if gotRows[key] != want {
					t.Fatalf("%s: rows de %s=%d, quer %d (got=%v)", format, key.part, gotRows[key], want, gotRows)
				}
			}

			// Grava um artefato traduzido (targets únicos por escopo/row) de
			// volta no mesmo formato: o import multi precisa reparsear tudo.
			expectedTargets := map[gateTextKey]map[string]string{} // part/variant/raw -> platform -> target
			allPlatforms := []string{"steam", "ps3", "x360"}
			for ek, entry := range parsed {
				for i := range entry.Rows {
					row := &entry.Rows[i]
					k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
					if kerr != nil {
						t.Fatalf("chave inválida: %v", kerr)
					}
					target := fmt.Sprintf("alvo|%s|%s|%s|%s|%d|%s", k.Part, k.Variant, k.Platform, k.Raw, row.Index, k.Locale)
					row.Target = target
					tk := gateTextKey{part: k.Part, variant: k.Variant, raw: k.Raw}
					if expectedTargets[tk] == nil {
						expectedTargets[tk] = map[string]string{}
					}
					if k.Platform == "common" {
						for _, pl := range allPlatforms {
							expectedTargets[tk][pl] = target
						}
					} else {
						expectedTargets[tk][k.Platform] = target
					}
				}
				parsed[ek] = entry
			}
			writeOpts := ArtifactOptions(env, nil)
			if _, err := formatters.NewWriter(fm, parsed, artifactPath, writeOpts).Write(); err != nil {
				t.Fatalf("regravando artefato traduzido (%s): %v", format, err)
			}

			textSvc := whitetext.NewTextService(nil)
			textSvc.SetEnvProvider(envFn)
			preview, err := textSvc.PreviewImportMulti(format, nil, nil)
			if err != nil {
				t.Fatalf("preview import multi (%s): %v", format, err)
			}
			if len(preview.Errors) != 0 {
				t.Fatalf("preview (%s) com erros: %v", format, preview.Errors)
			}
			if preview.Format != format {
				t.Fatalf("formato detectado = %q, quer %q", preview.Format, format)
			}
			for _, want := range []string{"steam", "ps3", "x360"} {
				found := false
				for _, p := range preview.Platforms {
					if p == want {
						found = true
					}
				}
				if !found {
					t.Fatalf("plataforma %s ausente no preview (%s): %v", want, format, preview.Platforms)
				}
			}
			if strings.Join(preview.Versions, ",") != "part1,part2,part3" {
				t.Fatalf("versões detectadas (%s) = %v", format, preview.Versions)
			}
			expectedScopes := 0
			for _, platform := range allPlatforms {
				for _, part := range selParts {
					expectedScopes += len(variantsFor(part, platform))
				}
			}
			if len(preview.Scopes) != expectedScopes {
				t.Fatalf("%s: escopos = %d, quer %d: %+v", format, len(preview.Scopes), expectedScopes, preview.Scopes)
			}
			for _, sc := range preview.Scopes {
				if sc.Error != "" {
					t.Fatalf("%s: escopo %s/%s com erro no preview: %s", format, sc.Platform, sc.Version, sc.Error)
				}
			}

			impRes, err := textSvc.ImportMultiTranslated(dto.MultiImportSelection{
				Format:    format,
				Platforms: preview.Platforms,
				Versions:  preview.Versions,
			})
			if err != nil {
				t.Fatalf("import multi (%s): %v", format, err)
			}
			if len(impRes.Errors) != 0 {
				t.Fatalf("import multi (%s) com erros: %v", format, impRes.Errors)
			}
			if impRes.Changed == 0 {
				t.Fatalf("import multi (%s) não alterou textos", format)
			}
			for _, sc := range impRes.Scopes {
				if sc.Error != "" {
					t.Fatalf("%s: escopo %s/%s falhou no import: %s", format, sc.Platform, sc.Version, sc.Error)
				}
			}

			// Confere os binários gravados em mods/<plataforma>/<part>_<sigla>.
			for _, platform := range allPlatforms {
				sub := common.DataSubdir(common.ParsePlatform(platform))
				for _, part := range selParts {
					for _, variant := range variantsFor(part, platform) {
						dst := filepath.Join(modsRoot, sub, part+"_"+variant, filepath.FromSlash(unitID+"_us.ztr"))
						rawOut, rerr := os.ReadFile(dst)
						if rerr != nil {
							t.Fatalf("%s: mods ausente em %s: %v", format, dst, rerr)
						}
						zf, zerr := ztr.Read(rawOut)
						if zerr != nil {
							t.Fatalf("%s: ztr inválido em %s: %v", format, dst, zerr)
						}
						ks, kerr := core.TextCodec(part)
						if kerr != nil {
							t.Fatal(kerr)
						}
						lines, derr := ks.DecodeLines(zf.Lines)
						if derr != nil {
							t.Fatal(derr)
						}
						if len(zf.IDs) != 2 || len(lines) != 2 {
							t.Fatalf("%s: %s/%s/%s com %d ids/%d linhas, quer 2", format, platform, part, variant, len(zf.IDs), len(lines))
						}
						for i, rawID := range zf.IDs {
							want := expectedTargets[gateTextKey{part: part, variant: variant, raw: rawID}][platform]
							if want == "" {
								t.Fatalf("%s: sem target esperado para %s/%s/%s/%s", format, platform, part, variant, rawID)
							}
							if lines[i] != want {
								t.Fatalf("%s: %s/%s/%s/%s = %q, quer %q", format, platform, part, variant, rawID, lines[i], want)
							}
						}
					}
				}
			}
		})
	}
}
