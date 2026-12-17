package servicetest

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
)

// O config de teste é DERIVADO do config do app (roots/binários/idiomas
// herdados — os testes dependentes de instalação continuam funcionando), mas
// a plataforma e o enableMods são CRAVADOS no baseline da suíte: o usuário
// pode estar com o app em ps3 e com mods ligados, e isso não pode tornar os
// testes não-determinísticos.
func TestWriteTestConfigPinsPlatformAndMods(t *testing.T) {
	appDir := t.TempDir()
	appCfgPath := filepath.Join(appDir, appconfig.FileName)
	appCfg := &appconfig.Config{
		Roots:           map[string]string{"part1|steam": `D:\Jogo XIII`},
		Binaries:        map[string]string{"x": `D:\bin`},
		Platform:        "ps3", // estado vivo do app — NÃO pode vazar
		DefaultLanguage: "us",
	}
	appCfg.EnableMods = boolPtr(true) // idem
	if err := appconfig.Save(appCfgPath, appCfg); err != nil {
		t.Fatal(err)
	}

	path, err := writeTestConfigFrom(appCfgPath)
	if err != nil {
		t.Fatalf("writeTestConfigFrom: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(path)) })
	t.Setenv(appconfig.EnvPath, path)

	got, _, err := appconfig.Load()
	if err != nil {
		t.Fatalf("Load do config de teste: %v", err)
	}
	if p := got.PlatformName(); p != "win32" {
		t.Errorf("plataforma = %q, queria win32 (pin da suíte)", p)
	}
	if got.EnableModsEnabled() {
		t.Error("enableMods deveria estar desligado no config de teste")
	}
	if got.RootFor("part1", "steam") != `D:\Jogo XIII` {
		t.Errorf("roots não herdados: %v", got.Roots)
	}
	if got.Binary("x") != `D:\bin` {
		t.Errorf("binários não herdados: %v", got.Binaries)
	}
	if got.LayoutVersion != appconfig.CurrentLayoutVersion {
		t.Errorf("layoutVersion = %d, queria %d (Load não migra nada)", got.LayoutVersion, appconfig.CurrentLayoutVersion)
	}
}

// Config do app ausente (clone limpo): o config de teste ainda é criado, com
// roots vazios (os testes dependentes de instalação pulam) e o pin mantido.
func TestWriteTestConfigMissingAppConfig(t *testing.T) {
	path, err := writeTestConfigFrom(filepath.Join(t.TempDir(), "nao-existe.json"))
	if err != nil {
		t.Fatalf("writeTestConfigFrom: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(path)) })
	t.Setenv(appconfig.EnvPath, path)

	got, _, err := appconfig.Load()
	if err != nil {
		t.Fatalf("Load do config de teste: %v", err)
	}
	if p := got.PlatformName(); p != "win32" {
		t.Errorf("plataforma = %q, queria win32", p)
	}
	if len(got.Roots) != 0 {
		t.Errorf("roots = %v, queria vazio sem config do app", got.Roots)
	}
}

func boolPtr(b bool) *bool { return &b }
