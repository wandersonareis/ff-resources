package vbf

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProbeFileAcceptsBuiltArchive(t *testing.T) {
	path := buildVBF(t, map[string][]byte{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp": []byte("conteudo"),
	}, false)

	probe, err := ProbeFile(path)
	if err != nil {
		t.Fatalf("ProbeFile: %v", err)
	}
	if probe.NumFiles != 1 {
		t.Fatalf("NumFiles = %d, queria 1", probe.NumFiles)
	}
	if probe.Size <= 0 || probe.HeaderLen == 0 {
		t.Fatalf("probe = %+v", probe)
	}
}

func TestProbeFileRejectsInvalidSignature(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not.vbf")
	if err := os.WriteFile(path, make([]byte, 64), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := ProbeFile(path); err == nil {
		t.Fatal("assinatura inválida deveria falhar")
	}
}

func TestProbeFileRejectsTruncatedHeader(t *testing.T) {
	path := buildVBF(t, map[string][]byte{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp": []byte("conteudo"),
	}, false)

	st, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if err := os.Truncate(path, st.Size()/2); err != nil {
		t.Fatalf("Truncate: %v", err)
	}
	if _, err := ProbeFile(path); err == nil {
		t.Fatal("header truncado deveria falhar")
	}
}
