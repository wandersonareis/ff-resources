package populate

import (
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
	sharedpop "ffresources/internal/shared/populate"
)

// --- descoberta -------------------------------------------------------

func TestFindSourcesVbf(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "FFX_Data.vbf")
	if err := os.WriteFile(path, []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}

	srcs := FindSources(testEnv(common.PlatformSteam), common.PlatformSteam, dir)
	if len(srcs) != 1 {
		t.Fatalf("fontes = %d, queria 1 (%+v)", len(srcs), srcs)
	}
	if srcs[0].Kind != KindVBF {
		t.Fatalf("kind = %q, queria %q", srcs[0].Kind, KindVBF)
	}
	if len(srcs[0].Paths) != 1 || srcs[0].Paths[0] != path {
		t.Fatalf("paths = %v, queria [%s]", srcs[0].Paths, path)
	}
}

// As partes do PS4 vêm em ordem NATURAL (P2 antes de P10), não alfabética.
func TestFindSourcesPsarcParts(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"FFX_Data_P1.psarc", "FFX_Data_P2.psarc", "FFX_Data_P10.psarc", "outro.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	srcs := FindSources(testEnv(common.PlatformPS4), common.PlatformPS4, dir)
	if len(srcs) != 1 {
		t.Fatalf("fontes = %d, queria 1 (%+v)", len(srcs), srcs)
	}
	got := srcs[0].Paths
	if len(got) != 3 || srcs[0].Kind != KindPSARC {
		t.Fatalf("fonte = %+v", srcs[0])
	}
	for i, want := range []string{"FFX_Data_P1.psarc", "FFX_Data_P2.psarc", "FFX_Data_P10.psarc"} {
		if filepath.Base(got[i]) != want {
			t.Fatalf("parte %d = %q, queria %q", i, filepath.Base(got[i]), want)
		}
	}
}

// Steam não procura PSARC e PS3 não procura .vbf.
func TestFindSourcesPorPlataforma(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"FFX_Data.psarc", "FFX_Data_P1.psarc"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if srcs := FindSources(testEnv(common.PlatformSteam), common.PlatformSteam, dir); len(srcs) != 0 {
		t.Fatalf("Steam não devia achar PSARC: %+v", srcs)
	}
	if srcs := FindSources(testEnv(common.PlatformPS3), common.PlatformPS3, dir); len(srcs) != 1 {
		t.Fatalf("PS3 devia achar o .psarc único: %+v", srcs)
	}
}

func TestFindSourcesNenhum(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []common.Platform{common.PlatformSteam, common.PlatformPS3, common.PlatformPS4} {
		if srcs := FindSources(testEnv(p), p, dir); len(srcs) != 0 {
			t.Fatalf("%s: fontes = %+v, queria nenhuma", p, srcs)
		}
	}
}

// --- populate ---------------------------------------------------------

func TestPopulateErroSemFonte(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "out")
	if _, err := Populate(testEnv(common.PlatformSteam), common.PlatformSteam, dest, Options{Roots: []string{t.TempDir()}}); err == nil {
		t.Fatal("Populate devia falhar sem container")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destino não devia ser criado: %v", err)
	}
}

// Round-trip real pelo codec: monta um .vbf com a estrutura do jogo, extrai
// e confere bytes e caminhos no destino.
func TestPopulateExtraiArvoreDoVBF(t *testing.T) {
	files := map[string][]byte{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp":              []byte("MACRODIC"),
		"ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2":    []byte("HELP"),
		"ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin":    []byte("LOCKIT"),
		"ffx-2_data/gamedata/ps3data/lockit/ffx2_loc_kit_ps3_us.bin": []byte("LOCKIT2"),
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "FFX_Data.vbf"), buildVBF(t, files), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "steam")
	var seen []string
	res, err := Populate(testEnv(common.PlatformSteam), common.PlatformSteam, dest, Options{
		Roots:  []string{dir},
		OnFile: func(rel string, _ int64) { seen = append(seen, rel) },
	})
	if err != nil {
		t.Fatalf("populate: %v", err)
	}
	if res.Files != len(files) {
		t.Fatalf("arquivos = %d, queria %d (failed=%v)", res.Files, len(files), res.Failed)
	}
	if res.Source.Kind != KindVBF || res.Source.Entries != len(files) {
		t.Fatalf("fonte = %+v", res.Source)
	}
	if len(seen) != len(files) || res.Bytes == 0 {
		t.Fatalf("OnFile chamado %d vezes, bytes=%d", len(seen), res.Bytes)
	}
	for rel, want := range files {
		got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("lendo %s: %v", rel, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%s = %q, queria %q", rel, got, want)
		}
	}
}

// O mesmo núcleo de escrita para o PSARC: um sintético de 3 partes com
// arquivos espalhados entre elas.
func TestPopulateExtraiArvoreDoPsarc(t *testing.T) {
	p1 := map[string]string{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp": "MACRODIC",
	}
	p2 := map[string]string{
		"ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2": "HELP",
	}
	p3 := map[string]string{
		"ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin": "LOCKIT",
	}
	dir := t.TempDir()
	for i, part := range []map[string]string{p1, p2, p3} {
		if err := os.WriteFile(filepath.Join(dir, "FFX_Data_P"+string(rune('1'+i))+".psarc"), buildPSARC(t, part), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	dest := filepath.Join(t.TempDir(), "ps4")
	res, err := Populate(testEnv(common.PlatformPS4), common.PlatformPS4, dest, Options{Roots: []string{dir}})
	if err != nil {
		t.Fatalf("populate: %v", err)
	}
	if res.Files != 3 || res.Source.Kind != KindPSARC || res.Source.Entries != 3 {
		t.Fatalf("resultado = %+v", res)
	}
	for _, want := range []struct{ rel, body string }{
		{"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", "MACRODIC"},
		{"ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2", "HELP"},
		{"ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin", "LOCKIT"},
	} {
		got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(want.rel)))
		if err != nil {
			t.Fatalf("lendo %s: %v", want.rel, err)
		}
		if string(got) != want.body {
			t.Fatalf("%s = %q, queria %q", want.rel, got, want.body)
		}
	}
}

func TestPopulatePrefixFiltra(t *testing.T) {
	files := map[string][]byte{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp":           []byte("MACRODIC"),
		"ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2": []byte("HELP"),
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "FFX_Data.vbf"), buildVBF(t, files), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "steam")
	res, err := Populate(testEnv(common.PlatformSteam), common.PlatformSteam, dest, Options{Roots: []string{dir}, Prefix: "ffx_ps2/ffx/master/new_uspc/help/"})
	if err != nil {
		t.Fatalf("populate: %v", err)
	}
	if res.Files != 1 {
		t.Fatalf("arquivos = %d, queria 1 (só o help)", res.Files)
	}
	if _, err := os.Stat(filepath.Join(dest, "ffx_ps2", "ffx", "master", "new_uspc", "help", "now_help", "now_help.sps2")); err != nil {
		t.Fatalf("arquivo do prefixo ausente: %v", err)
	}
}

// Reextrair a mesma árvore com SkipExisting não regrava nada.
func TestPopulateReextrairPulaIguais(t *testing.T) {
	files := map[string][]byte{"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp": []byte("MACRODIC")}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "FFX_Data.vbf"), buildVBF(t, files), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "steam")

	first, err := Populate(testEnv(common.PlatformSteam), common.PlatformSteam, dest, Options{Roots: []string{dir}})
	if err != nil {
		t.Fatalf("1a extracao: %v", err)
	}
	if first.Files != 1 || first.Skipped != 0 {
		t.Fatalf("1a extracao = %+v", first)
	}
	second, err := Populate(testEnv(common.PlatformSteam), common.PlatformSteam, dest, Options{Roots: []string{dir}, SkipExisting: true})
	if err != nil {
		t.Fatalf("2a extracao: %v", err)
	}
	if second.Files != 0 || second.Skipped != 1 {
		t.Fatalf("2a extracao = %+v, queria 0 gravados e 1 pulado", second)
	}
}

// Container corrompido não derruba a extração: ele vira Failed e o resto sai.
func TestPopulateContainerCorrompido(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "FFX_Data.vbf"), []byte("não é um vbf"), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "steam")
	if _, err := Populate(testEnv(common.PlatformSteam), common.PlatformSteam, dest, Options{Roots: []string{dir}}); err == nil {
		t.Fatal("Populate devia reportar o container inválido")
	}
}

// --- SafeJoin (motor compartilhado) ------------------------------------

func TestSafeJoinBarraEscape(t *testing.T) {
	dest := t.TempDir()
	// Barra inicial é normalizada (os nomes do PSARC vêm com "/"); o que
	// não pode é sair do destino.
	for _, rel := range []string{"../../etc/passwd", "ffx_ps2/../../fora", "C:/windows/win.ini", ""} {
		target, err := sharedpop.SafeJoin(dest, rel)
		if err == nil {
			t.Fatalf("safeJoin(%q) devolveu %s sem erro", rel, target)
		}
		if target != "" {
			t.Fatalf("safeJoin(%q) devolveu caminho %s com erro", rel, target)
		}
	}
	ok, err := sharedpop.SafeJoin(dest, "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp")
	if err != nil {
		t.Fatalf("caminho válido rejeitado: %v", err)
	}
	if want := filepath.Join(dest, "ffx_ps2", "ffx", "master", "new_uspc", "menu", "macrodic.dcp"); ok != want {
		t.Fatalf("target = %q, queria %q", ok, want)
	}
}

// --- builders sintéticos ----------------------------------------------

// buildVBF monta um .vbf legível por vbf.Open com os arquivos informados
// (todos menores que um bloco de 64 KiB, blocos crus).
func buildVBF(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)

	var nameTable []byte
	nameOff := map[string]int{}
	for _, n := range names {
		nameOff[n] = len(nameTable)
		nameTable = append(nameTable, n...)
		nameTable = append(nameTable, 0)
	}
	blocks := 0
	for _, n := range names {
		if len(files[n]) > 0 {
			blocks++
		}
	}
	headerLen := 16 + len(names)*48 + 4 + len(nameTable) + blocks*2

	var buf bytes.Buffer
	u32 := func(v uint32) { var b [4]byte; binary.LittleEndian.PutUint32(b[:], v); buf.Write(b[:]) }
	u64 := func(v uint64) { var b [8]byte; binary.LittleEndian.PutUint64(b[:], v); buf.Write(b[:]) }
	u16 := func(v uint16) { var b [2]byte; binary.LittleEndian.PutUint16(b[:], v); buf.Write(b[:]) }

	u32(vbf.Magic)
	u32(uint32(headerLen))
	u64(uint64(len(names)))
	for range names { // hashes: o índice é pelo nome
		buf.Write(make([]byte, md5.Size))
	}
	off := uint64(headerLen)
	block := uint32(0)
	for _, n := range names {
		data := files[n]
		u32(block)             // startBlock (blocos em ordem de entrada)
		u32(0)                 // campo zerado do formato
		u64(uint64(len(data))) // tamanho descomprimido
		u64(off)               // offset absoluto do 1º bloco
		u64(uint64(nameOff[n]))
		if len(data) > 0 {
			off += uint64(len(data))
			block++
		}
	}
	u32(uint32(4 + len(nameTable)))
	buf.Write(nameTable)
	for _, n := range names {
		if len(files[n]) > 0 {
			u16(uint16(len(files[n])))
		}
	}
	for _, n := range names {
		buf.Write(files[n])
	}
	trailer := md5.Sum(buf.Bytes()[:headerLen])
	buf.Write(trailer[:])
	return buf.Bytes()
}

// buildPSARC monta um PSARC mínimo (tabela de nomes + arquivos, um bloco zlib
// cada) no formato documentado em internal/platform/psarc.
func buildPSARC(t *testing.T, files map[string]string) []byte {
	t.Helper()
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)

	const (
		headerSize = 32
		entrySize  = 30
		blockSize  = 65536
	)
	var nameTable bytes.Buffer
	for _, n := range names {
		nameTable.WriteString("/")
		nameTable.WriteString(n)
		nameTable.WriteString("\n")
	}
	zlibBlock := func(data []byte) []byte {
		var out bytes.Buffer
		w := zlib.NewWriter(&out)
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}

	type entry struct {
		size   uint64
		offset uint32
		zsize  uint16
	}
	entries := make([]entry, 0, len(files)+1)
	var payload []byte
	startData := uint32(headerSize + (len(files)+1)*entrySize + (len(files)+1)*2)
	off := startData
	namesBlock := zlibBlock(nameTable.Bytes())
	entries = append(entries, entry{size: uint64(nameTable.Len()), offset: off, zsize: uint16(len(namesBlock))})
	payload = append(payload, namesBlock...)
	off += uint32(len(namesBlock))
	for _, n := range names {
		block := zlibBlock([]byte(files[n]))
		entries = append(entries, entry{size: uint64(len(files[n])), offset: off, zsize: uint16(len(block))})
		payload = append(payload, block...)
		off += uint32(len(block))
	}

	var out bytes.Buffer
	hdr := make([]byte, headerSize)
	copy(hdr[0:4], "PSAR")
	binary.BigEndian.PutUint16(hdr[4:6], 1)
	binary.BigEndian.PutUint16(hdr[6:8], 4)
	copy(hdr[8:12], "zlib")
	binary.BigEndian.PutUint32(hdr[12:16], startData)
	binary.BigEndian.PutUint32(hdr[16:20], entrySize)
	binary.BigEndian.PutUint32(hdr[20:24], uint32(len(entries)))
	binary.BigEndian.PutUint32(hdr[24:28], blockSize)
	out.Write(hdr)
	for i, e := range entries {
		raw := make([]byte, entrySize)
		binary.BigEndian.PutUint32(raw[16:20], uint32(i)) // zsizeIndex
		put40(raw[20:25], e.size)
		put40(raw[25:30], uint64(e.offset))
		out.Write(raw)
	}
	for _, e := range entries {
		var b [2]byte
		binary.BigEndian.PutUint16(b[:], e.zsize)
		out.Write(b[:])
	}
	out.Write(payload)
	return out.Bytes()
}

// put40 grava 5 bytes big-endian (tamanho/offset da TOC do PSARC).
func put40(b []byte, v uint64) {
	b[0] = byte(v >> 32)
	binary.BigEndian.PutUint32(b[1:5], uint32(v))
}
