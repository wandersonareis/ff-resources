package filelist

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	sharedpop "ffresources/internal/shared/populate"
)

// O "popular data" casa o caminho da referência (Steam) com o da plataforma
// ALVO tirando o infixo: title0.win32.imgb e title0.ps3.imgb são o MESMO
// arquivo. Sem isso nada casaria.
func TestStripPlatformToken(t *testing.T) {
	cases := map[string]string{
		"gui/resident/title0.win32.imgb":      "gui/resident/title0..imgb",
		"gui/resident/title0.ps3.imgb":        "gui/resident/title0..imgb",
		"gui/resident/title0.x360.imgb":       "gui/resident/title0..imgb",
		"txtres/ac/ac_aaea_007/txtres_us.ztr": "txtres/ac/ac_aaea_007/txtres_us.ztr",
	}
	for in, want := range cases {
		if got := stripPlatformToken(in); got != want {
			t.Errorf("stripPlatformToken(%q) = %q, quer %q", in, got, want)
		}
	}
}

// Os três tokens precisam casar entre si: é o que permite popular uma
// plataforma a partir da lista de outra.
func TestStripPlatformTokenMatchesAcrossPlatforms(t *testing.T) {
	steam := stripPlatformToken("chr/pc/c001/bin/c001.win32.trb")
	ps3 := stripPlatformToken("chr/pc/c001/bin/c001.ps3.trb")
	x360 := stripPlatformToken("chr/pc/c001/bin/c001.x360.trb")
	if steam != ps3 || ps3 != x360 {
		t.Fatalf("tokens não casaram: %q / %q / %q", steam, ps3, x360)
	}
	if populateKey("gui/resident/title0.win32.imgb") != populateKey("gui/resident/title0.PS3.imgb") {
		t.Fatal("populateKey devia casar tokens e caixa")
	}
}

// PlatformCandidates (usada só na GERAÇÃO da lista): o caminho steam com o
// token trocado primeiro, o original como fallback. Win32 e caminhos sem
// token: só o original.
func TestPlatformCandidates(t *testing.T) {
	steamRel := "gui/resident/title0.win32.imgb"
	if got := PlatformCandidates(common.PlatformPS3, steamRel); len(got) != 2 ||
		got[0] != "gui/resident/title0.ps3.imgb" || got[1] != steamRel {
		t.Errorf("ps3 = %v", got)
	}
	if got := PlatformCandidates(common.PlatformX360, steamRel); len(got) != 2 ||
		got[0] != "gui/resident/title0.x360.imgb" || got[1] != steamRel {
		t.Errorf("x360 = %v", got)
	}
	if got := PlatformCandidates(common.PlatformWin32, steamRel); len(got) != 1 || got[0] != steamRel {
		t.Errorf("win32 = %v", got)
	}
	plain := "txtres/ac/ac_aaea_007/txtres_us.ztr"
	if got := PlatformCandidates(common.PlatformPS3, plain); len(got) != 1 || got[0] != plain {
		t.Errorf("sem token = %v", got)
	}
}

// PopulateDataTo é o núcleo com destino EXPLÍCITO (a fachada do serviço
// passa o caminho do config; os testes/BeforeAll passam o direto). Destino
// vazio é erro — não há default implícito.
func TestPopulateDataToDestinoVazio(t *testing.T) {
	for _, dest := range []string{"", "   "} {
		if _, err := PopulateDataTo(config.LoadEnv(), "part1", common.PlatformWin32, dest); err == nil {
			t.Errorf("destino %q devia ser recusado", dest)
		}
	}
}

// As listas geradas e embutidas decodificam, estão ordenadas e têm o
// tamanho esperado de uma árvore de part (milhares de entradas).
func TestLoadPopulateListEmbutidas(t *testing.T) {
	cases := []struct {
		platform common.Platform
		part     string
		min      int
	}{
		{common.PlatformWin32, "part1", 4000},
		{common.PlatformWin32, "part2", 3000},
		{common.PlatformWin32, "part3", 4000},
		{common.PlatformPS3, "part1", 2000},
		{common.PlatformPS3, "part2", 2500},
		{common.PlatformPS3, "part3", 1500},
		{common.PlatformX360, "part1", 2000},
		{common.PlatformX360, "part2", 2800},
		{common.PlatformX360, "part3", 1500},
	}
	for _, tc := range cases {
		entries, err := LoadPopulateList(tc.platform, tc.part)
		if err != nil {
			t.Fatalf("LoadPopulateList(%s,%s): %v", tc.platform, tc.part, err)
		}
		if len(entries) < tc.min {
			t.Fatalf("LoadPopulateList(%s,%s) = %d entradas, esperado >= %d", tc.platform, tc.part, len(entries), tc.min)
		}
		for i := 1; i < len(entries); i++ {
			if entries[i-1].Rel >= entries[i].Rel {
				t.Fatalf("lista %s/%s fora de ordem em %d (%q >= %q)", tc.platform, tc.part, i, entries[i-1].Rel, entries[i].Rel)
			}
		}
	}
}

// A lista de referência ignora a pasta filelist/ (cópia dos ÍNDICES, não
// conteúdo).
func TestReferencePathsExcludesFilelistDir(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_DATA", root)
	base := filepath.Join(root, "steam", "part1")
	for _, rel := range []string{
		filepath.Join("txtres", "x.ztr"),
		filepath.Join("filelist", "filelistu.win32.bin"),
		filepath.Join("filelist", "zone", "f.bin"),
		filepath.Join("gui", "title.win32.imgb"),
	} {
		p := filepath.Join(base, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := ReferencePaths(config.LoadEnv(), "steam", "part1")
	want := "gui/title.win32.imgb,txtres/x.ztr"
	if strings.Join(got, ",") != want {
		t.Fatalf("ReferencePaths = %v, queria [%s]", got, want)
	}
}

// Opt-in contra instalação real: popula um subconjunto da lista embutida
// steam/part2 para um destino temporário a partir da instalação apontada
// e confere o hash de cada arquivo gravado. Sem a env, pula (nunca falha
// por fixture ausente — regra do repo).
func TestPopulateSmokeInstallReal(t *testing.T) {
	root := os.Getenv("FF13_POPULATE_SMOKE_ROOT")
	if root == "" {
		t.Skip("defina FF13_POPULATE_SMOKE_ROOT com a instalação steam do XIII-2 para o smoke real")
	}
	env := config.LoadEnvForPlatformPart("win32", "part2")
	entries, err := LoadPopulateList(common.PlatformWin32, "part2")
	if err != nil {
		t.Fatal(err)
	}
	var subset []sharedpop.Entry
	for _, e := range entries {
		if strings.HasPrefix(e.Rel, "txtres/") {
			subset = append(subset, e)
		}
		if len(subset) >= 25 {
			break
		}
	}
	ix, err := BuildPopulateIndex(env.WithGameRoot(root), "part2", root)
	if err != nil {
		t.Fatal(err)
	}
	defer ix.Close()
	dest := t.TempDir()
	res, err := sharedpop.Populate(subset, ix, dest, sharedpop.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Written == 0 {
		t.Fatalf("nada gravado da instalação real (failed=%v missing=%d)", res.Failed, res.Missing)
	}
	for _, e := range subset {
		p := filepath.Join(dest, filepath.FromSlash(e.Rel))
		data, err := os.ReadFile(p)
		if err != nil {
			continue // faltante/divergente já contado no resultado
		}
		got, herr := sharedpop.HashFile(p)
		if herr != nil || got != e.Hash {
			t.Fatalf("hash de %s gravado ≠ lista embutida", e.Rel)
		}
		_ = data
	}
}
