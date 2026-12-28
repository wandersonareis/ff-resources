package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/shared/dto"
)

// setupSkipIdenticalEnv monta data/part1 com uma unidade de texto e devolve a
// raiz (data/, mods/ e config isolados). Origem data/ (game root vazio).
func setupSkipIdenticalEnv(t *testing.T, unitID string, ids, texts []string) string {
	t.Helper()
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "sem-config.json"))
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"), testZtrBlob(t, ids, texts))
	return root
}

func skipIdenticalArtifact(t *testing.T, root, unitID string, rows ...dto.TextRow) string {
	t.Helper()
	path := filepath.Join(root, "import.json")
	writeTextArtifact(t, path, textUnitCollection(unitID, "part1", rows...))
	return path
}

func hasImportWarning(warnings []string, substr string) bool {
	for _, w := range warnings {
		if strings.Contains(w, substr) {
			return true
		}
	}
	return false
}

func modsTextPath(root, unitID string) string {
	return filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr")
}

// TestImportNodeTextUntranslatedTargetDoesNotWrite cobre o .po errado
// (msgstr=msgid): 100% dos values iguais ao ZTR atual/original, aviso e nenhum
// arquivo em mods/ — com o checkbox ligado ou desligado.
func TestImportNodeTextUntranslatedTargetDoesNotWrite(t *testing.T) {
	unitID := "txtres/event/ev_aaea_010/txtres"
	root := setupSkipIdenticalEnv(t, unitID,
		[]string{"id1", "id2"}, []string{"Hello", "World"})
	art := skipIdenticalArtifact(t, root, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hello"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "World"},
	)

	for _, skip := range []bool{false, true} {
		got, err := (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{
			WriteMods: true, Variant: "u", SkipIdentical: skip,
		})
		if err != nil {
			t.Fatalf("skip=%v: ImportNode: %v", skip, err)
		}
		if got.ChangedTexts != 0 {
			t.Fatalf("skip=%v: ChangedTexts = %d, esperado 0", skip, got.ChangedTexts)
		}
		if !hasImportWarning(got.Warnings, "100% dos valores") {
			t.Fatalf("skip=%v: falta aviso de 100%%: %v", skip, got.Warnings)
		}
		if len(got.Warnings) != 1 {
			t.Fatalf("skip=%v: esperava UM aviso (100%% + nada a importar juntos), veio %d: %v",
				skip, len(got.Warnings), got.Warnings)
		}
		if !strings.Contains(got.Warnings[0], "nada a importar") {
			t.Fatalf("skip=%v: aviso sem 'nada a importar': %v", skip, got.Warnings)
		}
		if _, err := os.Stat(modsTextPath(root, unitID)); !os.IsNotExist(err) {
			t.Fatalf("skip=%v: mods não deveria existir (err=%v)", skip, err)
		}
	}
}

// TestImportNodeTextUntranslatedTargetWithTranslation cobre o .po errado quando
// já existe tradução: desligado, aplica (sobrescreve); ligado, preserva os bytes.
func TestImportNodeTextUntranslatedTargetWithTranslation(t *testing.T) {
	unitID := "txtres/event/ev_aaea_010/txtres"
	root := setupSkipIdenticalEnv(t, unitID,
		[]string{"id1", "id2"}, []string{"Hello", "World"})
	art := skipIdenticalArtifact(t, root, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hello"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "World"},
	)
	mods := modsTextPath(root, unitID)
	translated := testZtrBlob(t, []string{"id1", "id2"}, []string{"Ola", "Mundo"})
	servicetest.WriteFile(t, mods, translated)

	got, err := (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{
		WriteMods: true, Variant: "u", SkipIdentical: false,
	})
	if err != nil {
		t.Fatalf("skip=false: ImportNode: %v", err)
	}
	if got.ChangedTexts != 2 {
		t.Fatalf("skip=false: ChangedTexts = %d, esperado 2", got.ChangedTexts)
	}
	if !hasImportWarning(got.Warnings, "100% dos valores são iguais ao original") {
		t.Fatalf("skip=false: falta aviso de original: %v", got.Warnings)
	}
	if texts := decodeUnitText(t, mustRead(t, mods)); texts[0] != "Hello" {
		t.Fatalf("skip=false: mods = %v, esperado original Hello", texts)
	}

	// Restaura a tradução e repete com o skip ligado: precisa preservar.
	servicetest.WriteFile(t, mods, translated)
	got, err = (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{
		WriteMods: true, Variant: "u", SkipIdentical: true,
	})
	if err != nil {
		t.Fatalf("skip=true: ImportNode: %v", err)
	}
	if got.ChangedTexts != 0 {
		t.Fatalf("skip=true: ChangedTexts = %d, esperado 0", got.ChangedTexts)
	}
	if texts := decodeUnitText(t, mustRead(t, mods)); texts[0] != "Ola" || texts[1] != "Mundo" {
		t.Fatalf("skip=true: mods = %v, esperado [Ola Mundo]", texts)
	}
}

// TestImportNodeTextCorrectPoApplies cobre o .po correto: values diferentes do
// atual e do original são aplicados e o ZTR em mods/ decodifica a tradução.
func TestImportNodeTextCorrectPoApplies(t *testing.T) {
	unitID := "txtres/event/ev_aaea_010/txtres"
	root := setupSkipIdenticalEnv(t, unitID,
		[]string{"id1", "id2"}, []string{"Hello", "World"})
	art := skipIdenticalArtifact(t, root, unitID,
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"},
	)

	for _, skip := range []bool{false, true} {
		got, err := (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{
			WriteMods: true, Variant: "u", SkipIdentical: skip,
		})
		if err != nil {
			t.Fatalf("skip=%v: ImportNode: %v", skip, err)
		}
		if got.ChangedTexts != 2 {
			t.Fatalf("skip=%v: ChangedTexts = %d, esperado 2", skip, got.ChangedTexts)
		}
		if hasImportWarning(got.Warnings, "100% dos valores") {
			t.Fatalf("skip=%v: aviso de 100%% inesperado: %v", skip, got.Warnings)
		}
		texts := decodeUnitText(t, mustRead(t, modsTextPath(root, unitID)))
		if texts[0] != "Ola" || texts[1] != "Mundo" {
			t.Fatalf("skip=%v: mods = %v, esperado [Ola Mundo]", skip, texts)
		}
		// Limpa para o próximo skip escrever de novo.
		_ = os.Remove(modsTextPath(root, unitID))
	}
}

// TestImportNodeTextSkipIdenticalOnlySkipsIdenticalRows: com skip ligado,
// linhas iguais ao atual/original preservam o texto; só as diferentes aplicam.
func TestImportNodeTextSkipIdenticalOnlySkipsIdenticalRows(t *testing.T) {
	unitID := "txtres/event/ev_aaea_010/txtres"
	root := setupSkipIdenticalEnv(t, unitID,
		[]string{"id1", "id2"}, []string{"Hello", "World"})
	mods := modsTextPath(root, unitID)
	servicetest.WriteFile(t, mods, testZtrBlob(t, []string{"id1", "id2"}, []string{"Ola", "Mundo"}))
	art := skipIdenticalArtifact(t, root, unitID,
		// id1 volta ao original (não deve sobrescrever Ola com skip ligado).
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hello"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo 2"},
	)

	got, err := (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{
		WriteMods: true, Variant: "u", SkipIdentical: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ChangedTexts != 1 {
		t.Fatalf("ChangedTexts = %d, esperado 1", got.ChangedTexts)
	}
	texts := decodeUnitText(t, mustRead(t, mods))
	if texts[0] != "Ola" || texts[1] != "Mundo 2" {
		t.Fatalf("mods = %v, esperado [Ola \"Mundo 2\"]", texts)
	}
}

// TestPreviewImportNodeBinaryIgnoresSkipIdentical garante que o binário pronto
// continua validando só chaves (o checkbox de value não entra no caminho).
func TestPreviewImportNodeBinaryIgnoresSkipIdentical(t *testing.T) {
	unitID := "txtres/event/ev_aaea_010/txtres"
	root := setupSkipIdenticalEnv(t, unitID,
		[]string{"id1", "id2"}, []string{"Hello", "World"})
	bin := filepath.Join(root, "ready.ztr")
	servicetest.WriteFile(t, bin, testZtrBlob(t, []string{"id1", "id2"}, []string{"Ola", "Mundo"}))

	got, err := (&TextService{}).PreviewImportNode("part1", unitID, bin, common.TextImportOptions{
		WriteMods: true, Variant: "u", SkipIdentical: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Binary || !got.Compatible {
		t.Fatalf("summary = %+v, esperado binário compatível", got)
	}
	if hasImportWarning(got.Warnings, "idênticos") {
		t.Fatalf("binário não deveria passar pela checagem de value: %v", got.Warnings)
	}
}

// TestPreviewImportTranslatedMergesIdenticalWarnings garante que um _all com
// VÁRIAS unidades 100% idênticas gera UM aviso do artefato, não um par
// "100% idêntico"/"nada a importar" por unidade.
func TestPreviewImportTranslatedMergesIdenticalWarnings(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "sem-config.json"))

	unit1 := "txtres/resident/book/txtres"
	unit2 := "txtres/resident/book/txtres2"
	for _, unitID := range []string{unit1, unit2} {
		servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
			testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	}
	c := textUnitCollection(unit1, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hello"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "World"},
	)
	maps.Copy(c, textUnitCollection(unit2, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Hello"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "World"},
	))
	writeTextArtifact(t, filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "resident.json"), c)

	preview, err := (&TextService{}).PreviewImportTranslated("part1", []string{"resident"})
	if err != nil {
		t.Fatal(err)
	}
	if preview.ChangedTexts != 0 {
		t.Fatalf("ChangedTexts = %d, esperado 0", preview.ChangedTexts)
	}
	identicalWarnings := 0
	for _, w := range preview.Warnings {
		if strings.Contains(w, "100% dos valores") {
			identicalWarnings++
			if !strings.HasPrefix(w, "artefato: ") {
				t.Fatalf("aviso 100%% deveria ser do artefato: %q", w)
			}
			if !strings.Contains(w, "nada a importar") {
				t.Fatalf("aviso 100%% sem 'nada a importar': %q", w)
			}
		}
		if strings.Contains(w, unit1+": nada a importar") || strings.Contains(w, unit2+": nada a importar") {
			t.Fatalf("aviso por unidade não deveria existir quando o _all é 100%%: %q", w)
		}
	}
	if identicalWarnings != 2 {
		t.Fatalf("esperava 2 avisos 100%% do artefato (um por áudio), veio %d: %v", identicalWarnings, preview.Warnings)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}
