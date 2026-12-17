package fixtures

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
)

// tempTree é a árvore de teste montada no TestMain (layout COM wrapper
// legado: FFX/binary/... e FFX-2/binary/...). Root() é memoizado por
// processo, então o layout é fixado antes de m.Run().
var tempTree string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fixtures-test-")
	if err != nil {
		panic(err)
	}
	tempTree = dir
	write := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			panic(err)
		}
	}
	write("FFX/binary/ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", "MACRODIC-FFX")
	write("FFX-2/binary/ffx_ps2/ffx2/master/new_uspc/menu/macrodic.dcp", "MACRODIC-FFX2")
	if err := os.Setenv(RootEnv, dir); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestCanonicalGame(t *testing.T) {
	cases := map[string]string{
		"FFX":    "FFX",
		"ffx":    "FFX",
		" Ffx ":  "FFX",
		"FFX-2":  "FFX-2",
		"ffx2":   "FFX-2",
		"ffx-2":  "FFX-2",
		"wii":    "",
		"":       "",
		"binary": "",
	}
	for in, want := range cases {
		if got := canonicalGame(in); got != want {
			t.Errorf("canonicalGame(%q) = %q, queria %q", in, got, want)
		}
	}
}

func TestStripWrapper(t *testing.T) {
	cases := []struct {
		in   []string
		want []string
	}{
		{[]string{"FFX", "binary", "ffx_ps2"}, []string{"ffx_ps2"}},
		{[]string{"ffx2", "binary", "x.bin"}, []string{"x.bin"}},
		{[]string{"FFX-2", "ffx_ps2"}, []string{"ffx_ps2"}},            // sem "binary"
		{[]string{"ffx_ps2"}, []string{"ffx_ps2"}},                     // já plano
		{[]string{"binary", "ffx_ps2"}, []string{"binary", "ffx_ps2"}}, // 1º não é jogo
		{nil, nil},
	}
	for _, tc := range cases {
		got := stripWrapper(tc.in)
		if len(got) != len(tc.want) {
			t.Errorf("stripWrapper(%v) = %v, queria %v", tc.in, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("stripWrapper(%v) = %v, queria %v", tc.in, got, tc.want)
				break
			}
		}
	}
}

// Tree resolve o wrapper legado (FFX/binary) na árvore do TestMain.
func TestTreeWrapperLayout(t *testing.T) {
	if got, want := Tree("FFX"), filepath.Join(tempTree, "FFX", "binary"); got != want {
		t.Errorf("Tree(FFX) = %q, queria %q", got, want)
	}
	if got, want := Tree("ffx2"), filepath.Join(tempTree, "FFX-2", "binary"); got != want {
		t.Errorf("Tree(ffx2) = %q, queria %q", got, want)
	}
	if got := Tree("wii"); got != tempTree {
		t.Errorf("Tree(wii) = %q, queria a raiz %q", got, tempTree)
	}
}

// Path monta caminhos dentro da árvore, ignorando o wrapper legado.
func TestPathInTree(t *testing.T) {
	rel := "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
	p := Path("FFX", "binary", filepath.FromSlash(rel))
	want := filepath.Join(tempTree, "FFX", "binary", filepath.FromSlash(rel))
	if p != want {
		t.Errorf("Path = %q, queria %q", p, want)
	}
	if _, err := os.Stat(p); err != nil {
		t.Errorf("arquivo do teste ausente: %v", err)
	}
	// Sem o wrapper: o mesmo caminho resolve.
	p2 := Path("FFX", filepath.FromSlash(rel))
	if p2 != p {
		t.Errorf("Path sem wrapper = %q, queria %q", p2, p)
	}
}

// appConfigContainerRootsFor lê as pastas dos containers do config do app
// (<bin>/config/config.json): a pasta do GameExeLocation e as localizações
// de plataforma. Pastas inexistentes são descartadas; o primeiro config
// encontrado vale.
func TestAppConfigContainerRootsFor(t *testing.T) {
	bin := t.TempDir()
	dataDir := filepath.Join(bin, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	gameDir := t.TempDir()
	ps3Dir := t.TempDir()
	cfg := `{"Locations":{"GameFilesLocation":"` + filepath.ToSlash(gameDir) + `","PS3GameFilesLocation":"` + filepath.ToSlash(ps3Dir) + `","ModsLocation":"` + filepath.ToSlash(filepath.Join(dataDir, "mods")) + `"},"GameExeLocation":"` + filepath.ToSlash(filepath.Join(gameDir, "FFX.exe")) + `"}`
	cfgDir := filepath.Join(bin, "config")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "config.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	got := appConfigContainerRootsFor([]string{dataDir})
	have := map[string]bool{}
	for _, r := range got {
		have[filepath.Clean(r)] = true
	}
	if !have[filepath.Clean(gameDir)] {
		t.Errorf("pasta do exe ausente das roots: %v", got)
	}
	if !have[filepath.Clean(ps3Dir)] {
		t.Errorf("localização PS3 ausente das roots: %v", got)
	}
	// A pasta do exe e a localização GameFilesLocation são a MESMA pasta:
	// entra uma vez só (dedupe).
	if n := countEq(got, gameDir); n != 1 {
		t.Errorf("pasta do jogo repetida %d vezes: %v", n, got)
	}
}

// Sem config legível: nil (o complemento fica só com as envs).
func TestAppConfigContainerRootsForNoConfig(t *testing.T) {
	if got := appConfigContainerRootsFor([]string{filepath.Join(t.TempDir(), "data")}); len(got) != 0 {
		t.Errorf("roots = %v, queria nenhuma sem config", got)
	}
	// Config inválido (JSON quebrado) também devolve vazio, sem panic.
	bin := t.TempDir()
	cfgDir := filepath.Join(bin, "config")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "config.json"), []byte("{ invalido"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := appConfigContainerRootsFor([]string{filepath.Join(bin, "data")}); len(got) != 0 {
		t.Errorf("roots = %v, queria nenhuma com config inválido", got)
	}
}

// complementTree com destino vazio e um root SEM container (pasta temporária
// vazia injetada): a varredura por tamanho acha lacunas, o populate não tem
// fonte e NADA é gravado — a árvore de teste nunca é tocada sem container.
func TestComplementTreeSemContainerNaoGrava(t *testing.T) {
	dest := t.TempDir()
	noContainer := t.TempDir()
	complementTree(common.PlatformSteam, dest, noContainer)

	entries, err := os.ReadDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("complemento gravou %d arquivo(s) sem container: %v", len(entries), entries)
	}
}

// complementTree respeita FFX_TESTDATA_NO_EXTRACT (a mesma classe de
// operação: container → disco): destino vazio + root com container sintético
// NÃO pode ser tocado — o complemento nem roda.
func TestComplementTreeRespeitaNoExtract(t *testing.T) {
	t.Setenv(NoExtractEnv, "1")
	dest := t.TempDir()
	complementTree(common.PlatformSteam, dest, t.TempDir())
	entries, err := os.ReadDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("complemento rodou com NO_EXTRACT: %v", entries)
	}
}

// O populate por lista embutida enxerga as listas das quatro plataformas
// (rede de regressão do go:embed — sem elas o complemento não tem o que
// popular).
func TestEmbeddedListsLoad(t *testing.T) {
	for _, p := range []common.Platform{
		common.PlatformSteam, common.PlatformPS3, common.PlatformPS4, common.PlatformNSW,
	} {
		entries, err := populate.LoadList(p)
		if err != nil {
			t.Fatalf("LoadList(%s): %v", p, err)
		}
		if len(entries) == 0 {
			t.Errorf("lista %s vazia", p)
		}
	}
}

func countEq(list []string, want string) int {
	n := 0
	for _, s := range list {
		if filepath.Clean(s) == filepath.Clean(want) {
			n++
		}
	}
	return n
}
