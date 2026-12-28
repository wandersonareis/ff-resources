package filelist

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
)

// TestReadFilelistBytesStrict garante que a fonte filelist lê o white bin em
// memória e não cai para data/steam/partN.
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
	env := config.LoadEnv()
	InvalidateAfterFilelistWrite(env, "part1")

	got, err := readFilelistBytes(env, "part1", unitID+"_us.ztr")
	if err != nil {
		t.Fatalf("readFilelistBytes: %v", err)
	}
	if !bytes.Equal(got, pristine) {
		t.Fatalf("bytes = %q, esperado o pristine do filelist", got)
	}

	source, raw, err := ResolveBaseline(env, "part1", unitID+"_us.ztr", core.BaselineCompress)
	if err != nil {
		t.Fatalf("ResolveBaseline(compress): %v", err)
	}
	if source != dto.ValidationSourceFilelist || !bytes.Equal(raw, pristine) {
		t.Fatalf("compress source=%s bytes=%q", source, raw)
	}

	source, raw, err = ResolveBaseline(env, "part1", unitID+"_us.ztr", core.BaselineInsertOnly)
	if err != nil {
		t.Fatalf("ResolveBaseline(insert): %v", err)
	}
	if source != dto.ValidationSourceFilelist || !bytes.Equal(raw, pristine) {
		t.Fatalf("insert source=%s bytes=%q", source, raw)
	}
}
