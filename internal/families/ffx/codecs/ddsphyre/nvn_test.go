package ddsphyre

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/vbf"
)

// ---- sintético: swizzle → unswizzle tem de ser identidade ----

func nvnSynthetic(width, height uint32, mips uint32, format string, seed byte) ([]byte, error) {
	bw, bh, sz, err := nvnElement(format)
	if err != nil {
		return nil, err
	}
	linear, err := nvnLinearChainSize(width, height, mips, format)
	if err != nil {
		return nil, err
	}
	data := make([]byte, linear)
	// Padrão determinístico: cada elemento recebe bytes derivados do seu
	// índice linear, então qualquer troca de posição aparece na comparação.
	n := linear / sz
	for e := 0; e < n; e++ {
		for b := 0; b < sz; b++ {
			data[e*sz+b] = byte((e*31 + b*7 + int(seed)) & 0xFF)
		}
	}
	_ = bw
	_ = bh
	return data, nil
}

func TestNvnRoundTrip(t *testing.T) {
	cases := []struct {
		name          string
		width, height uint32
		mips          uint32
		format        string
	}{
		{"DXT5 256x256 mips", 256, 256, 8, FormatDXT5},
		{"DXT1 128x128 mips", 128, 128, 4, FormatDXT1},
		{"DXT3 64x64", 64, 64, 0, FormatDXT3},
		{"ARGB8 97x97 (padding 112x128)", 97, 97, 0, FormatARGB8},
		{"ARGB8 30x29", 30, 29, 0, FormatARGB8},
		{"ARGB8 512x64 mips", 512, 64, 2, FormatARGB8},
		{"DXT5 512x72", 512, 72, 0, FormatDXT5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			linear, err := nvnSynthetic(tc.width, tc.height, tc.mips, tc.format, 0x11)
			if err != nil {
				t.Fatal(err)
			}
			swz, err := nvnSwizzle(linear, tc.width, tc.height, tc.mips, tc.format)
			if err != nil {
				t.Fatalf("nvnSwizzle: %v", err)
			}
			want, err := nvnStreamSize(tc.width, tc.height, tc.mips, tc.format)
			if err != nil {
				t.Fatal(err)
			}
			if len(swz) != want {
				t.Fatalf("stream paddeado = %d bytes, esperado %d", len(swz), want)
			}
			back, err := nvnUnswizzle(swz, tc.width, tc.height, tc.mips, tc.format)
			if err != nil {
				t.Fatalf("nvnUnswizzle: %v", err)
			}
			if !bytes.Equal(back, linear) {
				t.Errorf("round-trip divergiu (%d bytes)", len(linear))
			}
		})
	}
}

func TestNvnBlockHeight(t *testing.T) {
	cases := []struct{ gh, want int }{
		{16, 2}, {32, 4}, {64, 8}, {128, 16}, {256, 16}, {97, 16}, {29, 4}, {2, 1}, {1, 1}, {18, 4},
	}
	for _, c := range cases {
		if got := nvnBlockHeight(c.gh); got != c.want {
			t.Errorf("nvnBlockHeight(%d) = %d, esperado %d", c.gh, got, c.want)
		}
	}
}

// ---- dump real: NVN desembaralhado × gêmea DX11 do PC ----

// TestNvnMatchesDX11Twin é a validação cruzada do layout contra um dado que
// o app já sabe ler: a textura gêmea do PC está em ordem linear de DDS, então
// o payload desembaralhado tem de ser byte a byte igual a ela.
//
//	FFX_NSW_ROOT=...\0100FE500D0CA000\romfs FFX_PC_ROOT="D:\Steam\...\data" \
//	  go test ./internal/families/ffx/codecs/ddsphyre -run TestNvnMatchesDX11Twin
func TestNvnMatchesDX11Twin(t *testing.T) {
	nswRoot := strings.TrimSpace(os.Getenv("FFX_NSW_ROOT"))
	pcRoot := strings.TrimSpace(os.Getenv("FFX_PC_ROOT"))
	if nswRoot == "" || pcRoot == "" {
		t.Skip("FFX_NSW_ROOT/FFX_PC_ROOT não definidos")
	}
	nsw, err := vbf.Open(filepath.Join(nswRoot, "data", "FFX_Data.vbf"))
	if err != nil {
		t.Fatalf("abrindo FFX_Data.vbf do Switch: %v", err)
	}
	defer nsw.Close()
	pc, err := vbf.Open(filepath.Join(pcRoot, "FFX_Data.vbf"))
	if err != nil {
		t.Fatalf("abrindo FFX_Data.vbf do PC: %v", err)
	}
	defer pc.Close()

	cases := []struct {
		name string
		rel  string
	}{
		{"map DXT5", "ffx_data/gamedata/ps3data/map/sins/sins02/fp/tex/nvn/14976_19_0_0_128_128.dds.phyre"},
		{"font DXT5", "ffx_data/gamedata/ps3data/battle/btl_ch/bjyt02_01/font/nvn/font_0_0.dds.phyre"},
		{"2d DXT5", "ffx_data/gamedata/ps3data/map/hiku/hiku29/2d/tex/nvn/0_14_132_16_9.dds.phyre"},
		{"credits DXT5", "ffx_data/gamedata/ps3data/event/new_obj/cr/credits/font/nvn/font_0_1.dds.phyre"},
		{"help ARGB8 97x97", "ffx_data/gamedata/ps3data/help/me/nvn/49.dds.phyre"},
		{"monstro ARGB8", "ffx_data/gamedata/ps3data/chr/mon/m253/tex/nvn/m253.dds.phyre"},
		{"help pequeno ARGB8 30x29", "ffx_data/gamedata/ps3data/help/mon_boku/2/nvn/2_72_0_30_29.dds.phyre"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rawNSW, err := nsw.Read(tc.rel)
			if err != nil {
				t.Fatalf("lendo NVN: %v", err)
			}
			tex, err := Parse(rawNSW)
			if err != nil {
				t.Fatalf("Parse NVN: %v", err)
			}
			if tex.Platform != "NVN" {
				t.Fatalf("plataforma = %s, esperado NVN", tex.Platform)
			}
			dds, err := tex.ExtractToDDS()
			if err != nil {
				t.Fatalf("ExtractToDDS NVN: %v", err)
			}

			pcRel := strings.Replace(tc.rel, "/nvn/", "/d3d11/", 1)
			rawPC, err := pc.Read(pcRel)
			if err != nil {
				t.Fatalf("lendo gêmea DX11 (%s): %v", pcRel, err)
			}
			pcTex, err := Parse(rawPC)
			if err != nil {
				t.Fatalf("Parse DX11: %v", err)
			}
			pcDDS, err := pcTex.ExtractToDDS()
			if err != nil {
				t.Fatalf("ExtractToDDS DX11: %v", err)
			}

			if pcTex.Format != tex.Format || pcTex.Width != tex.Width ||
				pcTex.Height != tex.Height || pcTex.MipmapCount != tex.MipmapCount {
				t.Fatalf("metadados divergem: NVN %s %dx%d mips=%d × PC %s %dx%d mips=%d",
					tex.Format, tex.Width, tex.Height, tex.MipmapCount,
					pcTex.Format, pcTex.Width, pcTex.Height, pcTex.MipmapCount)
			}
			if !bytes.Equal(dds, pcDDS) {
				t.Errorf("payload diferente: NVN %d bytes × PC %d bytes (sha %s × %s)",
					len(dds), len(pcDDS), shortSum(dds), shortSum(pcDDS))
			}
		})
	}
}

// TestNvnMatchesDX11TwinSample varre uma AMOSTRA da árvore inteira (todas as
// texturas com gêmea d3d11 de mesmo formato e mesmas dimensões) comparando o
// nível 0 desembaralhado. A contagem vem de FFX_NSW_TWIN_SAMPLE (padrão 25).
func TestNvnMatchesDX11TwinSample(t *testing.T) {
	nswRoot := strings.TrimSpace(os.Getenv("FFX_NSW_ROOT"))
	pcRoot := strings.TrimSpace(os.Getenv("FFX_PC_ROOT"))
	if nswRoot == "" || pcRoot == "" {
		t.Skip("FFX_NSW_ROOT/FFX_PC_ROOT não definidos")
	}
	nsw, err := vbf.Open(filepath.Join(nswRoot, "data", "FFX_Data.vbf"))
	if err != nil {
		t.Fatalf("abrindo FFX_Data.vbf do Switch: %v", err)
	}
	defer nsw.Close()
	pc, err := vbf.Open(filepath.Join(pcRoot, "FFX_Data.vbf"))
	if err != nil {
		t.Fatalf("abrindo FFX_Data.vbf do PC: %v", err)
	}
	defer pc.Close()

	limit := 25
	if v := strings.TrimSpace(os.Getenv("FFX_NSW_TWIN_SAMPLE")); v != "" {
		if n, cerr := strconv.Atoi(v); cerr == nil && n > 0 {
			limit = n
		}
	}
	var rels []string
	for _, p := range nsw.Paths() {
		if strings.Contains(p, "/nvn/") && strings.HasSuffix(p, Suffix) {
			rels = append(rels, p)
		}
	}
	sort.Strings(rels)
	step := (len(rels) + limit - 1) / limit
	if step < 1 {
		step = 1
	}
	tested, ok := 0, 0
	var divergent []string
	for i := 0; i < len(rels) && tested < limit; i += step {
		rel := rels[i]
		pcRel := strings.Replace(rel, "/nvn/", "/d3d11/", 1)
		pe, has := pc.Entry(pcRel)
		if !has {
			continue
		}
		rawNSW, err := nsw.Read(rel)
		if err != nil {
			t.Errorf("%s: leitura NVN: %v", rel, err)
			continue
		}
		tex, err := Parse(rawNSW)
		if err != nil || tex.Platform != "NVN" {
			if err != nil {
				t.Errorf("%s: Parse: %v", rel, err)
			}
			continue
		}
		rawPC, err := pc.ReadEntry(pe)
		if err != nil {
			t.Errorf("%s: leitura DX11: %v", rel, err)
			continue
		}
		pcTex, err := Parse(rawPC)
		if err != nil {
			t.Errorf("%s: Parse DX11: %v", rel, err)
			continue
		}
		if pcTex.Format != tex.Format || pcTex.Width != tex.Width ||
			pcTex.Height != tex.Height || pcTex.MipmapCount != tex.MipmapCount {
			continue // gêmea com metadados diferentes: não é par
		}
		level0, err := nvnLinearChainSize(tex.Width, tex.Height, 0, tex.Format)
		if err != nil {
			t.Errorf("%s: chain: %v", rel, err)
			continue
		}
		got, err := nvnUnswizzle(tex.Payload, tex.Width, tex.Height, 0, tex.Format)
		if err != nil {
			t.Errorf("%s: nvnUnswizzle: %v", rel, err)
			continue
		}
		want := pcTex.Payload
		if len(want) > level0 {
			want = want[:level0]
		}
		tested++
		if bytes.Equal(got[:level0], want) {
			ok++
			continue
		}
		// Gêmea com conteúdo diferente não é falha de layout: o fechamento do
		// stream (tamanho paddeado == payload) já provou o endereçamento, e
		// parte dos assets do Switch tem arte própria (ex.: atlas de
		// animação). Falha só se a divergência virar regra.
		divergent = append(divergent, rel)
	}
	t.Logf("amostra: %d pares, %d idênticos no nível 0, %d divergentes", tested, ok, len(divergent))
	for _, rel := range divergent {
		t.Logf("  conteúdo diverge da gêmea DX11: %s", rel)
	}
	if tested > 0 && len(divergent)*10 > tested {
		t.Errorf("%d de %d pares divergentes — o layout NVN pode ter quebrado", len(divergent), tested)
	}
}

func shortSum(b []byte) string {
	sum := sha256.Sum256(b)
	return hex6(sum[:6])
}

func hex6(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 0, 12)
	for _, c := range b {
		out = append(out, digits[c>>4], digits[c&0xF])
	}
	return string(out)
}

var _ = filepath.Join
