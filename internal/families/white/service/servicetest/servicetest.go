// Package servicetest concentra o apoio aos testes do domínio White: o
// TestMain comum (config local do app), as raízes de fixture e os helpers de
// arquivo.
//
// Os pacotes de teste ficam um nível abaixo de white/service, então as
// relativas daqui apontam cinco níveis acima (a raiz do monorepo).
package servicetest

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/common"
)

// repoRoot é a raiz do monorepo: sobe a partir do diretório do pacote até
// achar o go.mod (o teste roda com CWD no diretório do pacote de teste).
var repoRoot = findRepoRoot()

// findRepoRoot procura o go.mod subindo a árvore a partir do CWD.
func findRepoRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return filepath.Join("..", "..", "..", "..", "..")
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return filepath.Join("..", "..", "..", "..", "..")
		}
		dir = parent
	}
}

// Main é o TestMain dos pacotes de domínio: fixa o arquivo de config no app
// (apps/ff13/ff13.config.json) para que os testes não criem um placeholder no
// diretório do pacote quando procuram a raiz do jogo.
func Main(m *testing.M) {
	cfg, err := filepath.Abs(filepath.Join(repoRoot, "apps", "ff13", "ff13.config.json"))
	if err == nil {
		_ = os.Setenv(appconfig.EnvPath, cfg)
	}
	os.Exit(m.Run())
}

// EnableMods aponta a config para um arquivo temporário com mods LIGADOS: o
// Main fixa apps/ff13/ff13.config.json, que deixa enableMods=false (o padrão
// do produto é mods-first). As raízes/binários do config do app são herdados
// para os testes que dependem do fallback entre containers.
func EnableMods(t *testing.T) {
	t.Helper()
	enabled := true
	cfg := &appconfig.Config{EnableMods: &enabled}
	if appCfg, _, err := appconfig.Load(); err == nil && appCfg != nil {
		cfg.Roots = appCfg.Roots
		cfg.Binaries = appCfg.Binaries
		cfg.DefaultLanguage = appCfg.DefaultLanguage
		cfg.TargetLanguage = appCfg.TargetLanguage
	}
	path := filepath.Join(t.TempDir(), appconfig.FileName)
	if err := appconfig.Save(path, cfg); err != nil {
		t.Fatalf("salvar config de teste: %v", err)
	}
	t.Setenv(appconfig.EnvPath, path)
}

// PartDataRoot devolve a pasta data/partN do app.
// PartDataRoot devolve a pasta apps/ff13/bin/data/<part> do fixture do app.
// Pasta AUSENTE ou VAZIA skipa o teste: bin/data é o runtime do app e outro
// teste pode ter criado a pasta sem conteúdo (sem a árvore do jogo não há o
// que ler).
func PartDataRoot(t *testing.T, part string) string {
	t.Helper()
	dir := filepath.Join(repoRoot, "apps", "ff13", "bin", "data", "steam", part)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("data/steam/%s ausente: %v", part, err)
	}
	if len(entries) == 0 {
		t.Skipf("data/steam/%s vazio (fixture ausente)", part)
	}
	return dir
}

// PartModsRoot devolve a pasta mods/partN do app.
func PartModsRoot(t *testing.T, part string) string {
	t.Helper()
	dir := filepath.Join(repoRoot, "apps", "ff13", "bin", "data", "mods", "steam", part)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("mods/steam/%s ausente: %v", part, err)
	}
	if len(entries) == 0 {
		t.Skipf("mods/steam/%s vazio (fixture ausente)", part)
	}
	return dir
}

// TestGameRoot devolve a raiz de instalação da part lida do ARQUIVO DE CONFIG
// local (ff13.config.json — o mesmo que o app usa). Skippa o teste quando o
// caminho não está configurado ou o jogo não está instalado.
func TestGameRoot(t *testing.T, part string) string {
	t.Helper()
	cfg, path, err := appconfig.Load()
	if err != nil {
		t.Skipf("config invalida (%s): %v", path, err)
	}
	root := cfg.Root(part)
	if root == "" {
		t.Skipf("config sem raiz para %s (%s)", part, path)
	}
	if _, err := os.Stat(root); err != nil {
		t.Skipf("jogo %s nao instalado em %s: %v", part, root, err)
	}
	return root
}

// PlatformDataRoot cria a raiz de dados/mods JÁ com a subpasta da plataforma
// ativa (data/steam, mods/steam, ...) e devolve o caminho pronto para uso.
//
// O layout é data/<plataforma>/... e mods/<plataforma>/..., então um teste
// que escreve direto na raiz temporária estaria no caminho antigo — daí este
// helper existir em vez de cada teste repetir o Join com DataSubdir.
func PlatformDataRoot(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(TempDir(t), common.DataSubdir(common.CurrentPlatform()))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("criando raiz da plataforma: %v", err)
	}
	return dir
}

// tempDirCleanupAttempts é o nº de retentativas ao remover o temp dir:
// 20 tentativas espaçadas de 25ms (~500ms) para o Windows liberar o
// "delete pendente" de arquivo recém-gravado (antivírus/indexador).
const tempDirCleanupAttempts = 20

// TempDir cria um diretório temporário e registra a remoção. A remoção é
// feita em retentativas porque no Windows um arquivo recém-gravado pode ficar
// em "delete pendente" por alguns instantes (antivírus/indexador) e o rmdir
// falha com "directory is not empty" — o que derrubaria o teste sem que nada
// estivesse errado.
func TempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "white-test-")
	if err != nil {
		t.Fatalf("temp dir: %v", err)
	}
	t.Cleanup(func() {
		for range tempDirCleanupAttempts {
			if err := os.RemoveAll(dir); err == nil {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
	})
	return dir
}

// WriteFile grava um arquivo criando a pasta.
func WriteFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// SetupInsertEnv monta uma instalação sintética (jogo + mods + data
// temporários) e devolve as raízes. Usado pelos testes de inserção no
// filelist e pelos que exportam a partir dela.
//
// Não invalida cache de propósito: quem chama decide (o apoio aqui não pode
// importar os pacotes de domínio, sob pena de fechar ciclo com os testes).
func SetupInsertEnv(t *testing.T) (gameRoot, modsRoot string) {
	t.Helper()
	base := TempDir(t)
	gameRoot = filepath.Join(base, "game")
	modsRoot = filepath.Join(base, "mods")
	dataRoot := filepath.Join(base, "data")
	// mods e data levam a subpasta da plataforma (layout data/<plataforma>).
	sub := common.DataSubdir(common.CurrentPlatform())
	for _, dir := range []string{
		filepath.Join(gameRoot, "white_data", "sys"),
		filepath.Join(gameRoot, "white_data", "zone"),
		filepath.Join(modsRoot, sub, "part1"),
		filepath.Join(dataRoot, sub, "part1"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("FF_RESOURCES_GAME_ROOT", gameRoot)
	t.Setenv("FF_RESOURCES_MODS", modsRoot)
	t.Setenv("FF_RESOURCES_DATA", dataRoot)
	return gameRoot, modsRoot
}
