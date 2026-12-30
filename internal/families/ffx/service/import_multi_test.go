package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	jsonfmt "ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	loggingService "ffresources/internal/shared/logging"
	"ffresources/testdata/ffx/tempdir"
)

// setupFFXMultiImport escreve eventos sintéticos (us) nos roots de steam e
// ps3 para FFX e FFX2, e devolve o env base (com ModsRoot/PlatformLocations) e
// as Metadata.Key canônicas de cada versão.
func setupFFXMultiImport(t *testing.T) (base *common.Env, modsRoot string, metaKeyFFX, metaKeyFFX2 string) {
	t.Helper()
	rootSteam := tempdir.TempDir(t)
	rootPs3 := tempdir.TempDir(t)
	modsRoot = tempdir.TempDir(t)
	id := "zev001"

	writePlatform := func(root string, platform common.Platform, version common.GameVersion, texts []string) string {
		envP := common.NewEnv(common.EnvConfig{
			Root: root, Platform: platform, Version: version, ModsEnabled: true,
		})
		if err := ensureVersionReady(envP, version); err != nil {
			t.Fatalf("prepare %s/%s: %v", platform, version, err)
		}
		event.ClearEvents(envP, version)
		clearDedupViewCache(envP)
		seedEventsSynthetic(envP, version, id, texts)
		writeEventBinary(t, envP, version, false, id, texts)
		coll, err := NewMetadataServiceForEnv(envP, nil).GetCollection(KindEvents, version, []string{id}, nil)
		if err != nil {
			t.Fatalf("collection %s/%s: %v", platform, version, err)
		}
		entry, ok := coll[id]
		if !ok {
			t.Fatalf("entrada %s ausente %s/%s", id, platform, version)
		}
		return entry.Metadata.Key
	}

	metaKeyFFX = writePlatform(rootSteam, common.PlatformSteam, common.GameVersionFFX, []string{"One", "Two"})
	_ = writePlatform(rootPs3, common.PlatformPS3, common.GameVersionFFX, []string{"One", "Two"})
	metaKeyFFX2 = writePlatform(rootSteam, common.PlatformSteam, common.GameVersionFFX2, []string{"Alpha", "Bravo"})
	_ = writePlatform(rootPs3, common.PlatformPS3, common.GameVersionFFX2, []string{"Alpha", "Bravo"})

	base = common.NewEnv(common.EnvConfig{
		Root:        rootSteam,
		Platform:    common.PlatformSteam,
		Version:     common.GameVersionFFX2,
		ModsEnabled: true,
		ModsRoot:    modsRoot,
		PlatformLocations: map[string]string{
			common.PlatformSteam.String(): rootSteam,
			common.PlatformPS3.String():   rootPs3,
		},
	})
	t.Cleanup(base.Close)
	return base, modsRoot, metaKeyFFX, metaKeyFFX2
}

func writeFFXMultiArtifact(t *testing.T, env *common.Env, metaKeyFFX, metaKeyFFX2 string) string {
	t.Helper()
	dir := MultiTranslatedTextRoot(env)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	id := "zev001"
	c := dto.Collection{
		"ffx_entry": {
			Metadata: dto.Metadata{Key: metaKeyFFX, ID: id},
			Rows: []dto.TextRow{
				platformRow(common.GameVersionFFX, metaKeyFFX, 0, "", "steam", "us", "One", "Steam1"),
				platformRow(common.GameVersionFFX, metaKeyFFX, 1, "", "steam", "us", "Two", "Steam2"),
				platformRow(common.GameVersionFFX, metaKeyFFX, 0, "", "ps3", "us", "One", "Ps3_1"),
				platformRow(common.GameVersionFFX, metaKeyFFX, 1, "", "ps3", "us", "Two", "Ps3_2"),
			},
		},
		"ffx2_entry": {
			Metadata: dto.Metadata{Key: metaKeyFFX2, ID: id},
			Rows: []dto.TextRow{
				platformRow(common.GameVersionFFX2, metaKeyFFX2, 0, "", "steam", "us", "Alpha", "SteamA"),
				platformRow(common.GameVersionFFX2, metaKeyFFX2, 1, "", "steam", "us", "Bravo", "SteamB"),
				platformRow(common.GameVersionFFX2, metaKeyFFX2, 0, "", "ps3", "us", "Alpha", "Ps3A"),
				platformRow(common.GameVersionFFX2, metaKeyFFX2, 1, "", "common", "us", "Bravo", "OlaB"),
			},
		},
	}
	opts := testTextArtifactOptions(common.GameVersionFFX2)
	opts.Platform = "multi"
	raw, err := jsonfmt.JSONFormatter{}.MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	path := filepath.Join(dir, "multi.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func eventTextsFor(t *testing.T, root, modsRoot string, platform common.Platform, version common.GameVersion, id string) []string {
	t.Helper()
	env := common.NewEnv(common.EnvConfig{
		Root: root, Platform: platform, Version: version, ModsEnabled: true, ModsRoot: modsRoot,
	})
	t.Cleanup(env.Close)
	coll, err := NewMetadataServiceForEnv(env, nil).GetCollection(KindEvents, version, []string{id}, nil)
	if err != nil {
		t.Fatalf("collection %s/%s: %v", platform, version, err)
	}
	entry, ok := coll[id]
	if !ok {
		return nil
	}
	out := make([]string, 0, len(entry.Rows))
	for _, r := range entry.Rows {
		out = append(out, r.Text[common.DefaultLocalization])
	}
	return out
}

func TestImportMultiFFXAppliesSelectedVersionAndPlatform(t *testing.T) {
	base, modsRoot, metaKeyFFX, metaKeyFFX2 := setupFFXMultiImport(t)
	writeFFXMultiArtifact(t, base, metaKeyFFX, metaKeyFFX2)

	svc := NewMetadataServiceForEnv(base, nil)
	preview, err := svc.PreviewImportMulti("", nil, nil)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.Format != "json" {
		t.Fatalf("formato = %q, quer json", preview.Format)
	}
	hasSteam, hasPs3 := false, false
	for _, p := range preview.Platforms {
		if p == "steam" {
			hasSteam = true
		}
		if p == "ps3" {
			hasPs3 = true
		}
	}
	if !hasSteam || !hasPs3 {
		t.Fatalf("plataformas = %v, quer steam e ps3", preview.Platforms)
	}
	hasFFX, hasFFX2 := false, false
	for _, v := range preview.Versions {
		if v == "ffx" {
			hasFFX = true
		}
		if v == "ffx2" {
			hasFFX2 = true
		}
	}
	if !hasFFX || !hasFFX2 {
		t.Fatalf("versões = %v, quer ffx e ffx2", preview.Versions)
	}

	// Seleção: só FFX2 e só ps3.
	if _, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
		Format: preview.Format, Platforms: []string{"ps3"}, Versions: []string{"ffx2"},
	}); err != nil {
		t.Fatalf("import: %v", err)
	}
	rootPs3 := base.PlatformLocation(common.PlatformPS3)
	rootSteam := base.PlatformLocation(common.PlatformSteam)

	gotPs3 := eventTextsFor(t, rootPs3, modsRoot, common.PlatformPS3, common.GameVersionFFX2, "zev001")
	if len(gotPs3) != 2 || gotPs3[0] != "Ps3A" || gotPs3[1] != "OlaB" {
		t.Fatalf("ps3 ffx2 = %v, quer [Ps3A OlaB]", gotPs3)
	}
	gotSteam := eventTextsFor(t, rootSteam, modsRoot, common.PlatformSteam, common.GameVersionFFX2, "zev001")
	if len(gotSteam) != 2 || gotSteam[0] != "Alpha" || gotSteam[1] != "Bravo" {
		t.Fatalf("steam ffx2 desmarcado não deveria mudar: %v", gotSteam)
	}
	gotPs3FFX := eventTextsFor(t, rootPs3, modsRoot, common.PlatformPS3, common.GameVersionFFX, "zev001")
	if len(gotPs3FFX) != 2 || gotPs3FFX[0] != "One" || gotPs3FFX[1] != "Two" {
		t.Fatalf("ffx desmarcado não deveria mudar: %v", gotPs3FFX)
	}
}

func TestImportMultiFFXCreatesFolderOnOpen(t *testing.T) {
	modsRoot := tempdir.TempDir(t)
	base := common.NewEnv(common.EnvConfig{
		Root: modsRoot, Platform: common.PlatformSteam, Version: common.GameVersionFFX2,
		ModsEnabled: true, ModsRoot: modsRoot,
	})
	t.Cleanup(base.Close)
	root := MultiTranslatedTextRoot(base)
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("pasta não deveria existir antes do preview: %v", err)
	}
	svc := NewMetadataServiceForEnv(base, nil)
	if _, err := svc.PreviewImportMulti("", nil, nil); err != nil {
		t.Fatalf("preview: %v", err)
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		t.Fatalf("preview deveria criar %s: %v", root, err)
	}
}

// O export multi deduplicado parte o mesmo arquivo em entradas por plataforma
// (common/steam/ps3...) com o MESMO Metadata.ID; o filtro de versão do import
// multi precisa somar as rows dessas entradas irmãs (não sobrescrever).
func TestImportMultiFFXSplitsPlatformEntriesMerged(t *testing.T) {
	base, modsRoot, _, metaKeyFFX2 := setupFFXMultiImport(t)
	dir := MultiTranslatedTextRoot(base)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	id := "zev001"
	meta := dto.Metadata{Key: metaKeyFFX2, ID: id}
	c := dto.Collection{
		"common|ffx2|entry": {
			Metadata: meta,
			Rows: []dto.TextRow{
				platformRow(common.GameVersionFFX2, metaKeyFFX2, 1, "", "common", "us", "Bravo", "OlaB"),
			},
		},
		"steam|ffx2|entry": {
			Metadata: meta,
			Rows: []dto.TextRow{
				platformRow(common.GameVersionFFX2, metaKeyFFX2, 0, "", "steam", "us", "Alpha", "SteamA"),
			},
		},
		"ps3|ffx2|entry": {
			Metadata: meta,
			Rows: []dto.TextRow{
				platformRow(common.GameVersionFFX2, metaKeyFFX2, 0, "", "ps3", "us", "Alpha", "Ps3A"),
			},
		},
	}
	opts := testTextArtifactOptions(common.GameVersionFFX2)
	opts.Platform = "multi"
	raw, err := jsonfmt.JSONFormatter{}.MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "multi.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewMetadataServiceForEnv(base, nil)
	if _, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
		Format: "json", Platforms: []string{"steam", "ps3"}, Versions: []string{"ffx2"},
	}); err != nil {
		t.Fatalf("import: %v", err)
	}
	rootSteam := base.PlatformLocation(common.PlatformSteam)
	rootPs3 := base.PlatformLocation(common.PlatformPS3)
	gotSteam := eventTextsFor(t, rootSteam, modsRoot, common.PlatformSteam, common.GameVersionFFX2, id)
	if len(gotSteam) != 2 || gotSteam[0] != "SteamA" || gotSteam[1] != "OlaB" {
		t.Fatalf("steam ffx2 = %v, quer [SteamA OlaB]", gotSteam)
	}
	gotPs3 := eventTextsFor(t, rootPs3, modsRoot, common.PlatformPS3, common.GameVersionFFX2, id)
	if len(gotPs3) != 2 || gotPs3[0] != "Ps3A" || gotPs3[1] != "OlaB" {
		t.Fatalf("ps3 ffx2 = %v, quer [Ps3A OlaB]", gotPs3)
	}
}

func TestImportMultiFFXWritesActionLogFile(t *testing.T) {
	logDir := tempdir.TempDir(t)
	loggingService.ResetForTest(logDir)
	t.Cleanup(func() { loggingService.ResetForTest(logDir) })
	t.Setenv("VERBOSE_MODE", "0")

	base, _, metaKeyFFX, metaKeyFFX2 := setupFFXMultiImport(t)
	writeFFXMultiArtifact(t, base, metaKeyFFX, metaKeyFFX2)
	svc := NewMetadataServiceForEnv(base, nil)
	if _, err := svc.ImportMultiTranslated(dto.MultiImportSelection{
		Format: "json", Platforms: []string{"steam"}, Versions: []string{"ffx"},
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
	for _, want := range []string{`"action":"import-multi"`, `"event":"action.summary"`, `"format":"json"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("log sem %s: %s", want, body)
		}
	}
	if strings.Contains(body, `"event":"action.details"`) {
		t.Fatalf("modo normal não deveria gravar detalhes: %s", body)
	}
}
