package interactions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

// newTestConfig monta um AppConfig com os caminhos por plataforma e um
// arquivo de config temporário.
func newTestConfig(t *testing.T) *AppConfig {
	t.Helper()
	return &AppConfig{
		filePath: filepath.Join(t.TempDir(), "config.json"),
		locations: map[string]string{
			"GameFilesLocation":      `C:\steam\data`,
			"SteamGameFilesLocation": `C:\steam\data`,
			"PS3GameFilesLocation":   `D:\ps3\USRDIR`,
			"PS4GameFilesLocation":   ``,
			"TranslateLocation":      `C:\steam\data\mods\translated`,
		},
		platform:    common.PlatformPS3,
		gameVersion: common.GameVersionFFX,
		enableMods:  true,
		theme:       "dark",
	}
}

func TestPlatformLocationsSwitch(t *testing.T) {
	cfg := newTestConfig(t)

	if got := cfg.GetLocation("GameFilesLocation"); got != `D:\ps3\USRDIR` {
		t.Fatalf("ativo PS3 = %q", got)
	}
	cfg.SetPlatform(common.PlatformSteam)
	if got := cfg.GetLocation("GameFilesLocation"); got != `C:\steam\data` {
		t.Fatalf("ativo Steam = %q", got)
	}
	cfg.SetPlatform(common.PlatformPS3)
	if got := cfg.GetLocation("GameFilesLocation"); got != `D:\ps3\USRDIR` {
		t.Fatalf("ativo PS3 após voltar = %q", got)
	}
}

func TestSetGameLocationWritesActivePlatform(t *testing.T) {
	cfg := newTestConfig(t)
	cfg.SetLocation("GameFilesLocation", `D:\ps3\novo`)
	if got := cfg.GetPlatformLocation(common.PlatformPS3); got != `D:\ps3\novo` {
		t.Fatalf("PS3 = %q", got)
	}
	if got := cfg.GetPlatformLocation(common.PlatformSteam); got != `C:\steam\data` {
		t.Fatalf("Steam foi alterado: %q", got)
	}
}

func TestConfigPersistsPlatformAndPaths(t *testing.T) {
	cfg := newTestConfig(t)
	cfg.SetPlatform(common.PlatformPS3)
	raw, err := os.ReadFile(cfg.filePath)
	if err != nil {
		t.Fatal(err)
	}
	var aux appConfigJSON
	if err := json.Unmarshal(raw, &aux); err != nil {
		t.Fatal(err)
	}
	if aux.Platform != "ps3" || aux.Locations["PS3GameFilesLocation"] != `D:\ps3\USRDIR` {
		t.Fatalf("config persistido: platform=%q ps3=%q", aux.Platform, aux.Locations["PS3GameFilesLocation"])
	}

	// Reload (UnmarshalJSON mescla sobre defaults) mantém a plataforma e o
	// caminho da plataforma.
	loaded := &AppConfig{filePath: cfg.filePath}
	if err := loaded.FromJson(); err != nil {
		t.Fatal(err)
	}
	if loaded.GetPlatform() != common.PlatformPS3 {
		t.Fatalf("plataforma recarregada = %v", loaded.GetPlatform())
	}
	if got := loaded.GetLocation("GameFilesLocation"); got != `D:\ps3\USRDIR` {
		t.Fatalf("caminho recarregado = %q", got)
	}
}

func TestUnmarshalMigratesLegacyGameFilesToPlatform(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "PS3_GAME", "USRDIR")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "FFX_Data.psarc"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &AppConfig{filePath: filepath.Join(root, "config.json")}
	raw := []byte(`{"Locations":{"GameFilesLocation":` + quoted(legacy) + `},"GameVersion":"ffx","EnableMods":true}`)
	if err := json.Unmarshal(raw, cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.GetPlatform() != common.PlatformPS3 {
		t.Fatalf("plataforma detectada = %v", cfg.GetPlatform())
	}
	if got := cfg.GetPlatformLocation(common.PlatformPS3); got != legacy {
		t.Fatalf("legado não migrou para PS3: %q", got)
	}
}

func quoted(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
