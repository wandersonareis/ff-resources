package service

import (
	fl "ffresources/internal/families/white/codecs/filelist"
	"os"
	"path/filepath"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"

	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/export"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
)

func testEntry(path string, posSectors uint64, size uint32) fl.Entry {
	return fl.Entry{
		FileCode: 1,
		FileInfo: fl.FormatFileInfo(fl.FileLocation{
			PosSectors: posSectors,
			UncmpSize:  size,
			CmpSize:    size,
			Path:       path,
		}),
	}
}

// testFilelistData monta o binário de um filelist V1 com as entradas dadas.
func testFilelistData(t *testing.T, entries ...fl.Entry) []byte {
	t.Helper()
	coll := &fl.Collection{
		GameCode: fl.GameFF131,
		Chunks:   []fl.Chunk{{ID: 0, Entries: entries}},
	}
	data, err := coll.Build()
	if err != nil {
		t.Fatalf("Build do filelist de teste: %v", err)
	}
	return data
}

// testZtrBlob monta um .ztr com os IDs/linhas pedidos (charset do part1).
func testZtrBlob(t *testing.T, ids []string, texts []string) []byte {
	t.Helper()
	ks, err := core.TextCodec("part1")
	if err != nil {
		t.Fatalf("core.TextCodec: %v", err)
	}
	lines, err := ks.EncodeLines(texts)
	if err != nil {
		t.Fatalf("EncodeLines: %v", err)
	}
	blob, err := ztr.WriteTie(&ztr.File{IDs: ids, Lines: lines}, ztr.Compressed, ztr.TieMinLast)
	if err != nil {
		t.Fatalf("WriteTie: %v", err)
	}
	return blob
}

// setupInsertEnv monta a instalação sintética e começa do cache limpo.
func setupInsertEnv(t *testing.T) (gameRoot, modsRoot string) {
	t.Helper()
	gameRoot, modsRoot = servicetest.SetupInsertEnv(t)
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")
	t.Cleanup(func() { filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1") })
	return gameRoot, modsRoot
}

// TestExportFilelistDecodeAndExtract fecha o fluxo do Exportar quando a fonte
// é o FILELIST:
//   - Descompactar gera o artefato a partir do texto do white bin (não de
//     data/);
//   - Extrair grava o binário REAL (descomprimido) em data/steam/partN.
func TestExportFilelistDecodeAndExtract(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	unitID := "txtres/resident/book/txtres"
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")

	pristine := testZtrBlob(t, []string{"id1", "id2"}, []string{"File1", "File2"})
	bin := make([]byte, 4096)
	copy(bin, pristine)
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry(unitID+"_us.ztr", 0, uint32(len(pristine)))), 0o644); err != nil {
		t.Fatal(err)
	}
	// /data NÃO tem a unidade: o export precisa sair do white bin.
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	svc := &Service{}
	paths, err := svc.ExportArtifactBatch(
		[]ExportPlanItem{{Kind: "resident", Source: "filelist"}},
		"part1", nil, "json",
		dto.ExportOptions{Decode: true, Extract: true},
	)
	if err != nil {
		t.Fatalf("ExportArtifactBatch: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("paths = %v, esperado artefato + binário", paths)
	}

	// Descompactar: o artefato tem o texto do white bin.
	var artifact string
	for _, p := range paths {
		if filepath.Ext(p) == ".json" {
			artifact = p
		}
	}
	if artifact == "" {
		t.Fatalf("artefato JSON não encontrado em %v", paths)
	}
	f, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	c, err := formatters.NewReader(f, artifact, export.ArtifactOptions(config.LoadEnv(), nil)).Read()
	if err != nil {
		t.Fatalf("lendo artefato: %v", err)
	}
	entry, ok := c[unitID]
	if !ok {
		t.Fatalf("artefato sem a unidade %s: %v", unitID, c.SortedKeys())
	}
	if len(entry.Rows) != 2 || entry.Rows[0].Text["us"] != "File1" {
		t.Fatalf("row do artefato = %+v", entry.Rows)
	}

	// Extrair: o binário descomprimido caiu em data/steam/partN.
	extracted := filepath.Join(os.Getenv("FF_RESOURCES_DATA"), "steam", "part1",
		filepath.FromSlash(unitID)+"_us.ztr")
	if _, err := os.Stat(extracted); err != nil {
		t.Fatalf("binário não extraído em data/: %v", err)
	}
	raw, err := os.ReadFile(extracted)
	if err != nil {
		t.Fatal(err)
	}
	zf, err := ztr.Read(raw)
	if err != nil {
		t.Fatalf("ztr extraído inválido: %v", err)
	}
	ks, err := core.TextCodec("part1")
	if err != nil {
		t.Fatal(err)
	}
	texts, err := ks.DecodeLines(zf.Lines)
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) != 2 || texts[0] != "File1" {
		t.Fatalf("texto extraído = %v", texts)
	}

	// Já existe: um segundo Extrair pula (não sobrescreve).
	paths2, err := svc.ExportArtifactBatch(
		[]ExportPlanItem{{Kind: "resident", Source: "filelist"}},
		"part1", nil, "json",
		dto.ExportOptions{Extract: true},
	)
	if err != nil {
		t.Fatalf("segundo Extract: %v", err)
	}
	for _, p := range paths2 {
		if p == extracted {
			t.Fatalf("binário existente foi reescrito: %s", p)
		}
	}

	// Extração por ESCOLHA (Converter desmarcado) sobrescreve: o arquivo
	// existente deixa de ser pulado quando Overwrite=true.
	if err := os.WriteFile(extracted, []byte("lixo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExportArtifactBatch(
		[]ExportPlanItem{{Kind: "resident", Source: "filelist"}},
		"part1", nil, "json",
		dto.ExportOptions{Extract: true, Overwrite: true},
	); err != nil {
		t.Fatalf("Extract com Overwrite: %v", err)
	}
	raw, err = os.ReadFile(extracted)
	if err != nil {
		t.Fatal(err)
	}
	zf, err = ztr.Read(raw)
	if err != nil {
		t.Fatalf("binário sobrescrito não é um ztr válido: %v", err)
	}
	texts, err = ks.DecodeLines(zf.Lines)
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) != 2 || texts[0] != "File1" {
		t.Fatalf("texto após overwrite = %v", texts)
	}
}

// TestExtractImageFilesFromFilelist confere o Extrair de imagem: o arquivo do
// nó vem do filelist; refs de data/ são recusadas.
func TestExtractImageFilesFromFilelist(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")

	payload := []byte("IMAGEM-CRU-DO-FILELIST")
	bin := make([]byte, 4096)
	copy(bin, payload)
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("gui/test.win32.dds", 0, uint32(len(payload)))), 0o644); err != nil {
		t.Fatal(err)
	}
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	filelistRef := core.EncodeImageRef(core.ImageRef{
		Source:   "filelist",
		Root:     filelistPath,
		Path:     "gui/test.win32.dds",
		Platform: "win32",
	})
	dataRef := core.EncodeImageRef(core.ImageRef{
		Source: "data",
		Path:   "gui/test.win32.dds",
	})

	svc := &Service{}
	res, err := svc.ExtractImageFiles("part1", []string{filelistRef, dataRef}, "", false)
	if err != nil {
		t.Fatalf("ExtractImageFiles: %v", err)
	}
	if len(res.Done) != 1 {
		t.Fatalf("done = %v, esperado 1", res.Done)
	}
	if len(res.Failed) != 1 {
		t.Fatalf("failed = %v, esperado 1 (ref de data/)", res.Failed)
	}
	got, err := os.ReadFile(res.Done[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("bytes extraídos = %q", got)
	}
}
