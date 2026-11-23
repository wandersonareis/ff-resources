package contentvalidation

import "testing"

func img(name, format string, w, h, mips uint32, cube bool) Image {
	return Image{Name: name, Format: format, Width: w, Height: h, MipCount: mips, Cubemap: cube}
}

func TestCompareImagesCompatible(t *testing.T) {
	target := []Image{img("a.txb", "DXT1", 64, 32, 3, false)}
	candidate := []Image{img("A.TXB", "DXT1", 64, 32, 3, false)}
	got := CompareImages(target, candidate)
	if !got.Compatible || len(got.MissingNames) != 0 {
		t.Fatalf("report = %+v", got)
	}
}

func TestCompareImagesMissingName(t *testing.T) {
	target := []Image{img("a.txb", "DXT1", 64, 32, 3, false)}
	candidate := []Image{img("b.txb", "DXT1", 64, 32, 3, false)}
	got := CompareImages(target, candidate)
	if got.Compatible {
		t.Fatal("nome ausente deve ser incompatível")
	}
	if len(got.MissingNames) != 1 || got.MissingNames[0] != "b.txb" {
		t.Fatalf("missing = %v", got.MissingNames)
	}
}

func TestCompareImagesMismatches(t *testing.T) {
	cases := []struct {
		name string
		got  Image
	}{
		{"formato", img("a.txb", "DXT5", 64, 32, 3, false)},
		{"dimensoes", img("a.txb", "DXT1", 128, 32, 3, false)},
		{"mips", img("a.txb", "DXT1", 64, 32, 4, false)},
		{"cubemap", img("a.txb", "DXT1", 64, 32, 3, true)},
	}
	target := []Image{img("a.txb", "DXT1", 64, 32, 3, false)}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CompareImages(target, []Image{tc.got})
			if got.Compatible {
				t.Fatalf("esperava incompatível: %+v", got)
			}
		})
	}
}

func TestCompareImagesTargetMissingIsWarning(t *testing.T) {
	target := []Image{
		img("a.txb", "DXT1", 64, 32, 3, false),
		img("b.txb", "DXT1", 64, 32, 3, false),
	}
	candidate := []Image{img("a.txb", "DXT1", 64, 32, 3, false)}
	got := CompareImages(target, candidate)
	if !got.Compatible {
		t.Fatalf("registro alvo ausente deve ser compatível com aviso: %+v", got)
	}
	if len(got.MissingTargetNames) != 1 || got.MissingTargetNames[0] != "b.txb" {
		t.Fatalf("missing target = %v", got.MissingTargetNames)
	}
}

func TestCompareImageNoRecords(t *testing.T) {
	got := CompareImages([]Image{img("a.txb", "DXT1", 1, 1, 1, false)}, nil)
	if got.Compatible {
		t.Fatal("conjunto vazio deve ser incompatível")
	}
}

func TestComparePayload(t *testing.T) {
	if got := ComparePayload(100, 100); !got.Compatible {
		t.Fatalf("report = %+v", got)
	}
	if got := ComparePayload(100, 90); got.Compatible {
		t.Fatalf("report = %+v", got)
	}
}
