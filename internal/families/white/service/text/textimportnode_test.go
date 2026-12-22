package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/shared/dto"
)

func TestImportNodeTextKeys(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	art := filepath.Join(root, "in.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"},
	))
	svc := &TextService{}
	got, err := svc.PreviewImportNode("part1", unitID, art, common.TextImportOptions{WriteMods: true, Variant: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if got.FormatVersion != 4 {
		t.Fatalf("format_version=%d, queria 4 (artefato v4/gtk1)", got.FormatVersion)
	}
	if !got.Compatible || got.KeysPresent != 2 || got.KeysMissing != 0 {
		t.Fatalf("summary = %+v", got)
	}
}

func TestImportNodeBinaryNoKeysIsIncompatible(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"real1"}, []string{"Hello"}))
	imp := filepath.Join(root, "other.ztr")
	servicetest.WriteFile(t, imp, testZtrBlob(t, []string{"other"}, []string{"World"}))
	got, err := (&TextService{}).PreviewImportNode("part1", unitID, imp, common.TextImportOptions{WriteMods: true, Variant: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Compatible || got.KeysPresent != 0 || len(got.Errors) == 0 {
		t.Fatalf("summary = %+v", got)
	}
}

func TestImportNodeBinarySizeWarning(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	keys := []string{"id1", "id2", "id3", "id4", "id5", "id6", "id7", "id8", "id9", "id10"}
	texts := []string{"Hello", "World", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"}
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, keys, texts))
	small := filepath.Join(root, "tiny.ztr")
	servicetest.WriteFile(t, small, testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	got, err := (&TextService{}).PreviewImportNode("part1", unitID, small, common.TextImportOptions{Variant: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Binary || !got.SizeWarning || !got.Compatible || got.KeysPresent != 1 {
		t.Fatalf("summary = %+v", got)
	}
	// Binário pronto não tem gramática de artefato: sem versão, a UI não
	// mostra o aviso de identidade (nem "legado").
	if got.FormatVersion != 0 {
		t.Fatalf("format_version=%d, queria 0 no binário", got.FormatVersion)
	}
}

// TestImportNodeTextWritesModsCreatesDirs fecha o "Comprimir" do import por
// nó: o binário reconstruído vai para mods/steam/partN/<caminho interno> e as pastas
// intermediárias são criadas.
func TestImportNodeTextWritesModsCreatesDirs(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	art := filepath.Join(root, "in.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"},
	))

	got, err := (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{WriteMods: true, Variant: "u"})
	if err != nil {
		t.Fatalf("ImportNode: %v", err)
	}
	if !got.Compatible || got.ChangedTexts != 2 {
		t.Fatalf("summary = %+v", got)
	}

	mods := filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr")
	raw, err := os.ReadFile(mods)
	if err != nil {
		t.Fatalf("mods não criado em %s: %v", mods, err)
	}
	if gotTexts := decodeUnitText(t, raw); len(gotTexts) != 2 || gotTexts[0] != "Ola" || gotTexts[1] != "Mundo" {
		t.Fatalf("textos em mods = %v, esperado [Ola Mundo]", gotTexts)
	}
}

// TestImportNodeTextBlocksInvalidTag garante que uma row com tag inválida é
// bloqueada (não grava mods) e o preview carrega o motivo.
func TestImportNodeTextBlocksInvalidTag(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	art := filepath.Join(root, "in.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello",
			Target: "{CLR:F9:41:IceBlue}Ola"},
	))

	got, err := (&TextService{}).PreviewImportNode("part1", unitID, art, common.TextImportOptions{WriteMods: true, Variant: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Compatible || got.ChangedTexts != 0 {
		t.Fatalf("summary = %+v, queria compatível e 0 alterações", got)
	}
	joined := strings.Join(got.Errors, "\n")
	if !strings.Contains(joined, "tag inválida") || !strings.Contains(joined, "cor sem reset") ||
		!strings.Contains(joined, `id1 = "{CLR:F9:41:IceBlue}Ola"`) {
		t.Fatalf("errors = %v, queria motivo de tag/cor com chave e valor", got.Errors)
	}

	if _, err := (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{WriteMods: true, Variant: "u"}); err != nil {
		t.Fatal(err)
	}
	mods := filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr")
	if _, err := os.Stat(mods); !os.IsNotExist(err) {
		t.Fatalf("mods não deveria ser criado para row bloqueada: %v", err)
	}
}

// TestImportNodeTextAcceptsTextNormalAlias: {TEXT_NORMAL} fecha o itálico no
// FF13 (mesmo byte) e não bloqueia.
func TestImportNodeTextAcceptsTextNormalAlias(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	art := filepath.Join(root, "in.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello",
			Target: "{TEXT_ITALIC}Ola{TEXT_NORMAL}"},
	))

	got, err := (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{WriteMods: true, Variant: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Compatible || got.ChangedTexts != 1 {
		t.Fatalf("summary = %+v, queria 1 alteração", got)
	}
	if len(got.Skipped) != 0 {
		t.Fatalf("TEXT_NORMAL não deveria bloquear: %+v", got.Skipped)
	}
	mods := filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr")
	if _, err := os.Stat(mods); err != nil {
		t.Fatalf("mods deveria ser criado: %v", err)
	}
}

// TestImportNodeTextModsWriteFailureSurfaces garante que uma falha real de
// escrita não vira "sucesso": o alvo é um diretório, então os.WriteFile falha.
func TestImportNodeTextModsWriteFailureSurfaces(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "none.json"))
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	art := filepath.Join(root, "in.json")
	writeTextArtifact(t, art, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"},
	))

	target := filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := (&TextService{}).ImportNode("part1", unitID, art, common.TextImportOptions{WriteMods: true, Variant: "u"})
	if err == nil {
		t.Fatal("esperava erro de escrita em mods/, veio sucesso")
	}
	if !strings.Contains(err.Error(), "mods/") {
		t.Fatalf("erro = %v, esperado mencionar mods/", err)
	}
}
