//go:build windows

package explorer

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/testdata/ffx/tempdir"
)

// Caminho inexistente precisa virar erro visível, não uma janela do Explorer
// na pasta padrão da conta.
func TestRevealOnOSRetornaErroParaCaminhoInexistente(t *testing.T) {
	abs := filepath.Join(tempdir.TempDir(t), "nao-existe.dds.phyre")
	if err := revealOnOS(abs, false); err == nil {
		t.Fatalf("revealOnOS(%s) = nil, esperado erro", abs)
	}
}

// Caminho com espaços e `&` precisa chegar inteiro à shell. Só roda quando
// pedido: abre uma janela do Explorer para conferência manual.
func TestRevealOnOSArquivoComEspacosECasosEspeciais(t *testing.T) {
	if os.Getenv("FFX_REVEAL_DEMO") == "" {
		t.Skip("defina FFX_REVEAL_DEMO=1 para abrir o Explorer e conferir a seleção")
	}
	abs := filepath.Join(tempdir.TempDir(t), "FINAL FANTASY FFX&FFX-2 (HD) arquivo de teste.txt")
	if err := os.WriteFile(abs, []byte("x"), 0o644); err != nil {
		t.Fatalf("criando arquivo de teste: %v", err)
	}
	if err := Reveal(abs); err != nil {
		t.Fatalf("Reveal(%s): %v", abs, err)
	}
}
