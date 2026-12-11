package common

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirHasFiles(t *testing.T) {
	root := t.TempDir()

	if DirHasFiles(filepath.Join(root, "nao-existe")) {
		t.Fatal("diretório inexistente não tem arquivos")
	}
	if DirHasFiles(root) {
		t.Fatal("diretório vazio não tem arquivos")
	}

	if err := os.MkdirAll(filepath.Join(root, "ffx_ps2", "vazio"), 0o755); err != nil {
		t.Fatal(err)
	}
	if DirHasFiles(root) {
		t.Fatal("só diretórios (mesmo aninhados) não contam como arquivo")
	}

	nested := filepath.Join(root, "ffx_ps2", "vazio", "events")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "ev.bin"), []byte{0x01}, 0o644); err != nil {
		t.Fatal(err)
	}
	if !DirHasFiles(root) {
		t.Fatal("arquivo aninhado deveria contar")
	}
}

func TestDataPlatformDir(t *testing.T) {
	execDir := GetExecDir()
	for _, platform := range ConfigurablePlatforms() {
		want := filepath.Join(execDir, DirData, platform.String())
		if got := DataPlatformDir(platform); got != want {
			t.Fatalf("DataPlatformDir(%s) = %q, quer %q", platform, got, want)
		}
	}
}
