package service

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/shared/dto"
)

// TestReadFilelistBytesStrict garante que a fonte filelist lê o white bin em
// memória e não cai para data/partN.
func TestReadFilelistBytesStrict(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	unitID := "txtres/resident/book/txtres"
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")

	pristine := testZtrBlob(t, []string{"id1"}, []string{"File1"})
	bin := make([]byte, 4096)
	copy(bin, pristine)
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry(unitID+"_us.ztr", 0, uint32(len(pristine)))), 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	got, err := readFilelistBytes("part1", unitID+"_us.ztr")
	if err != nil {
		t.Fatalf("readFilelistBytes: %v", err)
	}
	if !bytes.Equal(got, pristine) {
		t.Fatalf("bytes = %q, esperado o pristine do filelist", got)
	}

	source, raw, err := resolveBaseline("part1", unitID+"_us.ztr", baselineCompress)
	if err != nil {
		t.Fatalf("resolveBaseline(compress): %v", err)
	}
	if source != dto.ValidationSourceFilelist || !bytes.Equal(raw, pristine) {
		t.Fatalf("compress source=%s bytes=%q", source, raw)
	}

	source, raw, err = resolveBaseline("part1", unitID+"_us.ztr", baselineInsertOnly)
	if err != nil {
		t.Fatalf("resolveBaseline(insert): %v", err)
	}
	if source != dto.ValidationSourceFilelist || !bytes.Equal(raw, pristine) {
		t.Fatalf("insert source=%s bytes=%q", source, raw)
	}
}
