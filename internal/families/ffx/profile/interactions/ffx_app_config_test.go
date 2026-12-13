package interactions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/testdata/ffx/tempdir"
)

// TestMigrateNSWModsLayoutMovesTreesUnderTitleRomfs: as árvores salvas
// direto em <mods>/nsw vão para <mods>/nsw/<TITLE_ID>/romfs (título da
// origem configurada); destino existente não é mesclado e o resto do
// mods (exports/translated/images) fica intocado.
func TestMigrateNSWModsLayoutMovesTreesUnderTitleRomfs(t *testing.T) {
	execDir := t.TempDir()
	modsRoot := filepath.Join(execDir, "data", "mods")
	nswDir := filepath.Join(modsRoot, "nsw")

	seed := func(rel, body string) string {
		p := filepath.Join(nswDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	seed("ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", "texto")
	seed("ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin", "lockit")
	seed("ffx-2_data/x.bin", "ffx2")
	// Artefatos do app em mods/nsw (não são árvore de jogo): ficam.
	seed("exports/artefato.json", "{}")

	// Destino de ffx_data já existe: não mescla, o antigo fica.
	dstBase := filepath.Join(nswDir, "0100ABCDEF012345", "romfs")
	existing := filepath.Join(dstBase, "ffx_data", "ja", "existe.bin")
	if err := os.MkdirAll(filepath.Dir(existing), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(existing, []byte("novo"), 0o644); err != nil {
		t.Fatal(err)
	}

	locations := map[string]string{"ModsLocation": modsRoot}
	// O título sai da origem configurada (pasta do dump com título/romfs).
	migrateNSWModsLayout(locations, execDir, filepath.Join("dump", "0100ABCDEF012345", "romfs"))

	moved := filepath.Join(dstBase, "ffx_ps2", "ffx", "master", "new_uspc", "menu", "macrodic.dcp")
	if _, err := os.Stat(moved); err != nil {
		t.Fatalf("binário migrado não está em %q: %v", moved, err)
	}
	if _, err := os.Stat(filepath.Join(nswDir, "ffx_ps2")); !os.IsNotExist(err) {
		t.Fatalf("árvore antiga ffx_ps2 deveria ter sido movida (stat err = %v)", err)
	}
	if _, err := os.Stat(filepath.Join(nswDir, "ffx-2_data")); !os.IsNotExist(err) {
		t.Fatalf("árvore antiga ffx-2_data deveria ter sido movida (stat err = %v)", err)
	}
	// ffx_data com destino existente: o antigo NÃO foi movido/mesclado.
	if _, err := os.Stat(existing); err != nil {
		t.Fatalf("destino pré-existente sumiu: %v", err)
	}
	if _, err := os.Stat(filepath.Join(nswDir, "ffx_data", "gamedata", "ps3data", "lockit", "ffx_loc_kit_ps3_us.bin")); err != nil {
		t.Fatalf("ffx_data antigo deveria ficar (sem mescla): %v", err)
	}
	// exports/ sob mods/nsw não é árvore de jogo: intocado.
	if _, err := os.Stat(filepath.Join(nswDir, "exports", "artefato.json")); err != nil {
		t.Fatalf("artefato em exports/ deveria ficar: %v", err)
	}
}

// Migração 5: artefatos de <exports>/<plat>/… vão para a pasta única
// <exports>/, com _<plat> no nome (macrodic/ continua subpasta); colisão
// não sobrescreve e a pasta da plataforma vazia é removida.
func TestMigrateExportsLayoutFlattensPlatformDirs(t *testing.T) {
	execDir := t.TempDir()
	modsRoot := filepath.Join(execDir, "data", "mods")
	exportsRoot := filepath.Join(modsRoot, "exports")

	seed := func(rel, body string) string {
		p := filepath.Join(exportsRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	seed("ps3/events_all_localizations_US_BR_ffx.json", "ps3")
	seed("ps3/macrodic/macro_dictionary_all_localizations_US_BR_ffx.json", "macro")
	seed("steam/objects_all_localizations_US_BR_ffx.json", "steam")
	// Colisão com o destino do artefato ps3: o antigo fica, destino intacto.
	seed("events_all_localizations_US_BR_ffx_ps3.json", "já-existe")

	locations := map[string]string{"ModsLocation": modsRoot, "ExportsLocation": exportsRoot}
	migrateExportsLayout(locations, execDir)

	if got, err := os.ReadFile(filepath.Join(exportsRoot, "events_all_localizations_US_BR_ffx_ps3.json")); err != nil || string(got) != "já-existe" {
		t.Fatalf("colisão sobrescreveu: %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(exportsRoot, "ps3", "events_all_localizations_US_BR_ffx.json")); err != nil {
		t.Fatalf("arquivo em colisão deveria ficar na pasta antiga: %v", err)
	}
	macroDst := filepath.Join(exportsRoot, "macrodic", "macro_dictionary_all_localizations_US_BR_ffx_ps3.json")
	if _, err := os.Stat(macroDst); err != nil {
		t.Fatalf("macro migrado não está em %q: %v", macroDst, err)
	}
	objDst := filepath.Join(exportsRoot, "objects_all_localizations_US_BR_ffx_steam.json")
	if _, err := os.Stat(objDst); err != nil {
		t.Fatalf("objects migrado não está em %q: %v", objDst, err)
	}
	if _, err := os.Stat(filepath.Join(exportsRoot, "steam")); !os.IsNotExist(err) {
		t.Fatalf("pasta steam vazia deveria ter sido removida (stat err = %v)", err)
	}
	// Segunda execução é no-op mesmo com a colisão pendente.
	migrateExportsLayout(locations, execDir)
	if _, err := os.Stat(filepath.Join(exportsRoot, "ps3", "events_all_localizations_US_BR_ffx.json")); err != nil {
		t.Fatalf("segunda execução mexeu no arquivo em colisão: %v", err)
	}
}

// Sem subpastas de plataforma em exports/ a migração 5 é no-op.
func TestMigrateExportsLayoutNoopWithoutPlatformDirs(t *testing.T) {
	execDir := t.TempDir()
	modsRoot := filepath.Join(execDir, "data", "mods")
	exportsRoot := filepath.Join(modsRoot, "exports")
	if err := os.MkdirAll(filepath.Join(exportsRoot, "macrodic"), 0o755); err != nil {
		t.Fatal(err)
	}
	migrateExportsLayout(map[string]string{"ModsLocation": modsRoot}, execDir)
	if _, err := os.Stat(filepath.Join(exportsRoot, "macrodic")); err != nil {
		t.Fatalf("macrodic deveria continuar: %v", err)
	}
}

// Sem árvore de jogo em <mods>/nsw a migração 4 é no-op (não cria nada).
func TestMigrateNSWModsLayoutNoopWithoutTrees(t *testing.T) {
	execDir := t.TempDir()
	modsRoot := filepath.Join(execDir, "data", "mods")
	if err := os.MkdirAll(filepath.Join(modsRoot, "nsw"), 0o755); err != nil {
		t.Fatal(err)
	}
	migrateNSWModsLayout(map[string]string{"ModsLocation": modsRoot}, execDir, "")
	if _, err := os.Stat(filepath.Join(modsRoot, "nsw", common.NSWTitleID)); !os.IsNotExist(err) {
		t.Fatalf("nada deveria ser criado sem árvores (stat err = %v)", err)
	}
}

// O prefixo "<TITLE_ID>/romfs" do overlay do NSW acompanha a config:
// trocar a pasta do dump (SetGameExeLocation) ou a plataforma
// (SetPlatform) reaplica o segmento resolvido da origem.
func TestNSWTitleSegmentFollowsConfig(t *testing.T) {
	defer common.SetNSWTitleSegmentFromPath("") // volta ao fallback constante

	romfs := filepath.Join(t.TempDir(), "0100ABCDEF012345", "romfs")
	if err := os.MkdirAll(filepath.Join(romfs, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(romfs, "data", "FFX_Data.vbf"), []byte("SRYK"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &AppConfig{
		filePath:    filepath.Join(t.TempDir(), "config.json"),
		locations:   map[string]string{},
		gameVersion: common.GameVersionFFX,
		platform:    common.PlatformNSW,
	}
	c.SetGameExeLocation(romfs)
	if got, want := common.NSWTitleSegment(), "0100ABCDEF012345/romfs"; got != want {
		t.Fatalf("após SetGameExeLocation: segmento = %q (esperado %q)", got, want)
	}

	// Apontar romfs/data mantém o título da ancestralidade.
	c.SetGameExeLocation(filepath.Join(romfs, "data"))
	if got, want := common.NSWTitleSegment(), "0100ABCDEF012345/romfs"; got != want {
		t.Fatalf("após apontar romfs/data: segmento = %q (esperado %q)", got, want)
	}

	// Origem sem título em nenhum segmento: volta à constante.
	loose := filepath.Join(t.TempDir(), "extraido")
	if err := os.MkdirAll(loose, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(loose, "FFX_Data.vbf"), []byte("SRYK"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.SetGameExeLocation(loose)
	if got, want := common.NSWTitleSegment(), common.NSWTitleID+"/romfs"; got != want {
		t.Fatalf("após apontar pasta solta: segmento = %q (esperado %q)", got, want)
	}

	// Entrar no NSW com a origem já guardada resolve o segmento também.
	c.gameExeLoc = romfs
	c.SetPlatform(common.PlatformNSW)
	if got, want := common.NSWTitleSegment(), "0100ABCDEF012345/romfs"; got != want {
		t.Fatalf("após SetPlatform(nsw): segmento = %q (esperado %q)", got, want)
	}
}

// TestMigrateDataLayoutMovesSteamTree: a árvore compartilhada antiga vai
// para data/steam, os caminhos que apontavam para a raiz antiga são
// reapontados e os workspaces ps3/ps4 nascem; caminhos externos são
// preservados.
func TestMigrateDataLayoutMovesSteamTree(t *testing.T) {
	execDir := t.TempDir()
	oldData := filepath.Join(execDir, common.DirData)
	src := filepath.Join(oldData, "ffx_ps2", "ffx", "master", "new_uspc", "a.bin")
	if err := os.MkdirAll(filepath.Dir(src), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("A"), 0o644); err != nil {
		t.Fatal(err)
	}

	locations := map[string]string{
		"GameFilesLocation":      oldData,
		"SteamGameFilesLocation": oldData,
		"PS3GameFilesLocation":   oldData,
		"PS4GameFilesLocation":   oldData,
	}
	migrateDataLayout(locations, execDir)

	wantSteam := filepath.Join(execDir, common.DirData, common.PlatformSteam.String())
	if locations["SteamGameFilesLocation"] != wantSteam || locations["GameFilesLocation"] != wantSteam {
		t.Fatalf("Steam/GameFiles = %q/%q, esperado %q",
			locations["SteamGameFilesLocation"], locations["GameFilesLocation"], wantSteam)
	}
	moved := filepath.Join(wantSteam, "ffx_ps2", "ffx", "master", "new_uspc", "a.bin")
	if _, err := os.Stat(moved); err != nil {
		t.Fatalf("árvore não foi movida para %s: %v", moved, err)
	}
	for _, name := range []string{"ps3", "ps4"} {
		if _, err := os.Stat(filepath.Join(execDir, common.DirData, name)); !os.IsNotExist(err) {
			t.Fatalf("workspace %s não deveria ser criado automaticamente", name)
		}
	}
}

// TestMigrateDataLayoutKeepsExternalPaths: um caminho externo (dump do PS3,
// instalação do Steam) nunca é reapontado/movido.
func TestMigrateDataLayoutKeepsExternalPaths(t *testing.T) {
	execDir := t.TempDir()
	external := filepath.Join(t.TempDir(), "dump")
	locations := map[string]string{
		"GameFilesLocation":      external,
		"SteamGameFilesLocation": external,
		"PS3GameFilesLocation":   external,
		"PS4GameFilesLocation":   external,
	}
	migrateDataLayout(locations, execDir)
	for key, got := range locations {
		if got != external {
			t.Fatalf("%s = %q, esperado externo %q", key, got, external)
		}
	}
}

func TestDefaultLocationsUseAppData(t *testing.T) {
	execDir := common.GetExecDir()
	locations := defaultLocations()

	wantGame := filepath.Join(execDir, common.DirData, common.PlatformSteam.String())
	wantMods := filepath.Join(execDir, common.DirData, common.ModsFolderName)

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
			"PS3GameFilesLocation":   gameDir,
			"ModsLocation":           filepath.Join(tmp, "mods-custom"),
			"TranslateLocation":      filepath.Join(tmp, "traducao-custom"),
			"ExportsLocation":        filepath.Join(tmp, "exports-custom"),
		},
		gameVersion: common.GameVersionFFX,
		platform:    common.PlatformPS3,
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

func TestUnmarshalMigratesLegacyGameLocationToPlatformKey(t *testing.T) {
	payload := []byte(`{"Locations":{"GameFilesLocation":"C:\\custom"},"Platform":"ps3","LayoutVersion":2}`)
	cfg := &AppConfig{}
	if err := json.Unmarshal(payload, cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got := cfg.GetPlatformLocation(common.PlatformPS3); got != `C:\custom` {
		t.Fatalf("PS3GameFilesLocation = %q, esperado o legado C:\\custom", got)
	}
	if got := cfg.GetPlatformLocation(common.PlatformSteam); got == `C:\custom` {
		t.Fatalf("caminho do PS3 vazou para o Steam: %q", got)
	}
}

func TestUnmarshalMigratesLegacyGameLocationToSteam(t *testing.T) {
	payload := []byte(`{"Locations":{"GameFilesLocation":"C:\\steam"},"Platform":"steam","LayoutVersion":2}`)
	cfg := &AppConfig{}
	if err := json.Unmarshal(payload, cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got := cfg.GetPlatformLocation(common.PlatformSteam); got != `C:\steam` {
		t.Fatalf("SteamGameFilesLocation = %q, esperado o legado C:\\steam", got)
	}
}

func TestSetPlatformUsesTargetPath(t *testing.T) {
	cfg := &AppConfig{
		filePath: filepath.Join(t.TempDir(), "config.json"),
		locations: map[string]string{
			"GameFilesLocation":      `C:\steam\data`,
			"SteamGameFilesLocation": `C:\steam\data`,
			"PS3GameFilesLocation":   `D:\ps3\USRDIR`,
		},
		platform: common.PlatformSteam,
	}
	cfg.SetPlatform(common.PlatformPS3)
	if got := cfg.GetLocation("GameFilesLocation"); got != `D:\ps3\USRDIR` {
		t.Fatalf("PS3 GameFilesLocation = %q, esperado o dump do PS3", got)
	}
	cfg.SetPlatform(common.PlatformSteam)
	if got := cfg.GetLocation("GameFilesLocation"); got != `C:\steam\data` {
		t.Fatalf("Steam GameFilesLocation = %q, esperado o caminho Steam", got)
	}
}

func TestSetPlatformEmptyPS3ClearsActivePath(t *testing.T) {
	cfg := &AppConfig{
		filePath: filepath.Join(t.TempDir(), "config.json"),
		locations: map[string]string{
			"GameFilesLocation":      `C:\steam\data`,
			"SteamGameFilesLocation": `C:\steam\data`,
			"PS3GameFilesLocation":   "",
		},
		platform: common.PlatformSteam,
	}
	cfg.SetPlatform(common.PlatformPS3)
	if got := cfg.GetLocation("GameFilesLocation"); got != "" {
		t.Fatalf("PS3 sem caminho não pode herdar o Steam: %q", got)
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
func TestNormalizeGameRomfs(t *testing.T) {
	// "" limpa a configuração (desliga as raízes VBF).
	if got, ok := NormalizeGameRomfs("   "); !ok || got != "" {
		t.Fatalf("vazio = (%q,%v)", got, ok)
	}
	// Pasta que não é dump do Switch.
	plain := t.TempDir()
	if _, ok := NormalizeGameRomfs(plain); ok {
		t.Error("pasta sem marcadores do Switch não devia passar")
	}
	// O romfs do dump: .nrr + data/*.vbf.
	romfs := t.TempDir()
	if err := os.MkdirAll(filepath.Join(romfs, ".nrr"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(romfs, "data", "FFX_Data.vbf"), nil, 0o644); err != nil {
		// data/ pode não existir ainda — cria.
		if err := os.MkdirAll(filepath.Join(romfs, "data"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(romfs, "data", "FFX_Data.vbf"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, ok := NormalizeGameRomfs(romfs)
	if !ok || got != romfs {
		t.Fatalf("romfs = (%q,%v), esperado (%q,true)", got, ok, romfs)
	}
	// Um ARQUIVO não é romfs (o campo guarda uma PASTA no NSW).
	exe := filepath.Join(t.TempDir(), "FFX.exe")
	if err := os.WriteFile(exe, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := NormalizeGameRomfs(exe); ok {
		t.Error("arquivo não devia passar como romfs")
	}
	// A pasta do título (0100FE500D0CA000), com romfs/ dentro: vale —
	// recusar aqui em silêncio escondia a escolha do usuário.
	title := t.TempDir()
	if err := os.MkdirAll(filepath.Join(title, "romfs", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, ok := NormalizeGameRomfs(title); !ok {
		t.Error("pasta do título com romfs/ devia passar")
	}
	// Dump sem Common_Data.vbf, mas com .vbf no data/: também vale.
	partial := t.TempDir()
	if err := os.MkdirAll(filepath.Join(partial, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(partial, "data", "FFX_Data.vbf"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := NormalizeGameRomfs(partial); !ok {
		t.Error("dump com .vbf mas sem Common_Data.vbf devia passar")
	}
}

// O NSW é Steam-shaped: a árvore pristine é SEMPRE <app>/data/nsw (local) e o
// dump vive no campo do executável. A chave da plataforma é forçada junto —
// GetLocation("GameFilesLocation") dá preferência a ela, então uma config
// antiga com o caminho do dump nessa chave anularia a árvore local.
func TestValidateConfigNswForcesLocalTree(t *testing.T) {
	tmp := tempdir.TempDir(t)
	dump := filepath.Join(t.TempDir(), "romfs")

	cfg := &AppConfig{
		filePath: filepath.Join(tmp, "config.json"),
		locations: map[string]string{
			"GameFilesLocation":      dump,
			"NSWGameFilesLocation":   dump,
			"SteamGameFilesLocation": dump,
			"ModsLocation":           filepath.Join(tmp, "mods"),
			"TranslateLocation":      filepath.Join(tmp, "mods", "translated"),
			"ExportsLocation":        filepath.Join(tmp, "mods", "exports"),
		},
		platform:      common.PlatformNSW,
		layoutVersion: currentLayoutVersion,
		gameVersion:   common.GameVersionFFX,
		enableMods:    true,
	}
	if err := cfg.validateConfig(); err != nil {
		t.Fatalf("validateConfig() error = %v", err)
	}

	want := dataPlatformDir(common.GetExecDir(), common.PlatformNSW)
	if got := cfg.GetLocation("GameFilesLocation"); got != want {
		t.Fatalf("GameFilesLocation = %q, esperado a árvore local %q", got, want)
	}
	if got := cfg.locations[common.PlatformLocationKey(common.PlatformNSW)]; got != want {
		t.Fatalf("chave do NSW = %q, esperado %q (não pode sombrear a árvore local)",
			got, want)
	}
}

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

func newTestInteractionConfig(t *testing.T, platform common.Platform, steamPath, ps3Path string) *AppConfig {
	t.Helper()
	tmp := tempdir.TempDir(t)
	prevRoot, prevMods, prevPlatform := common.GameFilesRoot, common.ModsRoot(), common.CurrentPlatform()
	t.Cleanup(func() {
		common.ClosePsarcArchive()
		common.GameFilesRoot = prevRoot
		common.SetModsRoot(prevMods)
		common.SetCurrentPlatform(prevPlatform)
	})
	return &AppConfig{
		filePath: filepath.Join(tmp, "config.json"),
		locations: map[string]string{
			"GameFilesLocation":      steamPath,
			"SteamGameFilesLocation": steamPath,
			"PS3GameFilesLocation":   ps3Path,
			"PS4GameFilesLocation":   "",
			"ModsLocation":           filepath.Join(tmp, "mods"),
			"TranslateLocation":      filepath.Join(tmp, "mods", "translated"),
			"ExportsLocation":        filepath.Join(tmp, "mods", "exports"),
		},
		gameVersion: common.GameVersionFFX,
		platform:    platform,
	}
}

// TestApplyConfigPS3DoesNotInheritSteam: PS3 sem caminho não lê o Steam.
func TestApplyConfigPS3DoesNotInheritSteam(t *testing.T) {
	cfg := newTestInteractionConfig(t, common.PlatformPS3, `C:\steam\data`, "")
	NewInteractionServiceWithConfig(cfg)
	if common.GameFilesRoot != "" {
		t.Fatalf("PS3 sem caminho herdou a fonte: %q", common.GameFilesRoot)
	}
}

// TestApplyConfigPS3RejectsSteamSource: um PS3 apontando para data/steam é
// config corrompida pelo switch antigo; não pode virar fonte.
func TestApplyConfigPS3RejectsSteamSource(t *testing.T) {
	steamDir := filepath.Join(common.GetExecDir(), common.DirData, common.PlatformSteam.String())
	cfg := newTestInteractionConfig(t, common.PlatformPS3, steamDir, steamDir)
	NewInteractionServiceWithConfig(cfg)
	if common.GameFilesRoot != "" {
		t.Fatalf("PS3 leu a árvore do Steam: %q", common.GameFilesRoot)
	}
}

// TestApplyConfigSteamForcesLocalWorkspace: Steam lê sempre data/steam, mesmo
// que a config guarde outro caminho (o install/.vbf fica no GameExeLocation).
func TestApplyConfigSteamForcesLocalWorkspace(t *testing.T) {
	cfg := newTestInteractionConfig(t, common.PlatformSteam, `C:\steam\install\data`, "")
	NewInteractionServiceWithConfig(cfg)
	want := filepath.Join(common.GetExecDir(), common.DirData, common.PlatformSteam.String())
	if common.GameFilesRoot != want {
		t.Fatalf("Steam GameFilesRoot = %q, esperado %q", common.GameFilesRoot, want)
	}
}
