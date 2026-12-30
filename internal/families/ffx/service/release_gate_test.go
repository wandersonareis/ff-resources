//go:build release

package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// TestReleaseGateFFXMultiImportAllFormats exercita o contrato funcional do
// export/import multi-escopo do FFX em todos os formatos, com todas as
// versões (ffx/eternalcalm/ffx2/lastmiss) × plataformas configuráveis
// (steam/ps3/ps4/nsw) e rows common + específicas de plataforma. Roda só no
// gate de release (`-tags release`): é mais lento e completo que os testes de
// build.
func TestReleaseGateFFXMultiImportAllFormats(t *testing.T) {
	gatePlatforms := []common.Platform{
		common.PlatformSteam, common.PlatformPS3,
		common.PlatformPS4, common.PlatformNSW,
	}
	gateVersions := []common.GameVersion{
		common.GameVersionFFX, common.GameVersionEternalCalm,
		common.GameVersionFFX2, common.GameVersionLastMiss,
	}
	eventIDFor := map[common.GameVersion]string{
		common.GameVersionFFX:         "azit0000",
		common.GameVersionEternalCalm: "sc0000",
		common.GameVersionFFX2:        "azit0001",
		common.GameVersionLastMiss:    "lm0000",
	}

	tmp := t.TempDir()
	dataRoots := map[string]string{}
	for _, platform := range gatePlatforms {
		root := filepath.Join(tmp, "tree_"+platform.String())
		dataRoots[platform.String()] = root
		for _, version := range gateVersions {
			id := eventIDFor[version]
			texts := []string{
				"shared-" + version.String(),
				"specific-" + platform.String() + "-" + version.String(),
			}
			writeTreeEvent(t, root, platform, version, id, texts)
		}
	}

	versionStrings := make([]string, 0, len(gateVersions))
	for _, v := range gateVersions {
		versionStrings = append(versionStrings, v.String())
	}
	platformStrings := make([]string, 0, len(gatePlatforms))
	for _, p := range gatePlatforms {
		platformStrings = append(platformStrings, p.String())
	}

	for _, format := range gateFormats {
		t.Run(format, func(t *testing.T) {
			modsRoot := filepath.Join(tmp, "mods_"+format)
			exportsRoot := filepath.Join(modsRoot, "exports")
			env := common.NewEnv(common.EnvConfig{
				Root:              dataRoots[common.PlatformSteam.String()],
				Platform:          common.PlatformSteam,
				Version:           common.GameVersionFFX,
				ModsEnabled:       true,
				ModsRoot:          modsRoot,
				ExportsRoot:       exportsRoot,
				TranslatedRoot:    filepath.Join(modsRoot, "translated"),
				DataCommonDir:     filepath.Join(tmp, "common"),
				PlatformLocations: dataRoots,
			})
			defer env.Close()

			svc := NewMetadataServiceForEnv(env, nil)
			expRes, err := svc.ExportMultiText(MultiExportRequest{
				Versions:  versionStrings,
				Platforms: platformStrings,
				Format:    format,
			})
			if err != nil {
				t.Fatalf("export multi (%s): %v", format, err)
			}
			if len(expRes.Files) != 1 {
				t.Fatalf("arquivos exportados (%s) = %v, quer 1 (events)", format, expRes.Files)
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
			parsed, err := formatters.NewReader(fm, artifactPath, env.ArtifactOptions(nil)).Read()
			if err != nil {
				t.Fatalf("releitura do artefato (%s): %v", format, err)
			}

			// Cada versão tem 1 row common (idShared) + 1 row específica por
			// plataforma (idSpec): 5 rows por versão = 20 no total. Qualquer
			// fusão entre versões/plataformas (dedupe/parser) muda isso.
			rowsByVersion := map[string]int{}
			platformsByVersion := map[string]map[string]int{}
			for _, entry := range parsed {
				for _, row := range entry.Rows {
					k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
					if kerr != nil {
						t.Fatalf("%s: chave da row não é gtk1: %q (%v)", format, row.Key, kerr)
					}
					rowsByVersion[k.Version]++
					if platformsByVersion[k.Version] == nil {
						platformsByVersion[k.Version] = map[string]int{}
					}
					platformsByVersion[k.Version][k.Platform]++
				}
			}
			for _, version := range versionStrings {
				if rowsByVersion[version] != 1+len(gatePlatforms) {
					t.Fatalf("%s: rows de %s = %d, quer %d", format, version, rowsByVersion[version], 1+len(gatePlatforms))
				}
				seen := platformsByVersion[version]
				if seen["common"] != 1 {
					t.Fatalf("%s: %s common=%d, quer 1 (got=%v)", format, version, seen["common"], seen)
				}
				for _, p := range platformStrings {
					if seen[p] != 1 {
						t.Fatalf("%s: %s/%s rows=%d, quer 1 (got=%v)", format, version, p, seen[p], seen)
					}
				}
			}

			// Regrava o artefato com targets únicos por (versão/plataforma/id/row).
			type expectedKey struct {
				version  string
				platform string
				id       string
				index    int
			}
			expected := map[expectedKey]string{}
			for ek, entry := range parsed {
				entryID := strings.TrimSpace(entry.Metadata.ID)
				for i := range entry.Rows {
					row := &entry.Rows[i]
					k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
					if kerr != nil {
						t.Fatalf("chave inválida: %v", kerr)
					}
					id := entryID
					if id == "" {
						id = eventIDFor[mustVersion(t, k.Version)]
					}
					target := fmt.Sprintf("alvo|%s|%s|%s|%d", k.Version, k.Platform, id, row.Index)
					row.Target = target
					if k.Platform == "common" {
						for _, p := range platformStrings {
							expected[expectedKey{k.Version, p, id, row.Index}] = target
						}
					} else {
						expected[expectedKey{k.Version, k.Platform, id, row.Index}] = target
					}
				}
				parsed[ek] = entry
			}
			if _, err := formatters.NewWriter(fm, parsed, artifactPath, env.ArtifactOptions(nil)).Write(); err != nil {
				t.Fatalf("regravando artefato traduzido (%s): %v", format, err)
			}

			preview, err := svc.PreviewImportMulti(format, nil, nil)
			if err != nil {
				t.Fatalf("preview import multi (%s): %v", format, err)
			}
			if len(preview.Errors) != 0 {
				t.Fatalf("preview (%s) com erros: %v", format, preview.Errors)
			}
			if preview.Format != format {
				t.Fatalf("formato detectado = %q, quer %q", preview.Format, format)
			}
			if strings.Join(preview.Platforms, ",") != strings.Join(platformStrings, ",") {
				t.Fatalf("plataformas detectadas (%s) = %v, quer %v", format, preview.Platforms, platformStrings)
			}
			if strings.Join(preview.Versions, ",") != strings.Join(versionStrings, ",") {
				t.Fatalf("versões detectadas (%s) = %v, quer %v", format, preview.Versions, versionStrings)
			}
			if len(preview.Scopes) != len(gatePlatforms)*len(gateVersions) {
				t.Fatalf("%s: escopos = %d, quer %d", format, len(preview.Scopes), len(gatePlatforms)*len(gateVersions))
			}
			for _, sc := range preview.Scopes {
				if sc.Error != "" {
					t.Fatalf("%s: escopo %s/%s com erro no preview: %s", format, sc.Platform, sc.Version, sc.Error)
				}
			}

			impRes, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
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

			// Confere os binários gravados no mods de cada plataforma/versão.
			for _, platform := range gatePlatforms {
				for _, version := range gateVersions {
					id := eventIDFor[version]
					readEnv := common.NewEnv(common.EnvConfig{
						Root:              dataRoots[platform.String()],
						Platform:          platform,
						Version:           version,
						ModsEnabled:       true,
						ModsRoot:          modsRoot,
						DataCommonDir:     filepath.Join(tmp, "common"),
						PlatformLocations: dataRoots,
					})
					strs, rerr := event.ReadLocalizedEventStringsFrom(readEnv, id, version, common.SourceMods)
					readEnv.Close()
					if rerr != nil {
						t.Fatalf("%s: lendo evento %s de %s/%s em mods: %v", format, id, platform, version, rerr)
					}
					if len(strs) != 2 {
						t.Fatalf("%s: evento %s de %s/%s com %d strings, quer 2", format, id, platform, version, len(strs))
					}
					for idx := 0; idx < 2; idx++ {
						want := expected[expectedKey{version.String(), platform.String(), id, idx}]
						if want == "" {
							t.Fatalf("%s: sem target esperado para %s/%s/%s[%d]", format, platform, version, id, idx)
						}
						got := strs[idx].GetLocalizedString(common.DefaultLocalization)
						if got != want {
							t.Fatalf("%s: %s/%s/%s[%d] = %q, quer %q", format, platform, version, id, idx, got, want)
						}
					}
				}
			}
		})
	}
}

func mustVersion(t *testing.T, s string) common.GameVersion {
	t.Helper()
	v, err := common.ParseGameVersionStrict(s)
	if err != nil {
		t.Fatalf("versão inválida %q: %v", s, err)
	}
	return v
}

var gateFormats = []string{"json", "strings", "csv", "xlsx", "po"}
