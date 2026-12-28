package service

import (
	formatters "ffresources/internal/shared/artifact"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/families/white/service/text"
	"ffresources/internal/shared/dto"
	"ffresources/testdata/ffx/tempdir"
)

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

func setupBulkRoot(t *testing.T) string {
	t.Helper()
	root := tempdir.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "sem-config.json"))
	return root
}

func writeTextArtifact(t *testing.T, path string, c dto.Collection) {
	t.Helper()
	writeTextArtifactWithOptions(t, path, c, text.TextArtifactOptions(config.LoadEnv()))
}

func textUnitCollection(unitID, part string, rows ...dto.TextRow) dto.Collection {
	return dto.Collection{
		unitID: {
			Metadata: dto.Metadata{Key: part + "/" + unitID, ID: unitID},
			Rows:     rows,
		},
	}
}

func writeDataZtr(t *testing.T, root, unitID string, keys, texts []string) {
	t.Helper()
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"), testZtrBlob(t, keys, texts))
}

func writeValidationArtifact(t *testing.T, unitID string, rows ...dto.TextRow) string {
	t.Helper()
	path := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "art.json")
	writeTextArtifact(t, path, textUnitCollection(unitID, "part1", rows...))
	return path
}

// TestValidateTextDataOnly: o baseline é data/steam/partN; existir só em mods NÃO
// vale como encontrado.
func TestValidateTextDataOnly(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	// Só em mods/ — o baseline do bulk é data/.
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if v.Found || v.Compatible {
		t.Fatalf("esperado não encontrado em data, veio %+v", v)
	}
	if len(v.Warnings) == 0 || !strings.Contains(v.Warnings[0], "data/steam/part1") {
		t.Fatalf("esperado aviso de data, veio %+v", v.Warnings)
	}
}

// TestValidateTextIncompatibleUnit: chaves de outra unidade = incompatível.
func TestValidateTextIncompatibleUnit(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/zone/ac/txtres"
	writeDataZtr(t, root, unitID, []string{"real1", "real2"}, []string{"A", "B"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "resident1", Source: "X", Target: "Y"},
		dto.TextRow{Index: 1, Name: "resident2", Source: "Z", Target: "W"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if !v.Found || v.Compatible {
		t.Fatalf("esperado encontrado e incompatível, veio %+v", v)
	}
	if v.KeysPresent != 0 || len(v.Errors) == 0 {
		t.Fatalf("esperado 0 presentes + erro, veio %+v", v)
	}
}

// TestValidateTextPartial: 1+ chave casa = compatível com aviso.
func TestValidateTextPartial(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/partial/txtres"
	writeDataZtr(t, root, unitID, []string{"id1", "id2"}, []string{"A", "B"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "A", Target: "Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if !v.Compatible || v.KeysPresent != 1 || v.KeysMissing != 1 {
		t.Fatalf("esperado compatível/parcial, veio %+v", v)
	}
	if len(v.Warnings) == 0 {
		t.Fatalf("esperado aviso de parcial, veio %+v", v)
	}
}

// TestValidateTextRepeatedKeys: chave repetida é repetição real (conta por
// ocorrência, não vira "extra").
func TestValidateTextRepeatedKeys(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/repeat/txtres"
	writeDataZtr(t, root, unitID, []string{"a", "a", "b"}, []string{"A1", "A2", "B"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "a", Source: "A1", Target: "T1"},
		dto.TextRow{Index: 1, Name: "a", Source: "A2", Target: "T2"},
		dto.TextRow{Index: 2, Name: "b", Source: "B", Target: "T3"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if !v.Compatible || v.KeysPresent != 3 || v.KeysExtra != 0 || v.KeysMissing != 0 {
		t.Fatalf("chave repetida deveria casar por ocorrência, veio %+v", v)
	}
}

// TestValidateTextEmptyOriginalMissingIsSilent: chave ausente no artefato
// cujo original já é vazio não gera aviso — omitir é o esperado e não há
// tradução a importar. O total continua em KeysMissing, com o recorte em
// KeysMissingEmpty.
func TestValidateTextEmptyOriginalMissingIsSilent(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/system/txtres"
	writeDataZtr(t, root, unitID, []string{"empty1", "empty2", "real1"}, []string{"", "", "A"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "real1", Source: "A", Target: "Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if !v.Compatible || v.Changed != 1 {
		t.Fatalf("esperado compatível com 1 mudança, veio %+v", v)
	}
	if v.KeysMissing != 2 || v.KeysMissingText != 0 || v.KeysMissingEmpty != 2 {
		t.Fatalf("chaves ausentes = %d/%d/%d, esperado 2/0/2", v.KeysMissing, v.KeysMissingText, v.KeysMissingEmpty)
	}
	if strings.Contains(strings.Join(v.Warnings, "\n"), "não estão no artefato") {
		t.Fatalf("chave vazia no original não pode avisar, veio %+v", v.Warnings)
	}
}

// TestValidateTextEmptyOriginalWithArtifactContentIsApplied: a chave pode ser
// vazia no original us e trazer texto no artefato (tradução vinda de outro
// idioma). Isso NÃO é ruído: precisa continuar contando como mudança.
func TestValidateTextEmptyOriginalWithArtifactContentIsApplied(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/system/txtres"
	writeDataZtr(t, root, unitID, []string{"empty1", "real1"}, []string{"", "A"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "empty1", Source: "", Target: "Texto vindo do JP"},
		dto.TextRow{Index: 1, Name: "real1", Source: "A", Target: "Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if !v.Compatible || v.Changed != 2 {
		t.Fatalf("esperado compatível com 2 mudanças, veio %+v", v)
	}
	if v.KeysMissing != 0 || v.KeysMissingEmpty != 0 {
		t.Fatalf("não deveria haver chave ausente, veio %+v", v)
	}
}

// TestValidateTextMissingWithTextListsKeys: a lacuna real continua avisando e
// agora lista a chave e o texto do original — sem precisar abrir o binário.
func TestValidateTextMissingWithTextListsKeys(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeDataZtr(t, root, unitID,
		[]string{"real1", "real2", "empty1"}, []string{"Hello", "Goodbye", ""})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "real1", Source: "Hello", Target: "Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if v.KeysMissing != 2 || v.KeysMissingText != 1 || v.KeysMissingEmpty != 1 {
		t.Fatalf("chaves ausentes = %d/%d/%d, esperado 2/1/1", v.KeysMissing, v.KeysMissingText, v.KeysMissingEmpty)
	}
	warnings := strings.Join(v.Warnings, "\n")
	if !strings.Contains(warnings, "1 chave(s)") || !strings.Contains(warnings, "real2") ||
		!strings.Contains(warnings, "Goodbye") || strings.Contains(warnings, "empty1") {
		t.Fatalf("aviso deveria listar só a chave com texto, veio %+v", v.Warnings)
	}
}

// TestValidateTextMandatoryClosureIsError: fechamento obrigatório (cor sem
// reset, itálico sem par, tag sem "}") vira ERRO no preview, com chave e
// valor no formato do .strings, para todos os formatos de artefato.
func TestValidateTextMandatoryClosureIsError(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeDataZtr(t, root, unitID, []string{"id1"}, []string{"Hello"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello",
			Target: "{CLR:F9:41:IceBlue}Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if len(v.Errors) == 0 {
		t.Fatalf("fechamento obrigatório deveria virar erro, veio %+v", v)
	}
	if len(v.Warnings) != 0 {
		t.Fatalf("não deveria sobrar aviso de tag, veio %+v", v.Warnings)
	}
	joined := strings.Join(v.Errors, "\n")
	if !strings.Contains(joined, "cor sem reset") ||
		!strings.Contains(joined, `id1 = "{CLR:F9:41:IceBlue}Ola"`) {
		t.Fatalf("erro deveria trazer chave e valor, veio %+v", v.Errors)
	}
}

// TestValidateTextUnknownTagStaysWarning: problema que não é fechamento
// obrigatório continua como aviso; só os fechamentos viram erro.
func TestValidateTextUnknownTagStaysWarning(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	writeDataZtr(t, root, unitID, []string{"id1"}, []string{"Hello"})
	art := writeValidationArtifact(t, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "{FOO}Ola"})

	v, err := (&Service{}).ValidateText("part1", dto.ValidationSourceData, dto.TextValidateItem{
		UnitID: unitID, Path: art,
	})
	if err != nil {
		t.Fatalf("ValidateText: %v", err)
	}
	if len(v.Errors) != 0 {
		t.Fatalf("tag desconhecida não bloqueia como erro, veio %+v", v.Errors)
	}
	joined := strings.Join(v.Warnings, "\n")
	if !strings.Contains(joined, "tag inválida") || !strings.Contains(joined, "id1 = \"{FOO}Ola\"") {
		t.Fatalf("aviso deveria trazer chave e valor, veio %+v", v.Warnings)
	}
}

// TestValidateImageDataMissing: container fora de data = aviso de não
// encontrado (nunca erro).
func TestValidateImageDataMissing(t *testing.T) {
	setupBulkRoot(t)
	v, err := (&Service{}).ValidateImage("part1", dto.ValidationSourceData, dto.ImageValidateItem{
		Path: "gui/resident/missing.win32.xgr/461728_256_1.dds",
	})
	if err != nil {
		t.Fatalf("ValidateImage: %v", err)
	}
	if v.Found || v.Compatible {
		t.Fatalf("esperado não encontrado, veio %+v", v)
	}
	if len(v.Warnings) == 0 || !strings.Contains(v.Warnings[0], "container não encontrado") {
		t.Fatalf("esperado aviso de container, veio %+v", v.Warnings)
	}
}

// TestValidateImageSoloFile: sem a pasta do container não há rastro.
func TestValidateImageSoloFile(t *testing.T) {
	setupBulkRoot(t)
	v, err := (&Service{}).ValidateImage("part1", dto.ValidationSourceData, dto.ImageValidateItem{
		Path: "solta.dds",
	})
	if err != nil {
		t.Fatalf("ValidateImage: %v", err)
	}
	if v.Found {
		t.Fatalf("arquivo solto não deveria ser encontrado: %+v", v)
	}
	if len(v.Warnings) == 0 || !strings.Contains(v.Warnings[0], "arquivo solto") {
		t.Fatalf("esperado aviso de arquivo solto, veio %+v", v.Warnings)
	}
}
