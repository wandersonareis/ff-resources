package service

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/insertledger"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/shared/dto"
)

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

// setupInsertEnv monta uma instalação sintética (jogo + mods temporários) e
// devolve as raízes.
func setupInsertEnv(t *testing.T) (gameRoot, modsRoot string) {
	t.Helper()
	base := t.TempDir()
	gameRoot = filepath.Join(base, "game")
	modsRoot = filepath.Join(base, "mods")
	dataRoot := filepath.Join(base, "data")
	for _, dir := range []string{
		filepath.Join(gameRoot, "white_data", "sys"),
		filepath.Join(gameRoot, "white_data", "zone"),
		filepath.Join(modsRoot, "part1"),
		filepath.Join(dataRoot, "part1"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("FF_RESOURCES_GAME_ROOT", gameRoot)
	t.Setenv("FF_RESOURCES_MODS", modsRoot)
	t.Setenv("FF_RESOURCES_DATA", dataRoot)
	invalidateAfterFilelistWrite("part1")
	t.Cleanup(func() { invalidateAfterFilelistWrite("part1") })
	return gameRoot, modsRoot
}

// TestInsertBlobRepointsAndRestores cobre o fluxo completo de um índex em
// disco: append no white bin, reapontamento, manifesto e reverter.
func TestInsertBlobRepointsAndRestores(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)

	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")

	originalList := testFilelistData(t, testEntry("txtres/test_us.ztr", 0, 4))
	if err := os.WriteFile(filelistPath, originalList, 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	outs, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/test_us.ztr",
		Data:    []byte("novo"),
	}})
	if err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}
	if len(outs) != 1 || !outs[0].Inserted {
		t.Fatalf("outcome = %+v, esperado inserted", outs)
	}

	// O white bin cresceu no fim, alinhado a 2048.
	st, err := os.Stat(binPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != 4096+4 {
		t.Fatalf("tamanho do bin = %d, esperado 4100", st.Size())
	}

	// O filelist em disco aponta para o setor novo.
	raw, err := os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	refs := coll.FindByPath("txtres/test_us.ztr")
	if len(refs) != 1 {
		t.Fatalf("refs = %d, esperado 1", len(refs))
	}
	loc, err := fl.ParseFileInfo(coll.Chunks[refs[0].Chunk].Entries[refs[0].Entry].FileInfo)
	if err != nil {
		t.Fatal(err)
	}
	if loc.PosSectors != 2 || loc.UncmpSize != 4 || loc.CmpSize != 4 {
		t.Fatalf("entrada = %+v, esperado pos 2 / 4 / 4", loc)
	}

	// E os bytes são os inseridos.
	got, err := whitebin.ExtractAt(binPath, loc.PosSectors, loc.UncmpSize, loc.CmpSize)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte("novo")) {
		t.Fatalf("bytes = %q, esperado novo", got)
	}

	// Reverter volta o bin ao tamanho original e o filelist ao backup.
	res, err := svc.RestoreFilelistInserts("part1")
	if err != nil {
		t.Fatalf("RestoreFilelistInserts: %v", err)
	}
	if res.Bins != 1 || res.Filelists != 1 {
		t.Fatalf("restore = %+v, esperado 1 bin e 1 filelist", res)
	}
	st, err = os.Stat(binPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != 4096 {
		t.Fatalf("tamanho após restore = %d, esperado 4096", st.Size())
	}
	raw, err = os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, originalList) {
		t.Fatal("filelist não voltou ao conteúdo original")
	}
}

// TestInsertBlobDuplicatedPath garante que TODAS as ocorrências do mesmo
// caminho (endereços diferentes) são reapontadas.
func TestInsertBlobDuplicatedPath(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")

	list := testFilelistData(t,
		testEntry("txtres/dup_us.ztr", 0, 4),
		testEntry("txtres/dup_us.ztr", 1, 4),
	)
	if err := os.WriteFile(filelistPath, list, 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	copy(bin[2048:], []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	outs, err := (&Service{}).InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/dup_us.ztr",
		Data:    []byte("novo"),
	}})
	if err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}
	if outs[0].Entries != 2 {
		t.Fatalf("entries = %d, esperado 2", outs[0].Entries)
	}

	raw, _ := os.ReadFile(filelistPath)
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	refs := coll.FindByPath("txtres/dup_us.ztr")
	if len(refs) != 2 {
		t.Fatalf("refs = %d, esperado 2", len(refs))
	}
	for _, ref := range refs {
		loc, err := fl.ParseFileInfo(coll.Chunks[ref.Chunk].Entries[ref.Entry].FileInfo)
		if err != nil {
			t.Fatal(err)
		}
		if loc.PosSectors != 2 {
			t.Fatalf("ocorrência %+v não foi reapontada", loc)
		}
	}
}

// TestInsertBlobNotIndexed devolve motivo sem erro (o chamador transforma em
// aviso/erro).
func TestInsertBlobNotIndexed(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t, testEntry("txtres/test_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binPath, make([]byte, 2048), 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	out, err := (&Service{}).InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/nao_existe_us.ztr",
		Data:    []byte("x"),
	}})
	if err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}
	if len(out) != 1 || out[0].Inserted || out[0].Reason == "" {
		t.Fatalf("outcome = %+v, esperado não indexado com motivo", out)
	}
}

// TestFilelistImageReadIsSourceAware garante o contrato do navegador: uma ref
// de FILELIST lê do white bin do índice, não da cópia (possivelmente velha)
// de data/. É o que faz o arquivo inserido aparecer no filelist.
func TestFilelistImageReadIsSourceAware(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	sysDir := filepath.Join(gameRoot, "white_data", "sys")
	filelistPath := filepath.Join(sysDir, "filelistu.win32.bin")
	binPath := filepath.Join(sysDir, "white_imgu.win32.bin")

	list := testFilelistData(t, testEntry("gui/test.win32.imgb", 0, 4))
	if err := os.WriteFile(filelistPath, list, 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 2048)
	copy(bin, []byte("bin!"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	// Cópia de data/ DIFERENTE: a ref de filelist não pode servi-la.
	dataCopy := filepath.Join(os.Getenv("FF_RESOURCES_DATA"), "part1", "gui", "test.win32.imgb")
	if err := os.MkdirAll(filepath.Dir(dataCopy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dataCopy, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	f, err := ResolveImageFile("part1", ImageRef{
		Source:   "filelist",
		Root:     filelistPath,
		Path:     "gui/test.win32.imgb",
		Platform: "win32",
	})
	if err != nil {
		t.Fatalf("ResolveImageFile: %v", err)
	}
	got, err := f.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !bytes.Equal(got, []byte("bin!")) {
		t.Fatalf("ref de filelist leu %q; esperado bin! (não a cópia de data/)", got)
	}
}

// TestImageDeliverInsertOnly fecha o fluxo do import com "Inserir" apenas:
// o binário vai para o filelist, nada é gravado em mods/ e a leitura do
// filelist passa a devolver o conteúdo inserido.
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
	invalidateAfterFilelistWrite("part1")

	acc := newImageImportBatch()
	if err := acc.addDirect("", "gui/test.win32.imgb", []byte("novo"), "gui/test.win32.imgb.dds"); err != nil {
		t.Fatal(err)
	}
	updated, failed, warnings := acc.deliver(&Service{}, "part1", dto.ImageImportOptions{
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
	modsCopy := filepath.Join(os.Getenv("FF_RESOURCES_MODS"), "part1", "gui", "test.win32.imgb")
	if _, err := os.Stat(modsCopy); !os.IsNotExist(err) {
		t.Fatalf("mods/ não deveria ter o binário no modo insert-only (err=%v)", err)
	}

	// A leitura do filelist devolve o conteúdo inserido.
	invalidateAfterFilelistWrite("part1")
	f, err := ResolveImageFile("part1", ImageRef{
		Source:   "filelist",
		Root:     filelistPath,
		Path:     "gui/test.win32.imgb",
		Platform: "win32",
	})
	if err != nil {
		t.Fatalf("ResolveImageFile: %v", err)
	}
	got, err := f.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !bytes.Equal(got, []byte("novo")) {
		t.Fatalf("filelist leu %q, esperado novo", got)
	}
}

// TestInsertEmbeddedChain cobre a cadeia do part1: o filelist de zona mora
// dentro do white bin global e indexa um bin de zona separado.
func TestInsertEmbeddedChain(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)

	sysDir := filepath.Join(gameRoot, "white_data", "sys")
	zoneDir := filepath.Join(gameRoot, "white_data", "zone")
	parentListPath := filepath.Join(sysDir, "filelistu.win32.bin")
	parentBinPath := filepath.Join(sysDir, "white_imgu.win32.bin")
	zoneBinPath := filepath.Join(zoneDir, "white_z000u_img.win32.bin")

	// Índice de zona: uma entrada que aponta para o bin de zona.
	childBytes := testFilelistData(t, testEntry("txtres/zone_us.ztr", 0, 4))

	// Bin do pai: o arquivo do índice de zona no setor 0.
	parentBin := make([]byte, 4096)
	copy(parentBin, childBytes)
	if err := os.WriteFile(parentBinPath, parentBin, 0o644); err != nil {
		t.Fatal(err)
	}

	// Índice global declara o filelist de zona.
	parentList := testFilelistData(t,
		testEntry("zone/filelist_z000u.win32.bin", 0, uint32(len(childBytes))),
	)
	if err := os.WriteFile(parentListPath, parentList, 0o644); err != nil {
		t.Fatal(err)
	}

	// Bin da zona: dado original no setor 0.
	zoneBin := make([]byte, 4096)
	copy(zoneBin, []byte("orig"))
	if err := os.WriteFile(zoneBinPath, zoneBin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	outs, err := (&Service{}).InsertBlobs("part1", []InsertItem{{
		RelPath: "zone/z000/txtres/zone_us.ztr",
		Data:    []byte("novo"),
	}})
	if err != nil {
		t.Fatalf("InsertBlobs (cadeia): %v", err)
	}
	if len(outs) != 1 || !outs[0].Inserted {
		t.Fatalf("outcome = %+v, esperado inserted", outs)
	}

	// O bin de zona cresceu.
	st, err := os.Stat(zoneBinPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != 4100 {
		t.Fatalf("bin de zona = %d, esperado 4100", st.Size())
	}
	// O bin do pai ganhou a nova cópia do índice de zona.
	st, err = os.Stat(parentBinPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() <= 4096 {
		t.Fatalf("bin do pai = %d, esperado > 4096", st.Size())
	}

	// Redescobre a cadeia: o índice embutido aponta para os bytes novos.
	invalidateAfterFilelistWrite("part1")
	disc := DiscoverPart(parts.Get("part1"))
	var child *FilelistIndex
	for _, ix := range disc.Indexes {
		if ix.Virtual == "zone/filelist_z000u.win32.bin" {
			child = ix
			break
		}
	}
	if child == nil {
		t.Fatal("índice de zona não redescoberto")
	}
	got, err := whitebin.ExtractBytes(zoneBinPath, "txtres/zone_us.ztr", child.Coll)
	if err != nil {
		t.Fatalf("extract do dado inserido: %v", err)
	}
	if !bytes.Equal(got, []byte("novo")) {
		t.Fatalf("dado da zona = %q, esperado novo", got)
	}

	// Reverter volta os dois bins ao tamanho original.
	if _, err := (&Service{}).RestoreFilelistInserts("part1"); err != nil {
		t.Fatalf("restore: %v", err)
	}
	for _, p := range []string{zoneBinPath, parentBinPath} {
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if st.Size() != 4096 {
			t.Fatalf("%s após restore = %d, esperado 4096", filepath.Base(p), st.Size())
		}
	}
	invalidateAfterFilelistWrite("part1")
	disc = DiscoverPart(parts.Get("part1"))
	for _, ix := range disc.Indexes {
		if ix.Virtual == "zone/filelist_z000u.win32.bin" {
			child = ix
			break
		}
	}
	if child == nil {
		t.Fatal("índice de zona não redescoberto após restore")
	}
	got, err = whitebin.ExtractBytes(zoneBinPath, "txtres/zone_us.ztr", child.Coll)
	if err != nil {
		t.Fatalf("extract após restore: %v", err)
	}
	if !bytes.Equal(got, []byte("orig")) {
		t.Fatalf("dado da zona após restore = %q, esperado orig", got)
	}
}

func TestInsertBlobsDedupIdentical(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/test_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	item := InsertItem{RelPath: "txtres/test_us.ztr", Data: []byte("novo")}
	if _, err := svc.InsertBlobs("part1", []InsertItem{item}); err != nil {
		t.Fatalf("primeiro InsertBlobs: %v", err)
	}
	st, err := os.Stat(binPath)
	if err != nil || st.Size() != 4100 {
		t.Fatalf("bin após 1a inserção = %v (err=%v), esperado 4100", st, err)
	}

	out, err := svc.InsertBlobs("part1", []InsertItem{item})
	if err != nil {
		t.Fatalf("segundo InsertBlobs: %v", err)
	}
	if len(out) != 1 || !out[0].Inserted || !out[0].Unchanged {
		t.Fatalf("resultado = %+v, esperado inserido/unchanged", out)
	}
	st, err = os.Stat(binPath)
	if err != nil || st.Size() != 4100 {
		t.Fatalf("bin após dedup = %v (err=%v), esperado 4100", st, err)
	}
}

func TestBaselineUsesBackupAfterInsert(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/test_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	dataDir, err := config.PartRoot("data", "part1")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "txtres"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "txtres", "test_us.ztr"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/test_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}

	source, got, err := resolveBaseline("part1", "txtres/test_us.ztr", baselineCompress)
	if err != nil {
		t.Fatalf("resolveBaseline: %v", err)
	}
	if source != dto.ValidationSourceFilelist || !bytes.Equal(got, []byte("orig")) {
		t.Fatalf("baseline source=%s bytes=%q, esperado filelist/orig", source, got)
	}
	if conflict := CheckFilelistConflict("part1", []string{"txtres/test_us.ztr"}); conflict.Changed {
		t.Fatalf("insert do próprio app não pode virar conflito: %+v", conflict)
	}
}

func TestInsertBlobsConflictRebaseAndAbort(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/test_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/test_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}
	// Mod externo no alvo.
	external := testFilelistData(t, testEntry("txtres/test_us.ztr", 8, 4))
	if err := os.WriteFile(filelistPath, external, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/test_us.ztr", Data: []byte("mais"),
	}}); err == nil {
		t.Fatal("sem resolução o insert deveria abortar no conflito")
	} else if _, ok := err.(*FilelistConflictError); !ok {
		t.Fatalf("erro = %T, esperado *FilelistConflictError", err)
	}

	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/test_us.ztr", Data: []byte("mais"),
	}}, dto.FilelistConflictRebase); err != nil {
		t.Fatalf("insert com rebase: %v", err)
	}
	if conflict := CheckFilelistConflict("part1", []string{"txtres/test_us.ztr"}); conflict.Changed {
		t.Fatalf("após rebase não deveria haver conflito: %+v", conflict)
	}
}

func TestRestoreRefusesExternalFilelist(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/test_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/test_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}
	external := testFilelistData(t, testEntry("txtres/test_us.ztr", 8, 4))
	if err := os.WriteFile(filelistPath, external, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	res, err := svc.RestoreFilelistInserts("part1")
	if err != nil {
		t.Fatalf("RestoreFilelistInserts: %v", err)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("restore deveria recusar filelist alterado fora do app")
	}
	raw, err := os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, external) {
		t.Fatal("restore não pode sobrescrever a alteração externa")
	}
}

func TestInsertBlobsDedupAcrossPathsUsesLedger(t *testing.T) {
	gameRoot, modsRoot := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/a_us.ztr", 0, 4),
		testEntry("txtres/b_us.ztr", 1, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	copy(bin[2048:], []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/a_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("primeiro InsertBlobs: %v", err)
	}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/b_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("segundo InsertBlobs: %v", err)
	}

	st, err := os.Stat(binPath)
	if err != nil || st.Size() != 4100 {
		t.Fatalf("bin após dedup = %v (err=%v), esperado 4100", st, err)
	}
	raw, err := os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	refs := coll.FindByPath("txtres/b_us.ztr")
	if len(refs) != 1 {
		t.Fatalf("refs de b = %d", len(refs))
	}
	loc, err := fl.ParseFileInfo(coll.Chunks[refs[0].Chunk].Entries[refs[0].Entry].FileInfo)
	if err != nil {
		t.Fatal(err)
	}
	if loc.PosSectors != 2 {
		t.Fatalf("b deveria reutilizar o blob no setor 2, veio %+v", loc)
	}

	path := filepath.Join(modsRoot, "part1", insertLedgerName)
	led, err := insertledger.Load(path)
	if err != nil {
		t.Fatalf("ledger gob: %v", err)
	}
	if len(led.Blobs) != 1 || len(led.Patches) != 2 {
		t.Fatalf("ledger = %d blobs / %d patches, esperado 1/2", len(led.Blobs), len(led.Patches))
	}
}

func TestRestorePatchesPreservesExternalMod(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/a_us.ztr", 0, 4),
		testEntry("txtres/b_us.ztr", 1, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	copy(bin[2048:], []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/a_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}

	// Mod externo em OUTRA linha: b passa a apontar para um blob novo.
	if err := whitebin.AppendPayload(binPath, 6144, []byte("mod")); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coll.SetAddressByPathFold("txtres/b_us.ztr", 3, 3, 3); err != nil {
		t.Fatal(err)
	}
	raw, err = coll.Build()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	res, err := svc.RestoreFilelistInserts("part1")
	if err != nil {
		t.Fatalf("RestoreFilelistInserts: %v", err)
	}
	if len(res.Warnings) != 0 {
		t.Fatalf("avisos inesperados: %v", res.Warnings)
	}

	raw, err = os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err = fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	a := coll.FindByPath("txtres/a_us.ztr")
	b := coll.FindByPath("txtres/b_us.ztr")
	if len(a) != 1 || len(b) != 1 {
		t.Fatalf("refs a/b = %d/%d", len(a), len(b))
	}
	aLoc, _ := fl.ParseFileInfo(coll.Chunks[a[0].Chunk].Entries[a[0].Entry].FileInfo)
	bLoc, _ := fl.ParseFileInfo(coll.Chunks[b[0].Chunk].Entries[b[0].Entry].FileInfo)
	if aLoc.PosSectors != 0 || bLoc.PosSectors != 3 {
		t.Fatalf("restore por linha = a %+v / b %+v; esperado a no setor 0 e b no 3", aLoc, bLoc)
	}
	st, err := os.Stat(binPath)
	if err != nil || st.Size() != 6147 {
		t.Fatalf("bin não deveria ser truncado: %v (err=%v)", st, err)
	}
}

func TestRestorePatchesSkipsLaterSameLineMod(t *testing.T) {
	gameRoot, modsRoot := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/a_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/a_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}

	// Mod externo POSTERIOR na mesma linha.
	if err := whitebin.AppendPayload(binPath, 6144, []byte("mod")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/a_us.ztr", 3, 3)), 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	res, err := svc.RestoreFilelistInserts("part1")
	if err != nil {
		t.Fatalf("RestoreFilelistInserts: %v", err)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("esperava aviso de linha alterada fora do app")
	}
	raw, err := os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	refs := coll.FindByPath("txtres/a_us.ztr")
	loc, _ := fl.ParseFileInfo(coll.Chunks[refs[0].Chunk].Entries[refs[0].Entry].FileInfo)
	if loc.PosSectors != 3 {
		t.Fatalf("mod posterior deveria ser preservado, veio %+v", loc)
	}
	if _, err := insertledger.Load(filepath.Join(modsRoot, "part1", insertLedgerName)); err != nil {
		t.Fatalf("ledger deveria permanecer: %v", err)
	}
}

func TestPartialRestoreRetryKeepsExternalMod(t *testing.T) {
	gameRoot, modsRoot := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/a_us.ztr", 0, 4),
		testEntry("txtres/b_us.ztr", 1, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	copy(bin[2048:], []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{
		{RelPath: "txtres/a_us.ztr", Data: []byte("novoA")},
		{RelPath: "txtres/b_us.ztr", Data: []byte("novoB")},
	}); err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}

	// Mod externo posterior na linha a; b continua com a inserção do app.
	if err := whitebin.AppendPayload(binPath, 8192, []byte("mod")); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coll.SetAddressByPathFold("txtres/a_us.ztr", 4, 3, 3); err != nil {
		t.Fatal(err)
	}
	raw, err = coll.Build()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	// Primeiro restore: b volta ao original; a é preservado e fica pendente.
	if _, err := svc.RestoreFilelistInserts("part1"); err != nil {
		t.Fatalf("primeiro restore: %v", err)
	}
	// Segunda tentativa: NÃO pode cair no fast path e restaurar o backup
	// inteiro (isso apagaria o mod externo de a).
	if _, err := svc.RestoreFilelistInserts("part1"); err != nil {
		t.Fatalf("segundo restore: %v", err)
	}

	raw, err = os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err = fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	a := coll.FindByPath("txtres/a_us.ztr")
	b := coll.FindByPath("txtres/b_us.ztr")
	aLoc, _ := fl.ParseFileInfo(coll.Chunks[a[0].Chunk].Entries[a[0].Entry].FileInfo)
	bLoc, _ := fl.ParseFileInfo(coll.Chunks[b[0].Chunk].Entries[b[0].Entry].FileInfo)
	if aLoc.PosSectors != 4 || bLoc.PosSectors != 1 {
		t.Fatalf("após retry = a %+v / b %+v; esperado a mod externo no 4 e b original no 1", aLoc, bLoc)
	}
	if _, err := insertledger.Load(filepath.Join(modsRoot, "part1", insertLedgerName)); err != nil {
		t.Fatalf("ledger deveria permanecer com o patch pendente: %v", err)
	}
}

func TestOriginalLineFromBackupPreservesPriorMod(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/a_us.ztr", 0, 4),
		testEntry("txtres/b_us.ztr", 1, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	copy(bin[2048:], []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	// Mod ANTERIOR ao app na linha a.
	if err := whitebin.AppendPayload(binPath, 4096, []byte("mod")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/a_us.ztr", 2, 3),
		testEntry("txtres/b_us.ztr", 1, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/a_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}

	// Mod posterior em outra linha força o restore por linha.
	if err := whitebin.AppendPayload(binPath, 8192, []byte("modb")); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coll.SetAddressByPathFold("txtres/b_us.ztr", 4, 3, 3); err != nil {
		t.Fatal(err)
	}
	raw, err = coll.Build()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	if _, err := svc.RestoreFilelistInserts("part1"); err != nil {
		t.Fatalf("RestoreFilelistInserts: %v", err)
	}
	raw, err = os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err = fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	a := coll.FindByPath("txtres/a_us.ztr")
	b := coll.FindByPath("txtres/b_us.ztr")
	aLoc, _ := fl.ParseFileInfo(coll.Chunks[a[0].Chunk].Entries[a[0].Entry].FileInfo)
	bLoc, _ := fl.ParseFileInfo(coll.Chunks[b[0].Chunk].Entries[b[0].Entry].FileInfo)
	if aLoc.PosSectors != 2 || bLoc.PosSectors != 4 {
		t.Fatalf("original anterior = a %+v / b %+v; esperado a no setor 2 (mod anterior) e b no 4", aLoc, bLoc)
	}
}

func TestReinsertKeepsOriginalLine(t *testing.T) {
	gameRoot, modsRoot := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/a_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/a_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/a_us.ztr", Data: []byte("mais"),
	}}); err != nil {
		t.Fatal(err)
	}

	led, err := insertledger.Load(filepath.Join(modsRoot, "part1", insertLedgerName))
	if err != nil {
		t.Fatal(err)
	}
	if len(led.Patches) != 1 {
		t.Fatalf("patches = %d, esperado 1", len(led.Patches))
	}
	p := led.Patches[0]
	if p.OriginalPos != 0 || p.PreviousPos != 2 || p.NewPos != 3 {
		t.Fatalf("linha original/previous/new = %d/%d/%d, esperado 0/2/3", p.OriginalPos, p.PreviousPos, p.NewPos)
	}
}

func TestLoadInsertManifestMigratesJSONToGob(t *testing.T) {
	gameRoot, modsRoot := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	backupPath := filepath.Join(modsRoot, "part1", ".filelist-backup", "x.bak")
	if err := os.MkdirAll(filepath.Dir(backupPath), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filelistPath, binPath, backupPath} {
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	legacy := insertManifest{
		Version:   2,
		Bins:      map[string]int64{binPath: 4096},
		BinLast:   map[string]int64{binPath: 4100},
		Filelists: map[string]string{filelistPath: backupPath},
		State: map[string]insertFilelistState{
			filelistPath: {BackupSHA1: "aa", LastWrittenSHA1: "bb"},
		},
	}
	data, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	jsonPath := filepath.Join(modsRoot, "part1", insertManifestName)
	if err := os.WriteFile(jsonPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	got, path, err := loadInsertManifest("part1")
	if err != nil {
		t.Fatalf("loadInsertManifest: %v", err)
	}
	if got == nil || path != filepath.Join(modsRoot, "part1", insertLedgerName) {
		t.Fatalf("manifesto/path = %+v / %s", got, path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("gob não foi criado: %v", err)
	}
	if _, err := os.Stat(jsonPath + ".bak"); err != nil {
		t.Fatalf("JSON antigo deveria virar .bak: %v", err)
	}
	led, err := insertledger.Load(path)
	if err != nil {
		t.Fatalf("gob inválido: %v", err)
	}
	if len(led.Bins) != 1 || len(led.Filelists) != 1 {
		t.Fatalf("ledger migrado = %+v", led)
	}
}

func TestCheckFilelistConflictDetectsExternalTarget(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/test_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := make([]byte, 4096)
	copy(bin, []byte("orig"))
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	svc := &Service{}
	if _, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: "txtres/test_us.ztr", Data: []byte("novo"),
	}}); err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}

	// Mod externo: o mesmo caminho repontado para outro endereço.
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("txtres/test_us.ztr", 8, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	invalidateAfterFilelistWrite("part1")

	conflict := CheckFilelistConflict("part1", []string{"txtres/test_us.ztr", "outro/arquivo.bin"})
	if !conflict.Changed || len(conflict.Targets) != 1 || conflict.Targets[0].RelPath != "txtres/test_us.ztr" {
		t.Fatalf("conflito = %+v, esperado só o alvo alterado", conflict)
	}
}
