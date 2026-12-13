package common

import (
	"ffresources/testdata/ffx/tempdir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestResolvePathModsFirst valida a preferência mods-first da resolução de
// caminhos: com mods habilitado, um arquivo presente em mods/<rel> vence o
// de <gamefiles>/<rel>; sem mods (ou arquivo ausente em mods), cai para o
// original de data.
func TestResolvePathModsFirst(t *testing.T) {
	gameFiles := tempdir.TempDir(t)
	prevRoot, prevMods := GameFilesRoot, DisableMods
	GameFilesRoot = gameFiles
	defer func() {
		GameFilesRoot = prevRoot
		DisableMods = prevMods
	}()

	rel := filepath.Join("ffx_ps2", "ffx", "master", "new_uspc", "menu", "macrodic.dcp")
	modPath := ModsPathFor(rel)
	dataPath := filepath.Join(gameFiles, rel)
	if err := os.MkdirAll(filepath.Dir(modPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dataPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modPath, []byte("MODS"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dataPath, []byte("DATA"), 0644); err != nil {
		t.Fatal(err)
	}

	SetModsEnabled(true)
	acc, err := NewFileAccessor(rel)
	if err != nil {
		t.Fatalf("NewFileAccessor: %v", err)
	}
	if got, err := os.ReadFile(acc.ResolvedPath); err != nil || string(got) != "MODS" {
		t.Fatalf("com mods habilitado, deve resolver para mods/: got %q (err %v)", got, err)
	}

	// Ausente em mods → cai para data.
	if err := os.Remove(modPath); err != nil {
		t.Fatal(err)
	}
	acc2, err := NewFileAccessor(rel)
	if err != nil {
		t.Fatalf("NewFileAccessor fallback: %v", err)
	}
	if got, err := os.ReadFile(acc2.ResolvedPath); err != nil || string(got) != "DATA" {
		t.Fatalf("fallback para data: got %q (err %v)", got, err)
	}

	// Mods desabilitado → sempre data, mesmo com o arquivo presente em mods.
	if err := os.WriteFile(modPath, []byte("MODS"), 0644); err != nil {
		t.Fatal(err)
	}
	SetModsEnabled(false)
	acc3, err := NewFileAccessor(rel)
	if err != nil {
		t.Fatalf("NewFileAccessor com mods off: %v", err)
	}
	if got, err := os.ReadFile(acc3.ResolvedPath); err != nil || string(got) != "DATA" {
		t.Fatalf("com mods desabilitado, deve ler data/: got %q (err %v)", got, err)
	}
}

func TestSetModsEnabled(t *testing.T) {
	prev := DisableMods
	defer func() { DisableMods = prev }()

	SetModsEnabled(true)
	if !AreModsEnabled() {
		t.Fatal("SetModsEnabled(true) deve habilitar AreModsEnabled")
	}
	SetModsEnabled(false)
	if AreModsEnabled() {
		t.Fatalf("SetModsEnabled(false) deve desabilitar AreModsEnabled")
	}
}

// TestModsLayoutPerPlatform cobre o layout por plataforma: o overlay da
// plataforma ativa (<mods>/<plataforma>/<rel>) vence; o layout ANTIGO
// (<gamefiles>/mods/<rel>) continua legível SÓ no Steam — no PS3 o mesmo
// caminho guardaria bytes de outra plataforma.
func TestModsLayoutPerPlatform(t *testing.T) {
	gameFiles := tempdir.TempDir(t)
	prevRoot, prevPlatform, prevMods := GameFilesRoot, CurrentPlatform(), DisableMods
	defer func() {
		GameFilesRoot = prevRoot
		SetCurrentPlatform(prevPlatform)
		DisableMods = prevMods
	}()
	SetGameFilesRoot(gameFiles)
	SetModsRoot("")
	SetModsEnabled(true)
	SetCurrentPlatform(PlatformSteam)

	rel := filepath.Join("ffx_ps2", "ffx", "master", "new_uspc", "event", "azit0300.bin")
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	read := func() string {
		t.Helper()
		acc, err := NewFileAccessor(rel)
		if err != nil {
			t.Fatalf("NewFileAccessor: %v", err)
		}
		if !acc.Exists {
			return ""
		}
		data, rerr := acc.ReadBytes()
		if rerr != nil {
			t.Fatalf("ReadBytes: %v", rerr)
		}
		return string(data)
	}

	// Steam: o subtree da plataforma vence e o layout antigo é o fallback.
	write(ModsPathFor(rel), "STEAM")
	if got := read(); got != "STEAM" {
		t.Fatalf("subtree do Steam = %q", got)
	}
	write(filepath.Join(gameFiles, ModsFolderName, rel), "LEGADO")
	if got := read(); got != "STEAM" {
		t.Fatalf("o subtree da plataforma deve vencer o legado: %q", got)
	}

	// PS3: só o subtree do PS3 é lido — nem o Steam novo nem o legado.
	write(ModsPathFor(rel), "PS3")
	SetCurrentPlatform(PlatformPS3)
	write(ModsPathFor(rel), "PS3")
	if got := read(); got != "PS3" {
		t.Fatalf("subtree do PS3 = %q", got)
	}
	// Sem arquivo no PS3, o legado do Steam NÃO é lido.
	if err := os.Remove(ModsPathFor(rel)); err != nil {
		t.Fatal(err)
	}
	if got := read(); got != "" {
		t.Fatalf("PS3 não pode ler o mods legado do Steam: %q", got)
	}
}

// TestModsRootPerPlatform valida o destino de gravação e as raízes
// compartilhadas: binários e exports por plataforma; translated/ e images/
// compartilhados. CheckWritablePath aceita o ModsRoot mesmo fora da árvore
// do jogo (a árvore pode ser somente leitura).
func TestModsRootPerPlatform(t *testing.T) {
	gameFiles := tempdir.TempDir(t)
	modsRoot := tempdir.TempDir(t)
	prevRoot, prevPlatform := GameFilesRoot, CurrentPlatform()
	defer func() {
		GameFilesRoot = prevRoot
		SetModsRoot("")
		SetModsExportsRoot("")
		SetCurrentPlatform(prevPlatform)
	}()
	SetGameFilesRoot(gameFiles)
	SetModsRoot(modsRoot)
	SetCurrentPlatform(PlatformPS3)

	if got, want := ModsRoot(), modsRoot; got != want {
		t.Fatalf("ModsRoot = %q (esperado %q)", got, want)
	}
	textRel := filepath.FromSlash("ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp")
	if got, want := ModsPathFor(textRel), filepath.Join(modsRoot, "ps3", textRel); got != want {
		t.Fatalf("ModsPathFor = %q (esperado %q)", got, want)
	}
	if got, want := ModsExportsDir(), filepath.Join(modsRoot, ModsExportsDirName); got != want {
		t.Fatalf("ModsExportsDir = %q (esperado %q, sem subpasta de plataforma)", got, want)
	}
	if got, want := ModsImagesRoot(), filepath.Join(modsRoot, ModsImagesDir); got != want {
		t.Fatalf("ModsImagesRoot = %q (esperado %q)", got, want)
	}
	if got, want := DefaultTranslatedDir(ModsRoot()), filepath.Join(modsRoot, ModsTranslatedDir); got != want {
		t.Fatalf("translated = %q (esperado %q)", got, want)
	}

	// ModsRoot fora da árvore do jogo: gravável; data/ continua bloqueado.
	if err := CheckWritablePath(ModsPathFor(textRel)); err != nil {
		t.Fatalf("gravação no ModsRoot deveria ser aceita: %v", err)
	}
	if err := CheckWritablePath(filepath.Join(gameFiles, "ffx_ps2", "x.bin")); err == nil {
		t.Fatal("gravação em data/ deveria ser bloqueada")
	}

	// Sem ModsLocation, a raiz deriva de <gamefiles>/mods.
	SetModsRoot("")
	if got, want := ModsRoot(), filepath.Join(gameFiles, ModsFolderName); got != want {
		t.Fatalf("ModsRoot default = %q (esperado %q)", got, want)
	}
	if got := strings.ToLower(ModsDirFor()); !strings.HasSuffix(got, filepath.Join(ModsFolderName, "ps3")) {
		t.Fatalf("ModsDirFor sem ModsRoot custom = %q", got)
	}
}

// No NSW os binários vão para <mods>/nsw/<TITLE_ID>/romfs/<rel> (prefixo
// obrigatório do overlay solto); exports continua na pasta única exports
// (a plataforma vai no nome do arquivo) e as demais plataformas não
// ganham prefixo nenhum.
func TestModsPathForNSWTitleRomfs(t *testing.T) {
	modsRoot := tempdir.TempDir(t)
	prevRoot, prevPlatform := GameFilesRoot, CurrentPlatform()
	defer func() {
		GameFilesRoot = prevRoot
		SetModsRoot("")
		SetModsExportsRoot("")
		SetCurrentPlatform(prevPlatform)
		SetNSWTitleSegmentFromPath("") // volta ao fallback constante
	}()
	SetGameFilesRoot(tempdir.TempDir(t))
	SetModsRoot(modsRoot)
	SetCurrentPlatform(PlatformNSW)

	textRel := filepath.FromSlash("ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp")
	want := filepath.Join(modsRoot, "nsw", NSWTitleID, "romfs", textRel)
	if got := ModsPathFor(textRel); got != want {
		t.Fatalf("ModsPathFor NSW (fallback) = %q (esperado %q)", got, want)
	}
	if got, want := ModsDirFor(), filepath.Join(modsRoot, "nsw", NSWTitleID, "romfs"); got != want {
		t.Fatalf("ModsDirFor NSW = %q (esperado %q)", got, want)
	}
	if got, want := ModsExportsDir(), filepath.Join(modsRoot, ModsExportsDirName); got != want {
		t.Fatalf("ModsExportsDir NSW = %q (esperado %q, sem título/romfs nem subpasta nsw)", got, want)
	}
	if err := CheckWritablePath(want); err != nil {
		t.Fatalf("binário do NSW deveria ser gravável: %v", err)
	}

	// Origem com outro título: o overlay acompanha a pasta do dump.
	SetNSWTitleSegmentFromPath(filepath.Join("D:", "dump", "0100ABCDEF012345", "romfs"))
	want = filepath.Join(modsRoot, "nsw", "0100ABCDEF012345", "romfs", textRel)
	if got := ModsPathFor(textRel); got != want {
		t.Fatalf("ModsPathFor NSW (título da origem) = %q (esperado %q)", got, want)
	}

	// Fora do NSW o segmento volta a ser o simples da plataforma.
	SetCurrentPlatform(PlatformSteam)
	if got, want := ModsPathFor(textRel), filepath.Join(modsRoot, "steam", textRel); got != want {
		t.Fatalf("ModsPathFor steam = %q (esperado %q)", got, want)
	}
}

// A raiz de exportação do config é GLOBAL e ÚNICA (o mesmo caminho nas
// plataformas); ModsExportsDir a devolve sem subpasta — a plataforma vai
// no nome do arquivo.
func TestModsExportsRootOverride(t *testing.T) {
	modsRoot := tempdir.TempDir(t)
	exportsRoot := tempdir.TempDir(t)
	prevRoot, prevPlatform := GameFilesRoot, CurrentPlatform()
	defer func() {
		GameFilesRoot = prevRoot
		SetModsRoot("")
		SetModsExportsRoot("")
		SetCurrentPlatform(prevPlatform)
	}()
	SetGameFilesRoot(tempdir.TempDir(t))
	SetModsRoot(modsRoot)
	SetCurrentPlatform(PlatformPS3)

	SetModsExportsRoot(exportsRoot)
	if got := ModsExportsDir(); got != exportsRoot {
		t.Fatalf("ModsExportsDir = %q (esperado %q, sem subpasta)", got, exportsRoot)
	}

	SetCurrentPlatform(PlatformPS4)
	if got := ModsExportsDir(); got != exportsRoot {
		t.Fatalf("ModsExportsDir ps4 = %q (esperado %q, a mesma raiz)", got, exportsRoot)
	}

	SetModsExportsRoot("")
	if got, want := ModsExportsDir(), filepath.Join(modsRoot, ModsExportsDirName); got != want {
		t.Fatalf("ModsExportsDir default = %q (esperado %q)", got, want)
	}
}
