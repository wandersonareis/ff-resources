package imgbcore

import (
	"bytes"
	"math/rand"
	"testing"

	"ffresources/internal/families/white/codecs/filelist"
)

// x360Sizes devolve o tamanho do buffer do layout (linhas de 32 unidades,
// que é o regime suportado — ver CanTileX360).
func x360Sizes(unitsW, unitsH, unit int) (total int) {
	return unitsW * unit * unitsH
}

// O tiling do Xenos é uma permutação sobre linhas alinhadas a 32 unidades:
// untile(tile(x)) == x e tile(untile(x)) == x, para qualquer largura.
func TestX360TileUntileRoundTrip(t *testing.T) {
	cases := []struct{ unitsW, unitsH, unit int }{
		{32, 32, 8},     // DXT1 128x128
		{32, 32, 16},    // DXT5 128x128
		{32, 32, 4},     // sem compressão 32x32
		{32, 64, 8},     // DXT1 não quadrado 128x256
		{64, 32, 16},    // DXT5 256x128
		{128, 64, 16},   // DXT5 512x256

		{1024, 512, 8},  // grande

		{96, 96, 4},     // múltiplo de 32 maior, sem compressão
	}
	for _, c := range cases {
		total := x360Sizes(c.unitsW, c.unitsH, c.unit)
		src := make([]byte, total)
		r := rand.New(rand.NewSource(int64(total + c.unit)))
		r.Read(src)

		tiledData := TileX360(src, c.unitsW, c.unitsH, c.unit)
		if len(tiledData) != total {
			t.Errorf("%dx%x/%d: tile devolveu %d bytes, quer %d",
				c.unitsW, c.unitsH, c.unit, len(tiledData), total)
			continue
		}
		if bytes.Equal(tiledData, src) {
			t.Errorf("%dx%x/%d: tile não alterou nada (esperado permutação)",
				c.unitsW, c.unitsH, c.unit)
			continue
		}
		if back := UntileX360(tiledData, c.unitsW, c.unitsH, c.unit); !bytes.Equal(back, src) {
			t.Errorf("%dx%x/%d: untile(tile(x)) != x", c.unitsW, c.unitsH, c.unit)
		}
		if back := TileX360(UntileX360(src, c.unitsW, c.unitsH, c.unit), c.unitsW, c.unitsH, c.unit); !bytes.Equal(back, src) {
			t.Errorf("%dx%x/%d: tile(untile(x)) != x", c.unitsW, c.unitsH, c.unit)
		}
	}
}

// A permutação precisa usar TODAS as posições de destino: se alguma unidade
// nunca for escrita, a textura sai com buracos — e o round-trip passaria.
func TestX360TilingIsPermutation(t *testing.T) {
	const unitsW, unitsH, unit = 32, 32, 8 // DXT1 128x128
	total := x360Sizes(unitsW, unitsH, unit)
	units := total / unit

	// Marca cada unidade com um id único de 2 bytes; o padding fica zerado.
	ids := make([]byte, total)
	for k := 0; k < units; k++ {
		ids[k*unit] = byte(k + 1)
		ids[k*unit+1] = byte((k + 1) >> 8)
		for b := 2; b < unit; b++ {
			ids[k*unit+b] = 0xAA
		}
	}
	tiled := TileX360(ids, unitsW, unitsH, unit)

	count := map[int]int{}
	for off := 0; off+unit <= len(tiled); off += unit {
		id := (int(tiled[off]) | int(tiled[off+1])<<8) - 1
		if id >= 0 {
			count[id]++
		}
	}
	if len(count) != units {
		t.Fatalf("permutação incompleta: %d unidades distintas, quer %d",
			len(count), units)
	}
	for id, n := range count {
		if n != 1 {
			t.Errorf("unidade %d repetida %d vezes", id, n)
		}
	}
}

// Dimensões em que a permutação não fecharia passam INTACTAS, nas duas
// direções: corromper com buracos seria pior que devolver o que veio. É o
// comportamento documentado em shuffleX360/CanTileX360.
func TestX360TilingInexactDimensionsPassThrough(t *testing.T) {
	// 32x10 e 32x1: o endereçamento espalha as linhas por mais fileiras do
	// que a textura tem.
	// 16x16: largura que não é múltipla de 32 unidades.
	for _, c := range []struct{ unitsW, unitsH, unit int }{
		{32, 10, 8}, {32, 1, 8}, {16, 16, 8}, {8, 8, 4}, {24, 24, 8},
	} {
		total := x360Sizes(c.unitsW, c.unitsH, c.unit)
		src := make([]byte, total)
		r := rand.New(rand.NewSource(int64(total + c.unit)))
		r.Read(src)

		if got := UntileX360(src, c.unitsW, c.unitsH, c.unit); !bytes.Equal(got, src) {
			t.Errorf("untile %dx%d/%d alterou dados de regime não suportado",
				c.unitsW, c.unitsH, c.unit)
		}
		if got := TileX360(src, c.unitsW, c.unitsH, c.unit); !bytes.Equal(got, src) {
			t.Errorf("tile %dx%d/%d alterou dados de regime não suportado",
				c.unitsW, c.unitsH, c.unit)
		}
		g := &GTEX{
			Format: GTEXFormatDXT1,
			Width:  uint16(c.unitsW * 4),
			Height: uint16(c.unitsH * 4),
		}
		if got := ProcessX360ImageData(g, c.unitsW*4, c.unitsH*4, src); !bytes.Equal(got, src) {
			t.Errorf("Process %dx%d alterou dados de regime não suportado",
				c.unitsW, c.unitsH)
		}
	}
}

// Contrato real do app: o export faz ProcessX360ImageData e o import faz
// RestoreX360ImageData. O resultado do import sobre o dado de export tem de
// voluir ao ORIGINAL que estava no white bin — é isso que garante que uma
// textura editada e reimportada não corrompe o container.
func TestX360ProcessRestoreRoundTrip(t *testing.T) {
	cases := []struct{ unitsW, unitsH, unit int }{
		{32, 32, 8},    // DXT1 128x128
		{32, 32, 16},   // DXT5 128x128
		{32, 64, 8},    // DXT1 128x256
		{64, 64, 4},    // sem compressão 64x64
		{128, 64, 16},  // DXT5 512x256
	}
	for _, c := range cases {
		total := x360Sizes(c.unitsW, c.unitsH, c.unit)
		original := make([]byte, total)
		r := rand.New(rand.NewSource(int64(total + c.unit)))
		r.Read(original)

		var g *GTEX
		switch c.unit {
		case 8:
			g = &GTEX{Format: GTEXFormatDXT1}
		case 16:
			g = &GTEX{Format: GTEXFormatDXT5}
		default:
			g = &GTEX{Format: GTEXFormatRGBA}
		}
		w, h := c.unitsW*4, c.unitsH*4
		if c.unit == 4 {
			w, h = c.unitsW, c.unitsH
		}
		g.Width, g.Height = uint16(w), uint16(h)

		exported := ProcessX360ImageData(g, w, h, original)
		if bytes.Equal(exported, original) {
			t.Errorf("%dx%x/%d: export não alterou os dados", c.unitsW, c.unitsH, c.unit)
			continue
		}
		if back := RestoreX360ImageData(g, w, h, exported); !bytes.Equal(back, original) {
			t.Errorf("%dx%x/%d: restore(export(x)) != x — a importação corromperia o container",
				c.unitsW, c.unitsH, c.unit)
		}
	}
}

// untile é determinístico.
func TestX360TilingDeterministic(t *testing.T) {
	const unitsW, unitsH, unit = 32, 32, 8
	total := x360Sizes(unitsW, unitsH, unit)
	src := make([]byte, total)
	for i := range src {
		src[i] = byte(i * 7)
	}
	a := UntileX360(src, unitsW, unitsH, unit)
	b := UntileX360(src, unitsW, unitsH, unit)
	if !bytes.Equal(a, b) {
		t.Fatal("untile não é determinístico")
	}
}

// Endian: os dados do X360 são big-endian; o swap de 2 bytes (DXT) e de 4
// (raw) precisa ser inversível.
func TestX360SwapEndian(t *testing.T) {
	src := []byte{0x01, 0x02, 0x03, 0x04}
	if sw := swapEndianX360(src, 2); !bytes.Equal(sw, []byte{0x02, 0x01, 0x04, 0x03}) {
		t.Errorf("swap word2 = % x, quer 02 01 04 03", sw)
	}
	if sw := swapEndianX360(src, 4); !bytes.Equal(sw, []byte{0x04, 0x03, 0x02, 0x01}) {
		t.Errorf("swap word4 = % x, quer 04 03 02 01", sw)
	}
	if sw := swapEndianX360(src, 1); !bytes.Equal(sw, src) {
		t.Error("swap word1 alterou os dados")
	}
}

// Buffer menor que o layout completo não pode corromper: devolve intacto em
// vez de escrever fora.
func TestX360TilingShortBuffer(t *testing.T) {
	src := []byte{1, 2, 3, 4, 5}
	if got := UntileX360(src, 64, 64, 8); !bytes.Equal(got, src) {
		t.Error("buffer curto foi alterado")
	}
	if got := TileX360(src, 64, 64, 8); !bytes.Equal(got, src) {
		t.Error("buffer curto foi alterado (tile)")
	}
}

// Dimensões de mip: cada nível divide por 2 até o mínimo de 1.
func TestMipDimensions(t *testing.T) {
	g := &GTEX{Width: 256, Height: 128}
	want := []struct{ w, h int }{
		{256, 128}, {128, 64}, {64, 32}, {32, 16}, {16, 8}, {8, 4}, {4, 2}, {2, 1}, {1, 1},
	}
	for level, w := range want {
		gw, gh := MipDimensions(g, level)
		if gw != w.w || gh != w.h {
			t.Errorf("mip %d = %dx%d, quer %dx%d", level, gw, gh, w.w, w.h)
		}
	}
}

// Unidade de tiling por formato de GTEX.
func TestX360TilingUnitFor(t *testing.T) {
	cases := []struct {
		format GTEXFormat
		unit   int
		ok     bool
	}{
		{GTEXFormatDXT1, 8, true},
		{GTEXFormatDXT3, 16, true},
		{GTEXFormatDXT5, 16, true},
		{GTEXFormatRGBA, 4, true},
		{GTEXFormatRGB, 4, true},
		{GTEXFormat(200), 0, false},
	}
	for _, c := range cases {
		g := &GTEX{Format: c.format}
		u, ok := x360TilingUnitFor(g, 64, 32)
		if ok != c.ok || (ok && u.bytesPerUnit != c.unit) {
			t.Errorf("formato %d: unidade %+v ok=%v, quer unit=%d ok=%v",
				c.format, u, ok, c.unit, c.ok)
		}
	}
}

// Dimensões em unidades (blocos) por formato.
func TestX360TilingUnitDims(t *testing.T) {
	// DXT1: bloco 4x4, 8 bytes.
	u, ok := x360TilingUnitFor(&GTEX{Format: GTEXFormatDXT1}, 64, 32)
	if !ok || u.unitsWidth != 16 || u.unitsHeight != 8 {
		t.Errorf("DXT1 64x32: %+v", u)
	}
	// Sem compressão: 1 texel por unidade.
	u, _ = x360TilingUnitFor(&GTEX{Format: GTEXFormatRGBA}, 64, 32)
	if u.unitsWidth != 64 || u.unitsHeight != 32 {
		t.Errorf("RGBA 64x32: %+v", u)
	}
}

// ProcessX360ImageData devolve os dados intactos quando o formato não tem
// tiling conhecido — não corrompe o que não entende.
func TestProcessX360UnknownFormatUntouched(t *testing.T) {
	g := &GTEX{Format: GTEXFormat(200), Width: 16, Height: 16}
	src := []byte{9, 9, 9, 9, 9, 9, 9, 9}
	if got := ProcessX360ImageData(g, 16, 16, src); !bytes.Equal(got, src) {
		t.Error("formato desconhecido foi alterado")
	}
}

// ProcessX360ImageData em DXT1 devolve o buffer completo do layout (linha
// alinhada) e altera os dados (swap + untile).
func TestProcessX360ImageDataDXT1(t *testing.T) {
	const unit = 8
	total := x360Sizes(32, 32, unit)
	g := &GTEX{Format: GTEXFormatDXT1, Width: 128, Height: 128}
	src := make([]byte, total)
	for i := range src {
		src[i] = byte(i)
	}
	got := ProcessX360ImageData(g, 128, 128, src)
	if len(got) != total {
		t.Fatalf("tamanho %d, quer %d", len(got), total)
	}
	if bytes.Equal(got, src) {
		t.Error("processamento não alterou os dados")
	}
}

var _ = filelist.GameFF131