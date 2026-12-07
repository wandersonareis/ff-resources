package images

import (
	"os"
	"testing"
)

func TestImageQuadCountWithoutDisk(t *testing.T) {
	// O contador depende da resolução de arquivo; aqui só validamos o caminho
	// de "sem dados" devolver zero em vez de errar.
	if n := (ImageService{}).ImageQuadCount("part1", "ref-invalida"); n != 0 {
		t.Errorf("ref inválida: contador = %d, esperado 0", n)
	}
}

func TestXfvMultiTextureGroups(t *testing.T) {
	data, err := os.ReadFile("../codecs/imgb/core/testdata/ac_eark_011.xfv")
	if err != nil {
		t.Skip(err)
	}
	doc := buildXfvDocument("part1", "dummy", data, false)
	if len(doc.Quads) != 10 {
		t.Fatalf("quads globais = %d, esperado 10", len(doc.Quads))
	}
	if len(doc.Textures) != 2 {
		t.Fatalf("grupos = %d, esperado 2", len(doc.Textures))
	}
	want := map[string]struct{ w, h, quads int }{
		"v6cbdfa7079be8b": {512, 512, 7},
		"vee767e3abaeba6": {512, 256, 3},
	}
	for _, g := range doc.Textures {
		w, ok := want[g.Name]
		if !ok {
			t.Errorf("grupo inesperado %q", g.Name)
			continue
		}
		if g.Width != w.w || g.Height != w.h {
			t.Errorf("%s: %dx%d, esperado %dx%d", g.Name, g.Width, g.Height, w.w, w.h)
		}
		if len(g.Quads) != w.quads || len(g.Indices) != w.quads {
			t.Errorf("%s: %d quads/%d indices, esperado %d", g.Name, len(g.Quads), len(g.Indices), w.quads)
		}
	}
}

func TestXfvDimsAndQuads(t *testing.T) {
	data, err := os.ReadFile("../codecs/imgb/core/testdata/ev_bodm_010.xfv")
	if err != nil {
		t.Skip(err)
	}
	dims := xfvTextureDims(data)
	w, ok := dims["v8528d8b3cc5230"]
	if !ok || w[0] != 512 || w[1] != 256 {
		t.Fatalf("dims = %v, esperado 512x256", w)
	}
	recs := xfvRecords(data)
	if len(recs) != 6 {
		t.Fatalf("registros = %d, esperado 6", len(recs))
	}
	quads := parseAllQuads(data)
	if len(quads) != 5 {
		t.Fatalf("quads = %d, esperado 5", len(quads))
	}
	for _, q := range quads {
		if q.TextureName != "v8528d8b3cc5230" {
			t.Errorf("quad %s: textura %q", q.VanmName, q.TextureName)
		}
	}
	doc := buildXfvDocument("part1", "dummy", data, false)
	if len(doc.Textures) != 1 || len(doc.Textures[0].Quads) != 5 {
		t.Fatalf("grupos = %d, quads no grupo = %d", len(doc.Textures), len(doc.Textures[0].Quads))
	}
	if doc.Textures[0].Quads[0].Width != 334 || doc.Textures[0].Quads[0].Height != 46 {
		t.Errorf("Q1 = %dx%d, esperado 334x46",
			doc.Textures[0].Quads[0].Width, doc.Textures[0].Quads[0].Height)
	}
}
