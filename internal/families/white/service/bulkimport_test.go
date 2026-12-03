package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/profile/config"
	formatters "ffresources/internal/shared/artifact"
	_ "ffresources/internal/shared/artifact/po"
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

// TestBulkTextFromEdits: com IncludeEdits, o bulk também valida o texto
// exportado/avulso em mods/edits. Sem o opt-in, edits fica de fora.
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

	// Sem opt-in: edits não entra (a fonte padrão é só translated/).
	off, err := (&Service{}).PreviewBulkImportWithOptions("part1", BulkModeTextImage, "json",
		dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport (sem edits): %v", err)
	}
	if off.Texts != 0 || off.SelectedTexts != 0 {
		t.Fatalf("edits entrou sem opt-in: %+v", off)
	}

	got, err := (&Service{}).PreviewBulkImportWithOptions("part1", BulkModeTextImage, "json",
		dto.TextImportOptions{WriteMods: true, IncludeEdits: true})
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

// TestBulkPreviewNoopTextIsUnchangedNotSelected: texto idêntico ao original
// não é aplicado (o import não grava nada) e também não é "ignorado por
// precedência". Ele aparece como UnchangedTexts, fora do total a aplicar.
func TestBulkPreviewNoopTextIsUnchangedNotSelected(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"A"}))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part1"), "ac.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "A"}))

	svc := &Service{}
	got, err := svc.PreviewBulkImport("part1", BulkModeDefault, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Texts != 1 || got.SelectedTexts != 0 || got.UnchangedTexts != 1 || got.IgnoredTexts != 0 {
		t.Fatalf("texto sem mudança não pode ser selecionado: %+v", got)
	}
	for _, warning := range got.Warnings {
		if strings.Contains(warning, "nada a importar") {
			t.Fatalf("o bulk não deve avisar unidade sem mudança: %v", got.Warnings)
		}
	}

	textOnly, err := svc.PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport(text_image): %v", err)
	}
	if textOnly.SelectedTexts != 0 || textOnly.UnchangedTexts != 1 {
		t.Fatalf("modo texto/imagem = %+v", textOnly)
	}
}

// TestBulkPreviewArtifactsAndChangedTexts: o sumário por artefato conta
// unidades/linhas/modificadas e o total separa unidades de linhas. Um _all
// com duas unidades vira UMA linha de artefato.
func TestBulkPreviewArtifactsAndChangedTexts(t *testing.T) {
	root := setupBulkRoot(t)
	unitA := "txtres/resident/book/txtres"
	unitB := "txtres/resident/book/txtres2"
	for _, unitID := range []string{unitA, unitB} {
		writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
			testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	}
	c := textUnitCollection(unitA, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"},
	)
	for k, v := range textUnitCollection(unitB, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hello"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "World"},
	) {
		c[k] = v
	}
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part1"), "resident.json"), c)

	got, err := (&Service{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Texts != 2 || got.SelectedTexts != 1 || got.UnchangedTexts != 1 || got.ChangedTexts != 2 {
		t.Fatalf("contagens = %+v, esperado 2 textos / 1 aplicado / 1 sem mudança / 2 linhas", got)
	}
	if len(got.Artifacts) != 1 {
		t.Fatalf("artefatos = %+v, esperado 1 (_all)", got.Artifacts)
	}
	art := got.Artifacts[0]
	if art.Units != 2 || art.Rows != 4 || art.Changed != 2 || art.State != "partial" {
		t.Fatalf("artefato = %+v, esperado 2 unidades / 4 linhas / 2 modificadas / partial", art)
	}
}

// TestBulkTextItemsPropagatesSkipIdentical garante que a opção do config
// chega ao ValidateTexts também no PREVIEW (antes só o apply a usava).
func TestBulkTextItemsPropagatesSkipIdentical(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part1"), "ac.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}))

	items, _, _, _, _, err := (&Service{}).bulkTextItems("part1", "json",
		dto.TextImportOptions{WriteMods: true, SkipIdentical: true})
	if err != nil {
		t.Fatalf("bulkTextItems: %v", err)
	}
	if len(items) != 1 || !items[0].SkipIdentical {
		t.Fatalf("items = %+v, esperado SkipIdentical no item", items)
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
	if res.Applied != 1 || res.TextsApplied != 1 || res.ChangedTexts != 1 {
		t.Fatalf("resultado = %+v, esperado 1 texto/1 linha aplicada", res)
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

// TestBulkImportResultSeparatesUnitsAndLines: TextsApplied conta a UNIDADE;
// ChangedTexts conta as LINHAS. O modal mostra as duas métricas.
func TestBulkImportResultSeparatesUnitsAndLines(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part1"), "book.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
			dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"}))

	res, err := (&Service{}).ImportBulk("part1", BulkModeTextImage, "json",
		dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	if res.Applied != 1 || res.TextsApplied != 1 || res.ChangedTexts != 2 {
		t.Fatalf("resultado = %+v, esperado 1 unidade / 2 linhas", res)
	}
}

// writePOArtifact grava uma coleção no formato PO real (o writer usa o mesmo
// perfil do export do FF13).
func writePOArtifact(t *testing.T, path string, c dto.Collection) {
	t.Helper()
	f, ok := formatters.Get("po")
	if !ok {
		t.Fatal("formatter po não registrado")
	}
	if _, err := formatters.NewWriter(f, c, path, textArtifactOptions()).Write(); err != nil {
		t.Fatalf("gravando PO %s: %v", path, err)
	}
}

// TestBulkDetectsFormatsAndRequiresSelection: o lote detecta os formatos
// presentes na pasta da part mas NÃO escolhe nenhum. Sem seleção, texto não é
// validado e o ImportBulk exige uma escolha explícita.
func TestBulkDetectsFormatsAndRequiresSelection(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	partDir := TranslatedTextRoot("part1")
	rowJSON := dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola JSON"}
	rowPO := dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola PO"}
	writeTextArtifact(t, filepath.Join(partDir, "book.json"),
		textUnitCollection(unitID, "part1", rowJSON))
	writePOArtifact(t, filepath.Join(partDir, "book.po"),
		textUnitCollection(unitID, "part1", rowPO))
	// De outra part: não pode contar nem validar no part1.
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part2"), "book.json"),
		textUnitCollection(unitID, "part2", dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola 2"}))

	formats, err := detectBulkTextFormats("part1", false)
	if err != nil {
		t.Fatalf("detectBulkTextFormats: %v", err)
	}
	if len(formats) != 2 || formats[0].Format != "json" || formats[1].Format != "po" {
		t.Fatalf("formatos = %+v, esperado json+po", formats)
	}
	if formats[0].Files != 1 || formats[1].Files != 1 {
		t.Fatalf("contagem de arquivos = %+v, esperado 1 json + 1 po", formats)
	}

	svc := &Service{}
	opts := dto.TextImportOptions{WriteMods: true}
	preview, err := svc.PreviewBulkImportWithOptions("part1", BulkModeTextImage, "", opts)
	if err != nil {
		t.Fatalf("PreviewBulkImport sem formato: %v", err)
	}
	if preview.Texts != 0 || preview.SelectedTexts != 0 {
		t.Fatalf("texto foi validado sem formato escolhido: %+v", preview)
	}
	if len(preview.AvailableFormats) != 2 {
		t.Fatalf("available_formats = %+v, esperado 2", preview.AvailableFormats)
	}
	if _, err := svc.ImportBulk("part1", BulkModeTextImage, "", opts); err == nil ||
		!strings.Contains(err.Error(), "selecione o formato") {
		t.Fatalf("ImportBulk sem formato = %v, esperado erro de seleção", err)
	}

	preview, err = svc.PreviewBulkImportWithOptions("part1", BulkModeTextImage, "json", opts)
	if err != nil {
		t.Fatalf("PreviewBulkImport json: %v", err)
	}
	if preview.Texts != 1 || preview.SelectedTexts != 1 {
		t.Fatalf("preview json = %+v, esperado só a unidade do part1", preview)
	}
}

// TestBulkSelectedFormatIgnoresOthers: o mesmo conteúdo em JSON e PO não é
// misturado. O formato escolhido é o único lido; não há conflito entre
// formatos nem duplicação.
func TestBulkSelectedFormatIgnoresOthers(t *testing.T) {
	for _, tc := range []struct {
		name, format, target string
	}{
		{"json", "json", "Ola JSON"},
		{"po", "po", "Ola PO"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := setupBulkRoot(t)
			unitID := "txtres/resident/book/txtres"
			writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
				testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
			partDir := TranslatedTextRoot("part1")
			writeTextArtifact(t, filepath.Join(partDir, "book.json"),
				textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola JSON"}))
			writePOArtifact(t, filepath.Join(partDir, "book.po"),
				textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola PO"}))

			res, err := (&Service{}).ImportBulk("part1", BulkModeTextImage, tc.format,
				dto.TextImportOptions{WriteMods: true})
			if err != nil {
				t.Fatalf("ImportBulk(%s): %v", tc.format, err)
			}
			if res.TextsApplied != 1 {
				t.Fatalf("ImportBulk(%s) = %+v, esperado 1 texto", tc.format, res)
			}
			for _, w := range res.Warnings {
				if strings.Contains(w, "divergentes entre artefatos") {
					t.Fatalf("conflito entre formatos não escolhidos: %v", w)
				}
			}
			blob, err := os.ReadFile(filepath.Join(root, "mods", "part1", unitID+"_us.ztr"))
			if err != nil {
				t.Fatalf("lendo mods: %v", err)
			}
			texts := decodeUnitText(t, blob)
			if len(texts) != 1 || texts[0] != tc.target {
				t.Fatalf("textos em mods = %v, esperado [%s]", texts, tc.target)
			}
		})
	}
}

// TestBulkUsesOnlyPartRoot: a detecção/import é RASA e só na pasta da part.
// Arquivo flat em translated/text, arquivo em subpasta e arquivo de outra
// part ficam de fora.
func TestBulkUsesOnlyPartRoot(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	writeFile(t, filepath.Join(root, "data", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"A"}))
	partDir := TranslatedTextRoot("part1")
	writeTextArtifact(t, filepath.Join(partDir, "ac.json"),
		textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "B"}))
	// Subpasta: ignorada.
	writeTextArtifact(t, filepath.Join(partDir, "sub", "ac.json"),
		textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "C"}))
	// Flat na raiz base: ignorado.
	writeTextArtifact(t, filepath.Join(TranslatedTextBaseRoot(), "ac_flat.json"),
		textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "D"}))
	// Outra part: ignorada.
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot("part2"), "ac.json"),
		textUnitCollection(unitID, "part2", dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "E"}))

	preview, err := (&Service{}).PreviewBulkImportWithOptions("part1", BulkModeTextImage, "json",
		dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if preview.Texts != 1 || preview.SelectedTexts != 1 {
		t.Fatalf("preview = %+v, esperado só a unidade do part1", preview)
	}
	if _, err := (&Service{}).ImportBulk("part1", BulkModeTextImage, "json",
		dto.TextImportOptions{WriteMods: true}); err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	blob, err := os.ReadFile(filepath.Join(root, "mods", "part1", unitID+"_us.ztr"))
	if err != nil {
		t.Fatalf("lendo mods: %v", err)
	}
	texts := decodeUnitText(t, blob)
	if len(texts) != 1 || texts[0] != "B" {
		t.Fatalf("textos em mods = %v, esperado [B]", texts)
	}

	batch, err := (&Service{}).PreviewImportTranslatedWithOptions("part1", []string{"zone"},
		dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewImportTranslated: %v", err)
	}
	if batch.EntryCount != 1 || len(batch.Files) != 1 || batch.Files[0] != "ac.json" {
		t.Fatalf("batch = %+v, esperado só ac.json do part1", batch)
	}
}

// TestBulkPreviewImageFromEditsOptIn: edits/images não entra sem opt-in.
func TestBulkPreviewImageFromEditsOptIn(t *testing.T) {
	root := setupBulkRoot(t)
	writeFile(t, filepath.Join(root, "mods", "edits", "images", "part1", "gui", "x.win32.xgr", "tex.dds"),
		[]byte("DDS falso"))

	svc := &Service{}
	off, err := svc.PreviewBulkImportWithOptions("part1", BulkModeTextImage, "", dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport sem edits: %v", err)
	}
	if off.Images != 0 {
		t.Fatalf("edits/images entrou sem opt-in: %+v", off)
	}
	on, err := svc.PreviewBulkImportWithOptions("part1", BulkModeTextImage, "",
		dto.TextImportOptions{WriteMods: true, IncludeEdits: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport com edits: %v", err)
	}
	if on.Images != 1 {
		t.Fatalf("edits/images não detectada com opt-in: %+v", on)
	}
}

// TestBulkNoTextFormatsDoesNotRequireSelection: sem nenhum artefato de texto,
// o formato vazio não bloqueia (não há ambiguidade a resolver).
func TestBulkNoTextFormatsDoesNotRequireSelection(t *testing.T) {
	setupBulkRoot(t)
	res, err := (&Service{}).ImportBulk("part1", BulkModeTextImage, "",
		dto.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportBulk sem texto: %v", err)
	}
	if res.Applied != 0 {
		t.Fatalf("resultado = %+v, esperado nada aplicado", res)
	}
}

// TestEnsureTranslatedDirsCreatesOnlyOnClick: a criação de
// translated/text/<part> e translated/images/<part> só acontece no clique de
// import (EnsureTranslatedDirs), e só para a part ativa.
func TestEnsureTranslatedDirsCreatesOnlyOnClick(t *testing.T) {
	setupBulkRoot(t)
	textDir := TranslatedTextRoot("part1")
	imageDir := TranslatedImagesRoot("part1")
	if _, err := os.Stat(textDir); !os.IsNotExist(err) {
		t.Fatalf("translated/text/part1 já existia: %v", err)
	}
	if _, err := os.Stat(imageDir); !os.IsNotExist(err) {
		t.Fatalf("translated/images/part1 já existia: %v", err)
	}

	if err := (&Service{}).EnsureTranslatedDirs("part1"); err != nil {
		t.Fatalf("EnsureTranslatedDirs: %v", err)
	}
	// Segunda chamada reaproveita as pastas existentes.
	if err := (&Service{}).EnsureTranslatedDirs("part1"); err != nil {
		t.Fatalf("EnsureTranslatedDirs (idempotente): %v", err)
	}
	if st, err := os.Stat(textDir); err != nil || !st.IsDir() {
		t.Fatalf("translated/text/part1 não criado: %v", err)
	}
	if st, err := os.Stat(imageDir); err != nil || !st.IsDir() {
		t.Fatalf("translated/images/part1 não criado: %v", err)
	}
	if _, err := os.Stat(TranslatedTextRoot("part2")); !os.IsNotExist(err) {
		t.Fatalf("EnsureTranslatedDirs criou a part2: %v", err)
	}
}

// TestBulkPreviewDoesNotCreateTranslatedDirs: o preview (chamado fora do
// clique de import) NÃO pode criar as pastas de tradução.
func TestBulkPreviewDoesNotCreateTranslatedDirs(t *testing.T) {
	setupBulkRoot(t)
	if _, err := (&Service{}).PreviewBulkImportWithOptions("part1", BulkModeTextImage, "",
		dto.TextImportOptions{WriteMods: true}); err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if _, err := os.Stat(TranslatedTextRoot("part1")); !os.IsNotExist(err) {
		t.Fatalf("preview criou translated/text/part1: %v", err)
	}
	if _, err := os.Stat(TranslatedImagesRoot("part1")); !os.IsNotExist(err) {
		t.Fatalf("preview criou translated/images/part1: %v", err)
	}
}
