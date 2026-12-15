package vbf

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/testdata/ffx/tempdir"
)

// buildVBFNSW monta um .vbf na VARIANTE NSW: a mesma estrutura do Steam com
// uma tabela extra de numFiles × 16 bytes entre os hashes e as entradas (é
// o que o dump de Nintendo Switch tem). A entrada em si é idêntica.
func buildVBFNSW(t *testing.T, files map[string][]byte, compress bool) string {
	t.Helper()

	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sortStrings(names)

	var nameTab bytes.Buffer
	nameOffset := make(map[string]uint64, len(names))
	for _, n := range names {
		nameOffset[n] = uint64(nameTab.Len())
		nameTab.WriteString(n)
		nameTab.WriteByte(0)
	}

	type ent struct {
		name  string
		size  uint64
		start uint32
	}
	var (
		ents       []ent
		blockSizes []uint16
		chunks     [][]byte
		blockIx    uint32
	)
	for _, n := range names {
		e := ent{name: n, size: uint64(len(files[n])), start: blockIx}
		data := files[n]
		for pos := 0; pos < len(data); {
			end := min(pos+blockSize, len(data))
			stored, sz := encodeBlock(data[pos:end], compress, end == len(data))
			blockSizes = append(blockSizes, sz)
			chunks = append(chunks, stored)
			blockIx++
			pos = end
		}
		ents = append(ents, e)
	}

	nameTableLen := 4 + nameTab.Len()
	// 16 + nf*16 (hashes) + nf*16 (tabela extra) + nf*32 (entradas)
	headerLen := 16 + len(names)*64 + nameTableLen + len(blockSizes)*2

	payloadOff := make([]uint64, len(chunks))
	off := uint64(headerLen)
	for i, c := range chunks {
		payloadOff[i] = off
		off += uint64(len(c))
	}

	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, Magic)
	_ = binary.Write(&out, binary.LittleEndian, uint32(headerLen))
	_ = binary.Write(&out, binary.LittleEndian, uint64(len(names)))
	for _, n := range names {
		sum := md5.Sum([]byte(strings.ToLower(n)))
		out.Write(sum[:])
	}
	// Tabela extra do NSW: um segundo conjunto de hashes (o leitor a ignora,
	// mas o tamanho dela muda o fechamento do layout).
	for _, n := range names {
		sum := md5.Sum([]byte("nsw:" + strings.ToLower(n)))
		out.Write(sum[:])
	}
	for _, e := range ents {
		_ = binary.Write(&out, binary.LittleEndian, e.start)
		_ = binary.Write(&out, binary.LittleEndian, uint32(0))
		_ = binary.Write(&out, binary.LittleEndian, e.size)
		dataOff := uint64(headerLen)
		if int(e.start) < len(payloadOff) {
			dataOff = payloadOff[e.start]
		}
		_ = binary.Write(&out, binary.LittleEndian, dataOff)
		_ = binary.Write(&out, binary.LittleEndian, nameOffset[e.name])
	}
	_ = binary.Write(&out, binary.LittleEndian, uint32(nameTableLen))
	out.Write(nameTab.Bytes())
	for _, sz := range blockSizes {
		out.Write([]byte{byte(sz), byte(sz >> 8)})
	}
	if out.Len() != headerLen {
		t.Fatalf("montagem: headerLen calculado %d mas escrito %d", headerLen, out.Len())
	}
	for _, c := range chunks {
		out.Write(c)
	}
	sum := md5.Sum(out.Bytes()[:headerLen])
	out.Write(sum[:])

	path := filepath.Join(tempdir.TempDir(t), "nsw.vbf")
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func nswFixture() map[string][]byte {
	big := append(bytes.Repeat([]byte{0x5A}, blockSize), 0x5A) // 64 KiB + 1 byte
	return map[string][]byte{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp":           []byte("macro-payload-nsw"),
		"ffx_ps2/ffx/master/new_uspc/menu/menumain.bin":           big,
		"ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin": []byte("lockit-us"),
		"version_config/northamerica.txt":                         []byte("northamerica"),
	}
}

func TestOpenVariantNSWLayout(t *testing.T) {
	p := buildVBFNSW(t, nswFixture(), true)
	a, err := Open(p)
	if err != nil {
		t.Fatalf("Open variante NSW: %v", err)
	}
	defer a.Close()
	if a.layout != layoutNSW {
		t.Errorf("layout = %s, esperado nsw", a.layout)
	}
	if a.Len() != len(nswFixture()) {
		t.Errorf("Len = %d, esperado %d", a.Len(), len(nswFixture()))
	}
	if !a.Has("ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp") {
		t.Error("macrodic.dcp não encontrado no índice")
	}
	got, err := a.Read("ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin")
	if err != nil {
		t.Fatalf("Read lockit: %v", err)
	}
	if string(got) != "lockit-us" {
		t.Errorf("lockit = %q", got)
	}
	// O arquivo grande%...
	big, err := a.Read("ffx_ps2/ffx/master/new_uspc/menu/menumain.bin")
	if err != nil {
		t.Fatalf("Read menumain: %v", err)
	}
	if len(big) != blockSize+1 {
		t.Errorf("menumain = %d bytes, esperado %d", len(big), blockSize+1)
	}
	if !bytes.Equal(big, nswFixture()["ffx_ps2/ffx/master/new_uspc/menu/menumain.bin"]) {
		t.Error("payload de menumain divergiu do original")
	}
	// Árvore: filhos imediatos.
	nodes := a.List("")
	dirs := 0
	for _, n := range nodes {
		if n.IsDir {
			dirs++
		}
	}
	if dirs != 3 {
		t.Errorf("raiz: %d diretórios, esperado 3", dirs)
	}
	if got := a.List("ffx_ps2/ffx/master/new_uspc/menu"); len(got) != 2 {
		t.Errorf("menu: %d filhos, esperado 2", len(got))
	}
	if under := a.FilesUnder("ffx_ps2/ffx/master/new_uspc"); len(under) != 2 {
		t.Errorf("FilesUnder new_uspc = %d, esperado 2", len(under))
	}
}

func TestOpenVariantSteamUnchanged(t *testing.T) {
	p := buildVBF(t, nswFixture(), true)
	a, err := Open(p)
	if err != nil {
		t.Fatalf("Open variante Steam: %v", err)
	}
	defer a.Close()
	if a.layout != layoutSteam {
		t.Errorf("layout = %s, esperado steam", a.layout)
	}
	if a.Len() != len(nswFixture()) {
		t.Errorf("Len = %d, esperado %d", a.Len(), len(nswFixture()))
	}
}

// TestVariantNSWExtract exercita a extração (bloco a bloco) da variante NSW.
func TestVariantNSWExtract(t *testing.T) {
	files := map[string][]byte{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp":                      []byte("macro"),
		"ffx_ps2/ffx/master/new_uspc/event/obj_ps3/mi/mihn0200/mihn0200.bin": bytes.Repeat([]byte{0xAB}, 300000),
	}
	p := buildVBFNSW(t, files, true)
	a, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	dest := filepath.Join(tempdir.TempDir(t), "out")
	for _, e := range a.FilesUnder("") {
		if err := a.ExtractEntry(e, filepath.Join(dest, filepath.FromSlash(e.Path))); err != nil {
			t.Fatalf("ExtractEntry %s: %v", e.Path, err)
		}
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("lendo %s: %v", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s: %d bytes extraídos, conteúdo divergiu", name, len(got))
		}
	}
}

// TestVariantErrNotPanic garante que um .vbf com estrutura quebrada (o que
// inclui qualquer cabeçalho desconhecido) devolve ErrCorrupt em vez de
// estourar o processo: o dump do NSW fazia o leitor antigo alocar a lista de
// blocos a partir de campos lixosos.
func TestVariantErrNotPanic(t *testing.T) {
	files := nswFixture()
	p := buildVBFNSW(t, files, true)
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	// Corrompe o contador de arquivos: a entrada 0 passa a apitar para dados
	// que não existem e o fechamento do layout não pode fechar.
	broken := append([]byte(nil), raw...)
	binary.LittleEndian.PutUint64(broken[8:], 1<<40)
	bp := filepath.Join(tempdir.TempDir(t), "broken.vbf")
	if err := os.WriteFile(bp, broken, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(bp); err == nil {
		t.Error("Open deveria falhar no arquivo corrompido")
	}
	// Também um caminho que não é .vbf.
	txt := filepath.Join(tempdir.TempDir(t), "nao.vbf")
	if err := os.WriteFile(txt, []byte("SRYK e o resto é lixo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(txt); !strings.Contains(err.Error(), "vbf") {
		t.Errorf("erro inesperado: %v", err)
	}
}

// TestOpenRealVBFNSW abre os .vbf REAIS do dump de Nintendo Switch quando a
// máquina tem o dump (FFX_NSW_ROOT = ...\0100FE500D0CA000\romfs): confirma
// que a variante de cabeçalho do NSW fecha e que o payload decodifica.
func TestOpenRealVBFNSW(t *testing.T) {
	base := strings.TrimSpace(os.Getenv("FFX_NSW_ROOT"))
	if base == "" {
		t.Skip("dump NSW ausente (FFX_NSW_ROOT)")
	}
	for _, name := range []string{"metamenu.vbf", "FFX_Data.vbf", "FFX2_Data.vbf", "Common_Data.vbf"} {
		p := filepath.Join(base, "data", name)
		if _, err := os.Stat(p); err != nil {
			continue
		}
		a, err := Open(p)
		if err != nil {
			t.Fatalf("%s: Open: %v", name, err)
		}
		if a.Len() == 0 {
			t.Errorf("%s: índice vazio", name)
		}
		if a.layout != layoutNSW {
			t.Errorf("%s: layout = %s, esperado nsw", name, a.layout)
		}
		// Um arquivo pequeno conhecido: decodificar é a prova de que os
		// blocos e o índice casam (não só o MD5 do cabeçalho).
		const want = "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
		if name == "FFX_Data.vbf" {
			if !a.Has(want) {
				t.Errorf("%s: %s ausente do índice", name, want)
			} else if raw, rerr := a.Read(want); rerr != nil {
				t.Errorf("%s: Read(%s): %v", name, want, rerr)
			} else if len(raw) == 0 {
				t.Errorf("%s: %s devolveu vazio", name, want)
			} else {
				t.Logf("%s: %d arquivos, macrodic %d bytes", name, a.Len(), len(raw))
			}
		}
		_ = a.Close()
	}
}
