package service

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/shared/dto"
)

func setupBulkRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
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

// TestBulkImportPrecedence: binário em mods/ vence o texto do mesmo alvo no
// modo Padrão; os outros modos isolam a fonte.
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
