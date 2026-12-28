package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/shared/dto"
	"os"
	"path/filepath"
	"testing"
)

// TestDataCollectionAggregates confere o INVENTÁRIO da coleção: as unidades
// de texto (Text=true) e os arquivos que o app não decodifica (Text=false)
// convivem na mesma lista.
func TestDataCollectionAggregates(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))

	ids := []string{"id1", "id2"}
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "txtres", "resident", "book", "txtres_us.ztr"),
		testZtrBlob(t, ids, []string{"Hello", "World"}))
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "gui", "resident", "system.win32.imgb"),
		[]byte("IMGB"))

	var svc TextService
	entries, err := svc.ListDataEntries("part1")
	if err != nil {
		t.Fatalf("ListDataEntries: %v", err)
	}
	var text, other []core.DataEntry
	for _, e := range entries {
		if e.Text {
			text = append(text, e)
		} else {
			other = append(other, e)
		}
	}
	if len(text) != 1 {
		t.Fatalf("unidades de texto: %d, quer 1 (%+v)", len(text), text)
	}
	if text[0].ID != "txtres/resident/book/txtres" {
		t.Errorf("id da unidade: %q", text[0].ID)
	}
	if text[0].Primary != "txtres/resident/book/txtres_us.ztr" {
		t.Errorf("primario: %q", text[0].Primary)
	}
	if text[0].Modded {
		t.Error("unidade sem tradução marcada como modded")
	}
	if len(other) != 1 {
		t.Fatalf("arquivos fora do escopo: %d, quer 1 (%+v)", len(other), other)
	}
	if other[0].ID != "gui/resident/system.win32.imgb" {
		t.Errorf("id fora do escopo: %q", other[0].ID)
	}
}

// TestDataCollectionCache confere o CACHE da coleção: a segunda leitura
// devolve a MESMA coleção (a varredura do disco não paga de novo) e a
// invalidação descarta a cache (a próxima leitura refaz a varredura).
func TestDataCollectionCache(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))

	ids := []string{"id1"}
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "txtres", "resident", "book", "txtres_us.ztr"),
		testZtrBlob(t, ids, []string{"Hello"}))

	env := config.LoadEnv()
	first, err := CollectionFor(env, "part1")
	if err != nil {
		t.Fatalf("CollectionFor: %v", err)
	}
	second, err := CollectionFor(env, "part1")
	if err != nil {
		t.Fatalf("CollectionFor (2a): %v", err)
	}
	if first != second {
		t.Error("a coleção não foi reaproveitada: a varredura do disco pagou de novo")
	}

	// Um arquivo novo só aparece depois da invalidação.
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "txtres", "resident", "book", "txtres_fr.ztr"),
		testZtrBlob(t, ids, []string{"Bonjour"}))
	invalidateCollection(env, "part1")

	third, err := CollectionFor(env, "part1")
	if err != nil {
		t.Fatalf("CollectionFor (após invalidar): %v", err)
	}
	if third == first {
		t.Error("a invalidação não descartou a coleção")
	}
	unit, ok := third.units["txtres/resident/book/txtres"]
	if !ok {
		t.Fatal("unidade ausente depois da invalidação")
	}
	if _, ok := unit.Files["fr"]; !ok {
		t.Error("o idioma novo não entrou na coleção")
	}
}

// TestDataCollectionKeyIncludesRoots confere que a chave da coleção carrega
// as raízes: coleções de árvores diferentes não podem se misturar.
func TestDataCollectionKeyIncludesRoots(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))

	env := config.LoadEnv()
	key := collectionKey(env, "part1")
	sub := common.DataSubdir(env.Platform())
	if want := "part1|" + filepath.Join(root, "data", sub) + "|" +
		filepath.Join(root, "data", "common", "part1") + "|" +
		filepath.Join(root, "mods", sub) + "|us"; key != want {
		t.Errorf("collectionKey: %q, quer %q", key, want)
	}
}

// TestInvalidateCollectionResetsSameEnvOnly confere o contrato por Env: a
// invalidação zera os stores do contexto (as coleções daquela sessão são
// reconstruídas), mas NÃO afeta outro Env/sessão — cada contexto tem os seus
// caches.
func TestInvalidateCollectionResetsSameEnvOnly(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))

	ids := []string{"id1"}
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "txtres", "a", "txtres_us.ztr"),
		testZtrBlob(t, ids, []string{"Hello"}))
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part2", "txtres", "b", "txtres_us.ztr"),
		testZtrBlob(t, ids, []string{"Hallo"}))

	env := config.LoadEnv()
	otherEnv := config.LoadEnv()
	first1, err := CollectionFor(env, "part1")
	if err != nil {
		t.Fatalf("CollectionFor(part1): %v", err)
	}
	first2, err := CollectionFor(env, "part2")
	if err != nil {
		t.Fatalf("CollectionFor(part2): %v", err)
	}
	otherFirst, err := CollectionFor(otherEnv, "part2")
	if err != nil {
		t.Fatalf("CollectionFor(outro Env, part2): %v", err)
	}
	invalidateCollection(env, "part1")
	second2, err := CollectionFor(env, "part2")
	if err != nil {
		t.Fatalf("CollectionFor(part2) após invalidar: %v", err)
	}
	if second2 == first2 {
		t.Error("a invalidação não descartou os stores do Env")
	}
	second1, err := CollectionFor(env, "part1")
	if err != nil {
		t.Fatalf("CollectionFor(part1) após invalidar: %v", err)
	}
	if second1 == first1 {
		t.Error("a coleção do part1 não foi descartada")
	}
	// O outro Env mantém o próprio cache intacto.
	otherSecond, err := CollectionFor(otherEnv, "part2")
	if err != nil {
		t.Fatalf("CollectionFor(outro Env, part2) após invalidar: %v", err)
	}
	if otherSecond != otherFirst {
		t.Error("a invalidação de um Env derrubou o cache de outro Env")
	}
}

// TestCollectionContentCache confere o cache do CONTEÚDO: a segunda leitura
// da mesma unidade não decodifica de novo.
func TestCollectionContentCache(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))

	ids := []string{"id1"}
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "txtres", "resident", "book", "txtres_us.ztr"),
		testZtrBlob(t, ids, []string{"Hello"}))

	env := config.LoadEnv()
	coll, err := CollectionFor(env, "part1")
	if err != nil {
		t.Fatalf("CollectionFor: %v", err)
	}
	unit, err := CollectionUnit(env, coll, "part1", "txtres/resident/book/txtres")
	if err != nil {
		t.Fatalf("CollectionUnit: %v", err)
	}
	first, err := unitContentOf(env, coll, "part1", unit)
	if err != nil {
		t.Fatalf("unitContentOf: %v", err)
	}
	second, err := unitContentOf(env, coll, "part1", unit)
	if err != nil {
		t.Fatalf("unitContentOf (2a): %v", err)
	}
	if first != second {
		t.Error("o conteúdo não foi reaproveitado do cache")
	}
	if first.Orig["id1"] != "Hello" {
		t.Errorf("pristine: %q, quer %q", first.Orig["id1"], "Hello")
	}
}

// TestListDataEntriesAfterSave confere o caminho completo: o save grava em
// mods/<part>_<sigla> e a coleção é invalidada (a próxima leitura devolve a
// tradução). A listagem neutra continua válida; a GRAVAÇÃO exige uma variante
// real, então a unidade é servida pelo filelist de áudio na hora de salvar.
func TestListDataEntriesAfterSave(t *testing.T) {
	servicetest.EnableMods(t)
	gameRoot, _ := setupInsertEnv(t)

	ids := []string{"id1"}
	blob := testZtrBlob(t, ids, []string{"Hello"})
	unitPath := filepath.Join(os.Getenv("FF_RESOURCES_DATA"), "steam", "part1", "txtres", "resident", "book", "txtres_us.ztr")
	servicetest.WriteFile(t, unitPath, blob)

	env := config.LoadEnv()
	var svc TextService
	svc.SetEnvProvider(func() *common.Env { return env })
	entries, err := svc.ListDataEntries("part1")
	if err != nil {
		t.Fatalf("ListDataEntries: %v", err)
	}
	found := false
	for _, e := range entries {
		if e.ID == "txtres/resident/book/txtres" {
			found = true
			if e.Modded {
				t.Error("unidade pristine não deveria estar modded")
			}
		}
	}
	if !found {
		t.Fatal("unidade neutra ausente da coleção")
	}

	// Para gravar, a unidade precisa vir de uma variante: a cópia neutra sai e
	// o mesmo conteúdo passa a ser servido pelo filelist de áudio.
	if err := os.Remove(unitPath); err != nil {
		t.Fatal(err)
	}
	installTextUnitInTextAsset(t, gameRoot, "part1", "txtres/resident/book/txtres_us.ztr", blob)
	invalidateCollection(env, "part1")

	c := dto.Collection{
		"txtres/resident/book/txtres": {
			Metadata: dto.Metadata{Key: "part1/txtres/resident/book/txtres", ID: "txtres/resident/book/txtres"},
			Rows: []dto.TextRow{
				{Index: 0, Name: "id1", Text: map[string]string{"us": "Ola"}, Target: "Ola"},
			},
		},
	}
	if err := svc.ApplyTextCollection("part1", c); err != nil {
		t.Fatalf("ApplyTextCollection: %v", err)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("FF_RESOURCES_MODS"), "steam", "part1_u", "txtres", "resident", "book", "txtres_us.ztr")); err != nil {
		t.Fatalf("tradução ausente em mods: %v", err)
	}
	entry, err := svc.GetTextEntry("part1", "txtres/resident/book/txtres", "", "", "")
	if err != nil {
		t.Fatalf("GetTextEntry: %v", err)
	}
	if got := entry.Rows[0].Text["us"]; got != "Ola" {
		t.Errorf("text[us]: %q, quer %q (a tradução recém-salva)", got, "Ola")
	}

	// Com a árvore neutra de volta, a coleção reconstruída marca a unidade
	// como `modded` ao ver o espelho gravado na variante.
	servicetest.WriteFile(t, unitPath, blob)
	invalidateCollection(env, "part1")
	entries, err = svc.ListDataEntries("part1")
	if err != nil {
		t.Fatalf("ListDataEntries (após salvar): %v", err)
	}
	found = false
	for _, e := range entries {
		if e.ID != "txtres/resident/book/txtres" {
			continue
		}
		found = true
		if !e.Modded {
			t.Error("unidade traduzida não marcada como modded")
		}
	}
	if !found {
		t.Fatal("unidade ausente após o save")
	}
}
