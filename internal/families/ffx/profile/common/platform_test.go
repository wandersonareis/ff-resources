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
