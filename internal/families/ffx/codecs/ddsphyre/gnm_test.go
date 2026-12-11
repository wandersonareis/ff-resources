package ddsphyre

import (
	"bytes"
	"testing"
)

func linearPayload(elements, size int) []byte {
	out := make([]byte, elements*size)
	for i := 0; i < elements; i++ {
		for j := 0; j < size; j++ {
			out[i*size+j] = byte(i*31 + j*7)
		}
	}
	return out
}

func TestGnmSwizzleMortonTile(t *testing.T) {
	const w, h = 32, 32 // 8×8 blocos DXT5 = um tile completo
	payload := linearPayload(64, 16)
	sw, err := gnmSwizzle(payload, w, h, 0, FormatDXT5)
	if err != nil {
		t.Fatalf("gnmSwizzle: %v", err)
	}
	if len(sw) != len(payload) {
		t.Fatalf("tamanho = %d (esperado %d)", len(sw), len(payload))
	}
	// Morton 8×8: stream 1 = (1,0) = linear 1; stream 2 = (0,1) = linear 8;
	// stream 4 = (2,0) = linear 2.
	for stream, linear := range map[int]int{1: 1, 2: 8, 4: 2, 6: 10} {
		if !bytes.Equal(sw[stream*16:(stream+1)*16], payload[linear*16:(linear+1)*16]) {
			t.Fatalf("stream %d deveria ser o elemento linear %d", stream, linear)
		}
	}
	un, err := gnmUnswizzle(sw, w, h, 0, FormatDXT5)
	if err != nil {
		t.Fatalf("gnmUnswizzle: %v", err)
	}
	if !bytes.Equal(un, payload) {
		t.Fatal("round-trip swizzle→unswizzle divergiu")
	}
}

func TestGnmPartialTile(t *testing.T) {
	// 24×16 px = 6×4 blocos: o segundo tile da direita tem 2 blocos de
	// largura e o de baixo 4 de altura (sem padding no payload).
	const w, h = 24, 16
	payload := linearPayload(6*4, 16)
	sw, err := gnmSwizzle(payload, w, h, 0, FormatDXT5)
	if err != nil {
		t.Fatalf("gnmSwizzle: %v", err)
	}
	if len(sw) != len(payload) {
		t.Fatalf("tamanho com tile parcial = %d (esperado %d)", len(sw), len(payload))
	}
	un, err := gnmUnswizzle(sw, w, h, 0, FormatDXT5)
	if err != nil {
		t.Fatalf("gnmUnswizzle: %v", err)
	}
	if !bytes.Equal(un, payload) {
		t.Fatal("round-trip com tile parcial divergiu")
	}
}

func TestGnmMipsChain(t *testing.T) {
	// 8×8 DXT5: base 2×2 blocos (64 B) + mip 1×1 bloco (16 B) = 80 B.
	n, err := gnmChainSize(8, 8, 1, FormatDXT5)
	if err != nil {
		t.Fatalf("gnmChainSize: %v", err)
	}
	if n != 80 {
		t.Fatalf("gnmChainSize = %d (esperado 80)", n)
	}
	payload := linearPayload(5, 16)
	sw, err := gnmSwizzle(payload, 8, 8, 1, FormatDXT5)
	if err != nil {
		t.Fatalf("gnmSwizzle: %v", err)
	}
	un, err := gnmUnswizzle(sw, 8, 8, 1, FormatDXT5)
	if err != nil {
		t.Fatalf("gnmUnswizzle: %v", err)
	}
	if !bytes.Equal(un, payload) {
		t.Fatal("round-trip com mips divergiu")
	}
}

func TestGnmDXT1BlockSize(t *testing.T) {
	// DXT1 é 8 bytes por bloco (não 16 como DXT3/5/BC5).
	n, err := gnmChainSize(8, 8, 0, FormatDXT1)
	if err != nil {
		t.Fatalf("gnmChainSize: %v", err)
	}
	if n != 32 {
		t.Fatalf("DXT1 8×8 = %d bytes (esperado 32 = 2×2 blocos × 8)", n)
	}
	payload := linearPayload(4, 8)
	sw, err := gnmSwizzle(payload, 8, 8, 0, FormatDXT1)
	if err != nil {
		t.Fatalf("gnmSwizzle: %v", err)
	}
	un, err := gnmUnswizzle(sw, 8, 8, 0, FormatDXT1)
	if err != nil {
		t.Fatalf("gnmUnswizzle: %v", err)
	}
	if !bytes.Equal(un, payload) {
		t.Fatal("round-trip DXT1 divergiu")
	}
}

func TestGnmRejectsUnknownFormatAndShortPayload(t *testing.T) {
	if _, err := gnmUnswizzle(make([]byte, 32), 32, 32, 0, "BC7"); err == nil {
		t.Fatal("formato desconhecido aceito")
	}
	if _, err := gnmUnswizzle(make([]byte, 8), 32, 32, 0, FormatDXT5); err == nil {
		t.Fatal("payload curto aceito")
	}
	if _, err := gnmSwizzle(make([]byte, 8), 32, 32, 0, FormatDXT5); err == nil {
		t.Fatal("payload DDS curto aceito no swizzle")
	}
}
