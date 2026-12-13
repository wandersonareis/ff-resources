package common

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestDetectPlatformMarkers(t *testing.T) {
	ps3 := t.TempDir()
	if err := os.MkdirAll(filepath.Join(ps3, "FFX_Data", "GameData", "PS3Data", "de_lockit"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(ps3); got != PlatformPS3 {
		t.Fatalf("de_lockit: %v (esperado ps3)", got)
	}

	disc := t.TempDir()
	if err := os.WriteFile(filepath.Join(disc, "FFX_Data.psarc"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(disc); got != PlatformPS3 {
		t.Fatalf("psarc: %v (esperado ps3)", got)
	}
}

func TestDetectPlatformTextureSample(t *testing.T) {
	// GCM (PS3): "PHYR", size 88 BE, platformId GCM.
	ps3 := t.TempDir()
	dir := filepath.Join(ps3, "ffx_data", "gamedata", "ps3data", "x", "GCM")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	h := make([]byte, 16)
	copy(h[0:4], "PHYR")
	binary.BigEndian.PutUint32(h[4:8], 88)
	binary.BigEndian.PutUint32(h[12:16], 0x47434D00)
	if err := os.WriteFile(filepath.Join(dir, "a.dds.phyre"), h, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(ps3); got != PlatformPS3 {
		t.Fatalf("textura GCM: %v (esperado ps3)", got)
	}

	// DX11 (Steam): "RYHP", size 84 LE, platformId DX11 LE.
	pc := t.TempDir()
	dir = filepath.Join(pc, "ffx_data", "gamedata", "ps3data", "x", "d3d11")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	h = make([]byte, 16)
	copy(h[0:4], "RYHP")
	binary.LittleEndian.PutUint32(h[4:8], 84)
	binary.LittleEndian.PutUint32(h[12:16], 0x44583131)
	if err := os.WriteFile(filepath.Join(dir, "a.dds.phyre"), h, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(pc); got != PlatformSteam {
		t.Fatalf("textura DX11: %v (esperado steam)", got)
	}
}

func TestResolvePathCICaseInsensitive(t *testing.T) {
	prev := GameFilesRoot
	t.Cleanup(func() { GameFilesRoot = prev })
	root := t.TempDir()
	GameFilesRoot = root
	if err := os.MkdirAll(filepath.Join(root, "FFX_Data", "GameData", "PS3Data", "LocKit"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "FFX_Data", "GameData", "PS3Data", "LocKit", "FFX_LOC_KIT_PS3_US.BIN"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, ok := ResolvePathCI("ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin")
	if !ok {
		t.Fatal("ResolvePathCI não achou o LocKit do PS3")
	}
	want := filepath.Join(root, "FFX_Data", "GameData", "PS3Data", "LocKit", "FFX_LOC_KIT_PS3_US.BIN")
	if got != want {
		t.Fatalf("ResolvePathCI = %q (esperado %q)", got, want)
	}
}

func TestEffectiveRootPS3(t *testing.T) {
	root := t.TempDir()
	usrdir := filepath.Join(root, "PS3_GAME", "USRDIR")
	if err := os.MkdirAll(usrdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := EffectiveRoot(root, PlatformPS3); got != usrdir {
		t.Fatalf("disc root -> %q (esperado %q)", got, usrdir)
	}
	if got := EffectiveRoot(usrdir, PlatformPS3); got != usrdir {
		t.Fatalf("USRDIR -> %q", got)
	}
	if got := EffectiveRoot(root, PlatformSteam); got != root {
		t.Fatalf("steam não deve normalizar: %q", got)
	}
}

func TestDetectPlatformPS4Parts(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"FFX_Data_P1.psarc", "FFX_Data_P2.psarc", "FFX_Data_P10.psarc"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := DetectPlatform(root); got != PlatformPS4 {
		t.Fatalf("partes PS4: %v (esperado ps4)", got)
	}
	parts := PS4PartPaths(root, GameVersionFFX)
	if len(parts) != 3 {
		t.Fatalf("PS4PartPaths = %#v", parts)
	}
	if n, ok := PS4PartNumber(parts[2]); !ok || n != 10 {
		t.Fatalf("numeração natural = %d/%v (%s)", n, ok, parts[2])
	}
	if !IsPS4PartName("FFX-2_Data_P8.psarc") || IsPS4PartName("FFX_Data.psarc") {
		t.Fatal("IsPS4PartName divergiu")
	}
}

func TestDetectPlatformPS4MarkersDoNotConfusePS3(t *testing.T) {
	ps4 := t.TempDir()
	if err := os.MkdirAll(filepath.Join(ps4, "sce_sys"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ps4, "eboot.bin"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(ps4); got != PlatformPS4 {
		t.Fatalf("eboot.bin/sce_sys: %v (esperado ps4)", got)
	}

	ps3 := t.TempDir()
	if err := os.WriteFile(filepath.Join(ps3, "EBOOT.BIN"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ps3, "FFX_Data.psarc"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(ps3); got != PlatformPS3 {
		t.Fatalf("EBOOT.BIN/FFX_Data.psarc: %v (esperado ps3)", got)
	}
}

func TestDetectPlatformGNMTexture(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "ffx_data", "gamedata", "ps3data", "x", "GNM")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	h := make([]byte, 16)
	copy(h[0:4], "RYHP")
	binary.LittleEndian.PutUint32(h[4:8], 88)
	binary.LittleEndian.PutUint32(h[12:16], 0x474E4D02)
	if err := os.WriteFile(filepath.Join(dir, "a.dds.phyre"), h, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(root); got != PlatformPS4 {
		t.Fatalf("textura GNM: %v (esperado ps4)", got)
	}
}

func TestDetectPlatformNSWDump(t *testing.T) {
	// Raiz no romfs: data/*.vbf + .nrr.
	romfs := t.TempDir()
	if err := os.MkdirAll(filepath.Join(romfs, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(romfs, "data", "Common_Data.vbf"), []byte("SRYK"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(romfs, "data", "FFX_Data.vbf"), []byte("SRYK"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(romfs, ".nrr"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(romfs, "GameSetting.ini"), []byte("Language=jp"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(romfs); got != PlatformNSW {
		t.Fatalf("dump NSW: %v (esperado nsw)", got)
	}

	// Apontando direto na pasta data.
	if got := DetectPlatform(filepath.Join(romfs, "data")); got != PlatformNSW {
		t.Fatalf("data/ do dump: %v (esperado nsw)", got)
	}

	// Só o .nrr já basta (sem os .vbf).
	nrr := t.TempDir()
	if err := os.MkdirAll(filepath.Join(nrr, ".nrr"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(nrr); got != PlatformNSW {
		t.Fatalf(".nrr: %v (esperado nsw)", got)
	}
}

// O prefixo "<TITLE_ID>/romfs" do overlay do NSW sai da origem: título e
// romfs presentes no caminho mandam; o que faltar cai para as constantes.
// Sem origem alguma, o fallback constante mantém o destino estável.
func TestResolveNSWTitleSegment(t *testing.T) {
	const fallback = NSWTitleID + "/romfs"
	cases := []struct {
		name   string
		origin string
		want   string
	}{
		{"romfs com título", `C:\dump\0100FE500D0CA000\romfs`, "0100FE500D0CA000/romfs"},
		{"pasta do título", `C:\dump\0100FE500D0CA000`, "0100FE500D0CA000/romfs"},
		{"romfs/data sem título", `C:\dump\romfs\data`, fallback},
		{"outro título qualquer manda", `D:\yuzu\dump\0100ABCDEF012345\romfs`, "0100ABCDEF012345/romfs"},
		{"título em caixa baixa normaliza", `D:\dump\0100abcdef012345\Romfs`, "0100ABCDEF012345/romfs"},
		{"barras invertidas da UI", `C:/dump/0100FE500D0CA000/romfs/data`, "0100FE500D0CA000/romfs"},
		{"pasta solta com vbf", `C:\extraido`, fallback},
		{"vazio", "", fallback},
		{"só espaços", "   ", fallback},
		// 15 e 17 caracteres não são title id.
		{"quase-título de 15", `C:\dump\0100FE500D0CA00\romfs`, fallback},
		{"quase-título de 17", `C:\dump\0100FE500D0CA0000\romfs`, fallback},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveNSWTitleSegment(tc.origin); got != tc.want {
				t.Fatalf("ResolveNSWTitleSegment(%q) = %q, esperado %q", tc.origin, got, tc.want)
			}
		})
	}
}

func TestDetectPlatformNVNTexture(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "ffx_data", "gamedata", "ps3data", "x", "nvn")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	h := make([]byte, 16)
	copy(h[0:4], "RYHP")
	binary.LittleEndian.PutUint32(h[4:8], 88)
	binary.LittleEndian.PutUint32(h[12:16], 0x4E564E00)
	if err := os.WriteFile(filepath.Join(dir, "a.dds.phyre"), h, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectPlatform(root); got != PlatformNSW {
		t.Fatalf("textura NVN: %v (esperado nsw)", got)
	}
}

func TestParseAndLocationKeyNSW(t *testing.T) {
	for _, in := range []string{"nsw", "switch", "nintendo switch", "Nintendo-Switch"} {
		if got := ParsePlatform(in); got != PlatformNSW {
			t.Errorf("ParsePlatform(%q) = %q (esperado nsw)", in, got)
		}
	}
	if PlatformNSW.String() != "nsw" {
		t.Errorf("String = %q", PlatformNSW.String())
	}
	if key := PlatformLocationKey(PlatformNSW); key != "NSWGameFilesLocation" {
		t.Errorf("chave de location = %q", key)
	}
	platforms := ConfigurablePlatforms()
	if len(platforms) != 4 || platforms[3] != PlatformNSW {
		t.Fatalf("ConfigurablePlatforms = %#v", platforms)
	}
}

func TestEffectiveRootPS4File(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "FFX_Data_P1.psarc")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := EffectiveRoot(file, PlatformPS4); got != root {
		t.Fatalf("arquivo PS4 -> %q (esperado %q)", got, root)
	}
}
