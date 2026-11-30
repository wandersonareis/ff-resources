package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/shared/dto"
	"ffresources/testdata/ffx/tempdir"
)

func setupBulkRoot(t *testing.T) string {
	t.Helper()
	root := tempdir.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "sem-config.json"))
	return root
}

// TestBulkBinaryKnownFormats garante que só formatos conhecidos contam e que
// .bin/.wpd são classificados pelo registro ZTR.
// TestBulkPreviewImageNotFoundIsWarning: DDS exportado sem container em data
// entra como aviso — não como erro e não selecionado.
func TestBulkPreviewImageNotFoundIsWarning(t *testing.T) {
	setupBulkRoot(t)
	rel := "gui/resident/missing.win32.xgr/461728_256_1.dds"
	writeFile(t, filepath.Join(TranslatedImagesRoot("part1"), filepath.FromSlash(rel)),
		[]byte("DDS invalido de proposito: o container nem existe em data"))

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Images != 1 || got.SelectedImages != 0 {
		t.Fatalf("imagens = %+v, esperado 1 encontrada / 0 aplicável", got)
	}
	if len(got.Errors) != 0 {
		t.Fatalf("não encontrado não pode virar erro: %v", got.Errors)
	}
	if len(got.Warnings) == 0 {
		t.Fatalf("esperado aviso de container não encontrado")
	}
}

// TestBulkPreviewTextIncompatibleIsError: chaves de outra unidade viram erro
// na prévia e o texto não é selecionado.
func TestBulkPreviewTextIncompatibleIsError(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"real1"}, []string{"A"}))
	art := filepath.Join(TranslatedTextRoot("part1"), "ac.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "resident1", Source: "X", Target: "Y"}))

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if len(got.Errors) == 0 {
		t.Fatalf("esperado erro de incompatível, veio %+v", got)
	}
	if got.SelectedTexts != 0 {
		t.Fatalf("texto incompatível não pode ser selecionado: %+v", got)
	}
}

func TestBulkBinaryKnownFormats(t *testing.T) {
	root := setupBulkRoot(t)
	mods := filepath.Join(root, "mods", "part1")
	writeFile(t, filepath.Join(mods, "txt", "book_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	writeFile(t, filepath.Join(mods, "gui", "system.win32.imgb"), []byte("IMGB"))
	writeFile(t, filepath.Join(mods, "notes.txt"), []byte("ignorado"))

	ztrWpd, err := wpd.WriteFromParts([]wpd.Part{
		{Name: "book", Extension: "ztr", Data: testZtrBlob(t, []string{"id1"}, []string{"Hello"})},
	})
	if err != nil {
		t.Fatalf("wpd.WriteFromParts: %v", err)
	}
	writeFile(t, filepath.Join(mods, "txt", "book.win32.bin"), ztrWpd)

	imgWpd, err := wpd.WriteFromParts([]wpd.Part{
		{Name: "tex", Extension: "imgb", Data: []byte("IMGB")},
	})
	if err != nil {
		t.Fatalf("wpd.WriteFromParts: %v", err)
	}
	writeFile(t, filepath.Join(mods, "img", "tex.win32.bin"), imgWpd)

	files, err := scanBulkBinaries("part1")
	if err != nil {
		t.Fatalf("scanBulkBinaries: %v", err)
	}
	if len(files) != 4 {
		t.Fatalf("encontrados = %d (%v), esperado 4", len(files), files)
	}
	kinds := map[string]string{}
	for _, f := range files {
		kinds[f.Key] = f.Kind
	}
	if kinds["txt/book_us.ztr"] != "text" {
		t.Fatalf(".ztr = %q, esperado text", kinds["txt/book_us.ztr"])
	}
	if kinds["txt/book.win32.bin"] != "text" {
		t.Fatalf(".bin com ZTR = %q, esperado text", kinds["txt/book.win32.bin"])
	}
	if kinds["img/tex.win32.bin"] != "image" {
		t.Fatalf(".bin sem ZTR = %q, esperado image", kinds["img/tex.win32.bin"])
	}
	if kinds["gui/system.win32.imgb"] != "image" {
		t.Fatalf(".imgb = %q, esperado image", kinds["gui/system.win32.imgb"])
	}
}

// TestBulkTextFromEdits: o bulk também valida o texto exportado/avulso em
// mods/edits, não só translated/text.
func TestBulkTextFromEdits(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"A"}))
	editsRoot, err := config.DataRoot("mods")
	if err != nil {
		t.Fatal(err)
	}
	art := filepath.Join(editsRoot, "edits", "ac.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "B"}))

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedTexts != 1 || len(got.Errors) != 0 {
		t.Fatalf("texto de edits não validado: %+v", got)
	}
}

// TestBulkPreviewBinaryImagePayload: .imgb é validado pelo layout da tabela
// alvo; tamanho errado bloqueia, tamanho certo passa.
func TestBulkPreviewBinaryImagePayload(t *testing.T) {
	root := setupBulkRoot(t)
	tableRel := "gui/tex.win32.xgr"
	payloadRel := "gui/tex.win32.imgb"
	table := testImageWPD(t, testGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 3, 16))
	writeFile(t, filepath.Join(root, "data", "part1", filepath.FromSlash(tableRel)), table)
	writeFile(t, filepath.Join(root, "data", "part1", filepath.FromSlash(payloadRel)), make([]byte, 48))

	writeFile(t, filepath.Join(root, "mods", "part1", filepath.FromSlash(payloadRel)), make([]byte, 48))
	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeBinary, "")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 1 || len(got.Errors) != 0 {
		t.Fatalf("payload compatível deveria ser selecionado: %+v", got)
	}

	writeFile(t, filepath.Join(root, "mods", "part1", filepath.FromSlash(payloadRel)), make([]byte, 16))
	got, err = (&Service{}).PreviewBulkImport("part1", BulkModeBinary, "")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 0 || len(got.Errors) == 0 {
		t.Fatalf("payload curto deveria falhar: %+v", got)
	}
}

// TestBulkPreviewBinaryTextIncompatibleIsError: binário ZTR sem nenhuma chave
// do alvo vira erro por arquivo e não é selecionado.
func TestBulkPreviewBinaryTextIncompatibleIsError(t *testing.T) {
	root := setupBulkRoot(t)
	rel := "txtres/zone/ac/txtres_us.ztr"
	writeFile(t, filepath.Join(root, "data", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"real1"}, []string{"A"}))
	writeFile(t, filepath.Join(root, "mods", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"other"}, []string{"B"}))

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeBinary, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 0 || len(got.Errors) == 0 {
		t.Fatalf("esperado erro e 0 selecionados: %+v", got)
	}
	if len(got.Issues) == 0 || got.Issues[0].Kind != "binary" {
		t.Fatalf("issue = %+v", got.Issues)
	}
}

// TestBulkPreviewBinaryTextPartialIsWarning: algumas chaves casam → warning e
// o binário continua selecionado.
func TestBulkPreviewBinaryTextPartialIsWarning(t *testing.T) {
	root := setupBulkRoot(t)
	rel := "txtres/zone/ac/txtres_us.ztr"
	writeFile(t, filepath.Join(root, "data", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"A", "B"}))
	writeFile(t, filepath.Join(root, "mods", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"id1", "extra"}, []string{"A", "C"}))

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeBinary, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 1 || len(got.Errors) != 0 || len(got.Warnings) == 0 {
		t.Fatalf("esperado warning e 1 selecionado: %+v", got)
	}
}

// TestBulkPreviewBinaryTextNoBaselineIsWarning: sem baseline em data o
// conteúdo não é validado, mas o binário segue selecionado.
func TestBulkPreviewBinaryTextNoBaselineIsWarning(t *testing.T) {
	root := setupBulkRoot(t)
	rel := "txtres/zone/ac/txtres_us.ztr"
	writeFile(t, filepath.Join(root, "mods", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"id1"}, []string{"A"}))

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeBinary, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 1 || len(got.Errors) != 0 || len(got.Warnings) == 0 {
		t.Fatalf("esperado warning e 1 selecionado: %+v", got)
	}
}

// TestBulkInvalidBinaryDoesNotSuppressText: binário inválido não pode vencer a
// precedência contra um texto válido do mesmo alvo.
func TestBulkInvalidBinaryDoesNotSuppressText(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"real1"}, []string{"A"}))
	writeFile(t, filepath.Join(root, "mods", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"other"}, []string{"B"}))
	art := filepath.Join(TranslatedTextRoot("part1"), "ac.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "real1", Source: "A", Target: "B"}))

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeDefault, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 0 || got.SelectedTexts != 1 {
		t.Fatalf("binário inválido não pode suprimir o texto: %+v", got)
	}
}

func TestBulkImportPrecedence(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	writeFile(t, filepath.Join(root, "mods", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Ola"}))

	artifact := filepath.Join(TranslatedTextRoot("part1"), "resident.json")
	writeTextArtifact(t, artifact, textUnitCollection(
		unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
	))

	svc := &Service{}
	got, err := svc.PreviewBulkImport("part1", BulkModeDefault, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Binaries != 1 || got.Texts != 1 {
		t.Fatalf("contagens = %+v, esperado 1 binário / 1 texto", got)
	}
	if got.SelectedTexts != 0 || got.IgnoredTexts != 1 {
		t.Fatalf("precedência = %+v, esperado texto ignorado", got)
	}
	if got.SelectedBinaries != 1 {
		t.Fatalf("selected_binaries = %d, esperado 1", got.SelectedBinaries)
	}

	textOnly, err := svc.PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport(text_image): %v", err)
	}
	if textOnly.SelectedTexts != 1 || textOnly.SelectedBinaries != 0 {
		t.Fatalf("modo texto/imagem = %+v", textOnly)
	}

	binOnly, err := svc.PreviewBulkImport("part1", BulkModeBinary, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport(binary): %v", err)
	}
	if binOnly.SelectedBinaries != 1 || binOnly.SelectedTexts != 0 {
		t.Fatalf("modo binário = %+v", binOnly)
	}
}

// TestBulkImportTextFormat: o bulk de texto segue o formato global de export.
func TestBulkImportTextFormat(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part1"), "book.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}))

	svc := &Service{}
	jsonPreview, err := svc.PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport(json): %v", err)
	}
	if jsonPreview.Texts != 1 {
		t.Fatalf("textos(json) = %d, esperado 1", jsonPreview.Texts)
	}

	csvPreview, err := svc.PreviewBulkImport("part1", BulkModeTextImage, "csv")
	if err != nil {
		t.Fatalf("PreviewBulkImport(csv): %v", err)
	}
	if csvPreview.Texts != 0 {
		t.Fatalf("textos(csv) = %d, esperado 0", csvPreview.Texts)
	}
	if len(csvPreview.Warnings) == 0 {
		t.Fatalf("esperado aviso de artefatos de outro formato, veio %+v", csvPreview)
	}
}

func TestBulkPreviewFiltersOtherLanguagePair(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part1"), "br.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}))
	spOpts := textArtifactOptions()
	spOpts.TargetLang = "sp"
	spOpts.TargetLanguageName = "sp"
	writeTextArtifactWithOptions(t, filepath.Join(TranslatedTextRoot("part1"), "sp.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hola"}), spOpts)

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Texts != 1 || got.SelectedTexts != 1 {
		t.Fatalf("bulk = %+v, esperado apenas o par atual", got)
	}
	if !strings.Contains(strings.Join(got.Warnings, "\n"), "US→SP") {
		t.Fatalf("esperado aviso de par ignorado, veio %+v", got.Warnings)
	}
}

func TestBulkImportOtherLanguagePairIsNotApplied(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	spOpts := textArtifactOptions()
	spOpts.TargetLang = "sp"
	spOpts.TargetLanguageName = "sp"
	writeTextArtifactWithOptions(t, filepath.Join(TranslatedTextRoot("part1"), "sp.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hola"}), spOpts)

	res, err := (&Service{}).ImportBulk("part1", BulkModeTextImage, "json",
		dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	if res.TextsApplied != 0 {
		t.Fatalf("texto de outro par aplicado: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(root, "mods", "part1", unitID+"_us.ztr")); !os.IsNotExist(err) {
		t.Fatalf("mods não deveria ser gravado (err=%v)", err)
	}
}

// TestBulkImportTextApplies: modo Texto/Imagem aplica o artefato em mods/.
func TestBulkImportTextApplies(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part1"), "book.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}))

	res, err := (&Service{}).ImportBulk("part1", BulkModeTextImage, "json",
		dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	if res.Applied != 1 || res.TextsApplied != 1 {
		t.Fatalf("resultado = %+v, esperado 1 texto aplicado", res)
	}
	blob, err := os.ReadFile(filepath.Join(root, "mods", "part1", unitID+"_us.ztr"))
	if err != nil {
		t.Fatalf("lendo binário em mods: %v", err)
	}
	texts := decodeUnitText(t, blob)
	if len(texts) != 1 || texts[0] != "Ola" {
		t.Fatalf("textos em mods = %v, esperado [Ola]", texts)
	}
}
