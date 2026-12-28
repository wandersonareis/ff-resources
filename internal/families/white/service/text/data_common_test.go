package text

import (
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
)

// TestDataReadsPlatformThenCommon confere o merge data/<plataforma> →
// data/common/partN na varredura e na leitura de conteúdo: plataforma vence
// no mesmo caminho, common completa o que falta, e cada UnitFile guarda a
// raiz de origem.
func TestDataReadsPlatformThenCommon(t *testing.T) {
	root := servicetest.TempDir(t)
	dataBase := filepath.Join(root, "data")
	t.Setenv("FF_RESOURCES_DATA", dataBase)
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	env := config.LoadEnv()
	sub := common.DataSubdir(env.Platform())
	platformPart := filepath.Join(dataBase, sub, "part1")
	commonPart := filepath.Join(dataBase, "common", "part1")

	servicetest.WriteFile(t, filepath.Join(platformPart, "txtres", "plat", "plat_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Platform only"}))
	servicetest.WriteFile(t, filepath.Join(commonPart, "txtres", "comum", "comum_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Common only"}))
	servicetest.WriteFile(t, filepath.Join(platformPart, "txtres", "both", "both_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Platform wins"}))
	servicetest.WriteFile(t, filepath.Join(commonPart, "txtres", "both", "both_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Common loses"}))

	var svc TextService
	entries, err := svc.ListDataEntries("part1")
	if err != nil {
		t.Fatalf("ListDataEntries: %v", err)
	}
	ids := map[string]bool{}
	for _, e := range entries {
		if e.Text {
			ids[e.ID] = true
		}
	}
	if len(ids) != 3 || !ids["txtres/plat/plat"] || !ids["txtres/comum/comum"] || !ids["txtres/both/both"] {
		t.Fatalf("unidades da coleção = %v, queria plat/comum/both", ids)
	}

	coll, err := CollectionFor(env, "part1")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id   string
		want string
		root string
	}{
		{"txtres/plat/plat", "Platform only", platformPart},
		{"txtres/comum/comum", "Common only", commonPart},
		{"txtres/both/both", "Platform wins", platformPart},
	} {
		unit, err := CollectionUnit(env, coll, "part1", tc.id)
		if err != nil {
			t.Fatalf("%s: %v", tc.id, err)
		}
		if got := filepath.Clean(unit.Sources["us"].Source.Root); !strings.EqualFold(got, tc.root) {
			t.Fatalf("%s: raiz do UnitFile = %q, queria %q", tc.id, got, tc.root)
		}
		content, err := unitContentOf(env, coll, "part1", unit)
		if err != nil {
			t.Fatalf("%s: conteúdo: %v", tc.id, err)
		}
		if content.Orig["id1"] != tc.want {
			t.Fatalf("%s: texto = %q, queria %q", tc.id, content.Orig["id1"], tc.want)
		}
	}

	// Sem common (plataforma completa) o mesmo caminho continua funcionando.
	t.Setenv("FF_RESOURCES_DATA", dataBase)
	if _, err := CollectionFor(config.LoadEnv(), "part1"); err != nil {
		t.Fatal(err)
	}
}
