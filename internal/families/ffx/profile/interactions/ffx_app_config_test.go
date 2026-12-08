package interactions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/testdata/ffx/tempdir"
)

func TestDefaultLocationsUseAppData(t *testing.T) {
	execDir := common.GetExecDir()
	locations := defaultLocations()

	wantGame := filepath.Join(execDir, common.DirData)
	wantMods := filepath.Join(wantGame, common.ModsFolderName)

	if locations["GameFilesLocation"] != wantGame {
		t.Fatalf("GameFilesLocation = %q, want %q", locations["GameFilesLocation"], wantGame)
	}
	if locations["ModsLocation"] != wantMods {
		t.Fatalf("ModsLocation = %q, want %q", locations["ModsLocation"], wantMods)
	}
	if locations["TranslateLocation"] != common.DefaultTranslatedDir(wantMods) {
		t.Fatalf("TranslateLocation = %q, want %q", locations["TranslateLocation"], common.DefaultTranslatedDir(wantMods))
	}
	if locations["ExportsLocation"] != common.DefaultExportsDir(wantMods) {
		t.Fatalf("ExportsLocation = %q, want %q", locations["ExportsLocation"], common.DefaultExportsDir(wantMods))
	}
}

// Config anterior ao layout atual (sem LayoutVersion): os três caminhos do
// mods voltam aos DEFAULTs; só o caminho do jogo é preservado.
func TestValidateConfigResetsLegacyLayout(t *testing.T) {
	tmp := tempdir.TempDir(t)
	gameDir := filepath.Join(tmp, "jogo")

	config := &AppConfig{
		filePath: filepath.Join(tmp, "config.json"),
		locations: map[string]string{
			"GameFilesLocation":      gameDir,
			"SteamGameFilesLocation": gameDir,
			"ModsLocation":           filepath.Join(tmp, "mods-custom"),
			"TranslateLocation":      filepath.Join(tmp, "traducao-custom"),
			"ExportsLocation":        filepath.Join(tmp, "exports-custom"),
		},
		gameVersion: common.GameVersionFFX,
	}

	if err := config.validateConfig(); err != nil {
		t.Fatalf("validateConfig() error = %v", err)
	}

	wantMods := filepath.Join(common.GetExecDir(), common.DirData, common.ModsFolderName)
	if got := config.GetLocation("ModsLocation"); got != wantMods {
		t.Fatalf("ModsLocation = %q, want default %q", got, wantMods)
	}
	if got, want := config.GetLocation("TranslateLocation"), common.DefaultTranslatedDir(wantMods); got != want {
		t.Fatalf("TranslateLocation = %q, want %q", got, want)
	}
	if got, want := config.GetLocation("ExportsLocation"), common.DefaultExportsDir(wantMods); got != want {
		t.Fatalf("ExportsLocation = %q, want %q", got, want)
	}
	if got := config.GetLocation("GameFilesLocation"); got != gameDir {
		t.Fatalf("GameFilesLocation = %q, want preserved %q", got, gameDir)
	}
	if config.layoutVersion != currentLayoutVersion {
		t.Fatalf("LayoutVersion = %d, want %d", config.layoutVersion, currentLayoutVersion)
	}
}

// Config no layout ATUAL preserva os caminhos customizados do usuário.
func TestValidateConfigKeepsCustomPathsOnCurrentLayout(t *testing.T) {
	tmp := tempdir.TempDir(t)
	customMods := filepath.Join(tmp, "mods")
	customTranslate := filepath.Join(tmp, "traducao")
	customExports := filepath.Join(tmp, "exports")

	config := &AppConfig{
		filePath: filepath.Join(tmp, "config.json"),
		locations: map[string]string{
			"GameFilesLocation": filepath.Join(tmp, "jogo"),
			"ModsLocation":      customMods,
			"TranslateLocation": customTranslate,
			"ExportsLocation":   customExports,
		},
		gameVersion:   common.GameVersionFFX,
		layoutVersion: currentLayoutVersion,
	}

	if err := config.validateConfig(); err != nil {
		t.Fatalf("validateConfig() error = %v", err)
	}
	if got := config.GetLocation("ModsLocation"); got != customMods {
		t.Fatalf("ModsLocation = %q, want custom %q", got, customMods)
	}
	if got := config.GetLocation("TranslateLocation"); got != customTranslate {
		t.Fatalf("TranslateLocation = %q, want custom %q", got, customTranslate)
	}
	if got := config.GetLocation("ExportsLocation"); got != customExports {
		t.Fatalf("ExportsLocation = %q, want custom %q", got, customExports)
	}
}

func TestUnmarshalDerivesPathsWhenMissing(t *testing.T) {
	tmp := tempdir.TempDir(t)
	gameDir := filepath.Join(tmp, "jogo")

	payload, err := json.Marshal(appConfigJSON{
		Locations: map[string]string{
			"GameFilesLocation": gameDir,
		},
		GameVersion:   common.GameVersionFFX,
		LayoutVersion: currentLayoutVersion,
	})
	if err != nil {
		t.Fatalf("marshal error = %v", err)
	}

	config := &AppConfig{}
	if err := json.Unmarshal(payload, config); err != nil {
		t.Fatalf("unmarshal error = %v", err)
	}

	wantMods := defaultModsDir()
	if got := config.GetLocation("ModsLocation"); got != wantMods {
		t.Fatalf("ModsLocation = %q, want derived %q", got, wantMods)
	}
	if got, want := config.GetLocation("TranslateLocation"), common.DefaultTranslatedDir(wantMods); got != want {
		t.Fatalf("TranslateLocation = %q, want derived %q", got, want)
	}
	if got, want := config.GetLocation("ExportsLocation"), common.DefaultExportsDir(wantMods); got != want {
		t.Fatalf("ExportsLocation = %q, want derived %q", got, want)
	}
}

func TestSetLocationPersistsImmediately(t *testing.T) {
	tmp := tempdir.TempDir(t)
	configPath := filepath.Join(tmp, "config.json")
	custom := filepath.Join(tmp, "traduzido-custom")

	config := &AppConfig{
		filePath:    configPath,
		locations:   defaultLocations(),
		gameVersion: common.GameVersionFFX,
	}

	config.SetLocation("TranslateLocation", custom)

	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("config.json not persisted: %v", err)
	}

	var persisted appConfigJSON
	if err := json.Unmarshal(raw, &persisted); err != nil {
		t.Fatalf("unmarshal persisted config error = %v", err)
	}
	if got := persisted.Locations["TranslateLocation"]; got != custom {
		t.Fatalf("persisted TranslateLocation = %q, want %q", got, custom)
	}
}

// O seletor de arquivo e o campo de configuração só aceitam os DOIS
// executáveis do jogo: sem curinga *.exe e sem qualquer .exe do disco. ""
// (limpar) continua válido e mantém a árvore VBF desligada.
func TestNormalizeGameExe_SoAceitaFFXeFFX2(t *testing.T) {
	cases := []struct {
		in     string
		want   string
		wantOK bool
	}{
		{"", "", true},
		{"   ", "", true},
		{`D:\Jogo\FFX.exe`, `D:\Jogo\FFX.exe`, true},
		{`D:\Jogo\ffx-2.exe`, `D:\Jogo\ffx-2.exe`, true},
		{`D:\Jogo\FFX-2.EXE`, `D:\Jogo\FFX-2.EXE`, true},
		{"FFX.exe", "FFX.exe", true},
		{`D:\Jogo\explorer.exe`, "", false},
		{`D:\Jogo\FFX2.exe`, "", false},
		{`D:\Jogo\FFX-2 (1).exe`, "", false},
		{`D:\Jogo\*.exe`, "", false},
		{`D:\Jogo\FFX.exe.bak`, "", false},
	}
	for _, c := range cases {
		got, ok := NormalizeGameExe(c.in)
		if ok != c.wantOK || got != c.want {
			t.Errorf("NormalizeGameExe(%q) = (%q, %v), want (%q, %v)",
				c.in, got, ok, c.want, c.wantOK)
		}
	}
}
