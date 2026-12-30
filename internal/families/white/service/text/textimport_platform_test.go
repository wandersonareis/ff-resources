package text

// Testes do import v4 multi-plataforma: a plataforma ATIVA manda, "common" só
// aplica com identidade+hash no pristine ativo e nenhuma outra plataforma é
// escolhida por ausência. Sem dados reais: unidade sintética em raiz temporária.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
	"ffresources/testdata/ffx/tempdir"
)

type platformFixture struct {
	root   string
	unitID string
	part   string
	sub    string
}

func setupPlatformImport(t *testing.T, platform string) *platformFixture {
	t.Helper()
	root := tempdir.TempDir(t)
	cfg := filepath.Join(root, "ff13.config.json")
	if err := os.WriteFile(cfg, []byte(
		`{"platform":"`+platform+`","defaultLanguage":"us","targetLanguage":"br","layoutVersion":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FF_RESOURCES_CONFIG", cfg)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	p := common.ParsePlatform(platform)
	sub := common.DataSubdir(p)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", sub, "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	return &platformFixture{root: root, unitID: unitID, part: "part1", sub: sub}
}

// gtkRow monta uma row de artefato v4 com a chave gtk1 dada.
func gtkRow(platform, part, unitID, raw string, order uint64, locale, hash, source, target string) dto.TextRow {
	k := textkey.Key{
		Title: "ff13", Version: "hd", Platform: platform, Part: part,
		Locale: locale, Path: unitID, Order: order, XXH64: hash,
		Raw: raw,
	}
	return dto.TextRow{
		Index:  int(order),
		Key:    k.String(),
		Name:   raw,
		Source: source,
		Target: target,
	}
}

// writePlatformArtifact grava o artefato dentro da raiz de texto traduzido da
// variante u e devolve o caminho. metaPlatform vai no metadata.platform.
func writePlatformArtifact(t *testing.T, f *platformFixture, metaPlatform string, rows ...dto.TextRow) string {
	t.Helper()
	dir := filepath.Join(f.root, "mods", f.sub, "translated", "text", "part1_u")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "artifact.json")
	c := dto.Collection{
		"unit": {
			Metadata: dto.Metadata{Key: f.part + "/" + f.unitID, ID: f.unitID},
			Rows:     rows,
		},
	}
	opts := TextArtifactOptions(config.LoadEnv())
	opts.Platform = metaPlatform
	fm, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	if _, err := formatters.NewWriter(fm, c, path, opts).Write(); err != nil {
		t.Fatalf("gravando artefato: %v", err)
	}
	return path
}

func runPlatformImport(t *testing.T, f *platformFixture, artifact string) *textImportPlan {
	t.Helper()
	opts := common.TextImportOptions{WriteMods: true, Variant: "u", SourceVariant: "u"}
	plan, err := buildTextImportPlan(config.LoadEnv(), f.part, "", []string{artifact}, nil, true, nil,
		core.ValidationSourceFor(true, false), opts)
	if err != nil {
		t.Fatalf("plano: %v", err)
	}
	if err := (&TextService{}).applyTextImportPlan(f.part, plan, opts); err != nil {
		t.Fatalf("apply: %v", err)
	}
	return plan
}

func modsTexts(t *testing.T, f *platformFixture) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.root, "mods", f.sub, "part1_u", f.unitID+"_us.ztr"))
	if err != nil {
		return nil
	}
	zf, err := ztr.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	ks, err := core.TextCodec(f.part)
	if err != nil {
		t.Fatal(err)
	}
	texts, err := ks.DecodeLines(zf.Lines)
	if err != nil {
		t.Fatal(err)
	}
	return texts
}

func coverageOf(plan *textImportPlan, platform string) (dto.ImportPlatformCoverage, bool) {
	for _, e := range plan.summary.Platforms {
		if e.Platform == platform {
			return e, true
		}
	}
	return dto.ImportPlatformCoverage{}, false
}

// Ativo ps3 com linhas steam+ps3: só ps3 aplica.
func TestPlatformImportActiveOnly(t *testing.T) {
	f := setupPlatformImport(t, "ps3")
	artifact := writePlatformArtifact(t, f, "ps3",
		gtkRow("steam", f.part, f.unitID, "id1", 0, "us", textkey.ContentHash("Hello"), "Hello", "SteamA"),
		gtkRow("ps3", f.part, f.unitID, "id2", 1, "us", textkey.ContentHash("World"), "World", "Ps3B"),
	)
	plan := runPlatformImport(t, f, artifact)
	got := modsTexts(t, f)
	if len(got) != 2 || got[0] != "Hello" || got[1] != "Ps3B" {
		t.Fatalf("textos = %v, quer [Hello Ps3B]", got)
	}
	if plan.summary.Platform != "ps3" {
		t.Fatalf("platform ativa = %q, quer ps3", plan.summary.Platform)
	}
	if e, ok := coverageOf(plan, "steam"); !ok || e.Applied != 0 || e.Rows != 1 || e.Skipped != 1 {
		t.Fatalf("cobertura steam = %+v (ok=%v)", e, ok)
	}
	if e, ok := coverageOf(plan, "ps3"); !ok || e.Applied != 1 || e.Rows != 1 {
		t.Fatalf("cobertura ps3 = %+v (ok=%v)", e, ok)
	}
}

// Ativo x360 sem linhas x360: erro listando steam, ps3; nunca importa outra.
func TestPlatformImportMissingActiveErrors(t *testing.T) {
	f := setupPlatformImport(t, "x360")
	artifact := writePlatformArtifact(t, f, "x360",
		gtkRow("steam", f.part, f.unitID, "id1", 0, "us", textkey.ContentHash("Hello"), "Hello", "SteamA"),
		gtkRow("ps3", f.part, f.unitID, "id2", 1, "us", textkey.ContentHash("World"), "World", "Ps3B"),
	)
	plan := runPlatformImport(t, f, artifact)
	joined := strings.Join(plan.batch.Errors, "\n")
	for _, want := range []string{"x360", "steam", "ps3"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("erro sem %q: %s", want, joined)
		}
	}
	if got := modsTexts(t, f); got != nil {
		t.Fatalf("nada deveria ser gravado, veio %v", got)
	}
}

// common com identidade presente e hash igual no ativo: aplica.
func TestPlatformImportCommonApplies(t *testing.T) {
	f := setupPlatformImport(t, "steam")
	artifact := writePlatformArtifact(t, f, "steam",
		gtkRow("common", f.part, f.unitID, "id1", 0, "us", textkey.ContentHash("Hello"), "Hello", "Ola"),
	)
	plan := runPlatformImport(t, f, artifact)
	if got := modsTexts(t, f); len(got) != 2 || got[0] != "Ola" || got[1] != "World" {
		t.Fatalf("textos = %v, quer [Ola World]", got)
	}
	if e, ok := coverageOf(plan, PlatformCommon); !ok || e.Applied != 1 || e.Conflicts != 0 {
		t.Fatalf("cobertura common = %+v (ok=%v)", e, ok)
	}
}

// common com identidade presente e hash igual no ativo, mas sem mudança
// (alvo idêntico ao texto atual): não é "nenhuma linha common aplicável".
func TestPlatformImportCommonUnchangedNotUnreachable(t *testing.T) {
	f := setupPlatformImport(t, "steam")
	artifact := writePlatformArtifact(t, f, "steam",
		gtkRow("common", f.part, f.unitID, "id1", 0, "us", textkey.ContentHash("Hello"), "Hello", "Hello"),
	)
	plan := runPlatformImport(t, f, artifact)
	if len(plan.batch.Errors) != 0 {
		t.Fatalf("erros inesperados: %v", plan.batch.Errors)
	}
}

// common com hash diferente do pristine ativo: conflito, não aplica.
func TestPlatformImportCommonHashConflict(t *testing.T) {
	f := setupPlatformImport(t, "steam")
	artifact := writePlatformArtifact(t, f, "steam",
		gtkRow("steam", f.part, f.unitID, "id2", 1, "us", textkey.ContentHash("World"), "World", "Mundo"),
		gtkRow("common", f.part, f.unitID, "id1", 0, "us", textkey.ContentHash("Outro"), "Hello", "Ola"),
	)
	plan := runPlatformImport(t, f, artifact)
	if got := modsTexts(t, f); len(got) != 2 || got[0] != "Hello" || got[1] != "Mundo" {
		t.Fatalf("textos = %v, quer [Hello Mundo] (common não aplica)", got)
	}
	if e, ok := coverageOf(plan, PlatformCommon); !ok || e.Conflicts != 1 || e.Applied != 0 {
		t.Fatalf("cobertura common = %+v (ok=%v)", e, ok)
	}
}

// common com identidade ausente no pristine: pula com aviso.
func TestPlatformImportCommonIdentityMissing(t *testing.T) {
	f := setupPlatformImport(t, "steam")
	artifact := writePlatformArtifact(t, f, "steam",
		gtkRow("steam", f.part, f.unitID, "id2", 1, "us", textkey.ContentHash("World"), "World", "Mundo"),
		gtkRow("common", f.part, f.unitID, "idX", 9, "us", textkey.ContentHash("Nada"), "Nada", "Nada"),
	)
	plan := runPlatformImport(t, f, artifact)
	if got := modsTexts(t, f); len(got) != 2 || got[0] != "Hello" || got[1] != "Mundo" {
		t.Fatalf("textos = %v, quer [Hello Mundo]", got)
	}
	if e, ok := coverageOf(plan, PlatformCommon); !ok || e.Skipped != 1 || e.Applied != 0 {
		t.Fatalf("cobertura common = %+v (ok=%v)", e, ok)
	}
	found := false
	for _, issue := range plan.summary.Skipped {
		if strings.Contains(issue.Reason, "identidade ausente") {
			found = true
		}
	}
	if !found {
		t.Fatalf("esperado aviso de identidade common ausente: %+v", plan.summary.Skipped)
	}
}

// common presente no artefato mas ausente por completo no pristine da
// plataforma: ignora com aviso, sem virar erro de escopo (não é "nenhuma
// linha da ativa nem common" - o artefato tem common, só não casa aqui).
func TestPlatformImportCommonMissingOnlyNotUnreachable(t *testing.T) {
	f := setupPlatformImport(t, "steam")
	artifact := writePlatformArtifact(t, f, "steam",
		gtkRow("common", f.part, f.unitID, "idX", 9, "us", textkey.ContentHash("Nada"), "Nada", "Nada"),
	)
	plan := runPlatformImport(t, f, artifact)
	if len(plan.batch.Errors) != 0 {
		t.Fatalf("erros inesperados: %v", plan.batch.Errors)
	}
	found := false
	for _, issue := range plan.summary.Skipped {
		if strings.Contains(issue.Reason, "identidade ausente") {
			found = true
		}
	}
	if !found {
		t.Fatalf("esperado aviso de identidade common ausente: %+v", plan.summary.Skipped)
	}
}

// Metadata diz x360, rows são steam+ps3: a ativa (steam) manda, sem x360.
func TestPlatformImportMetadataIgnored(t *testing.T) {
	f := setupPlatformImport(t, "steam")
	artifact := writePlatformArtifact(t, f, "x360",
		gtkRow("steam", f.part, f.unitID, "id1", 0, "us", textkey.ContentHash("Hello"), "Hello", "SteamA"),
		gtkRow("ps3", f.part, f.unitID, "id2", 1, "us", textkey.ContentHash("World"), "World", "Ps3B"),
	)
	plan := runPlatformImport(t, f, artifact)
	if got := modsTexts(t, f); len(got) != 2 || got[0] != "SteamA" || got[1] != "World" {
		t.Fatalf("textos = %v, quer [SteamA World]", got)
	}
	if plan.summary.Platform != "steam" {
		t.Fatalf("platform ativa = %q, quer steam", plan.summary.Platform)
	}
	if _, ok := coverageOf(plan, "x360"); ok {
		t.Fatalf("x360 não existe nas rows e não pode aparecer na cobertura: %+v", plan.summary.Platforms)
	}
}

// Mistura de parts/jogos no mesmo artefato: erro.
func TestPlatformImportMixedScopeErrors(t *testing.T) {
	f := setupPlatformImport(t, "steam")
	artifact := writePlatformArtifact(t, f, "steam",
		gtkRow("steam", "part1", f.unitID, "id1", 0, "us", textkey.ContentHash("Hello"), "Hello", "A"),
		gtkRow("steam", "part2", f.unitID, "id2", 1, "us", textkey.ContentHash("World"), "World", "B"),
	)
	opts := common.TextImportOptions{WriteMods: true, Variant: "u", SourceVariant: "u"}
	_, err := buildTextImportPlan(config.LoadEnv(), f.part, "", []string{artifact}, nil, true, nil,
		core.ValidationSourceFor(true, false), opts)
	if err == nil || !strings.Contains(err.Error(), "escopos incompatíveis") {
		t.Fatalf("esperado erro de escopo misturado, veio %v", err)
	}
	if got := modsTexts(t, f); got != nil {
		t.Fatalf("nada deveria ser gravado, veio %v", got)
	}
}
