package filelist

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
)

// TestResolveFilelistTextUnitCarriesIndexVariant garante que a unidade
// resolvida pelo índice do filelist carrega a sigla de áudio do índice (u)
// e que o overlay de mods lê mods/<plataforma>/partN_u sem data/<plataforma>.
func TestResolveFilelistTextUnitCarriesIndexVariant(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "ff13.config.json")
	if err := os.WriteFile(cfgPath, []byte(
		`{"platform":"ps3","defaultLanguage":"us","targetLanguage":"br","enableMods":true,"layoutVersion":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FF_RESOURCES_CONFIG", cfgPath)

	gameRoot, modsRoot := setupInsertEnv(t)
	unitID := "txtres/resident/book/txtres"
	rel := unitID + "_us.ztr"

	pristine := testZtrBlob(t, []string{"id1"}, []string{"Pristine"})
	translated := testZtrBlob(t, []string{"id1"}, []string{"Traduzido"})

	sysDir := filepath.Join(gameRoot, "white_data", "sys")
	binPath := filepath.Join(sysDir, "white_imgu.ps3.bin")
	bin := make([]byte, 4096)
	copy(bin, pristine)
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	filelistPath := filepath.Join(sysDir, "filelistu.ps3.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t, testEntry(rel, 0, uint32(len(pristine)))), 0o644); err != nil {
		t.Fatal(err)
	}
	modsPath := filepath.Join(modsRoot, "ps3", "part1_u", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(modsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modsPath, translated, 0o644); err != nil {
		t.Fatal(err)
	}

	env := config.LoadEnv()
	InvalidateAfterFilelistWrite(env, "part1")

	unit, err := ResolveFilelistTextUnit(env, "part1", filelistPath, rel, unitID)
	if err != nil {
		t.Fatalf("ResolveFilelistTextUnit: %v", err)
	}
	if got := core.UnitVariant(unit); got != "u" {
		t.Fatalf("variante da unidade = %q, esperado \"u\"", got)
	}
	content, err := core.ReadUnitContent(env, "part1", unit)
	if err != nil {
		t.Fatalf("ReadUnitContent: %v", err)
	}
	if content.Orig["id1"] != "Pristine" || content.Cur["id1"] != "Traduzido" {
		t.Fatalf("orig=%q cur=%q, esperado Pristine/Traduzido", content.Orig["id1"], content.Cur["id1"])
	}
}
