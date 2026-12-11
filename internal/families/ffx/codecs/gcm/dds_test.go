package gcm

import (
	"bytes"
	"testing"
)

func TestExtractToDDSToPackRoundTripDXT5(t *testing.T) {
	payload := make([]byte, 8*4) // DXT5: 1 byte/px
	for i := range payload {
		payload[i] = byte(i)
	}
	original := buildContainer(t, 0x100, 0x88, 8, 4, 1, payload)

	tx, err := Parse(original)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	dds, err := tx.ExtractToDDS()
	if err != nil {
		t.Fatalf("ExtractToDDS: %v", err)
	}
	if string(dds[0:4]) != "DDS " || string(dds[84:88]) != "DXT5" {
		t.Fatalf("header DDS inesperado: magic=%q fourCC=%q", string(dds[0:4]), string(dds[84:88]))
	}
	format, w, h, levels, err := parseDDS(dds)
	if err != nil || format != "DXT5" || w != 8 || h != 4 || levels != 1 {
		t.Fatalf("parseDDS = %q %dx%d m%d, err=%v", format, w, h, levels, err)
	}

	packed, err := PackDDS(original, dds)
	if err != nil {
		t.Fatalf("PackDDS: %v", err)
	}
	if !bytes.Equal(packed, original) {
		t.Fatal("round-trip DXT5 não devolveu o container original")
	}
}

func TestExtractToDDSToPackRoundTripARGB8Swizzled(t *testing.T) {
	const w, h, bpp = 4, 4, 4
	linear := make([]byte, w*h*bpp)
	for i := range linear {
		linear[i] = byte(i * 7)
	}
	swizzled := MortonSwizzle(linear, w, h, bpp)
	original := buildContainer(t, 0x100, 0x85, w, h, 1, swizzled) // 0x85 = ARGB8 swizzled

	tx, err := Parse(original)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	dds, err := tx.ExtractToDDS()
	if err != nil {
		t.Fatalf("ExtractToDDS: %v", err)
	}
	if !bytes.Equal(dds[128:], linear) {
		t.Fatal("payload do DDS não foi desembaralhado")
	}
	packed, err := PackDDS(original, dds)
	if err != nil {
		t.Fatalf("PackDDS: %v", err)
	}
	if !bytes.Equal(packed, original) {
		t.Fatal("round-trip ARGB8 swizzled não devolveu o container original")
	}
}

func TestPackDDSRejectsFormatMismatch(t *testing.T) {
	tx := buildContainer(t, 0x100, 0x88, 8, 4, 1, make([]byte, 8*4)) // DXT5
	tx2 := buildContainer(t, 0x100, 0x88, 8, 4, 1, make([]byte, 8*4))
	parsed, err := Parse(tx2)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	dds, err := parsed.ExtractToDDS()
	if err != nil {
		t.Fatalf("ExtractToDDS: %v", err)
	}
	copy(dds[84:88], "DXT1") // muda o formato do DDS
	if _, err := PackDDS(tx, dds); err == nil {
		t.Fatal("PackDDS aceitou formato diferente do container")
	}
}

func TestPackDDSRejectsDimensionChange(t *testing.T) {
	original := buildContainer(t, 0x100, 0x88, 8, 4, 1, make([]byte, 8*4))
	tx, err := Parse(original)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	dds, err := tx.ExtractToDDS()
	if err != nil {
		t.Fatalf("ExtractToDDS: %v", err)
	}
	// muda a largura no header DDS de 8 para 16
	dds[16] = 16
	if _, err := PackDDS(original, dds); err == nil {
		t.Fatal("PackDDS aceitou dimensões diferentes")
	}
}
