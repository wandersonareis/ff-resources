package config

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
)

// SetGameRoot grava a raiz da part no MESMO arquivo local e normaliza o id;
// string vazia remove a entrada (a instalação é opcional).
func TestSetGameRootPersistsPerPart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ff13.config.json")
	t.Setenv(appconfig.EnvPath, path)
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	if err := SetGameRoot("part2", `D:\Jogo 2`); err != nil {
		t.Fatalf("SetGameRoot: %v", err)
	}
	cfg, _, err := appconfig.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.RootFor("part2", "steam"); got != `D:\Jogo 2` {
		t.Fatalf("raiz do part2: %q", got)
	}
	// O Placeholder/legado gravava na chave sem plataforma; ela não é lida.
	if got := cfg.Root("part2"); got == `D:\Jogo 2` {
		t.Fatal("escreveu na chave sem plataforma em vez de \"part2|steam\"")
	}

	// Id desconhecido cai no part1 (mesma normalização do app).
	if err := SetGameRoot("lixo", `D:\Jogo 1`); err != nil {
		t.Fatalf("SetGameRoot (id inválido): %v", err)
	}
	cfg, _, err = appconfig.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.RootFor("part1", "steam"); got != `D:\Jogo 1` {
		t.Fatalf("raiz do part1: %q", got)
	}

	// Vazio remove: o campo volta a "não configurado".
	if err := SetGameRoot("part2", ""); err != nil {
		t.Fatalf("SetGameRoot (vazio): %v", err)
	}
	cfg, _, err = appconfig.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.RootFor("part2", "steam"); got != "" {
		t.Fatalf("raiz do part2 deveria ter sido removida: %q", got)
	}
}

// Sem os campos no arquivo, os idiomas caem nos defaults históricos us/br.
func TestLanguageDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ff13.config.json")
	t.Setenv(appconfig.EnvPath, path)

	if got := DefaultLanguage(); got != "us" {
		t.Fatalf("DefaultLanguage default = %q, queria us", got)
	}
	if got := TargetLanguage(); got != "br" {
		t.Fatalf("TargetLanguage default = %q, queria br", got)
	}
}

// O source persiste e é validado contra o catálogo; o target aceita qualquer
// código de duas letras (não é um idioma do jogo).
func TestSetLanguages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ff13.config.json")
	t.Setenv(appconfig.EnvPath, path)

	if err := SetDefaultLanguage("jp"); err != nil {
		t.Fatalf("SetDefaultLanguage(jp): %v", err)
	}
	if got := DefaultLanguage(); got != "jp" {
		t.Fatalf("DefaultLanguage = %q, queria jp", got)
	}
	if err := SetDefaultLanguage("zz"); err == nil {
		t.Fatal("SetDefaultLanguage(zz) deveria falhar (fora do catálogo)")
	}
	for _, removed := range []string{"ck", "uk", "ru"} {
		if err := SetDefaultLanguage(removed); err == nil {
			t.Errorf("SetDefaultLanguage(%s) deveria falhar (fora do source)", removed)
		}
	}

	if err := SetTargetLanguage("RU"); err != nil {
		t.Fatalf("SetTargetLanguage(RU): %v", err)
	}
	if got := TargetLanguage(); got != "ru" {
		t.Fatalf("TargetLanguage = %q, queria ru", got)
	}
	if err := SetTargetLanguage("rus"); err == nil {
		t.Fatal("SetTargetLanguage(rus) deveria falhar (não são 2 letras)")
	}
}

// Config antiga com ck/uk/ru (removidos do seletor) cai para us em vez de
// esconder todo o conteúdo do app.
func TestRemovedSourceFallsBackToUS(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ff13.config.json")
	t.Setenv(appconfig.EnvPath, path)
	if err := os.WriteFile(path, []byte(`{"defaultLanguage":"ru"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DefaultLanguage(); got != "us" {
		t.Fatalf("DefaultLanguage = %q, queria us", got)
	}
}
