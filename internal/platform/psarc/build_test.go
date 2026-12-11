package psarc

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// synthPlan é o plano de uma entrada no escritor sintético (com o layout do
// PS4: padding antes de multi-bloco, registrado como slot extra).
type synthPlan struct {
	data    []byte
	blocks  [][]byte
	zsizes  []uint16
	pad     uint64
	padSlot bool
	extra   bool
}

func newSynthPlan(t *testing.T, data []byte, raw bool) synthPlan {
	t.Helper()
	const blockSize = DefaultBlockSize
	p := synthPlan{data: data}
	if len(data) == 0 {
		p.extra = true
		return p
	}
	for off := 0; off < len(data); off += blockSize {
		end := off + blockSize
		if end > len(data) {
			end = len(data)
		}
		chunk := data[off:end]
		if !raw && len(chunk) == blockSize {
			if comp := zlibBlock(t, chunk); len(comp) < len(chunk) {
				p.blocks = append(p.blocks, comp)
				p.zsizes = append(p.zsizes, uint16(len(comp)))
				continue
			}
		}
		p.blocks = append(p.blocks, chunk)
		if len(chunk) == blockSize {
			p.zsizes = append(p.zsizes, 0)
		} else {
			p.zsizes = append(p.zsizes, uint16(len(chunk)))
		}
	}
	return p
}

// writeAlignedPSARC cria um PSARC com a regra de layout do PS4: a entrada com
// mais de um bloco começa alinhada em `align` e o padding é registrado como um
// slot extra na tabela de zsizes da entrada anterior. Entradas de tamanho 0
// ganham um slot 0 (como nos arquivos reais).
func writeAlignedPSARC(t *testing.T, path string, files []synthFile, align int) {
	t.Helper()
	const blockSize = DefaultBlockSize

	var names bytes.Buffer
	for _, f := range files {
		names.WriteString("/" + f.name + "\n")
	}

	plans := make([]synthPlan, 0, len(files)+1)
	plans = append(plans, newSynthPlan(t, names.Bytes(), false))
	for _, f := range files {
		plans = append(plans, newSynthPlan(t, f.data, f.raw))
	}

	payloadLen := func(zs []uint16) uint64 {
		var total uint64
		for _, z := range zs {
			if z == 0 {
				total += blockSize
				continue
			}
			total += uint64(z)
		}
		return total
	}
	multiBlock := func(i int) bool {
		return len(plans[i].blocks) > 1
	}

	zidxOf := make([]int, len(plans))
	var zcount uint64
	for i := range plans {
		zidxOf[i] = int(zcount)
		if align > 0 && i+1 < len(plans) && multiBlock(i+1) {
			plans[i].padSlot = true
		}
		zcount += uint64(len(plans[i].zsizes))
		if plans[i].extra {
			zcount++
		}
		if plans[i].padSlot {
			zcount++
		}
	}
	startData := uint64(HeaderSize) + uint64(len(plans))*EntrySize + zcount*2
	offsets := make([]uint64, len(plans))
	cursor := startData
	for i := range plans {
		offsets[i] = cursor
		cursor += payloadLen(plans[i].zsizes)
		if plans[i].padSlot && align > 0 {
			if rem := cursor % uint64(align); rem != 0 {
				plans[i].pad = uint64(align) - rem
			}
			cursor += plans[i].pad
		}
	}

	out := make([]byte, 0, cursor)
	hdr := make([]byte, HeaderSize)
	copy(hdr[0:4], Magic)
	binary.BigEndian.PutUint16(hdr[4:6], 1)
	binary.BigEndian.PutUint16(hdr[6:8], 4)
	copy(hdr[8:12], "zlib")
	binary.BigEndian.PutUint32(hdr[12:16], uint32(startData))
	binary.BigEndian.PutUint32(hdr[16:20], EntrySize)
	binary.BigEndian.PutUint32(hdr[20:24], uint32(len(plans)))
	binary.BigEndian.PutUint32(hdr[24:28], blockSize)
	out = append(out, hdr...)

	for i := range plans {
		e := make([]byte, EntrySize)
		if i > 0 {
			h := NameHash(files[i-1].name)
			copy(e[0:16], h[:])
		}
		binary.BigEndian.PutUint32(e[16:20], uint32(zidxOf[i]))
		put40(e[20:25], uint64(len(plans[i].data)))
		put40(e[25:30], offsets[i])
		out = append(out, e...)
	}
	for i := range plans {
		for _, z := range plans[i].zsizes {
			out = append(out, byte(z>>8), byte(z))
		}
		if plans[i].extra {
			out = append(out, 0, 0)
		}
		if plans[i].padSlot {
			out = append(out, byte(plans[i].pad>>8), byte(plans[i].pad))
		}
	}
	for i := range plans {
		for _, b := range plans[i].blocks {
			out = append(out, b...)
		}
		for k := uint64(0); k < plans[i].pad; k++ {
			out = append(out, 0)
		}
	}

	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildReplaceNoopIsByteIdentical(t *testing.T) {
	big := bytes.Repeat([]byte("L"), DefaultBlockSize+4096)
	for _, tc := range []struct {
		name  string
		align int
		files []synthFile
	}{
		{
			name:  "contíguo",
			align: 0,
			files: []synthFile{
				{name: "a.bin", data: []byte("conteudo A")},
				{name: "big.bin", data: big, raw: true},
				{name: "vazio.bin", data: nil},
			},
		},
		{
			name:  "alinhado 8 KiB",
			align: 8192,
			files: []synthFile{
				{name: "a.bin", data: []byte("conteudo A")},
				{name: "big.bin", data: big, raw: true},
				{name: "b.bin", data: bytes.Repeat([]byte("B"), 300)},
				{name: "vazio.bin", data: nil},
				{name: "big2.bin", data: bytes.Repeat([]byte{0x5A}, 3*DefaultBlockSize), raw: true},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "src.psarc")
			writeAlignedPSARC(t, src, tc.files, tc.align)
			raw, err := os.ReadFile(src)
			if err != nil {
				t.Fatal(err)
			}
			a, err := Open(src)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			layout := DetectLayout(a)
			a.Close()
			if layout.AlignMultiBlock != tc.align {
				t.Fatalf("DetectLayout = %d (esperado %d)", layout.AlignMultiBlock, tc.align)
			}

			out := filepath.Join(dir, "out.psarc")
			res, err := BuildReplaceWithOptions(src, nil, out, BuildOptions{Verify: true, VerifyDeep: true})
			if err != nil {
				t.Fatalf("BuildReplaceWithOptions: %v", err)
			}
			if res.Replaced != 0 || res.Entries != len(tc.files)+1 {
				t.Fatalf("resultado inesperado: %+v", res)
			}
			got, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, raw) {
				t.Fatalf("no-op não é byte-a-byte (origem %d bytes, saída %d bytes)", len(raw), len(got))
			}
		})
	}
}

func TestBuildReplaceKeepsLayoutAndUntouchedBlocks(t *testing.T) {
	big := bytes.Repeat([]byte("Q"), 2*DefaultBlockSize+123)
	files := []synthFile{
		{name: "a.bin", data: []byte("conteudo A")},
		{name: "big.bin", data: big, raw: true},
		{name: "text.bin", data: []byte("linha original")},
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src.psarc")
	writeAlignedPSARC(t, src, files, 8192)

	out := filepath.Join(dir, "out.psarc")
	replacement := bytes.Repeat([]byte("novo texto "), 12000) // multi-bloco
	res, err := BuildReplaceWithOptions(src, map[string][]byte{"text.bin": replacement}, out, BuildOptions{
		Verify:     true,
		VerifyDeep: true,
	})
	if err != nil {
		t.Fatalf("BuildReplaceWithOptions: %v", err)
	}
	if res.Replaced != 1 || res.Layout.AlignMultiBlock != 8192 {
		t.Fatalf("resultado inesperado: %+v", res)
	}

	a, err := Open(out)
	if err != nil {
		t.Fatalf("Open saída: %v", err)
	}
	defer a.Close()
	got, err := a.Read("text.bin")
	if err != nil {
		t.Fatalf("Read substituído: %v", err)
	}
	if !bytes.Equal(got, replacement) {
		t.Fatalf("conteúdo substituído difere (%d bytes)", len(got))
	}
	orig, err := a.Read("big.bin")
	if err != nil || !bytes.Equal(orig, big) {
		t.Fatalf("big.bin intocado mudou: %v", err)
	}
	for i, e := range a.Entries {
		if blocksFor(e.Size, a.Header.BlockSize) > 1 && e.Offset%8192 != 0 {
			t.Fatalf("entrada %d (%s) não alinhada: offset %d", i, e.Name, e.Offset)
		}
	}
}

func TestBuildReplaceRejectsUnknownAndEmpty(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.psarc")
	writeSynthetic(t, src, []synthFile{{name: "a.bin", data: []byte("A")}})

	if _, err := BuildReplaceWithOptions(src, map[string][]byte{"nao_existe.bin": []byte("x")},
		filepath.Join(dir, "x.psarc"), BuildOptions{}); err == nil {
		t.Fatal("substituição de entrada inexistente aceita")
	}
	if _, err := BuildReplaceWithOptions(src, map[string][]byte{"a.bin": {}},
		filepath.Join(dir, "y.psarc"), BuildOptions{}); err == nil {
		t.Fatal("substituição vazia aceita")
	}
}
