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
	modPath := filepath.Join(gameFiles, "mods", rel)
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

// TestSharedTextModsFallback cobre o store compartilhado de TEXTO entre
// plataformas: ffx_ps2/ cai no root compartilhado quando não há cópia local,
// o local vence, e imagens (ffx_data/) NUNCA usam o root compartilhado.
func TestSharedTextModsFallback(t *testing.T) {
	gameFiles := tempdir.TempDir(t)
	shared := tempdir.TempDir(t)
	prevRoot, prevShared, prevMods := GameFilesRoot, sharedTextModsRoot, DisableMods
	prevPsarc := ActivePsarc()
	ClosePsarcArchive()
	defer func() {
		GameFilesRoot = prevRoot
		sharedTextModsRoot = prevShared
		DisableMods = prevMods
		SetPsarcArchive(prevPsarc)
	}()

	SetGameFilesRoot(gameFiles)
	SetSharedTextModsRoot(shared)
	SetModsEnabled(true)

	rel := filepath.Join("ffx_ps2", "ffx", "master", "new_uspc", "event", "azit0300.bin")
	sharedFile := filepath.Join(shared, rel)
	if err := os.MkdirAll(filepath.Dir(sharedFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sharedFile, []byte("SHARED"), 0644); err != nil {
		t.Fatal(err)
	}

	acc, err := NewFileAccessor(rel)
	if err != nil {
		t.Fatal(err)
	}
	if !acc.Exists {
		t.Fatal("texto: tradução no root compartilhado não foi encontrada")
	}
	if data, rerr := acc.ReadBytes(); rerr != nil || string(data) != "SHARED" {
		t.Fatalf("leitura do root compartilhado = %q (err %v)", data, rerr)
	}

	// Cópia local vence o root compartilhado.
	localFile := filepath.Join(gameFiles, "mods", rel)
	if err := os.MkdirAll(filepath.Dir(localFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(localFile, []byte("LOCAL"), 0644); err != nil {
		t.Fatal(err)
	}
	acc, err = NewFileAccessor(rel)
	if err != nil {
		t.Fatal(err)
	}
	if data, rerr := acc.ReadBytes(); rerr != nil || string(data) != "LOCAL" {
		t.Fatalf("local deveria vencer: %q (err %v)", data, rerr)
	}

	// Imagem NÃO usa o root compartilhado (DX11 x GCM no mesmo caminho).
	imgRel := filepath.Join("ffx_data", "gamedata", "ps3data", "menu_us", "gcm", "x.dds.phyre")
	imgFile := filepath.Join(shared, imgRel)
	if err := os.MkdirAll(filepath.Dir(imgFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(imgFile, []byte("IMG"), 0644); err != nil {
		t.Fatal(err)
	}
	if acc, err = NewFileAccessor(imgRel); err != nil {
		t.Fatal(err)
	}
	if acc.Exists {
		t.Fatal("imagem não pode vir do root compartilhado de texto")
	}
}

// TestModsPathForSharedText valida o destino de gravação: texto vai para o
// root compartilhado; imagem fica no root da plataforma; CheckWritablePath
// aceita o root compartilhado (é um mods/ por definição).
func TestModsPathForSharedText(t *testing.T) {
	gameFiles := tempdir.TempDir(t)
	prevRoot, prevShared := GameFilesRoot, sharedTextModsRoot
	defer func() {
		GameFilesRoot = prevRoot
		sharedTextModsRoot = prevShared
	}()
	SetGameFilesRoot(gameFiles)
	SetSharedTextModsRoot("")

	textRel := filepath.FromSlash("ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp")
	// Gravação é SEMPRE no mods/ da plataforma; o store compartilhado é
	// somente leitura (charset/estrutura da outra plataforma).
	want := filepath.Join(gameFiles, "mods", textRel)
	if got := ModsPathFor(textRel); !strings.EqualFold(got, want) {
		t.Fatalf("texto: ModsPathFor = %q (esperado %q)", got, want)
	}
	if err := CheckWritablePath(want); err != nil {
		t.Fatalf("gravação no mods/ da plataforma deveria ser aceita: %v", err)
	}

	imgRel := filepath.FromSlash("ffx_data/gamedata/ps3data/x.dds.phyre")
	wantImg := filepath.Join(gameFiles, "mods", imgRel)
	if got := ModsPathFor(imgRel); !strings.EqualFold(got, wantImg) {
		t.Fatalf("imagem: ModsPathFor = %q (esperado %q)", got, wantImg)
	}

	// Dentro da árvore do jogo, fora de mods/, continua bloqueado.
	if err := CheckWritablePath(filepath.Join(gameFiles, "ffx_ps2", "x.bin")); err == nil {
		t.Fatal("gravação em data/ deveria ser bloqueada")
	}
}
