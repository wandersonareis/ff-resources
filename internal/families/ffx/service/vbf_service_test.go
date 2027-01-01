package services

// Teste de integração do navegador contra os .vbf REAIS do jogo (pulado
// quando a máquina não tem a instalação): cobre o caminho completo
// descoberta → abertura → listagem → matcher, sem decodificar conteúdo
// (isso exige a árvore data/ extraída, que é justamente o que pode faltar).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/testdata/ffx/tempdir"
)

const realGameDir = `D:\Steam\steamapps\common\FINAL FANTASY FFX&FFX-2 HD Remaster`

func TestVbfNavegador_ContraOsContainersReais(t *testing.T) {
	vbfFile := filepath.Join(realGameDir, "data", "FFX_Data.vbf")
	if _, err := os.Stat(vbfFile); err != nil {
		t.Skipf("container do jogo ausente: %s", vbfFile)
	}

	env := common.NewEnv(common.EnvConfig{
		Root:            tempdir.TempDir(t),
		Platform:        common.PlatformSteam,
		Version:         common.GameVersionFFX,
		ModsEnabled:     true,
		GameExeLocation: filepath.Join(realGameDir, "FFX.exe"),
	})
	t.Cleanup(env.Close)

	svc := NewMetadataServiceForEnv(env, nil)

	roots, err := svc.ListVbfRoots()
	if err != nil {
		t.Fatalf("ListVbfRoots: %v", err)
	}
	// A pasta do jogo tem os dois containers principais (e pode ter mais,
	// ex.: metamenu.vbf) — o que importa é que sejam todos legíveis.
	if len(roots) < 2 {
		t.Fatalf("achou só %d raízes, esperava ao menos 2: %+v", len(roots), roots)
	}
	for _, r := range roots {
		if r.Entries <= 0 || r.Size <= 0 {
			t.Errorf("%s: índice/tamanho zerado (%d, %d)", r.Name, r.Entries, r.Size)
		}
	}

	byName := map[string]common.VbfRoot{}
	for _, r := range roots {
		byName[r.Name] = r
	}
	ffx, okFfx := byName["FFX_Data.vbf"]
	ffx2, okFfx2 := byName["FFX2_Data.vbf"]
	if !okFfx || !okFfx2 {
		t.Fatalf("raízes inesperadas: %+v", roots)
	}
	if ffx.Version != "ffx" || ffx2.Version != "ffx2" {
		t.Errorf("versões derivadas erradas: %s / %s", ffx.Version, ffx2.Version)
	}

	// Raiz do container: só diretórios, e os conhecidos estão lá.
	rootNodes, err := svc.ListVbfDir(ffx.Path, "")
	if err != nil {
		t.Fatalf("ListVbfDir(raiz): %v", err)
	}
	if len(rootNodes) == 0 {
		t.Fatal("raiz do .vbf vazia")
	}
	names := map[string]bool{}
	for _, n := range rootNodes {
		if !n.IsDir {
			t.Errorf("raiz devolveu arquivo solto: %s", n.Name)
		}
		names[n.Name] = true
	}
	for _, want := range []string{"ffx_data", "ffx_ps2"} {
		if !names[want] {
			t.Errorf("raiz sem o diretório %s (tem: %v)", want, names)
		}
	}

	// Descida até um evento conhecido, conferindo o matcher no caminho.
	dir := "ffx_ps2/ffx/master/new_uspc/event/obj_ps3/zn"
	dirs, err := svc.ListVbfDir(ffx.Path, dir)
	if err != nil {
		t.Fatalf("ListVbfDir(%s): %v", dir, err)
	}
	var evDir string
	for _, n := range dirs {
		if n.IsDir && n.Name == "znkd1400" {
			evDir = n.Path
		}
	}
	if evDir == "" {
		t.Fatalf("pasta znkd1400 não apareceu em %s (%d nós)", dir, len(dirs))
	}

	files, err := svc.ListVbfDir(ffx.Path, evDir)
	if err != nil {
		t.Fatalf("ListVbfDir(%s): %v", evDir, err)
	}
	if len(files) == 0 {
		t.Fatalf("pasta do evento vazia: %s", evDir)
	}
	hit := false
	for _, n := range files {
		if n.IsDir || n.Name != "znkd1400.bin" {
			continue
		}
		hit = true
		if n.Kind != KindEvents {
			t.Errorf("kind = %q, queria %q", n.Kind, KindEvents)
		}
		if n.ID != "znkd1400" {
			t.Errorf("id = %q, queria %q", n.ID, "znkd1400")
		}
		if n.Version != "ffx" {
			t.Errorf("version = %q, queria %q", n.Version, "ffx")
		}
		if n.Size == 0 {
			t.Error("tamanho do arquivo zerado")
		}
	}
	if !hit {
		t.Errorf("znkd1400.bin não apareceu em %s", evDir)
	}

	// Um arquivo FORA do escopo continua na árvore, sem kind — é o gatilho
	// do aviso "não suportado" no clique.
	off, err := svc.ListVbfDir(ffx.Path, "version_config")
	if err != nil {
		t.Fatalf("ListVbfDir(version_config): %v", err)
	}
	for _, n := range off {
		if n.Kind != "" {
			t.Errorf("version_config/%s foi marcado como kind %q", n.Name, n.Kind)
		}
	}

	// Conteúdo de verdade: um texto e uma textura decodificados de CADA
	// container de conteúdo (FFX e FFX-2), sem árvore data/ extraída.
	assertVbfTextAndImage(t, svc, ffx.Path, common.GameVersionFFX)
	assertVbfTextAndImage(t, svc, ffx2.Path, common.GameVersionFFX2)
}

// assertVbfTextAndImage abre um texto e uma textura reais do container pelo
// mesmo caminho que a sidebar usa (matchVbfPath → GetVbf*), conferindo que o
// conteúdo decodifica — não só que o índice lista.
func assertVbfTextAndImage(t *testing.T, svc *MetadataService, vbfPath string, version common.GameVersion) {
	t.Helper()
	a, err := vbfArchiveFor(svc.env(), vbfPath)
	if err != nil {
		t.Fatalf("abrir %s: %v", filepath.Base(vbfPath), err)
	}
	var textPath, imagePath string
	for _, p := range a.Paths() {
		tgt, ok := matchVbfPath(filepath.Base(vbfPath), p)
		if !ok || tgt.Version != version {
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
		t.Fatalf("%s: sem evento (%q) ou textura (%q)", filepath.Base(vbfPath), textPath, imagePath)
	}
	entry, err := svc.GetVbfTextEntry(vbfPath, textPath, "")
	if err != nil {
		t.Fatalf("%s: GetVbfTextEntry(%s): %v", filepath.Base(vbfPath), textPath, err)
	}
	if len(entry.Rows) == 0 {
		t.Fatalf("%s: texto %s veio sem rows", filepath.Base(vbfPath), textPath)
	}
	image, err := svc.GetVbfImageEntry(vbfPath, imagePath)
	if err != nil {
		t.Fatalf("%s: GetVbfImageEntry(%s): %v", filepath.Base(vbfPath), imagePath, err)
	}
	if image.Width == 0 || len(image.PNGData) == 0 {
		t.Fatalf("%s: textura %s veio vazia: %+v", filepath.Base(vbfPath), imagePath, image)
	}
}

// Fase G: mods/ órfão (sem contraparte no container) gera UM alerta por
// estado; mods/ em dia não gera nada; e arquivos de export/tradução em
// mods/ não contam como jogo.
func TestCheckVbfSync_AvisaUmaVezPorEstado(t *testing.T) {
	vbfFile := filepath.Join(realGameDir, "data", "FFX_Data.vbf")
	if _, err := os.Stat(vbfFile); err != nil {
		t.Skipf("container do jogo ausente: %s", vbfFile)
	}

	env := common.NewEnv(common.EnvConfig{
		Root:            tempdir.TempDir(t),
		Platform:        common.PlatformSteam,
		Version:         common.GameVersionFFX,
		ModsEnabled:     true,
		GameExeLocation: filepath.Join(realGameDir, "FFX.exe"),
	})
	t.Cleanup(env.Close)

	roots, err := NewMetadataServiceForEnv(env, nil).ListVbfRoots()
	if err != nil {
		t.Fatalf("ListVbfRoots: %v", err)
	}
	var ffx common.VbfRoot
	for _, r := range roots {
		if r.Name == "FFX_Data.vbf" {
			ffx = r
		}
	}
	if ffx.Path == "" {
		t.Fatal("FFX_Data.vbf não apareceu")
	}
	a, err := vbfArchiveFor(env, ffx.Path)
	if err != nil {
		t.Fatalf("abrir container: %v", err)
	}

	// Um caminho que JÁ existe no container, para o caso "em dia".
	var real string
	for _, p := range a.Paths() {
		if strings.HasSuffix(strings.ToLower(p), ".bin") {
			real = p
			break
		}
	}
	if real == "" {
		t.Fatal("nenhum .bin no container")
	}

	writeTreeFile(t, filepath.Join(env.ModsDirFor(), filepath.FromSlash(real)), []byte("ok"))
	writeTreeFile(t, filepath.Join(env.ModsDirFor(), "nao_existe_no_container.bin"), []byte("orfao"))
	writeTreeFile(t, filepath.Join(env.ModsDirFor(), "exports", "qualquer.json"), []byte("{}"))
	writeTreeFile(t, filepath.Join(env.ModsDirFor(), "translated", "qualquer.bin"), []byte("x"))

	fake := &fakeNotifier{}
	svc := NewMetadataServiceForEnv(env, fake)

	svc.checkVbfSync(env, roots)
	if len(fake.warns) != 1 {
		t.Fatalf("alertas = %d, esperava 1: %v", len(fake.warns), fake.warns)
	}
	if !strings.Contains(fake.warns[0], "sem contraparte") {
		t.Errorf("mensagem sem a frase esperada: %q", fake.warns[0])
	}
	if !strings.Contains(fake.warns[0], "nao_existe_no_container.bin") {
		t.Errorf("mensagem sem o caminho do órfão: %q", fake.warns[0])
	}
	if strings.Contains(fake.warns[0], "qualquer.json") ||
		strings.Contains(fake.warns[0], "exports/") {
		t.Errorf("artefato de export entrou no alerta: %q", fake.warns[0])
	}

	// Mesmo estado, nova listagem: não repete o toast.
	svc.checkVbfSync(env, roots)
	if len(fake.warns) != 1 {
		t.Fatalf("toast repetido: %v", fake.warns)
	}

	// Estado novo (outro órfão) → novo alerta.
	writeTreeFile(t, filepath.Join(env.ModsDirFor(), "outro_orfao.bin"), []byte("orfao2"))
	svc.checkVbfSync(env, roots)
	if len(fake.warns) != 2 {
		t.Fatalf("alerta de estado novo ausente: %v", fake.warns)
	}

	// Estado limpo → só o diagnóstico, sem alerta.
	if err := os.RemoveAll(filepath.Join(env.ModsDirFor(), "nao_existe_no_container.bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(env.ModsDirFor(), "outro_orfao.bin")); err != nil {
		t.Fatal(err)
	}
	svc.checkVbfSync(env, roots)
	if len(fake.warns) != 2 {
		t.Fatalf("alerta indevido com mods/ em dia: %v", fake.warns)
	}
}

// writeTreeFile cria o arquivo (e os diretórios) no caminho dado.
func writeTreeFile(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestContainerPathPrefixes(t *testing.T) {
	got := containerPathPrefixes([]string{
		"ffx_ps2/ffx/master/new_uspc/event/azit0300/azit0300.bin",
		"common_data/ffx_ps2/ffx/master/new_uspc/event/azit0300/azit0300.bin",
		"common_data/ffx_ps2/ffx/master/new_uspc/battle/btl/bsil05_00/bsil05_00.bin",
		"metamenu/gamedata/ps3data/x.dds.phyre",
	})
	want := []string{"common_data/", "metamenu/"}
	if len(got) != len(want) {
		t.Fatalf("prefixos = %v, esperado %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("prefixos = %v, esperado %v", got, want)
		}
	}
}

// Arquivo em mods/ com contraparte na árvore data/ não é órfão mesmo quando
// não existe em nenhum container .vbf.
func TestCheckVbfSync_DataTreeCounterpartNotOrphan(t *testing.T) {
	vbfFile := filepath.Join(realGameDir, "data", "FFX_Data.vbf")
	if _, err := os.Stat(vbfFile); err != nil {
		t.Skipf("container do jogo ausente: %s", vbfFile)
	}
	root := tempdir.TempDir(t)
	env := common.NewEnv(common.EnvConfig{
		Root:            root,
		Platform:        common.PlatformSteam,
		Version:         common.GameVersionFFX,
		ModsEnabled:     true,
		GameExeLocation: filepath.Join(realGameDir, "FFX.exe"),
	})
	t.Cleanup(env.Close)
	svc := NewMetadataServiceForEnv(env, nil)
	roots, err := svc.ListVbfRoots()
	if err != nil {
		t.Fatalf("ListVbfRoots: %v", err)
	}

	const rel = "ffx_ps2/ffx/master/new_uspc/data_apenas/arquivo.bin"
	writeTreeFile(t, filepath.Join(root, filepath.FromSlash(rel)), []byte("data"))
	writeTreeFile(t, filepath.Join(env.ModsDirFor(), filepath.FromSlash(rel)), []byte("mods"))

	fake := &fakeNotifier{}
	NewMetadataServiceForEnv(env, fake).checkVbfSync(env, roots)
	if len(fake.warns) != 0 {
		t.Fatalf("contraparte em data/ não pode gerar alerta: %v", fake.warns)
	}
}

// fakeNotifier captura os avisos emitidos pelos services.
type fakeNotifier struct {
	warns []string
	infos []string
}

func (f *fakeNotifier) Notify(_ Severity, message string) { f.infos = append(f.infos, message) }
func (f *fakeNotifier) NotifyError(err error)             { f.infos = append(f.infos, err.Error()) }
func (f *fakeNotifier) NotifyInfo(message string)         { f.infos = append(f.infos, message) }
func (f *fakeNotifier) NotifyWarn(message string)         { f.warns = append(f.warns, message) }
func (f *fakeNotifier) NotifySuccess(message string)      { f.infos = append(f.infos, message) }

// O caminho que o frontend usa ao clicar numa folha: decode SOB DEMANDA de
// um arquivo de TEXTO e de uma TEXTURA direto do container — em memória,
// sem extrair nada para disco e sem escrever no .vbf.
func TestVbfEntradas_ContraOsContainersReais(t *testing.T) {
	vbfFile := filepath.Join(realGameDir, "data", "FFX_Data.vbf")
	if _, err := os.Stat(vbfFile); err != nil {
		t.Skipf("container do jogo ausente: %s", vbfFile)
	}

	env := common.NewEnv(common.EnvConfig{
		Root:            tempdir.TempDir(t),
		Platform:        common.PlatformSteam,
		Version:         common.GameVersionFFX,
		ModsEnabled:     true,
		GameExeLocation: filepath.Join(realGameDir, "FFX.exe"),
	})
	t.Cleanup(env.Close)

	svc := NewMetadataServiceForEnv(env, nil)
	roots, err := svc.ListVbfRoots()
	if err != nil {
		t.Fatalf("ListVbfRoots: %v", err)
	}
	var ffx common.VbfRoot
	for _, r := range roots {
		if r.Name == "FFX_Data.vbf" {
			ffx = r
		}
	}
	if ffx.Path == "" {
		t.Fatal("FFX_Data.vbf não apareceu")
	}
	ffx2 := common.VbfRoot{}
	for _, r := range roots {
		if r.Name == "FFX2_Data.vbf" {
			ffx2 = r
		}
	}
	if ffx2.Path == "" {
		t.Fatal("FFX2_Data.vbf não apareceu")
	}

	// ---- TEXTO: o evento que a navegação do outro teste descobriu ----
	const evDir = "ffx_ps2/ffx/master/new_uspc/event/obj_ps3/zn/znkd1400"
	entry, err := svc.GetVbfTextEntry(ffx.Path, evDir+"/znkd1400.bin", "znkd1400")
	if err != nil {
		t.Fatalf("GetVbfTextEntry: %v", err)
	}
	if len(entry.Rows) == 0 {
		t.Fatal("evento sem rows")
	}
	orig, translated := 0, 0
	for _, r := range entry.Rows {
		if len(r.Original) > 0 {
			orig++
		}
		if len(r.Text) > 0 {
			translated++
		}
	}
	if orig == 0 {
		t.Fatal("coluna Original vazia: o original não veio do container")
	}
	if translated == 0 {
		t.Fatal("nenhuma row com texto: o estado atual não veio do container")
	}
	// O app lê o container, não o escreve: a comparação acima é de leitura.

	// ---- IMAGEM: a primeira .dds.phyre que o app sabe servir ----
	a, err := vbfArchiveFor(env, ffx.Path)
	if err != nil {
		t.Fatalf("abrir container: %v", err)
	}
	decoded, tried := 0, 0
	for _, p := range a.Paths() {
		if tried >= 15 {
			break
		}
		if !strings.HasSuffix(strings.ToLower(p), ".dds.phyre") {
			continue
		}
		tgt, ok := matchVbfPath(filepath.Base(ffx.Path), p)
		if !ok || tgt.Kind != KindImages {
			continue
		}
		tried++
		img, ierr := svc.GetVbfImageEntry(ffx.Path, p)
		if ierr != nil {
			continue // nem toda textura do container decoda (formato distinto)
		}
		if !strings.HasPrefix(img.PNGData, "data:image/") {
			t.Errorf("%s: pré-visualização sem data URL (%q)", p, img.PNGData)
		}
		if img.Metadata.ID == "" {
			t.Errorf("%s: metadata.id vazio", p)
		}
		if img.Width == 0 || img.Height == 0 {
			t.Errorf("%s: dimensões zeradas (%dx%d)", p, img.Width, img.Height)
		}
		decoded++
		break
	}
	if decoded == 0 {
		t.Fatalf("nenhuma das %d texturas candidatas decodificou", tried)
	}

	// ---- FFX2_Data.vbf: o mesmo par texto + textura na outra árvore ----
	a2, err := vbfArchiveFor(env, ffx2.Path)
	if err != nil {
		t.Fatalf("abrir FFX2_Data.vbf: %v", err)
	}
	var text2, img2 string
	for _, p := range a2.Paths() {
		tgt, ok := matchVbfPath(filepath.Base(ffx2.Path), p)
		if !ok || tgt.Version != common.GameVersionFFX2 {
			continue
		}
		if text2 == "" && tgt.Kind == KindEvents {
			text2 = p
		}
		if img2 == "" && tgt.Kind == KindImages {
			img2 = p
		}
		if text2 != "" && img2 != "" {
			break
		}
	}
	if text2 == "" || img2 == "" {
		t.Fatalf("FFX2_Data.vbf sem texto (%q) ou textura (%q)", text2, img2)
	}
	entry2, err := svc.GetVbfTextEntry(ffx2.Path, text2, "")
	if err != nil {
		t.Fatalf("GetVbfTextEntry(ffx2 %s): %v", text2, err)
	}
	if len(entry2.Rows) == 0 {
		t.Fatalf("texto ffx2 %s veio sem rows", text2)
	}
	image2, err := svc.GetVbfImageEntry(ffx2.Path, img2)
	if err != nil {
		t.Fatalf("GetVbfImageEntry(ffx2 %s): %v", img2, err)
	}
	if image2.Width == 0 || image2.PNGData == "" {
		t.Fatalf("textura ffx2 %s veio vazia: %+v", img2, image2)
	}
}

// Os containers de CONTEÚDO são os dois que a tradução usa (um por versão).
// A sidebar mostra todos os .vbf — metamenu.vbf e companhia incluídos; este
// predicado só decide quem vem primeiro e o que a validação exige.
func TestIsContentVbf_SoOsDoisDeConteudo(t *testing.T) {
	for _, name := range []string{"FFX_Data.vbf", "ffx_data.vbf", "FFX2_Data.vbf", "ffx2_data.vbf"} {
		if !isContentVbf(name) {
			t.Errorf("%s deveria entrar na sidebar", name)
		}
	}
	for _, name := range []string{"metamenu.vbf", "Metamenu.VBF", "FFX_Data.vbf.bak", "outro.vbf"} {
		if isContentVbf(name) {
			t.Errorf("%s não deveria entrar na sidebar", name)
		}
	}
}
