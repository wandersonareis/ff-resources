package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	loggingService "ffresources/internal/shared/logging"
	"ffresources/testdata/ffx/tempdir"
)

// TestMultiExportBenchmarkReal roda o export multi real (todas as versões ×
// todas as plataformas) usando os caminhos de um config.json do app e imprime
// o bloco "timings" gravado no log de ação (prepare/read/wait por plataforma e
// por versão). Opt-in: sem FFX_MULTI_BENCH_CONFIG o teste é pulado.
//
// Exemplo:
//
//	$env:FFX_MULTI_BENCH_CONFIG='F:\ff-resources\apps\ffx\bin\config\config.json'
//	go test ./internal/families/ffx/service -run TestMultiExportBenchmarkReal -v -count=1 -timeout 30m
func TestMultiExportBenchmarkReal(t *testing.T) {
	cfgPath := strings.TrimSpace(os.Getenv("FFX_MULTI_BENCH_CONFIG"))
	if cfgPath == "" {
		t.Skip("FFX_MULTI_BENCH_CONFIG não definido")
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Skipf("config de benchmark inacessível (%s): %v", cfgPath, err)
	}
	var parsed struct {
		Locations       map[string]string `json:"Locations"`
		GameVersion     string            `json:"GameVersion"`
		GameExeLocation string            `json:"GameExeLocation"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("ler config de benchmark: %v", err)
	}

	tmp := tempdir.TempDir(t)
	modsDir := filepath.Join(tmp, "mods")
	exportsDir := filepath.Join(tmp, "exports")
	for _, dir := range []string{modsDir, exportsDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	cfg := interactions.NewAppConfig()
	cfg.SetLocation("ModsLocation", modsDir)
	cfg.SetLocation("TranslateLocation", filepath.Join(modsDir, "translated"))
	cfg.SetLocation("ExportsLocation", exportsDir)
	if parsed.GameVersion != "" {
		if v, perr := common.ParseGameVersionStrict(parsed.GameVersion); perr == nil {
			cfg.SetGameVersion(v)
		}
	}
	if parsed.GameExeLocation != "" {
		cfg.SetGameExeLocation(parsed.GameExeLocation)
	}
	// Zera as plataformas antes de aplicar o config e reaplica os caminhos do
	// config de benchmark depois (o apply do Steam regrava o default local).
	for _, p := range common.ConfigurablePlatforms() {
		cfg.SetPlatformLocation(p, "")
	}
	interactions.NewInteractionServiceWithConfig(cfg)
	for _, p := range common.ConfigurablePlatforms() {
		cfg.SetPlatformLocation(p, parsed.Locations[common.PlatformLocationKey(p)])
	}

	logDir := tempdir.TempDir(t)
	loggingService.ResetForTest(logDir)
	t.Cleanup(func() { loggingService.ResetForTest(tempdir.TempDir(t)) })
	t.Setenv("VERBOSE_MODE", "0")

	res, err := NewMetadataService(nil).ExportMultiText(MultiExportRequest{
		Versions:  []string{"ffx", "eternalcalm", "ffx2", "lastmiss"},
		Platforms: []string{"steam", "ps3", "ps4", "nsw"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText (benchmark): %v", err)
	}

	entries, rerr := os.ReadDir(logDir)
	if rerr != nil {
		t.Fatal(rerr)
	}
	var actionLogPath string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "ffx-export-multi-") && strings.HasSuffix(name, ".log") {
			actionLogPath = filepath.Join(logDir, name)
		}
	}
	if actionLogPath == "" {
		t.Fatal("log de ação export-multi não encontrado")
	}
	logRaw, lerr := os.ReadFile(actionLogPath)
	if lerr != nil {
		t.Fatal(lerr)
	}
	firstLine, _, _ := strings.Cut(string(logRaw), "\n")
	var summary struct {
		Files    int             `json:"files"`
		Rows     int             `json:"rows"`
		Common   int             `json:"common"`
		Specific int             `json:"specific"`
		Timings  json.RawMessage `json:"timings"`
	}
	if uerr := json.Unmarshal([]byte(firstLine), &summary); uerr != nil {
		t.Fatalf("interpretar log de ação: %v", uerr)
	}
	if len(summary.Timings) == 0 || string(summary.Timings) == "null" {
		t.Fatalf("log de ação sem bloco timings: %s", firstLine)
	}
	var pretty []byte
	if p, perr := prettyJSON(summary.Timings); perr == nil {
		pretty = p
	} else {
		pretty = summary.Timings
	}
	t.Logf("BENCH result: files=%d rows=%d common=%d specific=%d scopes=%d",
		len(res.Files), res.Rows, res.Common, res.Specific, len(res.Scopes))
	t.Logf("BENCH timings:\n%s", pretty)
}

func prettyJSON(raw []byte) ([]byte, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return json.MarshalIndent(v, "", "  ")
}
