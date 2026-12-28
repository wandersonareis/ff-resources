package images

import (
	"bytes"
	fl "ffresources/internal/families/white/codecs/filelist"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/shared/dto"
)

// setupInsertEnv monta a instalação sintética e começa do cache limpo.
func setupInsertEnv(t *testing.T) (gameRoot, modsRoot string) {
	t.Helper()
	gameRoot, modsRoot = servicetest.SetupInsertEnv(t)
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")
	t.Cleanup(func() { filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1") })
	return gameRoot, modsRoot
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

func TestImageDeliverInsertOnly(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	sysDir := filepath.Join(gameRoot, "white_data", "sys")
	filelistPath := filepath.Join(sysDir, "filelistu.win32.bin")
	binPath := filepath.Join(sysDir, "white_imgu.win32.bin")

	if err := os.WriteFile(filelistPath,
		testFilelistData(t, testEntry("gui/test.win32.imgb", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 2048)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	env := config.LoadEnv()
	filelist.InvalidateAfterFilelistWrite(env, "part1")

	acc := NewImageImportBatch(env)
	if err := acc.addDirect("u", "gui/test.win32.imgb", []byte("novo"), "gui/test.win32.imgb.dds"); err != nil {
		t.Fatal(err)
	}
	updated, failed, warnings := acc.deliver("part1", dto.ImageImportOptions{
		WriteMods:      false,
		InsertFilelist: true,
	})
	if len(failed) > 0 || len(warnings) > 0 {
		t.Fatalf("failed=%v warnings=%v", failed, warnings)
	}
	if len(updated) != 1 || updated[0] != "gui/test.win32.imgb.dds" {
		t.Fatalf("updated = %v", updated)
	}

	// Inserir sem Converter: nada em mods/.
	modsCopy := filepath.Join(os.Getenv("FF_RESOURCES_MODS"), "steam", "part1", "gui", "test.win32.imgb")
	if _, err := os.Stat(modsCopy); !os.IsNotExist(err) {
		t.Fatalf("mods/ não deveria ter o binário no modo insert-only (err=%v)", err)
	}

	// A leitura do filelist devolve o conteúdo inserido.
	filelist.InvalidateAfterFilelistWrite(env, "part1")
	f, err := filelist.ResolveImageFile(env, "part1", core.ImageRef{
		Source:   "filelist",
		Root:     filelistPath,
		Path:     "gui/test.win32.imgb",
		Platform: "win32",
	})
	if err != nil {
		t.Fatalf("filelist.ResolveImageFile: %v", err)
	}
	got, err := f.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !bytes.Equal(got, []byte("novo")) {
		t.Fatalf("filelist leu %q, esperado novo", got)
	}
}
