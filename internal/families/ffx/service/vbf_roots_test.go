package services

// DESCOBERTA DAS RAÍZES .vbf DA SIDEBAR — com a árvore do Switch, que tem
// MAIS containers que o Steam: romfs/data traz Common_Data.vbf,
// FFX_Data.vbf, FFX2_Data.vbf e metamenu.vbf, e todos entram na árvore.
//
// Os testes aqui usam arquivos de mentira (o cabeçalho não precisa ser válido
// para a DESCOBERTA, que só lê nomes): a abertura de cada container é
// exercitada pelo teste de integração contra os .vbf reais.

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
)

// writeFakeVBFs cria os .vbf informados em dir (conteúdo irrelevante aqui).
func writeFakeVBFs(t *testing.T, dir string, names ...string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", dir, err)
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("vbf"), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", name, err)
		}
	}
}

// withNswDump aponta o config para um dump do Switch e devolve o restore.
// A plataforma é trocada NO CONFIG (não só na global): é o campo platform
// dele que decide como o caminho do "executável" é validado — no NSW ele
// guarda a pasta romfs.
func withNswDump(t *testing.T, romfs string) {
	t.Helper()
	prevRoot := common.GameFilesRoot
	prevPlatform := common.CurrentPlatform()
	cfg := interactions.NewInteractionService().FFXAppConfig()
	prevCfgPlatform := cfg.GetPlatform()
	prevExe := cfg.GetGameExeLocation()
	t.Cleanup(func() {
		common.SetCurrentPlatform(prevPlatform)
		common.GameFilesRoot = prevRoot
		cfg.SetPlatform(prevCfgPlatform)
		cfg.SetGameExeLocation(prevExe)
		CloseVbfArchives()
	})
	cfg.SetPlatform(common.PlatformNSW) // já sincroniza a plataforma global
	cfg.SetGameExeLocation(romfs)
}

// O dump do Switch tem quatro .vbf: os dois de conteúdo e mais dois
// (Common_Data.vbf, metamenu.vbf). A árvore mostra TODOS.
func TestDiscoverVbfRoots_ListaTodosOsVbfDoDump(t *testing.T) {
	romfs := t.TempDir()
	writeFakeVBFs(t, filepath.Join(romfs, "data"),
		"metamenu.vbf", "Common_Data.vbf", "FFX_Data.vbf", "FFX2_Data.vbf")
	withNswDump(t, romfs)

	roots := discoverVbfRoots()
	if len(roots) != 4 {
		t.Fatalf("raízes = %d (%+v), esperava os 4 .vbf do dump", len(roots), roots)
	}
	byName := map[string]bool{}
	for _, r := range roots {
		byName[r.Name] = true
		if r.Path != filepath.Join(romfs, "data", r.Name) {
			t.Errorf("%s: path = %q", r.Name, r.Path)
		}
	}
	for _, want := range []string{"metamenu.vbf", "Common_Data.vbf", "FFX_Data.vbf", "FFX2_Data.vbf"} {
		if !byName[want] {
			t.Errorf("%s ficou fora da árvore (tem: %v)", want, byName)
		}
	}
}

// A pasta do jogo do Steam também pode ter mais que os dois de conteúdo.
func TestDiscoverVbfRoots_ListaTodosOsVbfDoSteam(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "FFX.exe"), []byte("exe"), 0o644); err != nil {
		t.Fatalf("FFX.exe: %v", err)
	}
	writeFakeVBFs(t, filepath.Join(root, "data"),
		"metamenu.vbf", "FFX_Data.vbf", "FFX2_Data.vbf")

	prevRoot := common.GameFilesRoot
	prevPlatform := common.CurrentPlatform()
	cfg := interactions.NewInteractionService().FFXAppConfig()
	prevExe := cfg.GetGameExeLocation()
	t.Cleanup(func() {
		common.SetCurrentPlatform(prevPlatform)
		common.GameFilesRoot = prevRoot
		cfg.SetGameExeLocation(prevExe)
		CloseVbfArchives()
	})
	common.SetCurrentPlatform(common.PlatformSteam)
	cfg.SetGameExeLocation(filepath.Join(root, "FFX.exe"))

	roots := discoverVbfRoots()
	if len(roots) != 3 {
		t.Fatalf("raízes = %d (%+v), esperava os 3 .vbf da pasta do jogo", len(roots), roots)
	}
}

// Quem aponta a pasta do título (0100FE500D0CA000) em vez do romfs também
// precisa ver os containers: a varredura desce no romfs/.
func TestDiscoverVbfRoots_PastaDoTituloDesceNoRomfs(t *testing.T) {
	title := t.TempDir()
	writeFakeVBFs(t, filepath.Join(title, "romfs", "data"),
		"metamenu.vbf", "Common_Data.vbf", "FFX_Data.vbf", "FFX2_Data.vbf")
	withNswDump(t, title)

	roots := discoverVbfRoots()
	if len(roots) != 4 {
		t.Fatalf("raízes = %d (%+v), esperava os 4 .vbf de romfs/data", len(roots), roots)
	}
	for _, r := range roots {
		if r.Path != filepath.Join(title, "romfs", "data", r.Name) {
			t.Errorf("%s: path = %q", r.Name, r.Path)
		}
	}
}

// Ordem da sidebar: conteúdo (FFX_Data.vbf, FFX2_Data.vbf) primeiro, depois
// os demais em ordem alfabética — os dois de conteúdo são o que a tradução usa.
func TestSortVbfRootsContentFirst(t *testing.T) {
	roots := []common.VbfRoot{
		{Name: "metamenu.vbf"},
		{Name: "FFX2_Data.vbf"},
		{Name: "Common_Data.vbf"},
		{Name: "FFX_Data.vbf"},
	}
	sortVbfRootsContentFirst(roots)
	want := []string{"FFX_Data.vbf", "FFX2_Data.vbf", "Common_Data.vbf", "metamenu.vbf"}
	for i, name := range want {
		if roots[i].Name != name {
			t.Fatalf("posição %d = %q, esperava %q (ordem: %+v)", i, roots[i].Name, name, roots)
		}
	}
}

// Contra o dump REAL (opt-in: FFX_NSW_ROMFS = ...\0100FE500D0CA000\romfs):
// a árvore mostra os quatro .vbf, com o índice de cada um legível, e os de
// conteúdo vêm primeiro.
func TestListVbfRootsRealNswDump(t *testing.T) {
	base := strings.TrimSpace(os.Getenv("FFX_NSW_ROMFS"))
	if base == "" {
		t.Skip("dump NSW ausente (FFX_NSW_ROMFS)")
	}
	withNswDump(t, base)

	svc := NewMetadataService(nil)
	roots, err := svc.ListVbfRoots()
	if err != nil {
		t.Fatalf("ListVbfRoots: %v", err)
	}
	names := make([]string, 0, len(roots))
	for _, r := range roots {
		if r.Entries <= 0 || r.Size <= 0 {
			t.Errorf("%s: índice/tamanho zerado (%d, %d)", r.Name, r.Entries, r.Size)
		}
		names = append(names, r.Name)
	}
	if len(roots) < 4 {
		t.Fatalf("raízes = %d (%v), esperava os 4 .vbf do dump", len(roots), names)
	}
	// Conteúdo primeiro: FFX_Data.vbf, FFX2_Data.vbf, depois os extras.
	if roots[0].Name != "FFX_Data.vbf" || roots[1].Name != "FFX2_Data.vbf" {
		t.Fatalf("ordem inesperada: %v", names)
	}
	for _, want := range []string{"metamenu.vbf", "Common_Data.vbf"} {
		found := false
		for _, r := range roots {
			if r.Name == want {
				found = true
			}
		}
		if !found {
			t.Errorf("%s ficou fora da árvore (tem: %v)", want, names)
		}
	}
	// O Common_Data tem árvores de FFX e FFX-2: serve as duas abas.
	// O FFX_Data continua só na FFX (o lockit do ffx2 não conta).
	for _, r := range roots {
		switch r.Name {
		case "Common_Data.vbf":
			if !containsVersion(r.Versions, "ffx") || !containsVersion(r.Versions, "ffx2") {
				t.Errorf("Common_Data versions = %v, esperava ffx e ffx2", r.Versions)
			}
		case "FFX_Data.vbf":
			if containsVersion(r.Versions, "ffx2") {
				t.Errorf("FFX_Data não devia servir a aba FFX-2: %v", r.Versions)
			}
		}
	}
}

// O container de conteúdo não ganha a outra versão por um caminho solto; o
// extra (Common_Data) é data-driven e serve as duas abas quando tem as duas
// árvores.
func TestVbfRootVersions(t *testing.T) {
	cases := []struct {
		name    string
		primary string
		paths   []string
		want    []string
	}{
		{
			name: "FFX_Data", primary: "ffx",
			// O lockit do ffx2 mora no FFX_Data.vbf, mas não é a árvore do ffx2.
			paths: []string{"ffx_ps2/ffx/master/x", "ffx-2_data/gamedata/ps3data/lockit/x"},
			want:  []string{"ffx"},
		},
		{
			name: "FFX2_Data", primary: "ffx2",
			paths: []string{"ffx_ps2/ffx2/master/x", "ffx_ps2/ffx/master/y"},
			want:  []string{"ffx2"},
		},
		{
			name: "Common_Data", primary: "ffx",
			paths: []string{
				"common_data/ffx_ps2/ffx2/master/new_uspc/event/x.bin",
				"common_data/ffx_ps2/ffx/master/new_uspc/event/y.bin",
				"common_data/gamedata/comdata/nvn/z.dds.phyre",
			},
			want: []string{"ffx", "ffx2"},
		},
		{
			name: "metamenu", primary: "ffx",
			paths: []string{"metamenu/gamedata/ps3data/menucredit/nvn/x.dds.phyre"},
			want:  []string{"ffx"},
		},
	}
	for _, c := range cases {
		got := vbfRootVersions(c.name+".vbf", c.primary, c.paths)
		if len(got) != len(c.want) {
			t.Errorf("%s: versions = %v, queria %v", c.name, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: versions = %v, queria %v", c.name, got, c.want)
				break
			}
		}
	}
}

func containsVersion(versions []string, want string) bool {
	for _, v := range versions {
		if v == want {
			return true
		}
	}
	return false
}

// Contra o dump REAL (opt-in): o Common_Data.vbf guarda tudo sob
// "common_data/" e tem texto (eventos, batalha, help) e texturas próprias. O
// prefixo não pode fazer o container inteiro cair em "arquivo incompatível":
// a árvore marca o kind e a abertura decodifica.
func TestVbfRealCommonDataTextAndImage(t *testing.T) {
	base := strings.TrimSpace(os.Getenv("FFX_NSW_ROMFS"))
	if base == "" {
		t.Skip("dump NSW ausente (FFX_NSW_ROMFS)")
	}
	withNswDump(t, base)

	vbfPath := filepath.Join(base, "data", "Common_Data.vbf")
	a, err := vbfArchiveFor(vbfPath)
	if err != nil {
		t.Fatalf("abrindo Common_Data.vbf: %v", err)
	}
	svc := NewMetadataService(nil)

	var textPath, imagePath string
	for _, p := range a.Paths() {
		tgt, ok := matchVbfPath("Common_Data.vbf", p)
		if !ok {
			continue
		}
		if textPath == "" && tgt.Kind == KindEvents {
			textPath = p
		}
		if imagePath == "" && tgt.Kind == KindImages {
			imagePath = p
		}
		if textPath != "" && imagePath != "" {
			break
		}
	}
	if textPath == "" || imagePath == "" {
		t.Fatalf("Common_Data.vbf sem texto (%q) ou textura (%q) reconhecidos", textPath, imagePath)
	}

	// A árvore precisa entregar o kind no nó: é o que evita o aviso de
	// "formato fora do escopo" no clique.
	nodes, err := svc.ListVbfDir(vbfPath, path.Dir(textPath))
	if err != nil {
		t.Fatalf("ListVbfDir(%s): %v", path.Dir(textPath), err)
	}
	if !hasVbfNodeKind(nodes, textPath, KindEvents) {
		t.Fatalf("nó de texto sem kind events: %s (nós: %d)", textPath, len(nodes))
	}

	entry, err := svc.GetVbfTextEntry(vbfPath, textPath, "")
	if err != nil {
		t.Fatalf("GetVbfTextEntry(%s): %v", textPath, err)
	}
	if len(entry.Rows) == 0 {
		t.Fatalf("texto %s veio sem rows", textPath)
	}

	image, err := svc.GetVbfImageEntry(vbfPath, imagePath)
	if err != nil {
		t.Fatalf("GetVbfImageEntry(%s): %v", imagePath, err)
	}
	if image.Width == 0 || image.Height == 0 || len(image.PNGData) == 0 {
		t.Fatalf("textura %s veio vazia: %+v", imagePath, image)
	}
}

// O metamenu.vbf só tem texturas (3 .dds.phyre) — todas soltas, fora da raiz
// da versão. A árvore marca como imagem e a abertura decodifica.
func TestVbfRealMetamenuImage(t *testing.T) {
	base := strings.TrimSpace(os.Getenv("FFX_NSW_ROMFS"))
	if base == "" {
		t.Skip("dump NSW ausente (FFX_NSW_ROMFS)")
	}
	withNswDump(t, base)

	vbfPath := filepath.Join(base, "data", "metamenu.vbf")
	a, err := vbfArchiveFor(vbfPath)
	if err != nil {
		t.Fatalf("abrindo metamenu.vbf: %v", err)
	}
	svc := NewMetadataService(nil)

	imagePath := ""
	for _, p := range a.Paths() {
		if strings.EqualFold(filepath.Ext(p), ".phyre") && strings.HasSuffix(strings.ToLower(p), ".dds.phyre") {
			imagePath = p
			break
		}
	}
	if imagePath == "" {
		t.Fatal("metamenu.vbf sem .dds.phyre")
	}
	nodes, err := svc.ListVbfDir(vbfPath, path.Dir(imagePath))
	if err != nil {
		t.Fatalf("ListVbfDir: %v", err)
	}
	if !hasVbfNodeKind(nodes, imagePath, KindImages) {
		t.Fatalf("nó %s não veio como imagem", imagePath)
	}
	image, err := svc.GetVbfImageEntry(vbfPath, imagePath)
	if err != nil {
		t.Fatalf("GetVbfImageEntry(%s): %v", imagePath, err)
	}
	if image.Width == 0 || len(image.PNGData) == 0 {
		t.Fatalf("textura %s veio vazia: %+v", imagePath, image)
	}
}

// hasVbfNodeKind procura o nó pelo caminho e confere o kind marcado.
func hasVbfNodeKind(nodes []common.VbfNode, nodePath, kind string) bool {
	for _, n := range nodes {
		if eqPath(n.Path, nodePath) && n.Kind == kind {
			return true
		}
	}
	return false
}

// Versão de cada raiz: o nome manda (FFX_Data.vbf → ffx, FFX2_Data.vbf → ffx2),
// e os extras caem no ffx — é o que decide em qual aba cada container aparece.
func TestDiscoverVbfRoots_VersaoDerivadaDoNome(t *testing.T) {
	romfs := t.TempDir()
	writeFakeVBFs(t, filepath.Join(romfs, "data"),
		"metamenu.vbf", "Common_Data.vbf", "FFX_Data.vbf", "FFX2_Data.vbf")
	withNswDump(t, romfs)

	got := map[string]string{}
	for _, r := range discoverVbfRoots() {
		got[r.Name] = r.Version
	}
	for name, want := range map[string]string{
		"FFX_Data.vbf":    "ffx",
		"FFX2_Data.vbf":   "ffx2",
		"Common_Data.vbf": "ffx",
		"metamenu.vbf":    "ffx",
	} {
		if got[name] != want {
			t.Errorf("%s: versão = %q, esperava %q", name, got[name], want)
		}
	}
}
