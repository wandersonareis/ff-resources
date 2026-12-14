package populate

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

func entryOf(rel string, data []byte) Entry {
	return Entry{Rel: rel, Size: uint64(len(data)), Hash: xxhash.Sum64(data)}
}

// fakeIndex monta um MapIndex em memória a partir de path→bytes.
func fakeIndex(files map[string][]byte) *MapIndex {
	ix := NewMapIndex(nil)
	for rel, data := range files {
		data := data
		rel := rel
		ix.Add(&Ref{
			NativeRel: rel,
			Size:      uint64(len(data)),
			Read:      func() ([]byte, error) { return data, nil },
		})
	}
	return ix
}

func writeDest(t *testing.T, dest, rel string, data []byte) {
	t.Helper()
	p := filepath.Join(dest, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListRoundTrip(t *testing.T) {
	entries := []Entry{
		{Rel: "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", Size: 14625, Hash: 0x0123456789abcdef},
		{Rel: "a/b.bin", Size: 0, Hash: 0},
	}
	blob, err := EncodeList(entries)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeList(blob)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Rel != "a/b.bin" || got[1].Size != 14625 || got[1].Hash != 0x0123456789abcdef {
		t.Fatalf("round-trip = %+v", got)
	}
}

func TestListDuplicadaRecusa(t *testing.T) {
	if _, err := EncodeList([]Entry{{Rel: "a/b.bin", Size: 1, Hash: 1}, {Rel: "a/b.bin", Size: 2, Hash: 2}}); err == nil {
		t.Fatal("EncodeList devia recusar entrada duplicada")
	}
}

func TestListAdulteradaFalha(t *testing.T) {
	blob, err := EncodeList([]Entry{{Rel: "a/b.bin", Size: 3, Hash: 42}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(blob))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	plain[len(plain)-1] ^= 0xff
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeList(buf.Bytes()); err == nil {
		t.Fatal("DecodeList devia falhar com checksum divergente")
	}
	if _, err := DecodeList(blob[:len(blob)/2]); err == nil {
		t.Fatal("DecodeList devia falhar com blob truncado")
	}
	if _, err := DecodeList(nil); err == nil {
		t.Fatal("DecodeList devia falhar com blob vazio")
	}
}

func TestMapIndexFirstWinsELowerKey(t *testing.T) {
	ix := NewMapIndex(nil)
	ix.Add(&Ref{NativeRel: "A/B.bin", Read: func() ([]byte, error) { return []byte("1"), nil }})
	if ix.Add(&Ref{NativeRel: "a/b.bin", Read: func() ([]byte, error) { return []byte("2"), nil }}) {
		t.Fatal("segunda ocorrência não devia entrar")
	}
	ref, ok := ix.Lookup("a/B.BIN")
	if !ok {
		t.Fatal("lookup case-insensitive falhou")
	}
	data, _ := ref.Read()
	if string(data) != "1" || ix.Len() != 1 {
		t.Fatalf("primeira ocorrência devia vencer: ok=%v len=%d", ok, ix.Len())
	}
}

func TestPopulateGravaEPulaPristine(t *testing.T) {
	data := []byte("BYTES-PRISTINE")
	rel := "dir/file.bin"
	ix := fakeIndex(map[string][]byte{rel: data})
	dest := t.TempDir()
	entries := []Entry{entryOf(rel, data)}

	res, err := Populate(entries, ix, dest, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Written != 1 || res.Repaired != 0 || res.Existing != 0 {
		t.Fatalf("primeiro populate = %+v", res)
	}
	got, err := os.ReadFile(filepath.Join(dest, "dir", "file.bin"))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("gravado = %q, %v", got, err)
	}
	// Segundo populate: pristine por tamanho+hash → pulado.
	res, err = Populate(entries, ix, dest, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Existing != 1 || res.Written != 0 || res.Repaired != 0 {
		t.Fatalf("complemento pristine = %+v", res)
	}
}

func TestPopulateReparaTamanhoEHashDivergentes(t *testing.T) {
	dataA, dataB := []byte("AAAA"), []byte("BBBBBB")
	relA, relB := "a.bin", "b.bin"
	ix := fakeIndex(map[string][]byte{relA: dataA, relB: dataB})
	dest := t.TempDir()
	writeDest(t, dest, relA, []byte("XXXX")) // mesmo tamanho, bytes outros (corrompido)
	writeDest(t, dest, relB, []byte("curto")) // tamanho divergente
	entries := []Entry{entryOf(relA, dataA), entryOf(relB, dataB)}

	res, err := Populate(entries, ix, dest, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Written != 0 || res.Repaired != 2 || res.ExistingCorrupt != 2 {
		t.Fatalf("reparo = %+v", res)
	}
	for rel, want := range map[string][]byte{relA: dataA, relB: dataB} {
		got, _ := os.ReadFile(filepath.Join(dest, rel))
		if !bytes.Equal(got, want) {
			t.Fatalf("%s reparado = %q, queria %q", rel, got, want)
		}
	}
}

func TestPopulateDivergenteEMissing(t *testing.T) {
	rel := "a.bin"
	ix := fakeIndex(map[string][]byte{rel: []byte("BYTES-REAIS")})
	dest := t.TempDir()
	entries := []Entry{
		entryOf(rel, []byte("BYTES-OUTROS")), // hash ≠ fonte: não-pristine
		entryOf("gone.bin", []byte("ninguem")),
	}
	res, err := Populate(entries, ix, dest, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Written != 0 || res.Divergent != 1 || res.Missing != 1 {
		t.Fatalf("resultado = %+v", res)
	}
	if _, err := os.Stat(filepath.Join(dest, rel)); !os.IsNotExist(err) {
		t.Fatalf("divergente não devia ter sido escrito: %v", err)
	}
}

func TestPreviewContaCorrompidoSemGravar(t *testing.T) {
	data := []byte("BYTES")
	rel := "a.bin"
	ix := fakeIndex(map[string][]byte{rel: data})
	dest := t.TempDir()
	writeDest(t, dest, rel, []byte("XXXXX")) // mesmo tamanho, hash outro
	entries := []Entry{entryOf(rel, data), entryOf("gone.bin", []byte("x"))}

	res, err := Preview(entries, ix, dest)
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 || res.Found != 1 || res.Missing != 1 || res.Existing != 0 ||
		res.ExistingCorrupt != 1 || res.ToWrite != 1 || res.BytesToWrite != int64(len(data)) {
		t.Fatalf("preview = %+v", res)
	}
	if len(res.CorruptList) != 1 || res.CorruptList[0] != rel {
		t.Fatalf("amostra corrompidos = %v", res.CorruptList)
	}
	// Nada foi tocado no destino.
	got, _ := os.ReadFile(filepath.Join(dest, rel))
	if string(got) != "XXXXX" {
		t.Fatalf("preview tocou o destino: %q", got)
	}
}

func TestSafeJoinRejeitaEscape(t *testing.T) {
	for _, rel := range []string{"../x.bin", "a/../../x.bin"} {
		if _, err := SafeJoin(t.TempDir(), rel); err == nil {
			t.Fatalf("SafeJoin(%q) devia recusar", rel)
		}
	}
	dest := t.TempDir()
	// Barra inicial (nomes do PSARC) é tratada como relativa à raiz.
	got, err := SafeJoin(dest, "/a/b.bin")
	if err != nil {
		t.Fatalf("SafeJoin com barra inicial falhou: %v", err)
	}
	if got != filepath.Join(dest, "a", "b.bin") {
		t.Fatalf("SafeJoin(/a/b.bin) = %q", got)
	}
}

func TestReferencePathsComInclude(t *testing.T) {
	root := t.TempDir()
	writeDest(t, root, "txtres/x.ztr", []byte("1"))
	writeDest(t, root, "filelist/zone/f.bin", []byte("2"))
	writeDest(t, root, "gui/title.win32.imgb", []byte("3"))
	paths, err := ReferencePaths(root, func(rel string) bool {
		return rel != "filelist" && !strings.HasPrefix(rel, "filelist/")
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "gui/title.win32.imgb,txtres/x.ztr"
	if strings.Join(paths, ",") != want {
		t.Fatalf("paths = %v, queria %s", paths, want)
	}
}

func TestBuildEntriesDedupENativo(t *testing.T) {
	ix := fakeIndex(map[string][]byte{"title.ps3.imgb": []byte("IMG"), "x.bin": []byte("X")})
	refs := []string{"title.win32.imgb", "x.bin", "gone.bin"}
	cands := func(rel string) []string {
		return []string{strings.Replace(rel, ".win32.", ".ps3.", 1), rel}
	}
	entries, missing, readErrors := BuildEntries(refs, ix, cands)
	if len(entries) != 2 || entries[0].Rel != "title.ps3.imgb" {
		t.Fatalf("entries = %+v (missing=%v errors=%v)", entries, missing, readErrors)
	}
	if len(missing) != 1 || missing[0] != "gone.bin" {
		t.Fatalf("missing = %v", missing)
	}
}
