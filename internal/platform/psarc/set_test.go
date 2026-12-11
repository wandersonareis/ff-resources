package psarc

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func partPath(t *testing.T, dir, name string, files []synthFile) string {
	t.Helper()
	path := filepath.Join(dir, name)
	writeSynthetic(t, path, files)
	return path
}

func TestOpenSetMergesPartsFirstWins(t *testing.T) {
	dir := t.TempDir()
	p1 := partPath(t, dir, "FFX_Data_P1.psarc", []synthFile{
		{name: "ffx_ps2/a.bin", data: []byte("a1")},
		{name: "dup.bin", data: []byte("primeira")},
	})
	p2 := partPath(t, dir, "FFX_Data_P2.psarc", []synthFile{
		{name: "ffx_ps2/b.bin", data: []byte("b2")},
		{name: "dup.bin", data: []byte("segunda")},
	})
	p10 := partPath(t, dir, "FFX_Data_P10.psarc", []synthFile{
		{name: "ffx_ps2/c.bin", data: []byte("c10")},
	})

	// Ordem de entrada propositalmente fora da numeração.
	set, err := OpenSet([]string{p10, p2, p1})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	defer set.Close()
	if set.Parts() != 3 {
		t.Fatalf("Parts = %d", set.Parts())
	}
	want := []string{p1, p2, p10}
	got := set.Paths()
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Paths = %#v (esperado %#v)", got, want)
		}
	}
	if set.Path() != p1 {
		t.Fatalf("Path = %q", set.Path())
	}
	if set.EntriesCount() != 4 {
		t.Fatalf("EntriesCount = %d", set.EntriesCount())
	}
	if data, err := set.Read("dup.bin"); err != nil || string(data) != "primeira" {
		t.Fatalf("dup.bin = %q/%v (primeira parte deve ganhar)", data, err)
	}
	if data, err := set.Read("ffx_ps2/c.bin"); err != nil || string(data) != "c10" {
		t.Fatalf("c.bin = %q/%v", data, err)
	}
	kids := set.Children("")
	seen := map[string]bool{}
	for _, k := range kids {
		seen[k.Name] = true
	}
	for _, name := range []string{"ffx_ps2", "dup.bin"} {
		if !seen[name] {
			t.Fatalf("Children não tem %q: %#v", name, kids)
		}
	}
	if files := set.FilesUnder(""); len(files) != 4 {
		t.Fatalf("FilesUnder = %#v", files)
	}
	if size, isDir, ok := set.Stat("dup.bin"); !ok || isDir || size == 0 {
		t.Fatalf("Stat dup = %d/%v/%v", size, isDir, ok)
	}
	if _, isDir, ok := set.Stat("ffx_ps2"); !ok || !isDir {
		t.Fatal("Stat ffx_ps2 deveria ser diretório")
	}
	idx, ok := set.Lookup("DUP.BIN")
	if !ok || !bytes.Equal(mustRead(t, set, idx), []byte("primeira")) {
		t.Fatalf("Lookup/ReadEntry = %d/%v", idx, ok)
	}
}

func mustRead(t *testing.T, s *Set, i int) []byte {
	t.Helper()
	data, err := s.ReadEntry(i)
	if err != nil {
		t.Fatalf("ReadEntry(%d): %v", i, err)
	}
	return data
}

func TestOpenSetSkipsCorruptPart(t *testing.T) {
	dir := t.TempDir()
	p1 := partPath(t, dir, "FFX_Data_P1.psarc", []synthFile{{name: "a.bin", data: []byte("A")}})
	p2 := filepath.Join(dir, "FFX_Data_P2.psarc")
	if err := os.WriteFile(p2, []byte("PSAR"), 0o644); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "FFX_Data_P3.psarc")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	set, err := OpenSet([]string{p1, p2, empty})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	defer set.Close()
	if set.Parts() != 1 || len(set.Skipped()) != 2 {
		t.Fatalf("Parts/Skipped = %d/%d (%v)", set.Parts(), len(set.Skipped()), set.Skipped())
	}
	if _, err := OpenSet([]string{p2, empty}); err == nil {
		t.Fatal("OpenSet deveria falhar sem nenhuma parte válida")
	}
}

func TestSortPartsNatural(t *testing.T) {
	got := SortParts([]string{"FFX_Data_P10.psarc", "FFX_Data_P2.psarc", "FFX_Data_P1.psarc", "FFX_Data.psarc"})
	want := []string{"FFX_Data_P1.psarc", "FFX_Data_P2.psarc", "FFX_Data_P10.psarc", "FFX_Data.psarc"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SortParts = %#v", got)
		}
	}
}
