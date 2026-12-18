package ykd

import (
	"encoding/binary"
	"testing"
)

// TestWriteSourceRect valida a gravação in-place do retângulo de corte sem
// precisar de fixture: o buffer sintético reproduz o layout do recurso
// (campos em +32/+36/+40/+44).
func TestWriteSourceRect(t *testing.T) {
	data := make([]byte, 96)

	res := &Resource{Type: 0, Offset: 0}
	if err := WriteSourceRect(data, res, 10, 20, 300, 40); err != nil {
		t.Fatalf("Fragment: %v", err)
	}
	get := func(off int) int32 { return int32(binary.LittleEndian.Uint32(data[off : off+4])) }
	if get(32) != 10 || get(36) != 20 || get(40) != 300 || get(44) != 40 {
		t.Fatalf("bytes incorretos: %d %d %d %d", get(32), get(36), get(40), get(44))
	}

	// Extra (5) também tem retângulo; o Offset desloca a escrita.
	if err := WriteSourceRect(data, &Resource{Type: 5, Offset: 8}, 1, 2, 3, 4); err != nil {
		t.Fatalf("Extra: %v", err)
	}
	if got := int32(binary.LittleEndian.Uint32(data[8+40 : 8+44])); got != 3 {
		t.Fatalf("Extra: sourceWidth = %d, esperado 3", got)
	}

	// Full (3) e Empty (1) não têm retângulo no arquivo.
	if err := WriteSourceRect(data, &Resource{Type: 3, Offset: 0}, 0, 0, 1, 1); err == nil {
		t.Fatal("tipo 3 deveria falhar")
	}
	if err := WriteSourceRect(data, &Resource{Type: 1, Offset: 0}, 0, 0, 1, 1); err == nil {
		t.Fatal("tipo 1 deveria falhar")
	}

	// Segmento curto demais não pode ser escrito.
	if err := WriteSourceRect(data[:16], &Resource{Type: 0, Offset: 0}, 0, 0, 1, 1); err == nil {
		t.Fatal("segmento pequeno deveria falhar")
	}
}