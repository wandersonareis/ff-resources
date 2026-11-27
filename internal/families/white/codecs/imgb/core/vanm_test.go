package imgbcore

import (
	"encoding/binary"
	"os"
	"testing"
)

func loadXFV(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/ev_bodm_010.xfv")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func testQuads(t *testing.T) ([]byte, []VanmQuad) {
	t.Helper()
	data := loadXFV(t)
	var quads []VanmQuad
	quads = append(quads, ParseVanmQuads(data, 0x200, 0x14B8, "line01_us")...)
	quads = append(quads, ParseVanmQuads(data, 0x1700, 0x14B8, "day01_us")...)
	quads = append(quads, ParseVanmQuads(data, 0x2C00, 0x1664, "locname_us")...)
	quads = append(quads, ParseVanmQuads(data, 0x4280, 0x14B8, "day02_us")...)
	return data, quads
}

func TestParseVanmQuads(t *testing.T) {
	_, quads := testQuads(t)
	if len(quads) != 5 {
		t.Fatalf("esperados 5 quads, obtidos %d", len(quads))
	}
	// locname tem 2 quads, colados em y=110/111
	want := []struct{ name string; x0, y0, x1, y1 int }{
		{"line01_us", 1, 1, 335, 47},
		{"day01_us", 302, 196, 511, 254},
		{"locname_us", 1, 111, 395, 173},
		{"locname_us", 1, 48, 395, 110},
		{"day02_us", 396, 1, 511, 75},
	}
	for i, w := range want {
		x0, y0, x1, y1 := quads[i].UVBoxPixels(512, 256)
		if x0 != w.x0 || y0 != w.y0 || x1 != w.x1 || y1 != w.y1 {
			t.Errorf("quad %d: got (%d,%d,%d,%d) want (%d,%d,%d,%d)",
				i, x0, y0, x1, y1, w.x0, w.y0, w.x1, w.y1)
		}
		if quads[i].VanmName != w.name {
			t.Errorf("quad %d: vanm %q, esperado %q", i, quads[i].VanmName, w.name)
		}
		if quads[i].TextureName != "v8528d8b3cc5230" {
			t.Errorf("quad %d: textura %q, esperado v8528d8b3cc5230", i, quads[i].TextureName)
		}
	}
}

func TestApplyVanmQuadKeepsDuplicatesInSync(t *testing.T) {
	data, quads := testQuads(t)
	q := quads[2] // locname, "ity of Bodhum"
	edit := VanmQuadEdit{U0: 0.5, V0: 0.2, U1: 0.9, V1: 0.4,
		X0: 0, Y0: -0.31, X1: 3.94, Y1: 0.31}
	if err := ApplyVanmQuad(data, q, edit); err != nil {
		t.Fatal(err)
	}
	for i, v := range q.Verts {
		uvU, uvV := [4]float64{edit.U0, edit.U1, edit.U0, edit.U1}[i],
			[4]float64{edit.V0, edit.V0, edit.V1, edit.V1}[i]
		for _, off := range []int{v.UVOff, v.DupUVOff} {
			if got := HalfToFloat(binary.LittleEndian.Uint16(data[off:])); absDiff(got, uvU) > 0.002 {
				t.Errorf("v%d @%d: u=%v esperado %v", i, off, got, uvU)
			}
			if got := HalfToFloat(binary.LittleEndian.Uint16(data[off+2:])); absDiff(got, uvV) > 0.002 {
				t.Errorf("v%d @%d: v=%v esperado %v", i, off, got, uvV)
			}
		}
	}
	// o arquive continua com 5 quads após a edição
	after := ParseVanmQuads(data, 0x2C00, 0x1664, "locname_us")
	if len(after) != 2 {
		t.Fatalf("após edição: %d quads em locname, esperados 2", len(after))
	}
}

func TestUVOverlapAndBounds(t *testing.T) {
	_, quads := testQuads(t)
	// Q2 (y 48..110) e Q3 (y 111..173) não se sobrepõem
	if UVOverlap(quads[2], quads[3]) {
		t.Error("Q2 e Q3 não deveriam colidir")
	}
	// proposta cobrindo parte de Q3 deve colidir
	if i := UVOverlapEdit(quads, -1, quads[3].U0, quads[3].V0, quads[3].U1, quads[3].V1); i != 3 {
		t.Errorf("colisão esperada com Q3, índice=%d", i)
	}
	// estender a linha de baixo até a de cima também colide
	if i := UVOverlapEdit(quads, 2, quads[2].U0, quads[3].V0, quads[2].U1, quads[2].V1); i != 3 {
		t.Errorf("colisão esperada ao estender para cima, índice=%d", i)
	}
	if UVInBounds(0, 0, 1, 1) == false {
		t.Error("0..1 deveria caber")
	}
	if UVInBounds(0, 0, 1.1, 1) {
		t.Error("u>1 não deveria caber")
	}
}

func TestFloatHalfRoundTrip(t *testing.T) {
	vals := []float64{0, 1, -1, 0.001953125, 0.43359375, 0.998046875, -25.59375, 3.939453125}
	for _, v := range vals {
		got := HalfToFloat(FloatToHalf(v))
		if absDiff(got, v) > 0.001*absMax(1, absVal(v)) {
			t.Errorf("roundtrip %v -> %v", v, got)
		}
	}
}

func absVal(v float64) float64 { if v < 0 { return -v }; return v }
func absMax(a, b float64) float64 { if a > b { return a }; return b }
func absDiff(a, b float64) float64 { return absVal(a - b) }
