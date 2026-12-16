package explorer

import (
	"path/filepath"
	"testing"

	"ffresources/testdata/ffx/tempdir"
)

func TestRevealCaminhoInexistenteRetornaErro(t *testing.T) {
	abs := filepath.Join(tempdir.TempDir(t), "nao-existe.txt")
	if err := Reveal(abs); err == nil {
		t.Fatalf("Reveal(%s) = nil, esperado erro para caminho inexistente", abs)
	}
}

func TestRevealCaminhoVazioRetornaErro(t *testing.T) {
	if err := Reveal("  "); err == nil {
		t.Fatal("Reveal(vazio) = nil, esperado erro")
	}
}
