package psarc

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

type synthFile struct {
	name string
	data []byte
}

func zlibBlock(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w, err := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// writeSynthetic cria um PSARC mínimo com a tabela de nomes (entrada 0) e os
// arquivos informados (um bloco zlib cada).
func writeSynthetic(t *testing.T, path string, files []synthFile) {
	t.Helper()
	var names bytes.Buffer
	for _, f := range files {
		names.WriteString("/" + f.name + "\n")
	}
	const blockSize = 65536
	payloads := make([][]byte, 0, len(files)+1)
	sizes := make([]uint64, 0, len(files)+1)
	payloads = append(payloads, zlibBlock(t, names.Bytes()))
	sizes = append(sizes, uint64(names.Len()))
	for _, f := range files {
		payloads = append(payloads, zlibBlock(t, f.data))
		sizes = append(sizes, uint64(len(f.data)))
	}
	startData := uint32(HeaderSize + (len(files)+1)*EntrySize + (len(files)+1)*2)
	offsets := make([]uint32, len(payloads))
	off := startData
	for i, p := range payloads {
		offsets[i] = off
		off += uint32(len(p))
	}
	out := make([]byte, 0, off)
	hdr := make([]byte, HeaderSize)
	copy(hdr[0:4], Magic)
	binary.BigEndian.PutUint16(hdr[4:6], 1)
	binary.BigEndian.PutUint16(hdr[6:8], 4)
	copy(hdr[8:12], "zlib")
	binary.BigEndian.PutUint32(hdr[12:16], startData)
	binary.BigEndian.PutUint32(hdr[16:20], EntrySize)
	binary.BigEndian.PutUint32(hdr[20:24], uint32(len(payloads)))
	binary.BigEndian.PutUint32(hdr[24:28], blockSize)
	out = append(out, hdr...)
	for i := range payloads {
		e := make([]byte, EntrySize)
		binary.BigEndian.PutUint32(e[16:20], uint32(i))
		put40(e[20:25], sizes[i]) // tamanho descomprimido
		put40(e[25:30], uint64(offsets[i]))
		out = append(out, e...)
	}
	// zsize de cada bloco
	for _, p := range payloads {
		z := make([]byte, 2)
		binary.BigEndian.PutUint16(z, uint16(len(p)))
		out = append(out, z...)
	}
	for _, p := range payloads {
		out = append(out, p...)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOpenReadReplace(t *testing.T) {
	dir := t.TempDir()
	pristine := filepath.Join(dir, "a.psarc")
	writeSynthetic(t, pristine, []synthFile{
		{"a.bin", []byte("conteudo A")},
		{"b.bin", []byte("conteudo B")},
	})

	a, err := Open(pristine)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer a.Close()
	if a.Header.FilesCount != 3 {
		t.Fatalf("filesCount = %d", a.Header.FilesCount)
	}
	if names := a.Names(); len(names) != 2 || names[0] != "/a.bin" {
		t.Fatalf("nomes = %#v", names)
	}
	if idx, ok := a.Lookup("/A.BIN"); !ok || idx != 1 {
		t.Fatalf("Lookup case-insensitive = %d/%v", idx, ok)
	}
	data, err := a.Read("a.bin")
	if err != nil || string(data) != "conteudo A" {
		t.Fatalf("Read a = %q/%v", data, err)
	}
	if size, isDir, ok := a.Stat("/"); !ok || !isDir || size != 0 {
		t.Fatalf("Stat raiz = %d/%v/%v", size, isDir, ok)
	}
	if size, isDir, ok := a.Stat("a.bin"); !ok || isDir || size == 0 {
		t.Fatalf("Stat a.bin = %d/%v/%v", size, isDir, ok)
	}
	children := a.Children("")
	if len(children) != 2 || children[0].Name != "a.bin" || children[0].IsDir {
		t.Fatalf("Children = %#v", children)
	}

	// Substitui um arquivo e confere o outro intacto.
	out := filepath.Join(dir, "b.psarc")
	big := bytes.Repeat([]byte("X"), 150000) // 3 blocos
	n, err := BuildReplace(pristine, map[string][]byte{"/a.bin": big}, out)
	if err != nil {
		t.Fatalf("BuildReplace: %v", err)
	}
	if n != 1 {
		t.Fatalf("substituídas = %d", n)
	}
	a2, err := Open(out)
	if err != nil {
		t.Fatalf("Open novo: %v", err)
	}
	defer a2.Close()
	got, err := a2.Read("a.bin")
	if err != nil || !bytes.Equal(got, big) {
		t.Fatalf("a.bin novo: len=%d err=%v", len(got), err)
	}
	gotB, err := a2.Read("b.bin")
	if err != nil || string(gotB) != "conteudo B" {
		t.Fatalf("b.bin = %q/%v", gotB, err)
	}
	if names := a2.Names(); len(names) != 2 {
		t.Fatalf("nomes do novo = %#v", names)
	}

	// Extração em disco.
	dest := filepath.Join(dir, "extraido")
	if _, err := a2.ExtractAll(dest, ""); err != nil {
		t.Fatalf("ExtractAll: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(dest, "a.bin")); err != nil || !bytes.Equal(b, big) {
		t.Fatalf("extraído a.bin: %v", err)
	}
}

func TestFilesUnderAndChildrenDirs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.psarc")
	writeSynthetic(t, path, []synthFile{
		{"ffx_ps2/ffx/master/new_uspc/menu/a.bin", []byte("A")},
		{"ffx_ps2/ffx/master/new_uspc/menu/b.bin", []byte("B")},
	})
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	files := a.FilesUnder("ffx_ps2/ffx/master/new_uspc/menu")
	if len(files) != 2 {
		t.Fatalf("FilesUnder = %#v", files)
	}
	kids := a.Children("ffx_ps2/ffx/master/new_uspc/menu")
	if len(kids) != 2 || kids[0].Name != "a.bin" || kids[1].Name != "b.bin" {
		t.Fatalf("Children menu = %#v", kids)
	}
}
