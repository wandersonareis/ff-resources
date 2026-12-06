package service

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
)

// TestMain fixa o arquivo de config no APP (apps/ff13/ff13.config.json) para
// que os testes não criem um placeholder no diretório do pacote quando
// procuram a raiz do jogo.
func TestMain(m *testing.M) {
	cfg, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "apps", "ff13", "ff13.config.json"))
	if err == nil {
		_ = os.Setenv(appconfig.EnvPath, cfg)
	}
	os.Exit(m.Run())
}

// enableModsForTest aponta a config para um arquivo temporário com mods
// LIGADOS: o TestMain fixa apps/ff13/ff13.config.json, que deixa
// enableMods=false (o padrão do produto é mods-first). As raízes/binários do
// config do app são herdados para os testes que dependem do fallback entre
// containers.
func enableModsForTest(t *testing.T) {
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

// partDataRoot devolve a pasta data/partN do app (relativa ao package do
// teste, que é a raiz do app ff13).
func partDataRoot(t *testing.T, part string) string {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "..", "apps", "ff13", "bin", "data", part)
	if _, err := os.Stat(dir); err != nil {
		t.Skipf("data/%s ausente: %v", part, err)
	}
	return dir
}

// partModsRoot devolve a pasta mods/partN do app (relativa ao package do
// teste).
func partModsRoot(t *testing.T, part string) string {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "..", "apps", "ff13", "bin", "data", "mods", part)
	if _, err := os.Stat(dir); err != nil {
		t.Skipf("mods/%s ausente: %v", part, err)
	}
	return dir
}

// testGameRoot devolve a raiz de instalação da part lida do ARQUIVO DE CONFIG
// local (ff13.config.json — o mesmo que o app usa). Skippa o teste quando o
// caminho não está configurado ou o jogo não está instalado.
func testGameRoot(t *testing.T, part string) string {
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
