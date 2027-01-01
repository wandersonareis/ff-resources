package services_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	services "ffresources/internal/families/ffx/service"
	"ffresources/testdata/fixtures"
)

// O editor mostra os diálogos do azit0300 a partir de GetEntry (events). No
// NSW o macrodic está dividido entre data/nsw (chpc/krpc) e data/common
// (uspc/jppc/…): o runtime de texto do serviço (charsets + macrodic) precisa
// ler os DOIS locais para o `s06:l29` resolver "Cid" nos diálogos.
func TestEditorNSWMacrodicSplitShowsCidInAzit0300(t *testing.T) {
	src := fixtures.RequireTree(t, "FFX")
	base := t.TempDir()
	nswRoot := filepath.Join(base, "nsw")
	commonRoot := filepath.Join(base, "common")

	copyFixture := func(rel, dstRoot string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(rel)))
		if err != nil {
			t.Skipf("fixture ausente (%s): %v", rel, err)
		}
		dst := filepath.Join(dstRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	macroRel := func(loc string) string {
		return "ffx_ps2/ffx/master/new_" + loc + "pc/menu/macrodic.dcp"
	}

	// Mesmo split do NSW real: ch/kr na plataforma; us/jp/sp/fr/it/de no common.
	for _, loc := range []string{"ch", "kr"} {
		copyFixture(macroRel(loc), nswRoot)
	}
	for _, loc := range []string{"us", "jp", "sp", "fr", "it", "de"} {
		copyFixture(macroRel(loc), commonRoot)
	}
	copyFixture("ffx_ps2/ffx/master/new_uspc/event/obj_ps3/az/azit0300/azit0300.bin", nswRoot)

	env := common.NewEnv(common.EnvConfig{
		Root:          nswRoot,
		DataCommonDir: commonRoot,
		Platform:      common.PlatformNSW,
		Version:       common.GameVersionFFX,
		ModsEnabled:   false,
	})
	svc := services.NewMetadataServiceForEnv(env, nil)

	entry, err := svc.GetEntry(services.KindEvents, "azit0300", common.GameVersionFFX)
	if err != nil {
		t.Fatalf("GetEntry azit0300 (NSW): %v", err)
	}
	if len(entry.Rows) == 0 {
		t.Fatal("azit0300 sem rows")
	}

	foundCid, foundMissing := false, false
	for _, row := range entry.Rows {
		for _, text := range []string{row.Text["us"], row.Original["us"]} {
			if strings.Contains(text, `{MCR:s06:l29:"Cid"}`) {
				foundCid = true
			}
			if strings.Contains(text, "s06:l29:<Missing>") || strings.Contains(text, "{MCR:s06:l29}") {
				foundMissing = true
			}
		}
	}
	if foundMissing {
		t.Fatal("diálogos do azit0300 saíram com a macro s06:l29 sem texto (macrodic do common não carregado)")
	}
	if !foundCid {
		t.Fatal("diálogos do azit0300 sem Cid (macrodic do common não lido pelo encoding do serviço)")
	}
}
