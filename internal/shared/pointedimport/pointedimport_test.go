package pointedimport

import (
	"os"
	"path/filepath"
	"testing"
)

// TestOutputPathConvention: o destino é <pasta do binário>/imported/<basename
// real> — a pasta é reaproveitável para todos os importados da mesma origem.
func TestOutputPathConvention(t *testing.T) {
	got := OutputPath(filepath.Join("C:", "jogo", "part1", "veffs.us.win32.xfv"))
	want := filepath.Join("C:", "jogo", "part1", DirName, "veffs.us.win32.xfv")
	if got != want {
		t.Fatalf("OutputPath = %q, esperado %q", got, want)
	}
	if DirFor(filepath.Join("C:", "jogo", "veffs.us.win32.xfv")) !=
		filepath.Join("C:", "jogo", DirName) {
		t.Fatal("DirFor deveria ser a pasta imported/ ao lado do binário")
	}
}

// TestWriteCreatesFolderAndOverwrites: a pasta imported/ é criada na gravação
// e reimportar (mesmo nome) sobrescreve a cópia anterior.
func TestWriteCreatesFolderAndOverwrites(t *testing.T) {
	work := t.TempDir()
	bin := filepath.Join(work, "part1", "tex.dds")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Write(bin, []byte("importado-1")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	target := OutputPath(bin)
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("lendo destino: %v", err)
	}
	if string(got) != "importado-1" {
		t.Fatalf("conteúdo = %q", got)
	}
	// A fonte NÃO é tocada.
	if src, _ := os.ReadFile(bin); string(src) != "original" {
		t.Fatal("a fonte foi alterada pela gravação")
	}

	if err := Write(bin, []byte("importado-2")); err != nil {
		t.Fatalf("re-Write: %v", err)
	}
	if got, _ := os.ReadFile(target); string(got) != "importado-2" {
		t.Fatalf("reimportar deveria sobrescrever: %q", got)
	}
}

// TestWriteNamedRename: nomes renomeados (imagem direta .png que recebe um
// .dds) gravam com o nome pedido, DENTRO do imported/.
func TestWriteNamedRename(t *testing.T) {
	work := t.TempDir()
	bin := filepath.Join(work, "tex.png")
	if err := WriteNamed(bin, "tex.dds", []byte("dds")); err != nil {
		t.Fatalf("WriteNamed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(work, DirName, "tex.dds")); err != nil {
		t.Fatalf("destino renomeado ausente: %v", err)
	}
}

// TestWriteNamedRejectsBadNames: traversal e separadores são recusados — o
// destino nunca sai do imported/ do binário.
func TestWriteNamedRejectsBadNames(t *testing.T) {
	work := t.TempDir()
	for _, bad := range []string{"", ".", "..", `a\b`, "a/b"} {
		if err := WriteNamed(filepath.Join(work, "tex.dds"), bad, []byte("x")); err == nil {
			t.Fatalf("nome %q deveria ser recusado", bad)
		}
	}
}
