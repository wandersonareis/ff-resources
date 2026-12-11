package ddsphyre

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// buildGCM monta um container GCM sintético (header 88 BE, string de asset
// path e CellGcmTexture em 0x100; payload no fim).
func buildGCM(t *testing.T, formatByte byte, w, h uint32, payload []byte) []byte {
	t.Helper()
	const dataOffset = 0x200
	const structAt = 0x100
	buf := make([]byte, dataOffset+len(payload))
	copy(buf[0:4], "PHYR")
	be := binary.BigEndian
	be.PutUint32(buf[4:8], 88)
	be.PutUint32(buf[12:16], 0x47434D00)
	be.PutUint32(buf[0x48:0x4C], uint32(len(payload)))
	copy(buf[0x80:], []byte("PS3Data/teste/tex.dds\x00"))
	buf[structAt] = formatByte
	buf[structAt+1] = 1 // 1 nível
	buf[structAt+2] = 2 // 2D
	be.PutUint16(buf[structAt+8:structAt+10], uint16(w))
	be.PutUint16(buf[structAt+10:structAt+12], uint16(h))
	be.PutUint16(buf[structAt+12:structAt+14], 1)
	copy(buf[dataOffset:], payload)
	return buf
}

func TestParseGCMDispatch(t *testing.T) {
	raw := buildGCM(t, 0x88, 8, 4, bytes.Repeat([]byte{0xAB}, 8*4))

	if !IsPhyre(raw) {
		t.Fatal("IsPhyre recusou GCM")
	}
	tx, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if tx.Platform != "GCM" || tx.Format != "DXT5" || tx.Width != 8 || tx.Height != 4 {
		t.Fatalf("metadados GCM inesperados: %+v", tx)
	}
	if tx.AssetPath != "PS3Data/teste/tex.dds" {
		t.Fatalf("asset path = %q", tx.AssetPath)
	}
	dds, err := tx.ExtractToDDS()
	if err != nil {
		t.Fatalf("ExtractToDDS: %v", err)
	}
	if string(dds[0:4]) != "DDS " || string(dds[84:88]) != "DXT5" {
		t.Fatalf("DDS GCM inesperado: magic=%q fourCC=%q", string(dds[0:4]), string(dds[84:88]))
	}
	packed, err := PackDDS(raw, dds)
	if err != nil {
		t.Fatalf("PackDDS: %v", err)
	}
	if !bytes.Equal(packed, raw) {
		t.Fatal("round-trip GCM via ddsphyre não devolveu o container original")
	}
	off, err := dataOffsetOf(raw)
	if err != nil || off != tx.DataOffset {
		t.Fatalf("dataOffsetOf GCM = %d/%v (esperado %d)", off, err, tx.DataOffset)
	}
}
