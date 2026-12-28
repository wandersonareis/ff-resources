package text

import (
	"encoding/binary"
	"errors"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	"maps"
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

func writeImageFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("dds"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testImageWPD(t *testing.T, section []byte) []byte {
	t.Helper()
	raw, err := wpd.WriteFromParts([]wpd.Part{{Name: "tex", Extension: "txb", Data: section}})
	if err != nil {
		t.Fatalf("wpd.WriteFromParts: %v", err)
	}
	return raw
}

// testGTEXSection builds a section with a SEDB header + GTEX + one/three mip
// table entries. It is enough for SectionGTEX/ParseMipInfoTable.
func testGTEXSection(format imgbcore.GTEXFormat, width, height uint16, mips uint8, mipSize uint32) []byte {
	section := make([]byte, 48+20+int(mips)*8)
	binary.LittleEndian.PutUint32(section[0:4], imgbcore.SectionMagic)
	binary.LittleEndian.PutUint32(section[4:8], imgbcore.SectionTypeTxb)
	binary.BigEndian.PutUint32(section[8:12], 1)
	binary.BigEndian.PutUint32(section[16:20], uint32(len(section)))
	copy(section[48:52], "GTEX")
	h := 52
	section[h+0] = 1 // version
	section[h+1] = 0
	section[h+2] = byte(format)
	section[h+3] = mips
	section[h+4] = 0
	section[h+5] = byte(imgbcore.GTEXTypeClassic)
	binary.BigEndian.PutUint16(section[h+6:h+8], width)
	binary.BigEndian.PutUint16(section[h+8:h+10], height)
	binary.BigEndian.PutUint16(section[h+10:h+12], 1)
	binary.BigEndian.PutUint32(section[h+12:h+16], 20)
	table := 68
	for i := 0; i < int(mips); i++ {
		binary.BigEndian.PutUint32(section[table+i*8:table+i*8+4], uint32(i)*mipSize)
		binary.BigEndian.PutUint32(section[table+i*8+4:table+i*8+8], mipSize)
	}
	return section
}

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
// TestBulkPreviewImageNotFoundIsError: DDS exportado sem container no filelist
// nem em data é erro — não há alvo para validar/importar.
func TestBulkPreviewImageNotFoundIsError(t *testing.T) {
	setupBulkRoot(t)
	rel := "gui/resident/missing.win32.xgr/461728_256_1.dds"
	servicetest.WriteFile(t, filepath.Join(core.TranslatedImagesRoot(config.LoadEnv(), "part1"), filepath.FromSlash(rel)),
		[]byte("DDS invalido de proposito: o container nem existe em data"))

	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Images != 2 || got.SelectedImages != 0 {
		t.Fatalf("imagens = %+v, esperado 2 encontradas / 0 aplicável", got)
	}
	if len(got.Errors) == 0 {
		t.Fatalf("esperado erro de container não encontrado")
	}
}

// TestBulkPreviewTextIncompatibleIsError: chaves de outra unidade viram erro
// na prévia e o texto não é selecionado.
func TestBulkPreviewTextIncompatibleIsError(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"real1"}, []string{"A"}))
	art := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "ac.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "resident1", Source: "X", Target: "Y"}))

	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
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
	mods := filepath.Join(root, "mods", "steam", "part1")
	servicetest.WriteFile(t, filepath.Join(mods, "txt", "book_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	servicetest.WriteFile(t, filepath.Join(mods, "gui", "system.win32.imgb"), []byte("IMGB"))
	servicetest.WriteFile(t, filepath.Join(mods, "notes.txt"), []byte("ignorado"))

	ztrWpd, err := wpd.WriteFromParts([]wpd.Part{
		{Name: "book", Extension: "ztr", Data: testZtrBlob(t, []string{"id1"}, []string{"Hello"})},
	})
	if err != nil {
		t.Fatalf("wpd.WriteFromParts: %v", err)
	}
	servicetest.WriteFile(t, filepath.Join(mods, "txt", "book.win32.bin"), ztrWpd)

	imgWpd, err := wpd.WriteFromParts([]wpd.Part{
		{Name: "tex", Extension: "imgb", Data: []byte("IMGB")},
	})
	if err != nil {
		t.Fatalf("wpd.WriteFromParts: %v", err)
	}
	servicetest.WriteFile(t, filepath.Join(mods, "img", "tex.win32.bin"), imgWpd)

	files, err := scanBulkBinaries(config.LoadEnv(), "part1")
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

// TestBulkTextFromEdits: com IncludeExports, o bulk também valida o texto
// exportado/avulso em mods/edits. Sem o opt-in, edits fica de fora.
func TestBulkTextFromEdits(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"A"}))
	editsRoot, err := config.LoadEnv().DataRoot("mods")
	if err != nil {
		t.Fatal(err)
	}
	art := filepath.Join(editsRoot, "edits", "ac.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "B"}))

	// Sem opt-in: edits não entra (a fonte padrão é só translated/).
	off, err := (&TextService{}).PreviewBulkImportWithOptions("part1", BulkModeTextImage, "json",
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport (sem edits): %v", err)
	}
	if off.Texts != 0 || off.SelectedTexts != 0 {
		t.Fatalf("edits entrou sem opt-in: %+v", off)
	}

	got, err := (&TextService{}).PreviewBulkImportWithOptions("part1", BulkModeTextImage, "json",
		common.TextImportOptions{WriteMods: true, IncludeExports: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedTexts != 2 || len(got.Errors) != 0 {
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
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", filepath.FromSlash(tableRel)), table)
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", filepath.FromSlash(payloadRel)), make([]byte, 48))

	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", filepath.FromSlash(payloadRel)), make([]byte, 48))
	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeBinary, "")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 2 || len(got.Errors) != 0 {
		t.Fatalf("payload compatível deveria ser selecionado: %+v", got)
	}

	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", filepath.FromSlash(payloadRel)), make([]byte, 16))
	got, err = (&TextService{}).PreviewBulkImport("part1", BulkModeBinary, "")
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
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"real1"}, []string{"A"}))
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"other"}, []string{"B"}))

	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeBinary, "json")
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
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"A", "B"}))
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"id1", "extra"}, []string{"A", "C"}))

	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeBinary, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 2 || len(got.Errors) != 0 || len(got.Warnings) == 0 {
		t.Fatalf("esperado warning e 2 selecionados: %+v", got)
	}
}

// TestBulkPreviewBinaryTextNoBaselineIsError: sem filelist nem data não há
// alvo para validar/importar.
func TestBulkPreviewBinaryTextNoBaselineIsError(t *testing.T) {
	root := setupBulkRoot(t)
	rel := "txtres/zone/ac/txtres_us.ztr"
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", filepath.FromSlash(rel)),
		testZtrBlob(t, []string{"id1"}, []string{"A"}))

	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeBinary, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 0 || len(got.Errors) == 0 {
		t.Fatalf("esperado erro e 0 selecionado: %+v", got)
	}
}

// TestBulkInvalidBinaryDoesNotSuppressText: binário inválido não pode vencer a
// precedência contra um texto válido do mesmo alvo.
func TestBulkInvalidBinaryDoesNotSuppressText(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"real1"}, []string{"A"}))
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"other"}, []string{"B"}))
	art := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "ac.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "real1", Source: "A", Target: "B"}))

	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeDefault, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.SelectedBinaries != 0 || got.SelectedTexts != 2 {
		t.Fatalf("binário inválido não pode suprimir o texto: %+v", got)
	}
}

func TestBulkImportPrecedence(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Ola"}))

	artifact := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "resident.json")
	writeTextArtifact(t, artifact, textUnitCollection(
		unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
	))

	svc := &TextService{}
	got, err := svc.PreviewBulkImport("part1", BulkModeDefault, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Binaries != 2 || got.Texts != 2 {
		t.Fatalf("contagens = %+v, esperado 2 binários / 2 textos (uma execução por áudio)", got)
	}
	if got.SelectedTexts != 0 || got.IgnoredTexts != 2 {
		t.Fatalf("precedência = %+v, esperado texto ignorado", got)
	}
	if got.SelectedBinaries != 2 {
		t.Fatalf("selected_binaries = %d, esperado 2", got.SelectedBinaries)
	}

	textOnly, err := svc.PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport(text_image): %v", err)
	}
	if textOnly.SelectedTexts != 2 || textOnly.SelectedBinaries != 0 {
		t.Fatalf("modo texto/imagem = %+v", textOnly)
	}

	binOnly, err := svc.PreviewBulkImport("part1", BulkModeBinary, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport(binary): %v", err)
	}
	if binOnly.SelectedBinaries != 2 || binOnly.SelectedTexts != 0 {
		t.Fatalf("modo binário = %+v", binOnly)
	}
}

// TestBulkPreviewNoopTextIsUnchangedNotSelected: texto idêntico ao original
// não é aplicado (o import não grava nada) e também não é "ignorado por
// precedência". Ele aparece como UnchangedTexts, fora do total a aplicar.
func TestBulkPreviewNoopTextIsUnchangedNotSelected(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"A"}))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "ac.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "A"}))

	svc := &TextService{}
	got, err := svc.PreviewBulkImport("part1", BulkModeDefault, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Texts != 2 || got.SelectedTexts != 0 || got.UnchangedTexts != 2 || got.IgnoredTexts != 0 {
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
	if textOnly.SelectedTexts != 0 || textOnly.UnchangedTexts != 2 {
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
		servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
			testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	}
	c := textUnitCollection(unitA, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"},
	)
	maps.Copy(c, textUnitCollection(unitB, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hello"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "World"},
	))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "resident.json"), c)

	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Texts != 4 || got.SelectedTexts != 2 || got.UnchangedTexts != 2 || got.ChangedTexts != 4 {
		t.Fatalf("contagens = %+v, esperado 4 textos / 2 aplicados / 2 sem mudança / 4 linhas", got)
	}
	if len(got.Artifacts) != 2 {
		t.Fatalf("artefatos = %+v, esperado 2 (_all por áudio)", got.Artifacts)
	}
	for _, art := range got.Artifacts {
		if art.Units != 2 || art.Rows != 4 || art.Changed != 2 || art.State != "partial" {
			t.Fatalf("artefato = %+v, esperado 2 unidades / 4 linhas / 2 modificadas / partial", art)
		}
	}
}

// TestBulkTextItemsPropagatesSkipIdentical garante que a opção do config
// chega ao ValidateTexts também no PREVIEW (antes só o apply a usava).
func TestBulkTextItemsPropagatesSkipIdentical(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "ac.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}))

	items, _, _, _, _, err := (&TextService{}).bulkTextItems("part1", "json",
		common.TextImportOptions{WriteMods: true, SkipIdentical: true})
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
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "book.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}))

	svc := &TextService{}
	jsonPreview, err := svc.PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport(json): %v", err)
	}
	if jsonPreview.Texts != 2 {
		t.Fatalf("textos(json) = %d, esperado 2 (uma execução por áudio)", jsonPreview.Texts)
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
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "br.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}))
	spOpts := TextArtifactOptions(config.LoadEnv())
	spOpts.TargetLang = "sp"
	spOpts.TargetLanguageName = "sp"
	writeTextArtifactWithOptions(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "sp.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hola"}), spOpts)

	got, err := (&TextService{}).PreviewBulkImport("part1", BulkModeTextImage, "json")
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if got.Texts != 2 || got.SelectedTexts != 2 {
		t.Fatalf("bulk = %+v, esperado apenas o par atual", got)
	}
	if !strings.Contains(strings.Join(got.Warnings, "\n"), "US→SP") {
		t.Fatalf("esperado aviso de par ignorado, veio %+v", got.Warnings)
	}
}

func TestBulkImportOtherLanguagePairIsNotApplied(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	spOpts := TextArtifactOptions(config.LoadEnv())
	spOpts.TargetLang = "sp"
	spOpts.TargetLanguageName = "sp"
	writeTextArtifactWithOptions(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "sp.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hola"}), spOpts)

	res, err := (&TextService{}).ImportBulk("part1", BulkModeTextImage, "json",
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	if res.TextsApplied != 0 {
		t.Fatalf("texto de outro par aplicado: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(root, "mods", "steam", "part1", unitID+"_us.ztr")); !os.IsNotExist(err) {
		t.Fatalf("mods não deveria ser gravado (err=%v)", err)
	}
}

// TestBulkImportTextApplies: modo Texto/Imagem aplica o artefato em mods/.
func TestBulkImportTextApplies(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "book.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}))

	res, err := (&TextService{}).ImportBulk("part1", BulkModeTextImage, "json",
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	if res.Applied != 2 || res.TextsApplied != 2 || res.ChangedTexts != 2 {
		t.Fatalf("resultado = %+v, esperado 2 textos/2 linhas aplicadas", res)
	}
	blob, err := os.ReadFile(filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr"))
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
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "book.json"),
		textUnitCollection(unitID, "part1",
			dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
			dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"}))

	res, err := (&TextService{}).ImportBulk("part1", BulkModeTextImage, "json",
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	if res.Applied != 2 || res.TextsApplied != 2 || res.ChangedTexts != 4 {
		t.Fatalf("resultado = %+v, esperado 2 unidades / 4 linhas", res)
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
	if _, err := formatters.NewWriter(f, c, path, TextArtifactOptions(config.LoadEnv())).Write(); err != nil {
		t.Fatalf("gravando PO %s: %v", path, err)
	}
}

// TestBulkDetectsFormatsAndRequiresSelection: o lote detecta os formatos
// presentes na pasta da part mas NÃO escolhe nenhum. Sem seleção, texto não é
// validado e o ImportBulk exige uma escolha explícita.
func TestBulkDetectsFormatsAndRequiresSelection(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	partDir := TranslatedTextRoot(config.LoadEnv(), "part1")
	rowJSON := dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola JSON"}
	rowPO := dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola PO"}
	writeTextArtifact(t, filepath.Join(partDir, "book.json"),
		textUnitCollection(unitID, "part1", rowJSON))
	writePOArtifact(t, filepath.Join(partDir, "book.po"),
		textUnitCollection(unitID, "part1", rowPO))
	// De outra part: não pode contar nem validar no part1.
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part2"), "book.json"),
		textUnitCollection(unitID, "part2", dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola 2"}))

	formats, err := detectBulkTextFormats(config.LoadEnv(), "part1", false)
	if err != nil {
		t.Fatalf("detectBulkTextFormats: %v", err)
	}
	if len(formats) != 2 || formats[0].Format != "json" || formats[1].Format != "po" {
		t.Fatalf("formatos = %+v, esperado json+po", formats)
	}
	if formats[0].Files != 1 || formats[1].Files != 1 {
		t.Fatalf("contagem de arquivos = %+v, esperado 1 json + 1 po", formats)
	}

	svc := &TextService{}
	opts := common.TextImportOptions{WriteMods: true}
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
	if preview.Texts != 2 || preview.SelectedTexts != 2 {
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
			servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
				testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
			partDir := TranslatedTextRoot(config.LoadEnv(), "part1")
			writeTextArtifact(t, filepath.Join(partDir, "book.json"),
				textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola JSON"}))
			writePOArtifact(t, filepath.Join(partDir, "book.po"),
				textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola PO"}))

			res, err := (&TextService{}).ImportBulk("part1", BulkModeTextImage, tc.format,
				common.TextImportOptions{WriteMods: true})
			if err != nil {
				t.Fatalf("ImportBulk(%s): %v", tc.format, err)
			}
			if res.TextsApplied != 2 {
				t.Fatalf("ImportBulk(%s) = %+v, esperado 2 textos", tc.format, res)
			}
			for _, w := range res.Warnings {
				if strings.Contains(w, "divergentes entre artefatos") {
					t.Fatalf("conflito entre formatos não escolhidos: %v", w)
				}
			}
			blob, err := os.ReadFile(filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr"))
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
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"A"}))
	partDir := TranslatedTextRoot(config.LoadEnv(), "part1")
	writeTextArtifact(t, filepath.Join(partDir, "ac.json"),
		textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "B"}))
	// Subpasta: ignorada.
	writeTextArtifact(t, filepath.Join(partDir, "sub", "ac.json"),
		textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "C"}))
	// Flat na raiz base: ignorado.
	writeTextArtifact(t, filepath.Join(core.TranslatedTextBaseRoot(config.LoadEnv()), "ac_flat.json"),
		textUnitCollection(unitID, "part1", dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "D"}))
	// Outra part: ignorada.
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part2"), "ac.json"),
		textUnitCollection(unitID, "part2", dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "E"}))

	preview, err := (&TextService{}).PreviewBulkImportWithOptions("part1", BulkModeTextImage, "json",
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if preview.Texts != 2 || preview.SelectedTexts != 2 {
		t.Fatalf("preview = %+v, esperado só a unidade do part1", preview)
	}
	if _, err := (&TextService{}).ImportBulk("part1", BulkModeTextImage, "json",
		common.TextImportOptions{WriteMods: true}); err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	blob, err := os.ReadFile(filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr"))
	if err != nil {
		t.Fatalf("lendo mods: %v", err)
	}
	texts := decodeUnitText(t, blob)
	if len(texts) != 1 || texts[0] != "B" {
		t.Fatalf("textos em mods = %v, esperado [B]", texts)
	}

	batch, err := (&TextService{}).PreviewImportTranslatedWithOptions("part1", []string{"zone"},
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewImportTranslated: %v", err)
	}
	if batch.EntryCount != 2 || len(batch.Files) != 2 {
		t.Fatalf("batch = %+v, esperado só ac.json do part1", batch)
	}
	for _, f := range batch.Files {
		if f != "ac.json" {
			t.Fatalf("batch = %+v, esperado só ac.json do part1", batch)
		}
	}
}

// TestBulkPreviewImageFromEditsOptIn: edits/images não entra sem opt-in.
func TestBulkPreviewImageFromEditsOptIn(t *testing.T) {
	root := setupBulkRoot(t)
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "edits", "images", "part1", "gui", "x.win32.xgr", "tex.dds"),
		[]byte("DDS falso"))

	svc := &TextService{}
	off, err := svc.PreviewBulkImportWithOptions("part1", BulkModeTextImage, "", common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport sem edits: %v", err)
	}
	if off.Images != 0 {
		t.Fatalf("edits/images entrou sem opt-in: %+v", off)
	}
	on, err := svc.PreviewBulkImportWithOptions("part1", BulkModeTextImage, "",
		common.TextImportOptions{WriteMods: true, IncludeExports: true})
	if err != nil {
		t.Fatalf("PreviewBulkImport com edits: %v", err)
	}
	if on.Images != 2 {
		t.Fatalf("edits/images não detectada com opt-in: %+v", on)
	}
}

// TestBulkNoTextFormatsDoesNotRequireSelection: sem nenhum artefato de texto,
// o formato vazio não bloqueia (não há ambiguidade a resolver).
func TestBulkNoTextFormatsDoesNotRequireSelection(t *testing.T) {
	setupBulkRoot(t)
	res, err := (&TextService{}).ImportBulk("part1", BulkModeTextImage, "",
		common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportBulk sem texto: %v", err)
	}
	if res.Applied != 0 {
		t.Fatalf("resultado = %+v, esperado nada aplicado", res)
	}
}

// TestEnsureTranslatedDirsCreatesOnlyOnClick: a criação de
// translated/text/<part>_<sigla> e translated/images/<part>_<sigla> só acontece
// no clique de import (EnsureTranslatedDirs), só para a part ativa e só numa
// variante real: o neutro é somente leitura de legado.
func TestEnsureTranslatedDirsCreatesOnlyOnClick(t *testing.T) {
	setupBulkRoot(t)
	textDir := core.TranslatedTextRootVariant(config.LoadEnv(), "part1", "u")
	imageDir := core.TranslatedImagesRootVariant(config.LoadEnv(), "part1", "u")
	if _, err := os.Stat(textDir); !os.IsNotExist(err) {
		t.Fatalf("translated/text/part1_u já existia: %v", err)
	}
	if _, err := os.Stat(imageDir); !os.IsNotExist(err) {
		t.Fatalf("translated/images/part1_u já existia: %v", err)
	}

	if err := (&TextService{}).EnsureTranslatedDirs("part1", "u"); err != nil {
		t.Fatalf("EnsureTranslatedDirs: %v", err)
	}
	// Segunda chamada reaproveita as pastas existentes.
	if err := (&TextService{}).EnsureTranslatedDirs("part1", "u"); err != nil {
		t.Fatalf("EnsureTranslatedDirs (idempotente): %v", err)
	}
	if st, err := os.Stat(textDir); err != nil || !st.IsDir() {
		t.Fatalf("translated/text/part1_u não criado: %v", err)
	}
	if st, err := os.Stat(imageDir); err != nil || !st.IsDir() {
		t.Fatalf("translated/images/part1_u não criado: %v", err)
	}
	if _, err := os.Stat(core.TranslatedTextRootVariant(config.LoadEnv(), "part2", "u")); !os.IsNotExist(err) {
		t.Fatalf("EnsureTranslatedDirs criou a part2: %v", err)
	}
	// O neutro é somente leitura de legado: nem cria pasta, nem aceita gravar.
	if err := (&TextService{}).EnsureTranslatedDirs("part1", ""); !errors.Is(err, core.ErrNeutralReadOnly) {
		t.Fatalf("EnsureTranslatedDirs neutro = %v, esperado ErrNeutralReadOnly", err)
	}
	if _, err := os.Stat(TranslatedTextRoot(config.LoadEnv(), "part1")); !os.IsNotExist(err) {
		t.Fatalf("EnsureTranslatedDirs criou a raiz neutra: %v", err)
	}
}

// TestBulkPreviewDoesNotCreateTranslatedDirs: o preview (chamado fora do
// clique de import) NÃO pode criar as pastas de tradução.
func TestBulkPreviewDoesNotCreateTranslatedDirs(t *testing.T) {
	setupBulkRoot(t)
	if _, err := (&TextService{}).PreviewBulkImportWithOptions("part1", BulkModeTextImage, "",
		common.TextImportOptions{WriteMods: true}); err != nil {
		t.Fatalf("PreviewBulkImport: %v", err)
	}
	if _, err := os.Stat(TranslatedTextRoot(config.LoadEnv(), "part1")); !os.IsNotExist(err) {
		t.Fatalf("preview criou translated/text/part1: %v", err)
	}
	if _, err := os.Stat(core.TranslatedImagesRoot(config.LoadEnv(), "part1")); !os.IsNotExist(err) {
		t.Fatalf("preview criou translated/images/part1: %v", err)
	}
}

func TestBulkImageItemsUsesVariantRoots(t *testing.T) {
	mods := servicetest.TempDir(t)
	data := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)

	sub := common.DataSubdir(config.LoadEnv().Platform())
	writeImageFile(t, filepath.Join(mods, sub, "translated", "images", "part1", "gui", "neutral.dds"))
	writeImageFile(t, filepath.Join(mods, sub, "translated", "images", "part1_u", "gui", "english.dds"))
	writeImageFile(t, filepath.Join(mods, sub, "edits", "images", "part1_u", "gui", "english-edit.dds"))

	items, err := (&TextService{}).bulkImageItems("part1", "u", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !strings.Contains(items[0].Root, "part1_u") {
		t.Fatalf("fonte u = %+v", items)
	}
	items, err = (&TextService{}).bulkImageItems("part1", "u", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("fonte u + edits = %+v", items)
	}
	items, err = (&TextService{}).bulkImageItems("part1", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !strings.Contains(items[0].Root, filepath.Join("images", "part1")) {
		t.Fatalf("fonte neutra = %+v", items)
	}
}
