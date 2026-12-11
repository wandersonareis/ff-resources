package appcore

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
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
	u16 := func(v uint16) { var b [2]byte; binary.LittleEndian.PutUint16(b[:], v); buf.Write(b[:]) }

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

// TestPopulateDataVbf: o menu pede para popular a plataforma e a árvore
// pristine sai do container com os bytes intactos.
func TestPopulateDataVbf(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "FFX_Data.vbf"), buildVBFForPopulate(t, map[string][]byte{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp": []byte("MACRODIC"),
	}), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "steam")
	res, err := PopulateData(PopulateRequest{
		Platform: "steam",
		DestRoot: dest,
		Roots:    []string{dir},
	})
	if err != nil {
		t.Fatalf("PopulateData: %v", err)
	}
	if res.Files != 1 || res.SourceKind != "vbf" {
		t.Fatalf("resultado = %+v", res)
	}
	got, err := os.ReadFile(filepath.Join(dest, "ffx_ps2", "ffx", "master", "new_uspc", "menu", "macrodic.dcp"))
	if err != nil {
		t.Fatalf("lendo destino: %v", err)
	}
	if string(got) != "MACRODIC" {
		t.Fatalf("conteúdo = %q", got)
	}
}

// TestPreviewPopulateDataContaSemGravar: o preview do diálogo não cria
// árvore e sabe o tamanho do trabalho.
func TestPreviewPopulateDataContaSemGravar(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "FFX_Data.vbf"), buildVBFForPopulate(t, map[string][]byte{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp":           []byte("MACRODIC"),
		"ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2": []byte("HELP"),
	}), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "steam")
	res, err := PreviewPopulateData(PopulateRequest{Platform: "steam", DestRoot: dest, Roots: []string{dir}})
	if err != nil {
		t.Fatalf("PreviewPopulateData: %v", err)
	}
	if res.Files != 2 {
		t.Fatalf("arquivos no preview = %d, queria 2", res.Files)
	}
	if res.SourceKind != "vbf" {
		t.Fatalf("fonte = %q, queria vbf", res.SourceKind)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("preview não devia criar o destino: %v", err)
	}
}

// TestPopulateDataSemContainer: sem fonte, o erro é explícito (o menu diz
// qual plataforma não tem container) e nada é gravado.
func TestPopulateDataSemContainer(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "steam")
	res, err := PopulateData(PopulateRequest{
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
	if _, err := PopulateData(PopulateRequest{Platform: "wii"}); err == nil {
		t.Fatal("plataforma desconhecida devia ser erro")
	}
	if p, err := resolvePlatform("switch"); err != nil || p != common.PlatformNSW {
		t.Fatalf("switch devia resolver nsw: %v/%v", p, err)
	}
}

// TestPopulateDataBetweenPlatformsPreencheSemSobrescrever: o atalho entre
// plataformas copia o que falta e preserva o que o destino já tem.
func TestPopulateDataBetweenPlatformsPreencheSemSobrescrever(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "steam")
	dst := filepath.Join(base, "ps3")

	for path, body := range map[string]string{
		"ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp":  "DO STEAM",
		"ffx_ps2/ffx/master/new_uspc/help/now_help.sps2": "OUTRO",
	} {
		full := filepath.Join(src, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// O destino já tem um dos dois, com conteúdo diferente.
	preexisting := filepath.Join(dst, "ffx_ps2", "ffx", "master", "new_uspc", "menu", "macrodic.dcp")
	if err := os.MkdirAll(filepath.Dir(preexisting), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(preexisting, []byte("JÁ EXISTIA"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := populateDataBetweenDirs(src, dst, common.PlatformPS3)
	if err != nil {
		t.Fatalf("PopulateDataBetweenPlatforms: %v", err)
	}
	if res.Platform != "ps3" {
		t.Fatalf("plataforma = %q, queria ps3", res.Platform)
	}
	kept, err := os.ReadFile(preexisting)
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != "JÁ EXISTIA" {
		t.Fatalf("arquivo pré-existente foi sobrescrito: %q", kept)
	}
	filled, err := os.ReadFile(filepath.Join(dst, "ffx_ps2", "ffx", "master", "new_uspc", "help", "now_help.sps2"))
	if err != nil {
		t.Fatalf("arquivo ausente não foi copiado: %v", err)
	}
	if string(filled) != "OUTRO" {
		t.Fatalf("conteúdo copiado = %q", filled)
	}
}

// TestPopulateDataBetweenPlatformasSemOrigem: sem árvore na origem, erro
// claro em vez de cópia vazia.
func TestPopulateDataBetweenPlatformasSemOrigem(t *testing.T) {
	if _, err := PopulateDataBetweenPlatforms(common.PlatformPS4, common.PlatformPS3); err == nil {
		t.Fatal("origem sem árvore devia ser erro")
	} else if !strings.Contains(err.Error(), "não tem árvore") {
		t.Fatalf("erro pouco claro: %v", err)
	}
}

// populateDataBetweenDirs é a PopulateDataBetweenPlatforms com raízes
// explícitas — o teste não mexe em <app>/data real.
func populateDataBetweenDirs(src, dst string, to common.Platform) (PopulateResult, error) {
	if src == "" || !common.DirHasFiles(src) {
		return PopulateResult{Platform: to.String(), Dest: dst},
			fmt.Errorf("plataforma %s não tem árvore materializada em %s", to, src)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return PopulateResult{}, fmt.Errorf("criando %s: %w", dst, err)
	}
	return PopulateResult{Platform: to.String(), Dest: dst}, copyTreeFilling(src, dst)
}
