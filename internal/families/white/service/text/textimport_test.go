package text

import (
	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ffresources/internal/families/white/codecs/ztr"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/testdata/ffx/tempdir"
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

func writeTextArtifact(t *testing.T, path string, c dto.Collection) {
	t.Helper()
	writeTextArtifactWithOptions(t, path, c, TextArtifactOptions(config.LoadEnv()))
}

func writeTextArtifactWithOptions(t *testing.T, path string, c dto.Collection, opts formatters.Options) {
	t.Helper()
	f, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	if _, err := formatters.NewWriter(f, c, path, opts).Write(); err != nil {
		t.Fatalf("gravando artefato: %v", err)
	}
}

func textUnitCollection(unitID, part string, rows ...dto.TextRow) dto.Collection {
	return dto.Collection{
		unitID: {
			Metadata: dto.Metadata{Key: part + "/" + unitID, ID: unitID},
			Rows:     rows,
		},
	}
}

func decodeUnitText(t *testing.T, blob []byte) []string {
	t.Helper()
	zf, err := ztr.Read(blob)
	if err != nil {
		t.Fatalf("ztr.Read: %v", err)
	}
	ks, err := core.TextCodec("part1")
	if err != nil {
		t.Fatalf("core.TextCodec: %v", err)
	}
	texts, err := ks.DecodeLines(zf.Lines)
	if err != nil {
		t.Fatalf("DecodeLines: %v", err)
	}
	return texts
}

// TestTextImportModsPartial cobre o fluxo "Converter": import parcial por
// chave (só as rows com Target mudam), gravação em mods/ e preview.
func TestTextImportModsPartial(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	// Sem isso o appconfig real apontaria para a instalação do jogo.
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "sem-config.json"))

	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))

	artifact := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "resident.json")
	writeTextArtifact(t, artifact, textUnitCollection(
		unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
		// id2 fica de fora do artefato (ou com target vazio): preserva o atual.
		dto.TextRow{Index: 1, Name: "id2", Source: "World"},
	))

	svc := &TextService{}
	preview, err := svc.PreviewImportTranslated("part1", []string{"resident"})
	if err != nil {
		t.Fatalf("PreviewImportTranslated: %v", err)
	}
	if preview.EntryCount != 2 || preview.ChangedTexts != 2 {
		t.Fatalf("preview = %+v, esperado 2 unidades / 2 textos (uma execução por áudio)", preview)
	}

	batch, err := svc.ImportTranslated("part1", []string{"resident"},
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportTranslated: %v", err)
	}
	if batch.ChangedTexts != 2 {
		t.Fatalf("changed = %d, esperado 2", batch.ChangedTexts)
	}

	mods := filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr")
	raw, err := os.ReadFile(mods)
	if err != nil {
		t.Fatalf("mods não gravado: %v", err)
	}
	if got := decodeUnitText(t, raw); len(got) != 2 || got[0] != "Ola" || got[1] != "World" {
		t.Fatalf("textos em mods = %v, esperado [Ola World]", got)
	}
}

func TestTextImportPOAcceptsItalicAcrossNL(t *testing.T) {
	root := setupTextImportRoot(t)
	unitID := "txtres/event/ev_comn_000/txtres"
	source := "{TEXT_ITALIC}The thirteen days after we awoke{NL:40:72}were the beginning of the end.{TEXT_ITALIC}{END}{ESC}"
	target := "{TEXT_ITALIC}Os treze dias depois que despertamos{NL:40:72}foram o começo do fim.{TEXT_ITALIC}{END}{ESC}"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"$ecomn000_010nl", "$ecomn000_020sz"}, []string{source, "Hello"}))

	artifact := filepath.Join(root, "italic.po")
	po := `msgid ""
msgstr ""
"Content-Type: text/plain; charset=UTF-8\n"
"Language: PT\n"

#. import: {"file":"part1/txtres/event/ev_comn_000/txtres","name":"txtres/event/ev_comn_000/txtres","index":0,"field":"$ecomn000_010nl","lang":"us","hash":"$0000000000000000"}
#: part1/txtres/event/ev_comn_000/txtres:0
msgctxt "txtres/event/ev_comn_000/txtres|0|$ecomn000_010nl"
msgid "{TEXT_ITALIC}The thirteen days after we awoke{NL:40:72}were the beginning of the end.{TEXT_ITALIC}{END}{ESC}"
msgstr "{TEXT_ITALIC}Os treze dias depois que despertamos{NL:40:72}foram o começo do fim.{TEXT_ITALIC}{END}{ESC}"

#. import: {"file":"part1/txtres/event/ev_comn_000/txtres","name":"txtres/event/ev_comn_000/txtres","index":1,"field":"$ecomn000_020sz","lang":"us","hash":"$0000000000000000"}
#: part1/txtres/event/ev_comn_000/txtres:1
msgctxt "txtres/event/ev_comn_000/txtres|1|$ecomn000_020sz"
msgid "Hello"
msgstr "{FOO}Ola"
`
	if err := os.WriteFile(artifact, []byte(po), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := &TextService{}
	preview, err := svc.PreviewImport("part1", artifact, common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewImport: %v", err)
	}
	// As duas rows são aplicadas (2 rows × 2 áudios): {FOO} é tag desconhecida
	// (aviso não bloqueante) e não impede a inserção.
	if preview.ChangedTexts != 4 || len(preview.Skipped) != 0 {
		t.Fatalf("preview = %+v, esperado 4 alterações e nenhuma row inválida", preview)
	}
	if !strings.Contains(strings.Join(preview.Warnings, "\n"), "aviso(s) de tag não bloqueantes") {
		t.Fatalf("warnings = %+v, esperado registro do aviso", preview.Warnings)
	}

	changed, err := svc.ImportFile("part1", artifact, common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if changed != 4 {
		t.Fatalf("changed = %d, esperado 4", changed)
	}
	raw, err := os.ReadFile(filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr"))
	if err != nil {
		t.Fatalf("mods não gravado: %v", err)
	}
	if got := decodeUnitText(t, raw); len(got) != 2 || got[0] != target || got[1] != "{FOO}Ola" {
		t.Fatalf("textos em mods = %v, esperado [%q {FOO}Ola]", got, target)
	}
}

// TestTextImportInsertOnlyValidatedSource fecha o caso do filelist: o
// pristine vem do white bin (fonte validada), o /data tem OUTRO texto, e o
// Inserir apenas não grava em mods/.
func TestTextImportInsertOnlyValidatedSource(t *testing.T) {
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
	// /data tem OUTRO texto: se o import misturar fontes, o resultado sai
	// errado (o esperado é o texto do filelist).
	servicetest.WriteFile(t, filepath.Join(os.Getenv("FF_RESOURCES_DATA"), "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Data1", "Data2"}))
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	artifact := filepath.Join(core.TranslatedTextRootVariant(config.LoadEnv(), "part1", "u"), "resident.json")
	writeTextArtifact(t, artifact, textUnitCollection(
		unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "File1", Target: "Novo1"},
		dto.TextRow{Index: 1, Name: "id2", Source: "File2", Target: "Novo2"},
	))

	svc := &TextService{}
	if _, err := svc.ImportTranslated("part1", []string{"resident"}, common.TextImportOptions{
		WriteMods:      false,
		InsertFilelist: true,
		Sources:        []string{"u"},
	}); err != nil {
		t.Fatalf("ImportTranslated (insert-only): %v", err)
	}

	// Inserir sem Converter: nada em mods/ (nem no neutro legado, nem na variante).
	for _, root := range []string{"part1", "part1_u"} {
		mods := filepath.Join(os.Getenv("FF_RESOURCES_MODS"), "steam", root, unitID+"_us.ztr")
		if _, err := os.Stat(mods); !os.IsNotExist(err) {
			t.Fatalf("mods/ não deveria ter o binário no insert-only (err=%v)", err)
		}
	}

	// A leitura pela ORIGEM filelist devolve o texto inserido.
	entry, err := svc.GetTextEntry("part1", unitID, "", filelistPath, unitID+"_us.ztr")
	if err != nil {
		t.Fatalf("GetTextEntry(filelist): %v", err)
	}
	if len(entry.Rows) != 2 {
		t.Fatalf("rows = %d, esperado 2", len(entry.Rows))
	}
	if got := entry.Rows[0].Text["us"]; got != "Novo1" {
		t.Fatalf("filelist text = %q, esperado Novo1", got)
	}
	if got := entry.Rows[0].Original["us"]; got != "Novo1" {
		t.Fatalf("filelist original = %q, esperado Novo1", got)
	}

	// A leitura pela origem /data continua mostrando o texto de data/.
	dataEntry, err := svc.GetTextEntry("part1", unitID, "", "", "")
	if err != nil {
		t.Fatalf("GetTextEntry(data): %v", err)
	}
	if got := dataEntry.Rows[0].Original["us"]; got != "Data1" {
		t.Fatalf("data original = %q, esperado Data1", got)
	}
}

// TestTextImportSourceAwareFilelist confirma que o unit resolvido pelo
// filelist não usa o cache da coleção de data/.
func TestTextImportSourceAwareFilelist(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	unitID := "txtres/resident/book/txtres"
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")

	pristine := testZtrBlob(t, []string{"id1"}, []string{"Filelist"})
	bin := make([]byte, 2048)
	copy(bin, pristine)
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry(unitID+"_us.ztr", 0, uint32(len(pristine)))), 0o644); err != nil {
		t.Fatal(err)
	}
	servicetest.WriteFile(t, filepath.Join(os.Getenv("FF_RESOURCES_DATA"), "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Data"}))
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	unit, err := filelist.ResolveFilelistTextUnit(config.LoadEnv(), "part1", filelistPath, unitID+"_us.ztr", unitID)
	if err != nil {
		t.Fatalf("filelist.ResolveFilelistTextUnit: %v", err)
	}
	content, err := ReadUnitPrimaryContent(config.LoadEnv(), "part1", unit)
	if err != nil {
		t.Fatalf("ReadUnitPrimaryContent: %v", err)
	}
	if got := content.Orig["id1"]; got != "Filelist" {
		t.Fatalf("pristino = %q, esperado Filelist (não data/)", got)
	}
	if unit.Sources["us"].Source.IsDisk() {
		t.Fatalf("fonte validada deveria ser o white bin, veio %+v", unit.Sources["us"])
	}
}

func setupTextImportRoot(t *testing.T) string {
	t.Helper()
	root := tempdir.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "sem-config.json"))
	return root
}

func TestTextImportLegacyArtifactUsesHistoricalPair(t *testing.T) {
	setupTextImportRoot(t)
	path := filepath.Join(tempdir.TempDir(t), "legacy.json")
	raw := []byte(`{"txtres/resident/book/txtres":{"metadata":{"key":"part1/txtres/resident/book/txtres","id":"txtres/resident/book/txtres"},"rows":[{"index":0,"key":"id1","text":{"us":"Hello"},"source":"Hello","target":"Ola"}]}}`)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, info, err := parseTextArtifact(config.LoadEnv(), path)
	if err != nil {
		t.Fatalf("parseTextArtifact: %v", err)
	}
	if info.Declared || info.SourceLang != "us" || info.TargetLang != "br" {
		t.Fatalf("info legacy = %+v", info)
	}
	if info.FormatVersion != 1 {
		t.Fatalf("format_version=%d, queria 1 (v1 sem declaração)", info.FormatVersion)
	}
	if !textArtifactMatchesConfig(config.LoadEnv(), info) {
		t.Fatalf("par legacy não deveria ser filtrado: %+v", info)
	}
}

func TestTextImportFiltersOtherLanguagePair(t *testing.T) {
	root := setupTextImportRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "resident.json"), textUnitCollection(
		unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
	))
	spOpts := TextArtifactOptions(config.LoadEnv())
	spOpts.TargetLang = "sp"
	spOpts.TargetLanguageName = "sp"
	writeTextArtifactWithOptions(
		t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "resident_sp.json"), textUnitCollection(
			unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hola"},
		), spOpts,
	)

	batch, err := (&TextService{}).PreviewImportTranslated("part1", []string{"resident"})
	if err != nil {
		t.Fatalf("PreviewImportTranslated: %v", err)
	}
	if batch.EntryCount != 2 || batch.ChangedTexts != 2 {
		t.Fatalf("batch = %+v, esperado 2 unidades / 2 textos do par atual (uma execução por áudio)", batch)
	}
	if !strings.Contains(strings.Join(batch.Warnings, "\n"), "US→SP") {
		t.Fatalf("esperado aviso de par ignorado, veio %+v", batch.Warnings)
	}
}

func TestTextImportConflictNewestFileWins(t *testing.T) {
	root := setupTextImportRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	base := time.Now().Add(-time.Hour)
	oldPath := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "z_old.json")
	newPath := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "a_new.json")
	writeTextArtifact(t, oldPath, textUnitCollection(
		unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Old"},
	))
	writeTextArtifact(t, newPath, textUnitCollection(
		unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Novo"},
	))
	if err := os.Chtimes(oldPath, base, base); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newPath, base.Add(time.Minute), base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	batch, err := (&TextService{}).ImportTranslated("part1", []string{"resident"},
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportTranslated: %v", err)
	}
	if batch.ChangedTexts != 2 {
		t.Fatalf("changed = %d, esperado 2 (uma execução por áudio)", batch.ChangedTexts)
	}
	if !strings.Contains(strings.Join(batch.Warnings, "\n"), "1 chave(s)") ||
		!strings.Contains(strings.Join(batch.Warnings, "\n"), "a_new.json") {
		t.Fatalf("esperado aviso agregado de conflito, veio %+v", batch.Warnings)
	}

	raw, err := os.ReadFile(filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr"))
	if err != nil {
		t.Fatalf("mods não gravado: %v", err)
	}
	if got := decodeUnitText(t, raw); len(got) != 1 || got[0] != "Novo" {
		t.Fatalf("texto vencedor = %v, esperado [Novo]", got)
	}
}

func TestTextImportSingleFileWarnsOnOtherLanguagePair(t *testing.T) {
	root := setupTextImportRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	spOpts := TextArtifactOptions(config.LoadEnv())
	spOpts.TargetLang = "sp"
	spOpts.TargetLanguageName = "sp"
	artifact := filepath.Join(root, "sp.json")
	writeTextArtifactWithOptions(t, artifact, textUnitCollection(
		unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hola"},
	), spOpts)

	summary, err := (&TextService{}).PreviewImport("part1", artifact, common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewImport: %v", err)
	}
	if summary.ChangedTexts != 2 {
		t.Fatalf("changed = %d, esperado 2 no import explícito (uma execução por áudio)", summary.ChangedTexts)
	}
	if !strings.Contains(strings.Join(summary.Warnings, "\n"), "US→SP") {
		t.Fatalf("esperado aviso de par divergente, veio %+v", summary.Warnings)
	}
}
