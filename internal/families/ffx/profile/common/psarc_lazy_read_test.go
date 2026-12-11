package common

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/platform/psarc"
)

// synthFile é um arquivo do PSARC sintético dos testes.
type synthFile struct {
	name string
	data []byte
}

// writeSynthPsarc grava um PSARC mínimo (um bloco zlib por entrada) para os
// testes do overlay. A entrada 0 é sempre a lista de nomes, como no formato
// real.
func writeSynthPsarc(t *testing.T, path string, files []synthFile) {
	t.Helper()
	var names bytes.Buffer
	for _, f := range files {
		names.WriteByte('/')
		names.WriteString(f.name)
		names.WriteByte('\n')
	}
	type block struct {
		payload []byte
		size    uint64
	}
	blocks := make([]block, 0, len(files)+1)
	blocks = append(blocks, block{payload: synthZlib(t, names.Bytes()), size: uint64(names.Len())})
	for _, f := range files {
		blocks = append(blocks, block{payload: synthZlib(t, f.data), size: uint64(len(f.data))})
	}

	startData := uint32(psarc.HeaderSize + (len(files)+1)*psarc.EntrySize + (len(files)+1)*2)
	offsets := make([]uint32, len(blocks))
	off := startData
	for i, b := range blocks {
		offsets[i] = off
		off += uint32(len(b.payload))
	}

	hdr := make([]byte, psarc.HeaderSize)
	copy(hdr[0:4], psarc.Magic)
	binary.BigEndian.PutUint16(hdr[4:6], 1)
	binary.BigEndian.PutUint16(hdr[6:8], 4)
	copy(hdr[8:12], "zlib")
	binary.BigEndian.PutUint32(hdr[12:16], startData)
	binary.BigEndian.PutUint32(hdr[16:20], psarc.EntrySize)
	binary.BigEndian.PutUint32(hdr[20:24], uint32(len(blocks)))
	binary.BigEndian.PutUint32(hdr[24:28], psarc.DefaultBlockSize)

	out := append([]byte{}, hdr...)
	for i, b := range blocks {
		e := make([]byte, psarc.EntrySize)
		binary.BigEndian.PutUint32(e[16:20], uint32(i))
		synthPut40(e[20:25], b.size)
		synthPut40(e[25:30], uint64(offsets[i]))
		out = append(out, e...)
	}
	for _, b := range blocks {
		z := make([]byte, 2)
		binary.BigEndian.PutUint16(z, uint16(len(b.payload)))
		out = append(out, z...)
	}
	for _, b := range blocks {
		out = append(out, b.payload...)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func synthZlib(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func synthPut40(b []byte, v uint64) {
	b[0] = byte(v >> 32)
	binary.BigEndian.PutUint32(b[1:5], uint32(v))
}

// TestPsarcAccessorExistsWithoutReading cobre o stat preguiçoso do overlay:
// `NewFileAccessorFrom` consulta o ÍNDICE (mapa) e devolve existência +
// tamanho sem descomprimir nada, e o payload só é lido quando alguém chama
// ReadBytes. Era o oposto: a existência de 40k+ texturas do PS3 descompia
// 40k+ arquivos por listagem de árvore (2+ minutos por reload).
func TestPsarcAccessorExistsWithoutReading(t *testing.T) {
	prevPlatform, prevRoot := CurrentPlatform(), GameFilesRoot
	SetCurrentPlatform(PlatformPS3)

	gameFiles := t.TempDir()
	GameFilesRoot = gameFiles
	// Depois do TempDir (os cleanups rodam em LIFO: o overlay fecha antes
	// da remoção da pasta, senão o handle aberto trava o unlink no Windows).
	t.Cleanup(func() {
		SetCurrentPlatform(prevPlatform)
		GameFilesRoot = prevRoot
		SetPsarcSet(nil)
	})
	writeSynthPsarc(t, filepath.Join(gameFiles, "FFX_Data.psarc"), []synthFile{
		{name: "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", data: []byte("payload-macro")},
		{name: "ffx_ps2/ffx/master/new_uspc/cloudsave/cloud.bin", data: []byte("payload-cloud")},
	})
	set, err := psarc.OpenSet([]string{filepath.Join(gameFiles, "FFX_Data.psarc")})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	SetPsarcSet(set)

	rel := filepath.Join("ffx_ps2", "ffx", "master", "new_uspc", "menu", "macrodic.dcp")
	acc, err := NewFileAccessorFrom(rel, SourceData)
	if err != nil {
		t.Fatalf("NewFileAccessorFrom: %v", err)
	}
	if !acc.Exists {
		t.Fatal("entrada do PSARC deveria existir")
	}
	if !acc.IsPsarc() {
		t.Fatal("accessor do overlay deveria ser marcado como psarc")
	}
	if acc.Size != int64(len("payload-macro")) {
		t.Fatalf("Size = %d, esperado %d (tamanho DESCOMPRIMIDO)", acc.Size, len("payload-macro"))
	}
	if acc.Info == nil || acc.Info.Size() != int64(len("payload-macro")) {
		t.Fatalf("Info.Size() = %v, esperado %d", acc.Info, len("payload-macro"))
	}

	// A LEITURA é que materializa o payload — e memoiza para a próxima.
	got, err := acc.ReadBytes()
	if err != nil {
		t.Fatalf("ReadBytes: %v", err)
	}
	if string(got) != "payload-macro" {
		t.Fatalf("payload = %q", got)
	}
	again, err := acc.ReadBytes()
	if err != nil || string(again) != "payload-macro" {
		t.Fatalf("segunda leitura = %q (err %v)", again, err)
	}

	// Diretório do archive: existe, é diretório, e continua sem payload.
	dirAcc, err := NewFileAccessorFrom(filepath.Join("ffx_ps2", "ffx", "master", "new_uspc"), SourceData)
	if err != nil {
		t.Fatalf("NewFileAccessorFrom(dir): %v", err)
	}
	if !dirAcc.Exists || !dirAcc.IsPsarc() {
		t.Fatal("diretório do overlay deveria existir como psarc")
	}

	// Ausente no archive e no disco: não existe (mesma resposta de antes).
	missing, err := NewFileAccessorFrom(filepath.Join("ffx_ps2", "ffx", "master", "new_uspc", "nao_existe.bin"), SourceData)
	if err != nil {
		t.Fatalf("NewFileAccessorFrom(ausente): %v", err)
	}
	if missing.Exists {
		t.Fatal("arquivo inexistente não deveria existir")
	}

	// O que está no disco vence o overlay (a árvore local é a fonte da
	// verdade quando o binário foi extraído).
	onDisk := []byte("versao-em-disco")
	if err := os.MkdirAll(filepath.Dir(filepath.Join(gameFiles, rel)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gameFiles, rel), onDisk, 0o644); err != nil {
		t.Fatal(err)
	}
	diskAcc, err := NewFileAccessorFrom(rel, SourceData)
	if err != nil {
		t.Fatalf("NewFileAccessorFrom(disco): %v", err)
	}
	if diskAcc.IsPsarc() {
		t.Fatal("com o arquivo em disco o accessor não deveria ser do overlay")
	}
	got, err = diskAcc.ReadBytes()
	if err != nil || string(got) != string(onDisk) {
		t.Fatalf("leitura em disco = %q (err %v)", got, err)
	}
}

// TestPsarcAccessorPrefersMods garante que mods/ continua vencendo o overlay
// no caminho de leitura (o overlay só é consultado para SourceData).
func TestPsarcAccessorPrefersMods(t *testing.T) {
	prevPlatform, prevRoot, prevDisableMods := CurrentPlatform(), GameFilesRoot, DisableMods
	SetCurrentPlatform(PlatformPS3)

	gameFiles := t.TempDir()
	GameFilesRoot = gameFiles
	// Restaura a variável DIRETO (como os demais testes do pacote):
	// `SetModsEnabled(DisableMods)` inverteria a semântica e deixaria os
	// mods desabilitados para o teste seguinte.
	t.Cleanup(func() {
		SetCurrentPlatform(prevPlatform)
		GameFilesRoot = prevRoot
		DisableMods = prevDisableMods
		SetPsarcSet(nil)
	})
	writeSynthPsarc(t, filepath.Join(gameFiles, "FFX_Data.psarc"), []synthFile{
		{name: "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", data: []byte("payload-macro")},
	})
	set, err := psarc.OpenSet([]string{filepath.Join(gameFiles, "FFX_Data.psarc")})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	SetPsarcSet(set)

	rel := filepath.Join("ffx_ps2", "ffx", "master", "new_uspc", "menu", "macrodic.dcp")
	modPath := ModsPathFor(rel)
	if err := os.MkdirAll(filepath.Dir(modPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modPath, []byte("traduzido"), 0o644); err != nil {
		t.Fatal(err)
	}
	SetModsEnabled(true)

	acc, err := NewFileAccessor(rel)
	if err != nil {
		t.Fatalf("NewFileAccessor: %v", err)
	}
	got, err := acc.ReadBytes()
	if err != nil {
		t.Fatalf("ReadBytes: %v", err)
	}
	if string(got) != "traduzido" {
		t.Fatalf("mods/ deveria vencer o overlay: %q", got)
	}
}