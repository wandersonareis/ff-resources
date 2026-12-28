package populate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

// A classificação de common do FFX é estrita entre as 4 listas: entradas
// presentes em todas com mesmo caminho lógico + Size + Hash viram common; as
// demais (imagens .dds.phyre com twin, exclusivas etc.) ficam na plataforma.
func TestSplitEntriesCommonFFX(t *testing.T) {
	list, err := LoadList(common.PlatformSteam)
	if err != nil {
		t.Fatal(err)
	}
	platform, commonEntries := splitEntriesCommon(list)
	if len(commonEntries) == 0 || len(platform) == 0 {
		t.Fatalf("split inesperado: platform=%d common=%d", len(platform), len(commonEntries))
	}
	if len(platform)+len(commonEntries) != len(list) {
		t.Fatalf("split perdeu entradas: %d+%d != %d", len(platform), len(commonEntries), len(list))
	}
	sawMacroCommon := false
	for _, e := range commonEntries {
		if strings.HasSuffix(strings.ToLower(e.Rel), ".dds.phyre") {
			t.Fatalf("imagem não podia ser common: %s", e.Rel)
		}
		if e.Rel == "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp" {
			sawMacroCommon = true
		}
	}
	if !sawMacroCommon {
		t.Fatal("macrodic uspc (idêntico 4/4) devia estar em common")
	}
	sawImagePlatform := false
	for _, e := range platform {
		if strings.HasSuffix(strings.ToLower(e.Rel), ".dds.phyre") {
			sawImagePlatform = true
			break
		}
	}
	if !sawImagePlatform {
		t.Fatal("imagem .dds.phyre devia ficar na plataforma")
	}
}

// Sem entradas comuns o populate por lista com CommonDest não cria a pasta
// common (árvore de plataforma única) e mantém o destino normal.
func TestPopulateListCommonDestSemCandidatos(t *testing.T) {
	dir := t.TempDir()
	data := []byte("BYTES")
	rel := "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
	writeFile(t, filepath.Join(dir, "FFX_Data.vbf"), buildVBF(t, map[string][]byte{rel: data}))
	base := t.TempDir()
	dest := filepath.Join(base, "steam")
	commonDest := filepath.Join(base, "common")
	res, err := PopulateList(testEnv(common.PlatformSteam), common.PlatformSteam, dest, ListOptions{
		Roots:      []string{dir},
		Entries:    []ListEntry{entryOf(rel, data)},
		CommonDest: commonDest,
	})
	if err != nil {
		t.Fatalf("PopulateList: %v", err)
	}
	if res.Written != 1 || res.CommonTotal != 0 {
		t.Fatalf("resultado = %+v", res)
	}
	if _, err := os.Stat(commonDest); !os.IsNotExist(err) {
		t.Fatal("common não podia ser criado sem entradas comuns")
	}
}
