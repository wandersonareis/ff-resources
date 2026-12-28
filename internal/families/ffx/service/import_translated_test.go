package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ffresources/internal/families/ffx/profile/common"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/testdata/ffx/tempdir"
)

func translatedTestCollection(target string) dto.Collection {
	return dto.Collection{
		"azit0000": {
			Metadata: dto.Metadata{
				Key: "ffx/event/obj_ps3/az/azit0000/azit0000.bin",
				ID:  "azit0000",
			},
			Rows: []dto.TextRow{{
				Index:  0,
				Source: "Hello",
				Target: target,
			}},
		},
	}
}

func writeTranslatedArtifact(t *testing.T, path string, c dto.Collection, opts formatters.Options) {
	t.Helper()
	f, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	if _, err := formatters.NewWriter(f, c, path, opts).Write(); err != nil {
		t.Fatalf("gravando artefato: %v", err)
	}
}

func TestTranslatedImportCandidatesFilterOtherPair(t *testing.T) {
	root := tempdir.TempDir(t)
	files := []string{"br.json", "sp.json"}
	writeTranslatedArtifact(t, filepath.Join(root, "br.json"), translatedTestCollection("Ola"), testArtifactOptions())
	spOpts := testArtifactOptions()
	spOpts.TargetLang = "sp"
	spOpts.TargetLanguageName = "sp"
	writeTranslatedArtifact(t, filepath.Join(root, "sp.json"), translatedTestCollection("Hola"), spOpts)

	candidates, ignored, warnings, errs, err := translatedImportCandidates(newSvcTestEnv("", common.PlatformSteam, common.GameVersionFFX, true), root, files)
	if err != nil {
		t.Fatalf("translatedImportCandidates: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("errs = %v", errs)
	}
	if len(candidates) != 1 || candidates[0].Name != "br.json" {
		t.Fatalf("candidates = %+v", candidates)
	}
	if ignored != 1 {
		t.Fatalf("ignored = %d, esperado 1", ignored)
	}
	if !strings.Contains(strings.Join(warnings, "\n"), "US→SP") {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestTranslatedConflictNewestCandidateWinsAndOrdersApply(t *testing.T) {
	root := tempdir.TempDir(t)
	files := []string{"a_new.json", "z_old.json"}
	base := time.Now().Add(-time.Hour)
	writeTranslatedArtifact(t, filepath.Join(root, "a_new.json"), translatedTestCollection("Novo"), testArtifactOptions())
	writeTranslatedArtifact(t, filepath.Join(root, "z_old.json"), translatedTestCollection("Old"), testArtifactOptions())
	if err := os.Chtimes(filepath.Join(root, "a_new.json"), base.Add(time.Minute), base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(root, "z_old.json"), base, base); err != nil {
		t.Fatal(err)
	}

	candidates, _, _, _, err := translatedImportCandidates(newSvcTestEnv("", common.PlatformSteam, common.GameVersionFFX, true), root, files)
	if err != nil {
		t.Fatalf("translatedImportCandidates: %v", err)
	}
	warnings := translatedConflictWarnings(common.GameVersionFFX, candidates, nil)
	if len(warnings) != 1 || !strings.Contains(warnings[0], "1 coordenada(s)") ||
		!strings.Contains(warnings[0], "a_new.json") {
		t.Fatalf("warnings = %v", warnings)
	}

	ordered := append([]translatedArtifactCandidate(nil), candidates...)
	sortTranslatedCandidatesForApply(ordered)
	if len(ordered) != 2 || ordered[0].Name != "z_old.json" || ordered[1].Name != "a_new.json" {
		t.Fatalf("ordem de apply = %+v", ordered)
	}
}

func TestTranslatedImportCandidatesKeepLegacyPair(t *testing.T) {
	root := tempdir.TempDir(t)
	path := filepath.Join(root, "legacy.json")
	raw := []byte(`{"azit0000":{"metadata":{"key":"ffx/event/obj_ps3/az/azit0000/azit0000.bin","id":"azit0000"},"rows":[{"index":0,"text":{"us":"Hello"},"source":"Hello","target":"Ola"}]}}`)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	candidates, ignored, _, errs, err := translatedImportCandidates(newSvcTestEnv("", common.PlatformSteam, common.GameVersionFFX, true), root, []string{"legacy.json"})
	if err != nil {
		t.Fatalf("translatedImportCandidates: %v", err)
	}
	if len(errs) != 0 || len(candidates) != 1 || ignored != 0 {
		t.Fatalf("candidates=%+v ignored=%d errs=%v", candidates, ignored, errs)
	}
	info := candidates[0].Info
	if info.Declared || info.SourceLang != "us" || info.TargetLang != "br" {
		t.Fatalf("info legacy = %+v", info)
	}
}

func TestTranslatedStrictSourceRejectsOtherSource(t *testing.T) {
	root := tempdir.TempDir(t)
	path := filepath.Join(root, "jp.json")
	jpOpts := testArtifactOptions()
	jpOpts.SourceLang = "jp"
	writeTranslatedArtifact(t, path, translatedTestCollection("Ola"), jpOpts)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	if _, _, err := formatters.UnmarshalInfo(f, raw, testArtifactOptions()); err == nil {
		t.Fatal("source diferente de us deveria ser rejeitado")
	}
}

func TestExpansionSkipReason(t *testing.T) {
	sc := dto.Collection{
		"scene1": {Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/sc/scene1/scene1.bin"}},
	}
	if got := expansionSkipReason(common.GameVersionFFX, sc); !strings.Contains(got, "Eternal Calm") {
		t.Fatalf("sc na aba FFX: %q", got)
	}
	if got := expansionSkipReason(common.GameVersionEternalCalm, sc); got != "" {
		t.Fatalf("sc na aba Eternal Calm não pode ser pulado: %q", got)
	}

	lm := dto.Collection{
		"lmys0000": {Metadata: dto.Metadata{Key: "ffx2/event/obj_ps3/lm/lmys0000/lmys0000.bin"}},
	}
	if got := expansionSkipReason(common.GameVersionFFX2, lm); !strings.Contains(got, "Last Mission") {
		t.Fatalf("lm na aba FFX-2: %q", got)
	}
	if got := expansionSkipReason(common.GameVersionLastMiss, lm); got != "" {
		t.Fatalf("lm na aba Last Mission não pode ser pulado: %q", got)
	}

	normal := translatedTestCollection("Ola")
	if got := expansionSkipReason(common.GameVersionFFX, normal); got != "" {
		t.Fatalf("evento normal não pode ser pulado: %q", got)
	}
}
