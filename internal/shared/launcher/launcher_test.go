package launcher

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/shared/apppresence"
)

// TestManifestRaizValido valida o manifest.json da raiz do repositorio: e ele
// que guia a tela do launcher, e os campos `exe` tem de bater com os nomes de
// distribuicao gerados pelos builds (apps/ffx/bin/spira.exe, apps/ff13/bin/pulse.exe),
// que o stage:launcher copia para apps/launcher/bin/<id>/<exe>.
func TestManifestRaizValido(t *testing.T) {
	m, err := LoadManifest(filepath.Join("..", "..", "..", "manifest.json"))
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if len(m.Apps) != 2 {
		t.Fatalf("esperava 2 apps no manifest, veio %d", len(m.Apps))
	}

	wantExe := map[string]string{
		"ffx":  "ffx/spira.exe",
		"ff13": "ff13/pulse.exe",
	}
	wantInstanceID := map[string]string{
		"ffx":  apppresence.FFXInstanceID,
		"ff13": apppresence.FF13InstanceID,
	}
	instanceIDs := map[string]bool{}
	for _, app := range m.Apps {
		if app.InstanceID == "" {
			t.Errorf("app %q: sem instance_id", app.ID)
		} else if instanceIDs[app.InstanceID] {
			t.Errorf("instance_id duplicado: %q", app.InstanceID)
		}
		instanceIDs[app.InstanceID] = true
		if want, ok := wantInstanceID[app.ID]; ok && app.InstanceID != want {
			t.Errorf("app %q: instance_id = %q, esperava %q", app.ID, app.InstanceID, want)
		}

		if want, ok := wantExe[app.ID]; ok {
			if app.Exe != want {
				t.Errorf("app %q: exe = %q, esperava %q (nome de distribuicao do build)", app.ID, app.Exe, want)
			}
			if app.Cover == "" {
				t.Errorf("app %q: sem cover", app.ID)
			}
			continue
		}
		t.Errorf("app desconhecido no manifest: %q", app.ID)
	}
}

// TestLoadManifestInvalido garante que um JSON quebrado devolve erro, nao panic.
func TestLoadManifestInvalido(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(path, []byte("{ nao eh json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(path); err == nil {
		t.Fatal("esperava erro para manifest invalido")
	}
}
