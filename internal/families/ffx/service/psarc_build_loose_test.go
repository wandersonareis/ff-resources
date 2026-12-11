package services

// Testes do repack com arquivos FORA do PSARC e da limpeza do overlay. Usa um
// PSARC sintético (mesmo formato mínimo dos testes do pacote psarc) para não
// depender do dump real.

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
)

type synthPsarcFile struct {
	name string
	data []byte
}

func synthZlib(t *testing.T, data []byte) []byte {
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

func synthPut40(b []byte, v uint64) {
	b[0] = byte(v >> 32)
	binary.BigEndian.PutUint32(b[1:5], uint32(v))
}

// writeSynthPsarc grava um PSARC de um bloco por entrada.
func writeSynthPsarc(t *testing.T, path string, files []synthPsarcFile) {
	t.Helper()
	var names bytes.Buffer
	for _, f := range files {
		names.WriteString("/")
		names.WriteString(f.name)
		names.WriteString("\n")
	}
	payloads := make([][]byte, 0, len(files)+1)
	zsizes := make([]uint16, 0, len(files)+1)
	sizes := make([]uint64, 0, len(files)+1)
	namesPayload := synthZlib(t, names.Bytes())
	payloads = append(payloads, namesPayload)
	zsizes = append(zsizes, uint16(len(namesPayload)))
	sizes = append(sizes, uint64(names.Len()))
	for _, f := range files {
		block := synthZlib(t, f.data)
		payloads = append(payloads, block)
		zsizes = append(zsizes, uint16(len(block)))
		sizes = append(sizes, uint64(len(f.data)))
	}
	startData := uint32(psarc.HeaderSize + (len(files)+1)*psarc.EntrySize + (len(files)+1)*2)
	offsets := make([]uint32, len(payloads))
	off := startData
	for i, p := range payloads {
		offsets[i] = off
		off += uint32(len(p))
	}
	hdr := make([]byte, psarc.HeaderSize)
	copy(hdr[0:4], psarc.Magic)
	binary.BigEndian.PutUint16(hdr[4:6], 1)
	binary.BigEndian.PutUint16(hdr[6:8], 4)
	copy(hdr[8:12], "zlib")
	binary.BigEndian.PutUint32(hdr[12:16], startData)
	binary.BigEndian.PutUint32(hdr[16:20], psarc.EntrySize)
	binary.BigEndian.PutUint32(hdr[20:24], uint32(len(payloads)))
	binary.BigEndian.PutUint32(hdr[24:28], psarc.DefaultBlockSize)

	out := append([]byte{}, hdr...)
	for i := range payloads {
		e := make([]byte, psarc.EntrySize)
		binary.BigEndian.PutUint32(e[16:20], uint32(i))
		synthPut40(e[20:25], sizes[i])
		synthPut40(e[25:30], uint64(offsets[i]))
		out = append(out, e...)
	}
	for _, z := range zsizes {
		b := make([]byte, 2)
		binary.BigEndian.PutUint16(b, z)
		out = append(out, b...)
	}
	for _, p := range payloads {
		out = append(out, p...)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeMod(t *testing.T, rel string, data []byte) string {
	t.Helper()
	p := filepath.Join(common.ModsDirFor(), filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPsarcBuildCopiesLooseAndCleanupRemovesUnused(t *testing.T) {
	gameRoot := withEmptyInstall(t, common.PlatformPS3)
	common.SetCurrentGameVersion(common.GameVersionFFX)

	// Fonte solta do PS3 (LocKit) — aparência real da árvore do jogo.
	looseRel := "FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN"
	loosePath := filepath.Join(gameRoot, filepath.FromSlash(looseRel))
	if err := os.MkdirAll(filepath.Dir(loosePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loosePath, []byte("loose-source"), 0o644); err != nil {
		t.Fatal(err)
	}

	archivePath := filepath.Join(t.TempDir(), "FFX_Data.psarc")
	writeSynthPsarc(t, archivePath, []synthPsarcFile{
		{name: "ffx_ps2/ffx/master/new_uspc/cloudsave/cloud.bin", data: []byte("cloud-src")},
		{name: "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", data: []byte("macro-src")},
	})
	set, err := psarc.OpenSet([]string{archivePath})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	common.SetPsarcSet(set)
	t.Cleanup(common.ClosePsarcArchive)

	// Overlay: substituição real, cópia idêntica, fantasma e solto traduzido.
	writeMod(t, "ffx_ps2/ffx/master/new_uspc/cloudsave/cloud.bin", []byte("cloud-TR"))
	writeMod(t, "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", []byte("macro-src"))
	writeMod(t, "ffx_ps2/ffx/master/new_chpc/cloudsave/cloud.bin", []byte("ghost"))
	// Caixa divergente da fonte de propósito: a limpeza normaliza.
	writeMod(t, "ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin", []byte("loose-TR"))

	preview, err := NewMetadataService(nil).PreviewPsarcBuild(common.GameVersionFFX)
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if preview.Files != 3 || preview.LooseCount != 1 || preview.IgnoredCount != 1 {
		t.Fatalf("preview files=%d loose=%d ignored=%d", preview.Files, preview.LooseCount, preview.IgnoredCount)
	}

	outDir := filepath.Join(t.TempDir(), "repack")
	res, err := NewMetadataService(nil).BuildPsarcWithOptions(common.GameVersionFFX, outDir, common.PsarcBuildOptions{Verify: true})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if res.Replaced != 1 || res.LooseCount != 1 || res.Redundant != 1 || res.IgnoredCount != 1 {
		t.Fatalf("result replaced=%d loose=%d redundant=%d ignored=%d", res.Replaced, res.LooseCount, res.Redundant, res.IgnoredCount)
	}
	if _, err := os.Stat(filepath.Join(outDir, "FFX_Data.psarc")); err != nil {
		t.Fatalf("psarc de saída: %v", err)
	}
	looseOut := filepath.Join(outDir, filepath.FromSlash(looseRel))
	got, err := os.ReadFile(looseOut)
	if err != nil || string(got) != "loose-TR" {
		t.Fatalf("solto na saída = %q/%v (esperado loose-TR)", got, err)
	}

	// Limpeza: remove a cópia idêntica e o fantasma; mantém tradução e solto.
	cleanPreview, err := NewMetadataService(nil).PreviewPsarcBuildCleanup()
	if err != nil {
		t.Fatalf("CleanupPreview: %v", err)
	}
	if cleanPreview.Redundant != 1 || cleanPreview.Phantom != 1 || cleanPreview.Normalized != 1 {
		t.Fatalf("cleanup preview redundant=%d phantom=%d normalized=%d",
			cleanPreview.Redundant, cleanPreview.Phantom, cleanPreview.Normalized)
	}
	cleanRes, err := NewMetadataService(nil).CleanPsarcBuildFiles(false)
	if err != nil {
		t.Fatalf("Clean: %v", err)
	}
	if cleanRes.Removed != 2 || cleanRes.RemovedRedundant != 1 || cleanRes.RemovedPhantom != 1 || cleanRes.Normalized != 1 {
		t.Fatalf("clean result = %+v", cleanRes)
	}
	if _, err := os.Stat(filepath.Join(common.ModsDirFor(), "ffx_ps2/ffx/master/new_uspc/cloudsave/cloud.bin")); err != nil {
		t.Fatalf("tradução real foi removida: %v", err)
	}
	if _, err := os.Stat(filepath.Join(common.ModsDirFor(), "FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN")); err != nil {
		t.Fatalf("solto traduzido foi removido: %v", err)
	}
	if _, err := os.Stat(filepath.Join(common.ModsDirFor(), "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp")); !os.IsNotExist(err) {
		t.Fatalf("redundante deveria ter saído: %v", err)
	}
	if _, err := os.Stat(filepath.Join(common.ModsDirFor(), "ffx_ps2/ffx/master/new_chpc/cloudsave/cloud.bin")); !os.IsNotExist(err) {
		t.Fatalf("fantasma deveria ter saído: %v", err)
	}
}

// TestPsarcBuildRebuildOverwritesLoose: o 2º repack no MESMO outDir precisa
// sobrescrever o solto já existente (no Windows, Rename não sobrescreve).
func TestPsarcBuildRebuildOverwritesLoose(t *testing.T) {
	gameRoot := withEmptyInstall(t, common.PlatformPS3)
	common.SetCurrentGameVersion(common.GameVersionFFX)

	looseRel := "FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN"
	loosePath := filepath.Join(gameRoot, filepath.FromSlash(looseRel))
	if err := os.MkdirAll(filepath.Dir(loosePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loosePath, []byte("loose-source"), 0o644); err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(t.TempDir(), "FFX_Data.psarc")
	writeSynthPsarc(t, archivePath, []synthPsarcFile{
		{name: "ffx_ps2/ffx/master/new_uspc/cloudsave/cloud.bin", data: []byte("cloud-src")},
	})
	set, err := psarc.OpenSet([]string{archivePath})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	common.SetPsarcSet(set)
	t.Cleanup(common.ClosePsarcArchive)

	writeMod(t, "ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin", []byte("loose-TR"))
	outDir := filepath.Join(t.TempDir(), "repack")
	svc := NewMetadataService(nil)
	for i := 1; i <= 2; i++ {
		if _, err := svc.BuildPsarcWithOptions(common.GameVersionFFX, outDir, common.PsarcBuildOptions{Verify: true}); err != nil {
			t.Fatalf("build %d: %v", i, err)
		}
		got, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(looseRel)))
		if err != nil || string(got) != "loose-TR" {
			t.Fatalf("build %d: solto = %q/%v (esperado loose-TR)", i, got, err)
		}
	}
}

// TestCleanPsarcBuildFilesNonUS: binário de texto de OUTRA localização (jp) só
// é removido com a opção explícita (opt-in).
func TestCleanPsarcBuildFilesNonUS(t *testing.T) {
	withEmptyInstall(t, common.PlatformPS3)
	common.SetCurrentGameVersion(common.GameVersionFFX)

	archivePath := filepath.Join(t.TempDir(), "FFX_Data.psarc")
	writeSynthPsarc(t, archivePath, []synthPsarcFile{
		{name: "ffx_ps2/ffx/master/new_uspc/cloudsave/cloud.bin", data: []byte("us-src")},
		{name: "ffx_ps2/ffx/master/new_jppc/cloudsave/cloud.bin", data: []byte("jp-src")},
	})
	set, err := psarc.OpenSet([]string{archivePath})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	common.SetPsarcSet(set)
	t.Cleanup(common.ClosePsarcArchive)

	// non-us existe no archive e difere da fonte (recodificado) → categoria NonUS.
	jpRel := "ffx_ps2/ffx/master/new_jppc/cloudsave/cloud.bin"
	writeMod(t, jpRel, []byte("jp-TR"))

	svc := NewMetadataService(nil)
	preview, err := svc.PreviewPsarcBuildCleanup()
	if err != nil {
		t.Fatalf("CleanupPreview: %v", err)
	}
	if preview.NonUS != 1 || preview.Redundant != 0 || preview.Phantom != 0 {
		t.Fatalf("preview non_us=%d redundant=%d phantom=%d (esperado 1/0/0)",
			preview.NonUS, preview.Redundant, preview.Phantom)
	}

	// Sem a opção: o non-us é mantido.
	res, err := svc.CleanPsarcBuildFiles(false)
	if err != nil {
		t.Fatalf("Clean(false): %v", err)
	}
	if res.RemovedNonUS != 0 {
		t.Fatalf("Clean(false) removeu non-us: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(common.ModsDirFor(), filepath.FromSlash(jpRel))); err != nil {
		t.Fatalf("non-us não deveria sair sem a opção: %v", err)
	}

	// Com a opção: o non-us sai.
	res, err = svc.CleanPsarcBuildFiles(true)
	if err != nil {
		t.Fatalf("Clean(true): %v", err)
	}
	if res.RemovedNonUS != 1 {
		t.Fatalf("Clean(true) removed_non_us = %d, esperado 1 (%+v)", res.RemovedNonUS, res)
	}
	if _, err := os.Stat(filepath.Join(common.ModsDirFor(), filepath.FromSlash(jpRel))); !os.IsNotExist(err) {
		t.Fatalf("non-us deveria ter saído com a opção: %v", err)
	}
}
