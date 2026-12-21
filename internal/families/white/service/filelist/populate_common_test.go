package filelist

import (
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	sharedpop "ffresources/internal/shared/populate"
)

// As listas FF13 atualizadas (independentes por plataforma) classificam em
// runtime: common estrito = presente nas 3 plataformas da part com mesmo
// caminho lógico + Size + Hash; o resto fica na plataforma.
func TestSplitEntriesPartCommonEstrito(t *testing.T) {
	for _, tc := range []struct {
		part    string
		entries int
		common  int
	}{
		{"part1", 4434, 2148},
		{"part2", 3274, 2467},
		{"part3", 4242, 1520},
	} {
		entries, err := LoadPopulateList(common.PlatformWin32, tc.part)
		if err != nil {
			t.Fatalf("%s: %v", tc.part, err)
		}
		if len(entries) != tc.entries {
			t.Fatalf("%s: %d entradas, queria %d (lista nova?)", tc.part, len(entries), tc.entries)
		}
		platform, commonEntries, err := splitEntriesPart(tc.part, common.PlatformWin32, entries)
		if err != nil {
			t.Fatalf("%s: %v", tc.part, err)
		}
		if len(commonEntries) != tc.common {
			t.Fatalf("%s: %d comuns, queria %d", tc.part, len(commonEntries), tc.common)
		}
		if len(platform)+len(commonEntries) != len(entries) {
			t.Fatalf("%s: split perdeu/duplicou entradas (%d+%d != %d)", tc.part, len(platform), len(commonEntries), len(entries))
		}
		for _, e := range commonEntries {
			low := strings.ToLower(e.Rel)
			if strings.Contains(low, ".win32.") || strings.Contains(low, ".ps3.") || strings.Contains(low, ".x360.") {
				t.Fatalf("%s: caminho tokenizado em common: %s", tc.part, e.Rel)
			}
		}
		// Nenhum arquivo tokenizado pode ser common.
		tokenPlatform := 0
		tokenCommon := 0
		for _, e := range platform {
			low := strings.ToLower(e.Rel)
			if strings.Contains(low, ".win32.") || strings.Contains(low, ".ps3.") || strings.Contains(low, ".x360.") {
				tokenPlatform++
			}
		}
		for _, e := range commonEntries {
			low := strings.ToLower(e.Rel)
			if strings.Contains(low, ".win32.") || strings.Contains(low, ".ps3.") || strings.Contains(low, ".x360.") {
				tokenCommon++
			}
		}
		if tc.part == "part1" && (tokenPlatform == 0 || tokenCommon != 0) {
			t.Fatalf("%s: tokenizados platform=%d common=%d", tc.part, tokenPlatform, tokenCommon)
		}
	}
}

func TestCommonDestForExplicit(t *testing.T) {
	base := filepath.Join("base", "data")
	if got, want := commonDestForExplicit(filepath.Join(base, "steam", "part1"), "part1"), filepath.Join(base, "common", "part1"); got != want {
		t.Fatalf("steam/part1 -> %q, queria %q", got, want)
	}
	if got, want := commonDestForExplicit(filepath.Join(base, "ps3", "part3"), "part3"), filepath.Join(base, "common", "part3"); got != want {
		t.Fatalf("ps3/part3 -> %q, queria %q", got, want)
	}
	if got := commonDestForExplicit(filepath.Join("tmp", "solto"), "part1"); got != "" {
		t.Fatalf("destino solto devia desligar common, veio %q", got)
	}
}

// A lista atualizada steam/part1 cobre os textos novos e removidos da
// auditoria: 359 textos úteis entraram, 200 caminhos legados saíram.
func TestSteamPart1ListaAuditada(t *testing.T) {
	entries, err := LoadPopulateList(common.PlatformWin32, "part1")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]sharedpop.Entry{}
	for _, e := range entries {
		seen[strings.ToLower(e.Rel)] = e
	}
	if _, ok := seen["txtres/zone/z002/txtres_us.ztr"]; ok {
		t.Fatal("caminho legado removido ainda está na lista")
	}
	if _, ok := seen["zone/z002/txtres/zone/z002/txtres_us.ztr"]; !ok {
		t.Fatal("caminho nativo novo da zona z002 ausente")
	}
}
