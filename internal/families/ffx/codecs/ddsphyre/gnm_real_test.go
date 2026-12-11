package ddsphyre

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
)

// TestGnmRealRoundTrip valida o codec contra uma textura real do dump do PS4:
// parse dos metadados, extração do DDS e reempacotamento byte-a-byte igual ao
// container original. Opt-in:
//
//	FFX_PS4_ROOT="D:\...\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE" go test ./internal/families/ffx/codecs/ddsphyre -run TestGnmRealRoundTrip
func TestGnmRealRoundTrip(t *testing.T) {
	root := strings.TrimSpace(os.Getenv("FFX_PS4_ROOT"))
	if root == "" {
		t.Skip("FFX_PS4_ROOT não definido")
	}
	parts := common.PS4PartPaths(root, common.GameVersionFFX)
	if len(parts) == 0 {
		t.Skipf("nenhuma parte FFX em %s", root)
	}
	a, err := psarc.Open(parts[0])
	if err != nil {
		t.Fatalf("psarc.Open: %v", err)
	}
	defer a.Close()

	const rel = "ffx_data/gamedata/ps3data/menu_us/base_ftc/gnm/font_0_0.dds.phyre"
	raw, err := a.Read(rel)
	if err != nil {
		t.Fatalf("Read %s: %v", rel, err)
	}
	tex, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if tex.Platform != "GNM" {
		t.Fatalf("Platform = %q", tex.Platform)
	}
	if tex.Width != 512 || tex.Height != 1024 || tex.Format != FormatDXT5 || tex.MipmapCount != 0 {
		t.Fatalf("metadados = %dx%d %s mips=%d", tex.Width, tex.Height, tex.Format, tex.MipmapCount)
	}
	if len(tex.Payload) != 512*1024 {
		t.Fatalf("payload = %d bytes (esperado %d)", len(tex.Payload), 512*1024)
	}
	t.Logf("infoOffset=%d widthOff=%d heightOff=%d mipOff=%d maxMipOff=%d dataOffset=%d len=%d",
		tex.InfoOffset, tex.widthOffset, tex.heightOffset, tex.mipmapCountOffset, tex.maxMipmapLevelOffs, tex.DataOffset, len(raw))

	dds, err := tex.ExtractToDDS()
	if err != nil {
		t.Fatalf("ExtractToDDS: %v", err)
	}
	if len(dds) != 128+512*1024 || string(dds[0:4]) != "DDS " {
		t.Fatalf("DDS inválido: %d bytes, magic %q", len(dds), dds[0:4])
	}
	if string(dds[84:88]) != "DXT5" {
		t.Fatalf("fourCC = %q (esperado DXT5)", dds[84:88])
	}

	packed, err := PackDDS(raw, dds)
	if err != nil {
		t.Fatalf("PackDDS: %v", err)
	}
	if !bytes.Equal(packed, raw) {
		for i := 0; i < len(raw) && i < len(packed); i++ {
			if raw[i] != packed[i] {
				t.Fatalf("round-trip divergiu no byte %d (0x%02x != 0x%02x, raw=%d packed=%d)",
					i, raw[i], packed[i], len(raw), len(packed))
			}
		}
		t.Fatalf("round-trip com tamanhos diferentes: raw=%d packed=%d", len(raw), len(packed))
	}

	// Um segundo asset (fonte de menu sem atlas): valida que a regra não é
	// específica de uma textura.
	rel2 := "ffx_data/gamedata/ps3data/menu_us/gnm/worldmap.dds.phyre"
	if raw2, err2 := a.Read(rel2); err2 == nil {
		tex2, perr := Parse(raw2)
		if perr != nil {
			t.Fatalf("Parse %s: %v", filepath.Base(rel2), perr)
		}
		if tex2.Platform != "GNM" || tex2.Width != 1920 || tex2.Height != 1080 || tex2.Format != FormatARGB8 {
			t.Fatalf("metadados worldmap = %+v", tex2)
		}
		dds2, derr := tex2.ExtractToDDS()
		if derr != nil {
			t.Fatalf("ExtractToDDS worldmap: %v", derr)
		}
		packed2, perr := PackDDS(raw2, dds2)
		if perr != nil {
			t.Fatalf("PackDDS worldmap: %v", perr)
		}
		if !bytes.Equal(packed2, raw2) {
			t.Fatal("round-trip do worldmap ARGB8 divergiu")
		}
	}
}
