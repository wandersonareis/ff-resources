package service

import (
	"encoding/binary"
	"testing"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
)

// testGTEXSection builds a section with a SEDB header + GTEX + one/three mip
// table entries. It is enough for SectionGTEX/ParseMipInfoTable.
func testGTEXSection(format imgbcore.GTEXFormat, width, height uint16, mips uint8, mipSize uint32) []byte {
	section := make([]byte, 48+20+int(mips)*8)
	binary.LittleEndian.PutUint32(section[0:4], imgbcore.SectionMagic)
	binary.LittleEndian.PutUint32(section[4:8], imgbcore.SectionTypeTxb)
	binary.BigEndian.PutUint32(section[8:12], 1)
	binary.BigEndian.PutUint32(section[16:20], uint32(len(section)))
	copy(section[48:52], "GTEX")
	h := 52
	section[h+0] = 1 // version
	section[h+1] = 0
	section[h+2] = byte(format)
	section[h+3] = mips
	section[h+4] = 0
	section[h+5] = byte(imgbcore.GTEXTypeClassic)
	binary.BigEndian.PutUint16(section[h+6:h+8], width)
	binary.BigEndian.PutUint16(section[h+8:h+10], height)
	binary.BigEndian.PutUint16(section[h+10:h+12], 1)
	binary.BigEndian.PutUint32(section[h+12:h+16], 20)
	table := 68
	for i := 0; i < int(mips); i++ {
		binary.BigEndian.PutUint32(section[table+i*8:table+i*8+4], uint32(i)*mipSize)
		binary.BigEndian.PutUint32(section[table+i*8+4:table+i*8+8], mipSize)
	}
	return section
}

func testImageWPD(t *testing.T, section []byte) []byte {
	t.Helper()
	raw, err := wpd.WriteFromParts([]wpd.Part{{Name: "tex", Extension: "txb", Data: section}})
	if err != nil {
		t.Fatalf("wpd.WriteFromParts: %v", err)
	}
	return raw
}

func TestValidateImageContainerCompatible(t *testing.T) {
	sec := testGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 3, 16)
	raw := testImageWPD(t, sec)
	got, err := validateImageContainer("part1", "gui/tex.win32.xgr", raw, raw)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Compatible {
		t.Fatalf("report = %+v", got)
	}
}

func TestValidateImageContainerMismatch(t *testing.T) {
	target := testImageWPD(t, testGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 3, 16))
	candidate := testImageWPD(t, testGTEXSection(imgbcore.GTEXFormatDXT5, 64, 32, 3, 16))
	got, err := validateImageContainer("part1", "gui/tex.win32.xgr", target, candidate)
	if err != nil {
		t.Fatal(err)
	}
	if got.Compatible || len(got.Records) == 0 || got.Records[0].FormatOK {
		t.Fatalf("report = %+v", got)
	}
}

func TestValidateImagePayloadLayout(t *testing.T) {
	table := testImageWPD(t, testGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 3, 16))
	ok, err := validateImagePayload("part1", "gui/tex.win32.xgr", table, nil, make([]byte, 48))
	if err != nil {
		t.Fatal(err)
	}
	if !ok.Compatible {
		t.Fatalf("payload 48 bytes deveria casar com a tabela: %+v", ok)
	}
	bad, err := validateImagePayload("part1", "gui/tex.win32.xgr", table, nil, make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	if bad.Compatible {
		t.Fatalf("payload curto deveria falhar: %+v", bad)
	}
}
