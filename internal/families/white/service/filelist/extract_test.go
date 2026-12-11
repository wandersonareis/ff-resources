package filelist

import (
	"bytes"
	"compress/zlib"
	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"testing"
)

// buildWhiteBin monta um WHITE BIN sintético: um arquivo comprimido (zlib)
// no setor 1 e o filelist que o indexa. Devolve o caminho do bin e a coleção
// já parseada.
func buildWhiteBin(t *testing.T, vpath string, payload []byte) (string, *fl.Collection) {
	t.Helper()
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write(payload); err != nil {
		t.Fatalf("zlib.Write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zlib.Close: %v", err)
	}
	cmp := buf.Bytes()
	if len(cmp) == len(payload) {
		t.Fatal("payload comprimido do mesmo tamanho: o teste precisa de um arquivo comprimido")
	}
	bin := make([]byte, 2048)
	bin = append(bin, cmp...)

	loc := fl.FileLocation{
		PosSectors: 1,
		UncmpSize:  uint32(len(payload)),
		CmpSize:    uint32(len(cmp)),
		Path:       vpath,
	}
	coll := &fl.Collection{
		GameCode: fl.GameFF131,
		Chunks: []fl.Chunk{{
			ID: 0,
			Entries: []fl.Entry{
				{FileCode: 1, FileInfo: fl.FormatFileInfo(loc)},
			},
		}},
	}
	raw, err := coll.Build()
	if err != nil {
		t.Fatalf("Collection.Build: %v", err)
	}
	parsed, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatalf("filelist.Parse: %v", err)
	}
	path := filepath.Join(servicetest.TempDir(t), "white.bin")
	servicetest.WriteFile(t, path, bin)
	return path, parsed
}

// TestExtractIndexEntriesGlobal confere que um índice global grava em
// data/steam/partN/<caminho interno>.
func TestExtractIndexEntriesGlobal(t *testing.T) {
	root := servicetest.TempDir(t)
	dataDir := filepath.Join(root, "data", "steam", "part1")
	payload := []byte("GLOBAL-CONTENT")
	vpath := "txtres/resident/book/txtres_us.ztr"

	bin, coll := buildWhiteBin(t, vpath, payload)
	idx := &core.FilelistIndex{Container: bin, Coll: coll}

	res := ExtractIndexEntriesToData(dataDir, "", idx, []IndexEntry{{Path: vpath}}, false)
	if len(res.Errors) > 0 {
		t.Fatalf("erros: %v", res.Errors)
	}
	if res.Written != 1 || res.Requested != 1 {
		t.Fatalf("resultado: %+v", res)
	}

	got, err := os.ReadFile(filepath.Join(dataDir, filepath.FromSlash(vpath)))
	if err != nil {
		t.Fatalf("leitura: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("conteúdo: %q, quer %q", got, payload)
	}
}

// TestExtractIndexEntriesZone confere que um índice de zona grava em
// data/steam/partN/zone/<z>/<caminho relativo> — o caminho canônico do app.
func TestExtractIndexEntriesZone(t *testing.T) {
	root := servicetest.TempDir(t)
	dataDir := filepath.Join(root, "data", "steam", "part1")
	payload := []byte("ZONE-CONTENT")
	vpath := "txtres/resident/book/txtres_us.ztr"

	bin, coll := buildWhiteBin(t, vpath, payload)
	idx := &core.FilelistIndex{Container: bin, Coll: coll}

	res := ExtractIndexEntriesToData(dataDir, "z000", idx, []IndexEntry{{Path: vpath}}, false)
	if len(res.Errors) > 0 {
		t.Fatalf("erros: %v", res.Errors)
	}
	if res.Written != 1 {
		t.Fatalf("resultado: %+v", res)
	}

	got, err := os.ReadFile(filepath.Join(dataDir, "zone", "z000", filepath.FromSlash(vpath)))
	if err != nil {
		t.Fatalf("leitura: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("conteúdo: %q, quer %q", got, payload)
	}
}

// TestExtractIndexEntriesSkipsExisting confere o force=false/true.
func TestExtractIndexEntriesSkipsExisting(t *testing.T) {
	root := servicetest.TempDir(t)
	dataDir := filepath.Join(root, "data", "steam", "part1")
	payload := []byte("ONE")
	vpath := "txtres/x_us.ztr"
	bin, coll := buildWhiteBin(t, vpath, payload)
	idx := &core.FilelistIndex{Container: bin, Coll: coll}
	entries := []IndexEntry{{Path: vpath}}

	first := ExtractIndexEntriesToData(dataDir, "", idx, entries, false)
	if first.Written != 1 || first.Skipped != 0 {
		t.Fatalf("primeira extração: %+v", first)
	}
	second := ExtractIndexEntriesToData(dataDir, "", idx, entries, false)
	if second.Written != 0 || second.Skipped != 1 {
		t.Fatalf("segunda extração: %+v", second)
	}
	forced := ExtractIndexEntriesToData(dataDir, "", idx, entries, true)
	if forced.Written != 1 || forced.Skipped != 0 {
		t.Fatalf("extração forçada: %+v", forced)
	}
}

// TestSelectExtractEntries confere a seleção por arquivo e por diretório.
func TestSelectExtractEntries(t *testing.T) {
	entries := []IndexEntry{
		{Path: "txtres/a/x_us.ztr"},
		{Path: "txtres/a/y_us.ztr"},
		{Path: "txtres/b/z_us.ztr"},
	}

	byFile := SelectExtractEntries(entries, []string{"txtres/a/x_us.ztr"})
	if len(byFile) != 1 || byFile[0].Path != "txtres/a/x_us.ztr" {
		t.Fatalf("seleção por arquivo: %+v", byFile)
	}

	byDir := SelectExtractEntries(entries, []string{"txtres/a"})
	if len(byDir) != 2 {
		t.Fatalf("seleção por diretório: %+v", byDir)
	}

	if got := SelectExtractEntries(entries, []string{"txtres/b/z_us.ztr"}); len(got) != 1 {
		t.Fatalf("seleção com barras invertidas: %+v", got)
	}
}
