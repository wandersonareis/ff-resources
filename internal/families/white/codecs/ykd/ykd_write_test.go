package ykd

import (
	"encoding/binary"
	"math"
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

func TestWriteResourceViewRefAndPosition(t *testing.T) {
	data := make([]byte, 128)

	res := &Resource{Type: 0, Offset: 8}
	if err := WriteResourceView(data, res, 33, 17); err != nil {
		t.Fatalf("WriteResourceView: %v", err)
	}
	if got := int32(binary.LittleEndian.Uint32(data[8+48 : 8+52])); got != 33 {
		t.Fatalf("viewWidth = %d, esperado 33", got)
	}
	if got := int32(binary.LittleEndian.Uint32(data[8+52 : 8+56])); got != 17 {
		t.Fatalf("viewHeight = %d, esperado 17", got)
	}
	if err := WriteResourceView(data, &Resource{Type: 3, Offset: 0}, 1, 1); err == nil {
		t.Fatal("tipo 3 deveria falhar em WriteResourceView")
	}

	ref := &ResourceRef{ResourceIndex: 10, Offset: 24}
	if err := WriteResourceRef(data, ref, 77); err != nil {
		t.Fatalf("WriteResourceRef: %v", err)
	}
	if got := int32(binary.LittleEndian.Uint32(data[24:28])); got != 77 || ref.ResourceIndex != 77 {
		t.Fatalf("ref = %d (campo %d), esperado 77", got, ref.ResourceIndex)
	}
	if err := WriteResourceRef(data, &ResourceRef{Offset: 126}, 1); err == nil {
		t.Fatal("ref fora do segmento deveria falhar")
	}

	block := &Block{Offset: 0}
	if err := WriteBlockPosition(data, block, 123.5, -4.25); err != nil {
		t.Fatalf("WriteBlockPosition: %v", err)
	}
	if got := math.Float32frombits(binary.LittleEndian.Uint32(data[48:52])); got != 123.5 {
		t.Fatalf("position.x = %v, esperado 123.5", got)
	}
	if got := math.Float32frombits(binary.LittleEndian.Uint32(data[52:56])); got != -4.25 {
		t.Fatalf("position.y = %v, esperado -4.25", got)
	}
	if block.Position[0] != 123.5 || block.Position[1] != -4.25 {
		t.Fatalf("block.Position não atualizado: %v", block.Position)
	}
}
