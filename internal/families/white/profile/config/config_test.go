package config

import (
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
	if got := cfg.Root("part2"); got != `D:\Jogo 2` {
		t.Fatalf("raiz do part2: %q", got)
	}

	// Id desconhecido cai no part1 (mesma normalização do app).
	if err := SetGameRoot("lixo", `D:\Jogo 1`); err != nil {
		t.Fatalf("SetGameRoot (id inválido): %v", err)
	}
	cfg, _, err = appconfig.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.Root("part1"); got != `D:\Jogo 1` {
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
	if got := cfg.Root("part2"); got != "" {
		t.Fatalf("raiz do part2 deveria ter sido removida: %q", got)
	}
}
