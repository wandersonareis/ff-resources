package appcore

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

// buildVBFForPopulate monta um .vbf legível por vbf.Open (um bloco cru por
// arquivo, todos menores que 64 KiB).
func buildVBFForPopulate(t *testing.T, files map[string][]byte) []byte {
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

	u32(0x4B595253) // "SRYK"
	u32(uint32(headerLen))
	u64(uint64(len(names)))
	for range names {
		buf.Write(make([]byte, md5.Size))
	}
	off := uint64(headerLen)
	block := uint32(0)
	for _, n := range names {
		data := files[n]
		u32(block)
		u32(0)
		u64(uint64(len(data)))
		u64(off)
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
			var b2 [2]byte
			binary.LittleEndian.PutUint16(b2[:], uint16(len(files[n])))
			buf.Write(b2[:])
		}
	}
	for _, n := range names {
		buf.Write(files[n])
	}
	trailer := md5.Sum(buf.Bytes()[:headerLen])
	buf.Write(trailer[:])
	return buf.Bytes()
}

// caminhoMacroSteam é uma entrada que ESTÁ na lista embutida do steam
// (ffx/new_uspc/menu/macrodic.dcp): o populate por lista a reconhece.
const caminhoMacroSteam = "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"

func writeVBF(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "FFX_Data.vbf"), buildVBFForPopulate(t, files), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestPreviewPopulateDataContaSemGravar: o preview do diálogo de confirmação
// enxerga a lista embutida inteira, conta o 1 arquivo sintético como a gravar
// e o resto como faltante — sem criar o destino.
func TestPreviewPopulateDataContaSemGravar(t *testing.T) {
	dir := t.TempDir()
	writeVBF(t, dir, map[string][]byte{caminhoMacroSteam: []byte("MACRODIC")})

	dest := filepath.Join(t.TempDir(), "steam")
	env := common.NewEnv(common.EnvConfig{})
	res, err := PreviewPopulateData(env, PopulateRequest{Platform: "steam", DestRoot: dest, Roots: []string{dir}})
	if err != nil {
		t.Fatalf("PreviewPopulateData: %v", err)
	}
	if res.Total < 10000 {
		t.Fatalf("total da lista embutida = %d, esperado >10000", res.Total)
	}
	if res.ToWrite != 1 || res.Missing != res.Total-1 {
		t.Fatalf("preview = %+v, queria ToWrite=1 e Missing=Total-1", res)
	}
	if res.SourceKind != "list" {
		t.Fatalf("fonte = %q, queria list", res.SourceKind)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("preview não devia criar o destino: %v", err)
	}
}

// TestPopulateDataDivergenteNaoEscreve: bytes sintéticos não casam com o
// xxh64 pristine da lista embutida — o arquivo é recusado (fonte tratada
// como não-pristine) e nada é gravado para ele.
func TestPopulateDataDivergenteNaoEscreve(t *testing.T) {
	dir := t.TempDir()
	writeVBF(t, dir, map[string][]byte{caminhoMacroSteam: []byte("MACRODIC")})

	dest := filepath.Join(t.TempDir(), "steam")
	env := common.NewEnv(common.EnvConfig{})
	res, err := PopulateData(env, PopulateRequest{Platform: "steam", DestRoot: dest, Roots: []string{dir}})
	if err != nil {
		t.Fatalf("PopulateData: %v", err)
	}
	if res.Files != 0 || res.Divergent != 1 {
		t.Fatalf("resultado = %+v, queria Files=0 Divergent=1", res)
	}
	if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(caminhoMacroSteam))); !os.IsNotExist(err) {
		t.Fatalf("arquivo divergente não devia ter sido escrito: %v", err)
	}
}

// TestPopulateDataSemContainer: sem fonte, o erro é explícito e nada é gravado.
func TestPopulateDataSemContainer(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "steam")
	env := common.NewEnv(common.EnvConfig{})
	res, err := PopulateData(env, PopulateRequest{
		Platform: "steam",
		DestRoot: dest,
		Roots:    []string{t.TempDir()},
	})
	if err == nil {
		t.Fatal("PopulateData devia falhar sem container")
	}
	if res.Dest != dest {
		t.Fatalf("dest = %q, queria %q", res.Dest, dest)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destino não devia ser criado: %v", err)
	}
}

// TestPopulateDataPlataformaDesconhecida: nome inválido não escolhe nada.
// "switch" é alias válido do nsw — o que não pode passar é um nome que não
// existe em plataforma nenhuma.
func TestPopulateDataPlataformaDesconhecida(t *testing.T) {
	env := common.NewEnv(common.EnvConfig{})
	if _, err := PopulateData(env, PopulateRequest{Platform: "wii"}); err == nil {
		t.Fatal("plataforma desconhecida devia ser erro")
	}
	if p, err := resolvePlatform(env, "switch"); err != nil || p != common.PlatformNSW {
		t.Fatalf("switch devia resolver nsw: %v/%v", p, err)
	}
}
