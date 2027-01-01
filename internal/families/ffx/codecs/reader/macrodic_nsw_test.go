package reader_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/converter"
	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/reader"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/datastore"
	"ffresources/testdata/fixtures"
)

// No NSW o macrodic pode estar em DOIS locais: as localizações específicas do
// Switch (chpc/krpc do FFX, p.ex.) ficam em data/nsw e as idênticas às outras
// plataformas (uspc, jppc, …) ficam em data/common — é o split estrito do
// populate. O encoding (reader.PrepareVersion/InitializeInternals) precisa
// ler os DOIS locais: sem o common, as tags {MCR} da localização padrão (us)
// não resolvem e os diálogos do editor (ex.: azit0300) saem sem o texto da
// macro ("Cid").
func TestMacrodicSplitNSWReadsPlatformAndCommon(t *testing.T) {
	src := fixtures.RequireTree(t, "FFX")
	base := t.TempDir()
	nswRoot := filepath.Join(base, "nsw")       // data/nsw
	commonRoot := filepath.Join(base, "common") // data/common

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

	// Layout NSW real: ch/kr só na plataforma; us/jp/sp/fr/it/de no common.
	for _, loc := range []string{"ch", "kr"} {
		copyFixture(macroRel(loc), nswRoot)
	}
	for _, loc := range []string{"us", "jp", "sp", "fr", "it", "de"} {
		copyFixture(macroRel(loc), commonRoot)
	}
	// Evento azit0300 (us) na plataforma, como no dump do Switch.
	const azitRel = "ffx_ps2/ffx/master/new_uspc/event/obj_ps3/az/azit0300/azit0300.bin"
	copyFixture(azitRel, nswRoot)

	env := common.NewEnv(common.EnvConfig{
		Root:          nswRoot,
		DataCommonDir: commonRoot,
		Platform:      common.PlatformNSW,
		Version:       common.GameVersionFFX,
		ModsEnabled:   false,
	})
	t.Cleanup(ffxencoding.ClearAllCharMaps)
	if err := reader.InitializeInternals(env, common.GameVersionFFX); err != nil {
		t.Fatalf("InitializeInternals (encoding + macrodic NSW): %v", err)
	}

	// 1) Macros publicados das duas localizações: `us` (uspc, no common) e
	// `kr`/`ch` (krpc/chpc, na plataforma).
	hasUs, hasKr, hasCh := false, false, false
	store := datastore.StoreFor(env)
	store.GetMacros(common.GameVersionFFX).ForEach(func(_ int, obj datastore.IGlobalLocalizedMacroStringObject) {
		if c, ok := obj.GetLocalizedContent("us"); ok && c != nil && !c.IsEmpty() {
			hasUs = true
		}
		if c, ok := obj.GetLocalizedContent("kr"); ok && c != nil && !c.IsEmpty() {
			hasKr = true
		}
		if c, ok := obj.GetLocalizedContent("ch"); ok && c != nil && !c.IsEmpty() {
			hasCh = true
		}
	})
	if !hasUs {
		t.Fatal("macros `us` ausentes: o macrodic de data/common (uspc) não foi lido")
	}
	if !hasKr || !hasCh {
		t.Fatalf("macros da plataforma ausentes (kr=%v ch=%v): o macrodic de data/nsw não foi lido", hasKr, hasCh)
	}

	// 2) A tag MCR s06:l29 resolve para "Cid" — conteúdo do uspc, que no NSW
	// mora em data/common.
	if got := converter.BytesToString(env, []byte{0x19, 0x59}, "us", common.GameVersionFFX); got != `{MCR:s06:l29:"Cid"}` {
		t.Fatalf("decode MCR s06:l29 [us] = %q, esperado `{MCR:s06:l29:\"Cid\"}`", got)
	}

	// 3) Os diálogos do azit0300 saem com "Cid" (o editor decodifica por este
	// mesmo caminho: encoding + macrodic das duas localizações).
	strs, err := event.ReadLocalizedEventStringsFrom(env, "azit0300", common.GameVersionFFX, common.SourceData)
	if err != nil {
		t.Fatalf("lendo azit0300: %v", err)
	}
	foundCid, foundMissing := false, false
	for _, s := range strs {
		txt := s.GetLocalizedString("us")
		if strings.Contains(txt, `{MCR:s06:l29:"Cid"}`) {
			foundCid = true
		}
		if strings.Contains(txt, "s06:l29:<Missing>") || strings.Contains(txt, "{MCR:s06:l29}") {
			foundMissing = true
		}
	}
	if foundMissing {
		t.Fatal("azit0300 decodificou s06:l29 sem o texto da macro (macrodic do common não aplicado)")
	}
	if !foundCid {
		t.Fatal("diálogos do azit0300 sem Cid: o editor não está usando o macrodic do common")
	}
}
