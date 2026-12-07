package gcm

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// buildContainer monta um container GCM sintético: header de 88 bytes, uma
// string de asset path e o bloco CellGcmTexture na posição informada, com o
// payload (vram) no fim.
func buildContainer(t *testing.T, structAt int, formatByte byte, w, h, mips uint32, payload []byte) []byte {
	t.Helper()
	const dataOffset = 0x200
	buf := make([]byte, dataOffset+len(payload))
	copy(buf[0:4], Magic)
	be := binary.BigEndian
	be.PutUint32(buf[4:8], HeaderSize)
	be.PutUint32(buf[8:12], 0) // namespace (não usado pelo parser)
	be.PutUint32(buf[12:16], PlatformID)
	be.PutUint32(buf[0x48:0x4C], uint32(len(payload)))

	// asset path antes do payload
	copy(buf[0x80:], []byte("PS3Data/test/tex.dds\x00"))

	be.PutUint32(buf[structAt+4:structAt+8], 0x0000AAE4)
	buf[structAt] = formatByte
	buf[structAt+1] = byte(mips)
	buf[structAt+2] = 2 // 2D
	buf[structAt+3] = 0
	be.PutUint16(buf[structAt+8:structAt+10], uint16(w))
	be.PutUint16(buf[structAt+10:structAt+12], uint16(h))
	be.PutUint16(buf[structAt+12:structAt+14], 1)
	be.PutUint16(buf[structAt+14:structAt+16], 0)

	copy(buf[dataOffset:], payload)
	return buf
}

func TestParseDXT5(t *testing.T) {
	payload := bytes.Repeat([]byte{0xAB}, 8*4) // DXT5: 1 byte/px
	buf := buildContainer(t, 0x100, 0x88, 8, 4, 1, payload)

	tx, err := Parse(buf)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if tx.Format != "DXT5" || tx.Width != 8 || tx.Height != 4 || tx.MipLevels != 1 {
		t.Fatalf("metadados inesperados: %+v", tx)
	}
	if !tx.Linear {
		t.Fatal("DXT deveria ser linear")
	}
	if tx.AssetPath != "PS3Data/test/tex.dds" {
		t.Fatalf("asset path = %q", tx.AssetPath)
	}
	if !bytes.Equal(tx.Payload, payload) {
		t.Fatal("payload não bate")
	}
}

func TestParseARGB8SwizzledRoundTrip(t *testing.T) {
	const w, h, bpp = 4, 4, 4
	linear := make([]byte, w*h*bpp)
	for i := range linear {
		linear[i] = byte(i)
	}
	swizzled := MortonSwizzle(linear, w, h, bpp)

	buf := buildContainer(t, 0x100, 0x85, w, h, 1, swizzled) // 0x85 = ARGB8 swizzled
	tx, err := Parse(buf)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if tx.Format != "ARGB8" || tx.Linear {
		t.Fatalf("esperava ARGB8 swizzled: %+v", tx)
	}
	if got := tx.Unswizzled(); !bytes.Equal(got, linear) {
		t.Fatalf("unswizzle não restaurou o linear:\n got=% X\nwant=% X", got, linear)
	}
}

func TestParseARGB8Linear(t *testing.T) {
	payload := bytes.Repeat([]byte{7}, 4*4*4)
	buf := buildContainer(t, 0x100, 0xA5, 4, 4, 1, payload) // 0xA5 = ARGB8 linear
	tx, err := Parse(buf)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !tx.Linear {
		t.Fatal("0xA5 deveria ser linear")
	}
	if got := tx.Unswizzled(); !bytes.Equal(got, payload) {
		t.Fatal("linear não deveria mudar")
	}
}

func TestParseRejectsNonGCM(t *testing.T) {
	buf := buildContainer(t, 0x100, 0x88, 8, 4, 1, make([]byte, 32))
	binary.BigEndian.PutUint32(buf[12:16], 0x44583131) // DX11
	if IsGCM(buf) {
		t.Fatal("IsGCM aceitou DX11")
	}
	if _, err := Parse(buf); err == nil {
		t.Fatal("Parse aceitou DX11")
	}
}

func TestMortonIndexKnownValues(t *testing.T) {
	// Z-order 2x2: (0,0)=0 (1,0)=1 (0,1)=2 (1,1)=3
	cases := []struct{ x, y, want int }{
		{0, 0, 0}, {1, 0, 1}, {0, 1, 2}, {1, 1, 3},
		{2, 0, 4}, {3, 0, 5}, {2, 1, 6}, {3, 1, 7},
	}
	for _, c := range cases {
		if got := MortonIndex(c.x, c.y); got != c.want {
			t.Fatalf("MortonIndex(%d,%d)=%d (want %d)", c.x, c.y, got, c.want)
		}
	}
}
