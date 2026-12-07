package imgbcore

import "testing"

// testGTEX monta um GTEX sintético válido para exercitar formatos.
func testGTEX(format GTEXFormat) *GTEX {
	return &GTEX{
		Version:  2,
		Format:   format,
		MipCount: 1,
		Type:     GTEXTypeClassic,
		Width:    4,
		Height:   4,
	}
}

// TestGTEXFormatValidity garante que só os formatos reais do Pulse
// (3/4/24/25/26) são aceitos; 0/1/2 do primeiro port são rejeitados.
func TestGTEXFormatValidity(t *testing.T) {
	valid := []GTEXFormat{
		GTEXFormatRGB, GTEXFormatRGBA,
		GTEXFormatDXT1, GTEXFormatDXT3, GTEXFormatDXT5,
	}
	for _, f := range valid {
		if !testGTEX(f).IsValidGTEX() {
			t.Errorf("formato %d deveria ser válido", f)
		}
	}

	invalid := []GTEXFormat{0, 1, 2, 27, 255}
	for _, f := range invalid {
		if testGTEX(f).IsValidGTEX() {
			t.Errorf("formato %d deveria ser inválido", f)
		}
	}
}

func TestGTEXFormatName(t *testing.T) {
	cases := map[GTEXFormat]string{
		GTEXFormatDXT1: "DXT1",
		GTEXFormatDXT3: "DXT3",
		GTEXFormatDXT5: "DXT5",
		GTEXFormatRGB:  "X8R8G8B8",
		GTEXFormatRGBA: "A8R8G8B8",
		0:              "GTEX(0)",
		1:              "GTEX(1)",
		2:              "GTEX(2)",
	}
	for f, want := range cases {
		if got := FormatName(f); got != want {
			t.Errorf("FormatName(%d) = %q, want %q", f, got, want)
		}
	}
}

func TestGTEXFormatToDDS(t *testing.T) {
	cases := map[GTEXFormat]uint32{
		GTEXFormatDXT1: 0x31545844,
		GTEXFormatDXT3: 0x33545844,
		GTEXFormatDXT5: 0x35545844,
		GTEXFormatRGB:  0,
		GTEXFormatRGBA: 0,
	}
	for f, want := range cases {
		got, ok := GTEXFormatToDDS[f]
		if !ok || got != want {
			t.Errorf("GTEXFormatToDDS[%d] = 0x%08X (ok=%v), want 0x%08X", f, got, ok, want)
		}
	}
	for _, f := range []GTEXFormat{0, 1, 2} {
		if _, ok := GTEXFormatToDDS[f]; ok {
			t.Errorf("GTEXFormatToDDS não deveria ter entrada para %d", f)
		}
	}
}

func TestGTEXMipSize(t *testing.T) {
	cases := []struct {
		name  string
		fmt   GTEXFormat
		w, h  uint16
		level int
		want  uint32
	}{
		{"dxt1 8x8 nivel 0", GTEXFormatDXT1, 8, 8, 0, 32},
		{"dxt1 8x8 nivel 1", GTEXFormatDXT1, 8, 8, 1, 8},
		{"dxt1 8x8 nivel 3", GTEXFormatDXT1, 8, 8, 3, 8},
		{"dxt1 10x6 nivel 0", GTEXFormatDXT1, 10, 6, 0, 48},
		{"dxt1 10x6 nivel 1", GTEXFormatDXT1, 10, 6, 1, 16},
		{"dxt3 8x8 nivel 0", GTEXFormatDXT3, 8, 8, 0, 64},
		{"dxt5 16x16 nivel 0", GTEXFormatDXT5, 16, 16, 0, 256},
		{"dxt5 16x16 nivel 1", GTEXFormatDXT5, 16, 16, 1, 64},
		{"dxt5 16x16 nivel 2", GTEXFormatDXT5, 16, 16, 2, 16},
		{"dxt5 16x16 nivel 4", GTEXFormatDXT5, 16, 16, 4, 16},
		{"rgba 4x4 nivel 0", GTEXFormatRGBA, 4, 4, 0, 64},
		{"rgba 4x4 nivel 1", GTEXFormatRGBA, 4, 4, 1, 16},
		{"rgba 4x4 nivel 2", GTEXFormatRGBA, 4, 4, 2, 4},
		{"rgba 4x4 nivel 3", GTEXFormatRGBA, 4, 4, 3, 4},
		{"rgba 10x6 nivel 0", GTEXFormatRGBA, 10, 6, 0, 240},
		{"rgba 10x6 nivel 1", GTEXFormatRGBA, 10, 6, 1, 60},
		{"rgb 4x4 nivel 0", GTEXFormatRGB, 4, 4, 0, 64},
	}
	for _, c := range cases {
		g := &GTEX{Format: c.fmt, Width: c.w, Height: c.h}
		if got := g.MipSize(c.level); got != c.want {
			t.Errorf("%s: MipSize = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestDdsPitch(t *testing.T) {
	cases := []struct {
		name string
		fmt  GTEXFormat
		w, h uint16
		want uint32
	}{
		{"dxt1 usa linear size", GTEXFormatDXT1, 8, 8, 32},
		{"dxt5 usa linear size", GTEXFormatDXT5, 16, 16, 256},
		{"rgba usa pitch de linha", GTEXFormatRGBA, 16, 16, 64},
		{"rgb usa pitch de linha", GTEXFormatRGB, 8, 8, 32},
	}
	for _, c := range cases {
		g := &GTEX{Format: c.fmt, Width: c.w, Height: c.h}
		if got := ddsPitch(g); got != c.want {
			t.Errorf("%s: ddsPitch = %d, want %d", c.name, got, c.want)
		}
	}
}
