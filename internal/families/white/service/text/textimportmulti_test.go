package text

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
	loggingService "ffresources/internal/shared/logging"
	"ffresources/internal/shared/textkey"
	"ffresources/testdata/ffx/tempdir"
)

type multiFixture struct {
	root   string
	unitID string
}

// setupMultiImport monta data/steam e data/ps3 (pristine part1) e a pasta
// compartilhada mods/translated/text. Sem dados para x360.
func setupMultiImport(t *testing.T) (*common.Env, *multiFixture) {
	t.Helper()
	root := tempdir.TempDir(t)
	cfg := filepath.Join(root, "ff13.config.json")
	if err := os.WriteFile(cfg, []byte(
		`{"platform":"steam","defaultLanguage":"us","targetLanguage":"br","layoutVersion":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FF_RESOURCES_CONFIG", cfg)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	unitID := "txtres/resident/book/txtres"
	for _, sub := range []string{"steam", "ps3"} {
		servicetest.WriteFile(t, filepath.Join(root, "data", sub, "part1", unitID+"_us.ztr"),
			testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	}
	return config.LoadEnv(), &multiFixture{root: root, unitID: unitID}
}

// addMultiUnit grava a unidade pristine na raiz de dados da plataforma.
func addMultiUnit(t *testing.T, f *multiFixture, platform, unitID string, ids, texts []string) {
	t.Helper()
	sub := common.DataSubdir(common.ParsePlatform(platform))
	servicetest.WriteFile(t, filepath.Join(f.root, "data", sub, "part1", unitID+"_us.ztr"),
		testZtrBlob(t, ids, texts))
}

// multiRowForUnit monta uma row gtk1 do artefato multi (part1/u) para a unidade.
func multiRowForUnit(platform, unitID, raw string, order int, source, target string) dto.TextRow {
	us, br := "us", "br"
	k := textkey.Key{
		Title:    TextKeyTitle,
		Version:  TextKeyVersion,
		Platform: platform,
		Part:     "part1",
		Locale:   "us",
		Path:     unitID,
		Variant:  "u",
		Order:    uint64(order),
		XXH64:    textkey.ContentHash(source),
		Raw:      raw,
		Src:      &us,
		Dst:      &br,
	}
	return dto.TextRow{Index: order, Key: k.String(), Name: raw, Source: source, Target: target}
}

// multiRow monta uma row gtk1 do artefato multi (part1/u).
func multiRow(platform, raw string, order int, source, target string, f *multiFixture) dto.TextRow {
	return multiRowForUnit(platform, f.unitID, raw, order, source, target)
}

type multiArtifactUnit struct {
	unitID string
	rows   []dto.TextRow
}

// writeMultiCollection grava um artefato v4 com várias unidades (entradas)
// na pasta compartilhada do import multi e devolve o caminho.
func writeMultiCollection(t *testing.T, env *common.Env, units ...multiArtifactUnit) string {
	t.Helper()
	dir := core.MultiTranslatedTextRoot(env)
	if dir == "" {
		t.Fatal("raiz multi vazia")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "artifact.json")
	c := dto.Collection{}
	for _, u := range units {
		c[u.unitID] = dto.FileEntry{
			Metadata: dto.Metadata{
				Key: dto.WithVariantPrefix("part1/"+u.unitID, "u"),
				ID:  u.unitID,
			},
			Rows: u.rows,
		}
	}
	opts := TextArtifactOptions(env)
	opts.Platform = "multi"
	fm, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	if _, err := formatters.NewWriter(fm, c, path, opts).Write(); err != nil {
		t.Fatalf("gravando artefato: %v", err)
	}
	return path
}

// writeMultiArtifact grava o artefato na pasta compartilhada do import multi
// e devolve o caminho.
func writeMultiArtifact(t *testing.T, env *common.Env, f *multiFixture, rows ...dto.TextRow) string {
	t.Helper()
	return writeMultiCollection(t, env, multiArtifactUnit{unitID: f.unitID, rows: rows})
}

// readMultiUnitModsTexts lê os textos gravados no mods da plataforma (part1_u)
// para uma unidade específica.
func readMultiUnitModsTexts(t *testing.T, f *multiFixture, platform, unitID string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.root, "mods", platform, "part1_u", unitID+"_us.ztr"))
	if err != nil {
		return nil
	}
	zf, err := ztr.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	ks, err := core.TextCodec("part1")
	if err != nil {
		t.Fatal(err)
	}
	texts, err := ks.DecodeLines(zf.Lines)
	if err != nil {
		t.Fatal(err)
	}
	return texts
}

// readMultiModsTexts lê os textos gravados no mods da plataforma (part1_u).
func readMultiModsTexts(t *testing.T, f *multiFixture, platform string) []string {
	t.Helper()
	return readMultiUnitModsTexts(t, f, platform, f.unitID)
}

func TestImportMultiAppliesSelectedPlatformsAndCommon(t *testing.T) {
	env, f := setupMultiImport(t)
	writeMultiArtifact(t, env, f,
		multiRow("steam", "id1", 0, "Hello", "SteamA", f),
		multiRow("steam", "id2", 1, "World", "SteamB", f),
		multiRow("ps3", "id1", 0, "Hello", "Ps3A", f),
		multiRow("common", "id2", 1, "World", "Ola2", f),
		multiRow("x360", "id1", 0, "Hello", "X360A", f),
	)

	svc := NewTextService(nil)
	svc.SetEnvProvider(func() *common.Env { return env })

	preview, err := svc.PreviewImportMulti("", nil, nil)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.Format != "json" {
		t.Fatalf("formato = %q, quer json", preview.Format)
	}
	for _, p := range []string{"steam", "ps3", "x360"} {
		found := false
		for _, got := range preview.Platforms {
			if got == p {
				found = true
			}
		}
		if !found {
			t.Fatalf("plataforma %s ausente de %v", p, preview.Platforms)
		}
	}
	if len(preview.Versions) != 1 || preview.Versions[0] != "part1" {
		t.Fatalf("versões = %v, quer [part1]", preview.Versions)
	}
	// x360 sem pristine: o escopo da plataforma reporta erro, sem contaminar as outras.
	var hasX360Error bool
	for _, sc := range preview.Scopes {
		if sc.Platform == "x360" && sc.Error != "" {
			hasX360Error = true
		}
	}
	if !hasX360Error {
		t.Fatalf("esperado erro de escopo do x360 (sem pristine): %+v", preview.Scopes)
	}

	res, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
		Format: preview.Format, Platforms: preview.Platforms, Versions: preview.Versions,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if res.Changed == 0 {
		t.Fatalf("resultado sem mudanças: %+v", res)
	}
	gotSteam := readMultiModsTexts(t, f, "steam")
	if len(gotSteam) != 2 || gotSteam[0] != "SteamA" || gotSteam[1] != "SteamB" {
		t.Fatalf("steam = %v, quer [SteamA SteamB]", gotSteam)
	}
	gotPs3 := readMultiModsTexts(t, f, "ps3")
	if len(gotPs3) != 2 || gotPs3[0] != "Ps3A" || gotPs3[1] != "Ola2" {
		t.Fatalf("ps3 = %v, quer [Ps3A Ola2]", gotPs3)
	}
	if got := readMultiModsTexts(t, f, "x360"); len(got) != 0 {
		t.Fatalf("x360 não deveria gravar sem pristine, veio %v", got)
	}
}

// Unidade B só existe em steam+ps3, mas o artefato traz rows common dela.
// No x360 (que tem pristine válido, só sem a B) ela vira skip + aviso
// agregado com amostra de IDs; steam/ps3 aplicam e x360 não grava B.
func TestImportMultiCommonOnlyMissingUnitWithSourceSkipsPlatform(t *testing.T) {
	env, f := setupMultiImport(t)
	addMultiUnit(t, f, "x360", f.unitID, []string{"id1", "id2"}, []string{"Hello", "World"})
	unitB := "txtres/resident/book/only_steam_ps3"
	addMultiUnit(t, f, "steam", unitB, []string{"idB"}, []string{"OnlySteamPs3"})
	addMultiUnit(t, f, "ps3", unitB, []string{"idB"}, []string{"OnlySteamPs3"})

	writeMultiCollection(t, env,
		multiArtifactUnit{unitID: f.unitID, rows: []dto.TextRow{
			multiRowForUnit("common", f.unitID, "id1", 0, "Hello", "Ola"),
		}},
		multiArtifactUnit{unitID: unitB, rows: []dto.TextRow{
			multiRowForUnit("common", unitB, "idB", 0, "OnlySteamPs3", "SoSteamPs3"),
		}},
	)

	svc := NewTextService(nil)
	svc.SetEnvProvider(func() *common.Env { return env })
	preview, err := svc.PreviewImportMulti("json", nil, nil)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(preview.Errors) != 0 {
		t.Fatalf("preview não deveria ter erros: %v", preview.Errors)
	}
	var x360Scope dto.MultiImportScope
	found := false
	for _, sc := range preview.Scopes {
		if sc.Platform == "x360" && sc.Version == "part1" {
			x360Scope = sc
			found = true
		}
	}
	if !found {
		t.Fatalf("escopo x360/part1 ausente: %+v", preview.Scopes)
	}
	if x360Scope.Error != "" {
		t.Fatalf("x360 com pristine válido não pode falhar por common ausente: %+v", x360Scope)
	}
	if x360Scope.Skipped != 1 {
		t.Fatalf("x360 skipped = %d, quer 1: %+v", x360Scope.Skipped, x360Scope)
	}
	warnings := strings.Join(preview.Warnings, "\n")
	for _, want := range []string{
		"1 linha(s) common de 1 unidade(s)",
		"sem unidade no pristine de x360 ignorada(s) no import multi",
		unitB,
	} {
		if !strings.Contains(warnings, want) {
			t.Fatalf("aviso agregado sem %q: %v", want, preview.Warnings)
		}
	}

	res, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
		Format: "json", Platforms: preview.Platforms, Versions: preview.Versions,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("import não deveria ter erros: %v", res.Errors)
	}
	for _, platform := range []string{"steam", "ps3"} {
		if got := readMultiModsTexts(t, f, platform); len(got) != 2 || got[0] != "Ola" || got[1] != "World" {
			t.Fatalf("%s unidade A = %v, quer [Ola World]", platform, got)
		}
		if got := readMultiUnitModsTexts(t, f, platform, unitB); len(got) != 1 || got[0] != "SoSteamPs3" {
			t.Fatalf("%s unidade B = %v, quer [SoSteamPs3]", platform, got)
		}
	}
	if got := readMultiModsTexts(t, f, "x360"); len(got) != 2 || got[0] != "Ola" || got[1] != "World" {
		t.Fatalf("x360 unidade A = %v, quer [Ola World]", got)
	}
	if got := readMultiUnitModsTexts(t, f, "x360", unitB); len(got) != 0 {
		t.Fatalf("x360 não deveria gravar a unidade B ausente, veio %v", got)
	}
}

// Mesmo artefato common-only, mas x360 SEM fonte/pristine: o erro de
// resolução continua (não pode virar escopo verde só com aviso).
func TestImportMultiCommonOnlyMissingWithoutPristineStillErrors(t *testing.T) {
	env, f := setupMultiImport(t)
	writeMultiArtifact(t, env, f,
		multiRow("common", "id1", 0, "Hello", "Ola", f),
		multiRow("common", "id2", 1, "World", "Mundo", f),
	)
	svc := NewTextService(nil)
	svc.SetEnvProvider(func() *common.Env { return env })
	preview, err := svc.PreviewImportMulti("json", []string{"x360"}, []string{"part1"})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	var x360Scope dto.MultiImportScope
	found := false
	for _, sc := range preview.Scopes {
		if sc.Platform == "x360" && sc.Version == "part1" {
			x360Scope = sc
			found = true
		}
	}
	if !found {
		t.Fatalf("escopo x360/part1 ausente: %+v", preview.Scopes)
	}
	if x360Scope.Error == "" {
		t.Fatalf("x360 sem pristine deveria falhar: %+v", x360Scope)
	}
	if x360Scope.Skipped != 0 {
		t.Fatalf("x360 sem pristine não pode contar skip common: %+v", x360Scope)
	}
	if len(preview.Errors) == 0 {
		t.Fatalf("preview.Errors deveria listar o erro do x360")
	}
	if joined := strings.Join(preview.Warnings, "\n"); strings.Contains(joined, "ignorada(s) no import multi") {
		t.Fatalf("sem pristine não pode emitir aviso de skip common: %v", preview.Warnings)
	}
	res, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
		Format: "json", Platforms: []string{"x360"}, Versions: []string{"part1"},
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(res.Errors) == 0 {
		t.Fatalf("resultado deveria reportar o erro do x360 sem pristine")
	}
	if got := readMultiModsTexts(t, f, "x360"); len(got) != 0 {
		t.Fatalf("x360 sem pristine não deveria gravar nada, veio %v", got)
	}
}

// Row específica da plataforma ativa em unidade ausente continua erro mesmo
// com pristine válido do x360.
func TestImportMultiActiveMissingUnitWithSourceStillErrors(t *testing.T) {
	env, f := setupMultiImport(t)
	addMultiUnit(t, f, "x360", f.unitID, []string{"id1", "id2"}, []string{"Hello", "World"})
	missingUnit := "txtres/resident/book/active_missing"
	writeMultiCollection(t, env, multiArtifactUnit{
		unitID: missingUnit,
		rows: []dto.TextRow{
			multiRowForUnit("x360", missingUnit, "idX", 9, "Src", "Tgt"),
		},
	})
	svc := NewTextService(nil)
	svc.SetEnvProvider(func() *common.Env { return env })
	preview, err := svc.PreviewImportMulti("json", []string{"x360"}, []string{"part1"})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	var x360Scope dto.MultiImportScope
	found := false
	for _, sc := range preview.Scopes {
		if sc.Platform == "x360" && sc.Version == "part1" {
			x360Scope = sc
			found = true
		}
	}
	if !found || x360Scope.Error == "" {
		t.Fatalf("row específica ausente no x360 deveria falhar: %+v", preview.Scopes)
	}
	if len(preview.Errors) == 0 {
		t.Fatalf("preview.Errors deveria listar o erro do x360")
	}
	if joined := strings.Join(preview.Warnings, "\n"); strings.Contains(joined, "ignorada(s) no import multi") {
		t.Fatalf("row específica ausente não pode virar skip common: %v", preview.Warnings)
	}
	if got := readMultiUnitModsTexts(t, f, "x360", missingUnit); len(got) != 0 {
		t.Fatalf("unidade específica ausente não deveria gravar, veio %v", got)
	}
}

func TestImportMultiSelectionDisablesPlatform(t *testing.T) {
	env, f := setupMultiImport(t)
	writeMultiArtifact(t, env, f,
		multiRow("steam", "id1", 0, "Hello", "SteamA", f),
		multiRow("ps3", "id1", 0, "Hello", "Ps3A", f),
	)
	svc := NewTextService(nil)
	svc.SetEnvProvider(func() *common.Env { return env })

	_, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
		Format: "json", Platforms: []string{"ps3"}, Versions: []string{"part1"},
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if got := readMultiModsTexts(t, f, "steam"); len(got) != 0 {
		t.Fatalf("steam desmarcado não deveria gravar, veio %v", got)
	}
	gotPs3 := readMultiModsTexts(t, f, "ps3")
	if len(gotPs3) != 2 || gotPs3[0] != "Ps3A" || gotPs3[1] != "World" {
		t.Fatalf("ps3 = %v, quer [Ps3A World]", gotPs3)
	}
}

func TestImportMultiLegacyArtifactIgnored(t *testing.T) {
	env, f := setupMultiImport(t)
	// Artefato SEM chave gtk1 (legado): não entra no import multi.
	dir := core.MultiTranslatedTextRoot(env)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "legacy.json")
	legacy := `{
  "unit": {
    "metadata": {"key": "part1/` + f.unitID + `", "id": "` + f.unitID + `", "format_version": 3, "source_lang": "us", "target_lang": "br", "platform": "steam"},
    "rows": [{"key": "legacy-key", "name": "id1", "index": 0, "source": "Hello", "target": "Ola"}]
  }
}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatalf("gravar legado: %v", err)
	}

	svc := NewTextService(nil)
	svc.SetEnvProvider(func() *common.Env { return env })
	preview, err := svc.PreviewImportMulti("json", nil, nil)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(preview.Scopes) != 0 {
		t.Fatalf("legado não deveria gerar escopos: %+v", preview.Scopes)
	}
	joined := strings.Join(preview.Warnings, "\n")
	if !strings.Contains(joined, "gtk1") {
		t.Fatalf("esperado aviso de linhas sem gtk1: %v", preview.Warnings)
	}
}

func TestImportMultiCreatesFolderOnOpen(t *testing.T) {
	env, _ := setupMultiImport(t)
	root := core.MultiTranslatedTextRoot(env)
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("pasta não deveria existir antes do preview: %v", err)
	}
	svc := NewTextService(nil)
	svc.SetEnvProvider(func() *common.Env { return env })
	if _, err := svc.PreviewImportMulti("", nil, nil); err != nil {
		t.Fatalf("preview: %v", err)
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		t.Fatalf("preview deveria criar %s: %v", root, err)
	}
}

func TestImportMultiWritesActionLogFile(t *testing.T) {
	logDir := tempdir.TempDir(t)
	loggingService.ResetForTest(logDir)
	t.Cleanup(func() { loggingService.ResetForTest(logDir) })
	t.Setenv("VERBOSE_MODE", "0")

	env, f := setupMultiImport(t)
	writeMultiArtifact(t, env, f,
		multiRow("steam", "id1", 0, "Hello", "SteamA", f),
		multiRow("steam", "id2", 1, "World", "SteamB", f),
	)
	svc := NewTextService(nil)
	svc.SetEnvProvider(func() *common.Env { return env })
	if _, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
		Format: "json", Platforms: []string{"steam"}, Versions: []string{"part1"},
	}); err != nil {
		t.Fatalf("import: %v", err)
	}

	entries, err := os.ReadDir(logDir)
	if err != nil {
		t.Fatalf("ler logs: %v", err)
	}
	var actionLog string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "ffx-import-multi-") && strings.HasSuffix(name, ".log") {
			actionLog = filepath.Join(logDir, name)
		}
	}
	if actionLog == "" {
		t.Fatalf("log de ação import-multi não encontrado em %s", logDir)
	}
	raw, err := os.ReadFile(actionLog)
	if err != nil {
		t.Fatalf("ler %s: %v", actionLog, err)
	}
	body := string(raw)
	for _, want := range []string{`"action":"import-multi"`, `"event":"action.summary"`, `"applied":1`} {
		if !strings.Contains(body, want) {
			t.Fatalf("log sem %s: %s", want, body)
		}
	}
	if strings.Contains(body, `"event":"action.details"`) {
		t.Fatalf("modo normal não deveria gravar detalhes: %s", body)
	}
}
