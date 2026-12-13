package appconfig

import (
	"os"
	"path/filepath"
	"testing"
)

// A migração move (não copia) data/steam/partN e mods/steam/partN para as subpastas de
// plataforma. Depois dela o caminho antigo fica vazio.
func TestMigrateLayoutMovesTree(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	for _, part := range []string{"part1", "part2"} {
		if err := os.MkdirAll(filepath.Join(data, part), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(data, part, "marca.bin"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(data, "mods", "part1"), 0o755); err != nil {
		t.Fatal(err)
	}

	if !MigrateLayout(root) {
		t.Fatal("MigrateLayout devolveu false, esperava true (havia o que mover)")
	}

	for _, part := range []string{"part1", "part2"} {
		// O antigo saiu.
		if _, err := os.Stat(filepath.Join(data, part)); !os.IsNotExist(err) {
			t.Errorf("data/%s ainda existe depois da migração", part)
		}
		// O novo tem o conteúdo.
		if _, err := os.Stat(filepath.Join(data, SteamSubdir, part, "marca.bin")); err != nil {
			t.Errorf("data/%s/%s/marca.bin não existe: %v", SteamSubdir, part, err)
		}
	}
	// O mods foi junto.
	if _, err := os.Stat(filepath.Join(data, "mods", SteamSubdir, "part1")); err != nil {
		t.Errorf("mods/%s/part1 não existe: %v", SteamSubdir, err)
	}
	if _, err := os.Stat(filepath.Join(data, "mods", "part1")); !os.IsNotExist(err) {
		t.Error("mods/part1 ainda existe depois da migração")
	}
}

// Segunda execução não tem o que mover: devolve false e não mexe no que já
// está no lugar certo.
func TestMigrateLayoutIdempotent(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	if err := os.MkdirAll(filepath.Join(data, "part1"), 0o755); err != nil {
		t.Fatal(err)
	}

	if !MigrateLayout(root) {
		t.Fatal("primeira migração deveria mover")
	}
	// Marca o conteúdo novo para detectar qualquer mudança indevida.
	novo := filepath.Join(data, SteamSubdir, "part1", "marca.bin")
	if err := os.WriteFile(novo, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	if MigrateLayout(root) {
		t.Error("segunda migração deveria ser no-op")
	}
	got, err := os.ReadFile(novo)
	if err != nil {
		t.Fatalf("conteúdo novo desapareceu: %v", err)
	}
	if string(got) != "original" {
		t.Errorf("conteúdo novo foi alterado: %q", got)
	}
}

// Sem árvore antiga não há migração.
// Migração 1 -> 2: mods/<plat>/edits/** vai para a pasta única
// mods/exports/** — texto ganha _<plat> no nome, images/ preserva o rel
// sem sufixo, colisão não sobrescreve e a segunda execução é no-op.
func TestMigrateExportsLayout(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_MODS", "")
	mods := filepath.Join(root, "data", "mods")
	edits := filepath.Join(mods, "steam", "edits")
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(edits, "resident_all_localizations_US_BR_part1.json"), "texto")
	write(filepath.Join(edits, "images", "part1_u", "gui", "tex.dds"), "img")
	write(filepath.Join(mods, "ps3", "edits", "event_all_localizations_US_BR_part1.json"), "ps3txt")
	// Colisão: destino já existe — o antigo fica e o destino não muda.
	write(filepath.Join(mods, "exports", "resident_all_localizations_US_BR_part1_steam.json"), "já-existe")
	write(filepath.Join(edits, "conflict.json"), "antigo")

	if !MigrateExportsLayout(root) {
		t.Fatal("não moveu nada")
	}
	exports := filepath.Join(mods, "exports")
	got, err := os.ReadFile(filepath.Join(exports, "event_all_localizations_US_BR_part1_ps3.json"))
	if err != nil || string(got) != "ps3txt" {
		t.Fatalf("ps3 migrado = %q, %v", got, err)
	}
	got, err = os.ReadFile(filepath.Join(exports, "images", "part1_u", "gui", "tex.dds"))
	if err != nil || string(got) != "img" {
		t.Fatalf("imagem migrada = %q, %v", got, err)
	}
	got, err = os.ReadFile(filepath.Join(exports, "resident_all_localizations_US_BR_part1_steam.json"))
	if err != nil || string(got) != "já-existe" {
		t.Fatalf("colisão sobrescreveu: %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(edits, "resident_all_localizations_US_BR_part1.json")); err != nil {
		t.Fatalf("arquivo em colisão deveria ficar no lugar antigo: %v", err)
	}
	if _, err := os.Stat(filepath.Join(edits, "conflict.json")); err == nil {
		// conflict.json não colidia: devia ter migrado p/ conflict_steam.json.
		t.Fatal("conflict.json não migrou")
	}
	if MigrateExportsLayout(root) {
		t.Fatal("segunda execução moveu (não idempotente)")
	}
}

func TestMigrateLayoutNoopWithoutLegacyTree(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if MigrateLayout(root) {
		t.Error("migrou sem ter o que mover")
	}
}

// Se o destino já existe, não sobrescreve: o usuário pode ter começado a
// extrair no layout novo.
func TestMigrateLayoutDoesNotOverwrite(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	if err := os.MkdirAll(filepath.Join(data, "part1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "part1", "marca.bin"), []byte("antigo"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(data, SteamSubdir, "part1")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "marca.bin"), []byte("novo"), 0o644); err != nil {
		t.Fatal(err)
	}

	MigrateLayout(root)

	got, err := os.ReadFile(filepath.Join(dst, "marca.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "novo" {
		t.Errorf("destino foi sobrescrito: %q, quer \"novo\"", got)
	}
	// O antigo fica onde estava (não moveria por cima).
	if _, err := os.Stat(filepath.Join(data, "part1", "marca.bin")); err != nil {
		t.Errorf("origem desapareceu sem ter sido movida: %v", err)
	}
}

// As chaves de raiz são uniformes: "<part>|<plataforma>" para as três, e a
// chave antiga "part1" (sem plataforma) não é lida.
func TestRootForUniformKeys(t *testing.T) {
	c := &Config{Roots: map[string]string{
		"part1|steam": "S",
		"part1|ps3":   "P",
		"part1|x360":  "X",
		"part1":       "LEGADO",
	}}
	cases := map[string]string{
		"steam": "S", "win32": "S", "": "S",
		"ps3": "P", "x360": "X",
	}
	for platform, want := range cases {
		if got := c.RootFor("part1", platform); got != want {
			t.Errorf("RootFor(part1, %q) = %q, quer %q", platform, got, want)
		}
	}
	// Legado não é lido: a chave sem plataforma foi aposentada.
	if got := c.RootFor("part1", "steam"); got == "LEGADO" {
		t.Error("ainca l a chave legada \"part1\"")
	}
}

// REGRESSÃO: um junction NUNCA pode ser removido pela migração. O FFX tem
// apps/ffx/bin/data como junction para a rvore do outro projeto; se a
// migrao do FF13 rodasse remover o apontamento, o app perderia o caminho
// para a rvore real (mesmo que o destino esteja em outro drive).
// appsFFXData é a junction real do FFX (árvore de dados do outro projeto),
// usada como caso vivo no teste de regressão.
var appsFFXData = filepath.Join(
	"..", "..", "..", "..", "..", "apps", "ffx", "bin", "data",
)

func TestMigrateLayoutKeepsJunction(t *testing.T) {
	if _, err := os.Lstat(appsFFXData); err != nil {
		t.Skipf("apps/ffx/bin/data ausente: %v", err)
	}
	info, err := os.Lstat(appsFFXData)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 && !isReparsePoint(info) {
		t.Skip("apps/ffx/bin/data no  junction neste ambiente")
	}

	// Simula o exato cenrio perigoso: a raiz  um junction e, depois de
	// mover as parts, ela fica VAZIA. Sem a guarda, removeIfEmpty a
	// removeria.
	junction := t.TempDir()
	real := filepath.Join(junction, "destino-real")
	if err := os.MkdirAll(filepath.Join(real, "part1"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(junction, "data")
	if err := os.Symlink(real, root); err != nil {
		// Sem privilgio para criar junction (modo desenvolvedor/elevao) o
		// cenrio no pode ser montado. A guarda  testada direto abaixo.
		t.Skipf("junction no criada (privilgio): %v", err)
	}

	MigrateLayout(junction)

	// O junction continua de p.
	li, err := os.Lstat(root)
	if err != nil {
		t.Fatalf("junction foi REMOVIDA pela migrao: %v", err)
	}
	if li.Mode()&os.ModeSymlink == 0 && !isReparsePoint(li) {
		t.Error("o apontamento deixou de ser um link")
	}
	// E o destino continua alcanavel por ele.
	if _, err := os.Stat(filepath.Join(root, "steam", "part1")); err != nil {
		t.Errorf("contedo no acessvel pelo junction: %v", err)
	}
}

// A guarda em si: removeIfEmpty no pode remover um link, mesmo vazio.
func TestRemoveIfEmptyKeepsReparsePoint(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "destino")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("link no criado (privilgio): %v", err)
	}

	// Diretrio vazio (nem deveria ser removido) e link vazio: nenhum sai.
	removeIfEmpty(link)
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("link foi REMOVIDO: %v", err)
	}
	if _, err := os.Stat(real); err != nil {
		t.Fatalf("destino do link desapareceu: %v", err)
	}

	// Pasta comum vazia continua sendo removida ( a funo original).
	empty := filepath.Join(root, "vazia")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	removeIfEmpty(empty)
	if _, err := os.Stat(empty); !os.IsNotExist(err) {
		t.Error("pasta vazia comum no foi removida")
	}
}

// Config legado tem as raízes na chave sem plataforma ("part1"), que o código
// não lê. A migração renomeia para "part1|steam" sem perder o caminho.
func TestMigrateRootKeys(t *testing.T) {
	cfg := &Config{Roots: map[string]string{
		"part1":     `D:\Steam\FFXIII`,
		"part2":     `D:\Steam\FFXIII-2`,
		"part3":     `D:\Steam\LR`,
		"part1|ps3": `D:\dump\PS3`,
	}}
	if !MigrateRootKeys(cfg) {
		t.Fatal("MigrateRootKeys devolveu false, esperava true")
	}
	want := map[string]string{
		"part1|steam": `D:\Steam\FFXIII`,
		"part2|steam": `D:\Steam\FFXIII-2`,
		"part3|steam": `D:\Steam\LR`,
		"part1|ps3":   `D:\dump\PS3`,
	}
	if len(cfg.Roots) != len(want) {
		t.Fatalf("raízes: %v, quer %v", cfg.Roots, want)
	}
	for k, v := range want {
		if cfg.Roots[k] != v {
			t.Errorf("raiz %s = %q, quer %q", k, cfg.Roots[k], v)
		}
	}
}

// Segunda execução não tem o que renomear.
func TestMigrateRootKeysIdempotent(t *testing.T) {
	cfg := &Config{Roots: map[string]string{"part1|steam": `D:\Steam`}}
	if MigrateRootKeys(cfg) {
		t.Error("renomeou sem ter chave legada")
	}
	if got := cfg.RootFor("part1", "steam"); got != `D:\Steam` {
		t.Errorf("raiz perdida: %q", got)
	}
}

func TestRootForSetRoundTrip(t *testing.T) {
	c := &Config{Roots: map[string]string{}}
	c.SetRootFor("part2", "ps3", "  /dump/ps3  ")
	if got := c.RootFor("part2", "ps3"); got != "/dump/ps3" {
		t.Errorf("ps3 = %q", got)
	}
	c.SetRootFor("part2", "steam", "/steam")
	if got := c.RootFor("part2", "steam"); got != "/steam" {
		t.Errorf("steam = %q", got)
	}
	// Vazio remove.
	c.SetRootFor("part2", "steam", "")
	if got := c.RootFor("part2", "steam"); got != "" {
		t.Errorf("steam depois de remover = %q", got)
	}
}