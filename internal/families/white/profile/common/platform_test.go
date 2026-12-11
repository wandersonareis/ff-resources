package common

import "testing"

func TestParsePlatformAliases(t *testing.T) {
	cases := map[string]Platform{
		"":         PlatformWin32,
		"steam":    PlatformWin32,
		"pc":       PlatformWin32,
		"ps3":      PlatformPS3,
		"X360":     PlatformX360,
		"xbox 360": PlatformX360,
	}
	for in, want := range cases {
		if got := ParsePlatform(in); got != want {
			t.Errorf("ParsePlatform(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDataSubdir(t *testing.T) {
	// As três plataformas são uniformes: cada uma tem a sua subpasta. O Steam
	// usa "steam" (nome que o usuário reconhece), não "win32".
	if got := DataSubdir(PlatformWin32); got != "steam" {
		t.Fatalf("win32 subdir = %q, want \"steam\"", got)
	}
	if got := DataSubdir(PlatformPS3); got != "ps3" {
		t.Fatalf("ps3 subdir = %q", got)
	}
	if got := DataSubdir(PlatformX360); got != "x360" {
		t.Fatalf("x360 subdir = %q", got)
	}
}

func TestDetectPlatformByRootName(t *testing.T) {
	if got := DetectPlatform(`D:\dumps\Final Fantasy XIII PS3\USRDIR`); got != PlatformPS3 {
		t.Fatalf("PS3 detectado = %q", got)
	}
	if got := DetectPlatform(`D:\dumps\Xbox 360\FF13`); got != PlatformX360 {
		t.Fatalf("X360 detectado = %q", got)
	}
	if got := DetectPlatform(`D:\Steam\FINAL FANTASY XIII`); got != PlatformWin32 {
		t.Fatalf("Steam detectado = %q", got)
	}
}
