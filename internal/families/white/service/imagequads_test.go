package service

import (
	"os"
	"testing"
)

func TestXfvDimsAndQuads(t *testing.T) {
	data, err := os.ReadFile("../codecs/imgb/core/testdata/ev_bodm_010.xfv")
	if err != nil {
		t.Skip(err)
	}
	w, h := xfvDims(data)
	if w != 512 || h != 256 {
		t.Fatalf("dims = %dx%d, esperado 512x256", w, h)
	}
	recs := xfvRecords(data)
	if len(recs) != 6 {
		t.Fatalf("registros = %d, esperado 6", len(recs))
	}
	quads := parseAllQuads(data)
	if len(quads) != 5 {
		t.Fatalf("quads = %d, esperado 5", len(quads))
	}
	dto := quadsToDTO(quads, w, h)
	if dto[0].Width != 334 || dto[0].Height != 46 {
		t.Errorf("Q1 = %dx%d, esperado 334x46", dto[0].Width, dto[0].Height)
	}
}
