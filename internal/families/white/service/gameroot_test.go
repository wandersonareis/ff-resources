package service

import (
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/config"
)

// TestSetActivePartFeedsSnapshot confere que a part ativa é estado de
// EXECUÇÃO do backend: a aba principal manda a part e o ConfigSnapshot a
// devolve (é o que a janela de config usa para mostrar a instalação certa).
func TestSetActivePartFeedsSnapshot(t *testing.T) {
	svc := New()
	t.Cleanup(func() { svc.SetActivePart("part1") })

	svc.SetActivePart("part3")
	if got := svc.ConfigSnapshot().GameVersion; got != "part3" {
		t.Errorf("gameVersion: %q, quer %q", got, "part3")
	}

	// O id é normalizado: part desconhecida cai no part1.
	svc.SetActivePart("lixo")
	if got := svc.ConfigSnapshot().GameVersion; got != "part1" {
		t.Errorf("gameVersion (id inválido): %q, quer %q", got, "part1")
	}
}

// TestActivePartDefault confere o default: sem nenhum aviso da aba, a part
// ativa é o part1.
func TestActivePartDefault(t *testing.T) {
	session := config.NewSession()
	session.SetActivePart("")
	if got := session.ActivePart(); got != "part1" {
		t.Errorf("ActivePart: %q, quer %q", got, "part1")
	}
}

// TestConfigSnapshotCarriesPlatform confere que o snapshot do config usado
// pelo store da UI leva a plataforma ativa: sem isso o eco AppConfigChanged
// não atualiza o platform-store das outras janelas.
func TestConfigSnapshotCarriesPlatform(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(t.TempDir(), "ff13.config.json"))
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(t.TempDir(), "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(t.TempDir(), "mods"))
	t.Cleanup(func() { _ = config.SetPlatform("win32") })

	for _, platform := range []string{"ps3", "x360", "win32"} {
		if err := config.SetPlatform(platform); err != nil {
			t.Fatalf("SetPlatform(%q): %v", platform, err)
		}
		if got := (Service{}).ConfigSnapshot().Platform; got != platform {
			t.Errorf("ConfigSnapshot().Platform = %q, quer %q", got, platform)
		}
	}
}
