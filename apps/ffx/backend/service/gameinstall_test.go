package service

import (
	"ffresources/internal/families/ffx/profile/common"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeGameExeStore struct {
	exe string
}

func (f *fakeGameExeStore) GetGameExeLocation() string { return f.exe }
func (f *fakeGameExeStore) SetGameExeLocation(path string) {
	f.exe = path
}

func fakeValidate(root string) func(*common.Env, string) common.GameInstallValidation {
	return func(_ *common.Env, path string) common.GameInstallValidation {
		if path == "" {
			return common.GameInstallValidation{OK: true}
		}
		ok := strings.HasPrefix(path, root)
		return common.GameInstallValidation{
			Exe:        path,
			Root:       root,
			Configured: true,
			OK:         ok,
		}
	}
}

func TestEnsureDetectsWhenEmpty(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "FFX.exe"), []byte("exe"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	store := &fakeGameExeStore{}
	svc := NewGameInstallService(store)
	svc.locateAll = func(uint32) []string { return []string{root} }
	svc.validate = fakeValidate(root)

	svc.EnsureGameInstallResolved()

	want := filepath.Join(root, "FFX.exe")
	if store.exe != want {
		t.Fatalf("exe = %q, queria %q", store.exe, want)
	}
}

func TestEnsureKeepsValidAndSwitchesInvalid(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "FFX.exe"), []byte("exe"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	valid := filepath.Join(root, "FFX.exe")

	// Válido: não troca.
	store := &fakeGameExeStore{exe: valid}
	svc := NewGameInstallService(store)
	svc.locateAll = func(uint32) []string { return []string{root} }
	svc.validate = fakeValidate(root)
	svc.EnsureGameInstallResolved()
	if store.exe != valid {
		t.Fatalf("válido foi trocado: %q", store.exe)
	}

	// Inválido: troca pelo detectado.
	invalid := filepath.Join(t.TempDir(), "FFX.exe")
	store = &fakeGameExeStore{exe: invalid}
	svc = NewGameInstallService(store)
	svc.locateAll = func(uint32) []string { return []string{root} }
	svc.validate = fakeValidate(root)
	svc.EnsureGameInstallResolved()
	if store.exe != valid {
		t.Fatalf("inválido não foi trocado: %q", store.exe)
	}
}

func TestEnsureKeepsInvalidWithoutCandidate(t *testing.T) {
	invalid := filepath.Join(t.TempDir(), "FFX.exe")
	store := &fakeGameExeStore{exe: invalid}
	svc := NewGameInstallService(store)
	svc.locateAll = func(uint32) []string { return nil }
	svc.validate = func(_ *common.Env, path string) common.GameInstallValidation {
		return common.GameInstallValidation{Exe: path, Configured: true, OK: false, Errors: []string{"invalido"}}
	}

	svc.EnsureGameInstallResolved()
	if store.exe != invalid {
		t.Fatalf("inválido deveria ser mantido: %q", store.exe)
	}
}

func TestDetectAndApplyOnlyPersistsValidCandidate(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "FFX.exe"), []byte("exe"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	store := &fakeGameExeStore{}
	svc := NewGameInstallService(store)
	svc.locateAll = func(uint32) []string { return []string{root} }
	svc.validate = fakeValidate(root)

	got := svc.DetectAndApplyGameInstall()
	if !got.Found {
		t.Fatalf("detecção não encontrou: %+v", got)
	}
	if store.exe != filepath.Join(root, "FFX.exe") {
		t.Fatalf("exe = %q", store.exe)
	}
}
