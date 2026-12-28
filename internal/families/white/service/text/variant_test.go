package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"testing"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/insertledger"
	"ffresources/internal/shared/dto"
)

func TestInsertBlobsVariantFiltersFilelist(t *testing.T) {
	gameRoot, modsRoot := servicetest.SetupInsertEnv(t)
	sys := filepath.Join(gameRoot, "white_data", "sys")
	filelistU := filepath.Join(sys, "filelistu.win32.bin")
	filelistC := filepath.Join(sys, "filelistc.win32.bin")
	binU := filepath.Join(sys, "white_imgu.win32.bin")
	binC := filepath.Join(sys, "white_imgc.win32.bin")
	for _, path := range []string{filelistU, filelistC} {
		if err := os.WriteFile(path, testFilelistData(t,
			testEntry("txtres/a_us.ztr", 0, 4)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{binU, binC} {
		bin := make([]byte, 4096)
		copy(bin, []byte("orig"))
		if err := os.WriteFile(path, bin, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")
	if _, err := (&filelist.FilelistService{}).InsertBlobs("part1", []filelist.InsertItem{{
		RelPath: "txtres/a_us.ztr", Data: []byte("novo"), Variant: "c",
	}}); err != nil {
		t.Fatalf("insert c: %v", err)
	}

	uLoc := readEntryLocation(t, filelistU, "txtres/a_us.ztr")
	cLoc := readEntryLocation(t, filelistC, "txtres/a_us.ztr")
	if uLoc.PosSectors != 0 {
		t.Fatalf("u foi alterado: %+v", uLoc)
	}
	if cLoc.PosSectors != 2 {
		t.Fatalf("c não recebeu o append: %+v", cLoc)
	}
	if st, _ := os.Stat(binU); st.Size() != 4096 {
		t.Fatalf("bin u cresceu: %d", st.Size())
	}
	if st, _ := os.Stat(binC); st.Size() != 4100 {
		t.Fatalf("bin c = %d, esperado 4100", st.Size())
	}

	if _, err := (&filelist.FilelistService{}).InsertBlobs("part1", []filelist.InsertItem{{
		RelPath: "txtres/a_us.ztr", Data: []byte("mais"), Variant: "u",
	}}); err != nil {
		t.Fatalf("insert u: %v", err)
	}
	uLoc = readEntryLocation(t, filelistU, "txtres/a_us.ztr")
	cLoc = readEntryLocation(t, filelistC, "txtres/a_us.ztr")
	if uLoc.PosSectors != 2 || cLoc.PosSectors != 2 {
		t.Fatalf("após u = u %+v / c %+v", uLoc, cLoc)
	}
	if st, _ := os.Stat(binU); st.Size() != 4100 {
		t.Fatalf("bin u = %d, esperado 4100", st.Size())
	}

	led, err := insertledger.Load(filepath.Join(modsRoot, "steam", "part1_c", filelist.InsertLedgerName))
	if err != nil {
		t.Fatalf("ledger: %v", err)
	}
	if len(led.Blobs) != 2 {
		t.Fatalf("blobs = %d, esperado 2 (um por áudio)", len(led.Blobs))
	}
	variants := map[string]bool{}
	for _, b := range led.Blobs {
		variants[b.Variant] = true
	}
	if !variants["u"] || !variants["c"] {
		t.Fatalf("variantes dos blobs = %+v", variants)
	}
}

func readEntryLocation(t *testing.T, filelistPath, entry string) fl.FileLocation {
	t.Helper()
	raw, err := os.ReadFile(filelistPath)
	if err != nil {
		t.Fatal(err)
	}
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatal(err)
	}
	refs := coll.FindByPath(entry)
	if len(refs) != 1 {
		t.Fatalf("refs de %s = %d", entry, len(refs))
	}
	loc, err := fl.ParseFileInfo(coll.Chunks[refs[0].Chunk].Entries[refs[0].Entry].FileInfo)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestListImportSourcesDetectsOnlyExisting(t *testing.T) {
	_, _ = servicetest.SetupInsertEnv(t)
	env := config.LoadEnv()
	for _, variant := range []string{"neutral", "c"} {
		root := core.TranslatedTextRootVariant(env, "part1", variant)
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "x.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sources, err := (&TextService{}).ListImportSources("part1", BulkModeTextImage, "json", false)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, src := range sources {
		got[src.Variant] = true
	}
	if !got["neutral"] || !got["c"] || got["u"] {
		t.Fatalf("fontes = %+v", sources)
	}
}

func TestImportBulkSourcesWholeSourcePrecedence(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	env := config.LoadEnv()
	neutral := filepath.Join(core.TranslatedTextRootVariant(env, "part1", "neutral"), "book.json")
	writeTextArtifact(t, neutral, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Neutro"}))
	english := filepath.Join(core.TranslatedTextRootVariant(env, "part1", "u"), "book.json")
	writeTextArtifact(t, english, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ingles"}))
	if _, err := (&TextService{}).ImportBulk("part1", BulkModeTextImage, "json", common.TextImportOptions{
		WriteMods: true,
		Sources:   []string{"neutral", "u"},
	}); err != nil {
		t.Fatalf("ImportBulk: %v", err)
	}
	englishOut := filepath.Join(root, "mods", "steam", "part1_u", filepath.FromSlash(unitID+"_us.ztr"))
	neutralOut := filepath.Join(root, "mods", "steam", "part1_c", filepath.FromSlash(unitID+"_us.ztr"))
	if _, err := os.Stat(englishOut); err != nil {
		t.Fatalf("inglês deveria usar a fonte _u: %v", err)
	}
	if _, err := os.Stat(neutralOut); err != nil {
		t.Fatalf("japonês deveria usar o neutro e gravar no alvo _c: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "mods", "steam", "part1", filepath.FromSlash(unitID+"_us.ztr"))); !os.IsNotExist(err) {
		t.Fatalf("o neutro é somente leitura de legado, não destino: %v", err)
	}
}

func TestResolveTargetSourcesPrecedence(t *testing.T) {
	env := config.LoadEnv()
	got, err := core.ResolveTargetSources(env, "part1", []string{"neutral", "u"})
	if err != nil {
		t.Fatal(err)
	}
	if got["u"] != "u" || got["c"] != "neutral" {
		t.Fatalf("neutral+u = %+v", got)
	}

	got, err = core.ResolveTargetSources(env, "part1", []string{"neutral", "c"})
	if err != nil {
		t.Fatal(err)
	}
	if got["u"] != "neutral" || got["c"] != "c" {
		t.Fatalf("neutral+c = %+v", got)
	}

	got, err = core.ResolveTargetSources(env, "part1", []string{"u", "c", "neutral"})
	if err != nil {
		t.Fatal(err)
	}
	if got["u"] != "u" || got["c"] != "c" {
		t.Fatalf("u+c+neutral = %+v", got)
	}

	got, err = core.ResolveTargetSources(env, "part1", []string{"neutral"})
	if err != nil {
		t.Fatal(err)
	}
	if got["u"] != "neutral" || got["c"] != "neutral" {
		t.Fatalf("neutral = %+v", got)
	}
}

func TestResolveNodeSourceRejectsMismatch(t *testing.T) {
	env := config.LoadEnv()
	if _, err := core.ResolveNodeSource(env, "part1", "c", []string{"u"}); err == nil {
		t.Fatal("esperava erro de sigla incompatível")
	}
	got, err := core.ResolveNodeSource(env, "part1", "c", []string{"neutral"})
	if err != nil || got != "neutral" {
		t.Fatalf("node neutral = %q, %v", got, err)
	}
	got, err = core.ResolveNodeSource(env, "part1", "c", []string{"c"})
	if err != nil || got != "c" {
		t.Fatalf("node c = %q, %v", got, err)
	}
}

func TestSourceVariantForPathUsesParentDirectory(t *testing.T) {
	_, _ = servicetest.SetupInsertEnv(t)
	env := config.LoadEnv()
	if got := core.SourceVariantForPath(env, "part1", filepath.Join(core.TranslatedTextRootVariant(env, "part1", "c"), "x.json")); got != "c" {
		t.Fatalf("source c = %q", got)
	}
	if got := core.SourceVariantForPath(env, "part1", filepath.Join(core.TranslatedTextRootVariant(env, "part1", "u"), "x.json")); got != "u" {
		t.Fatalf("source u = %q", got)
	}
	if got := core.SourceVariantForPath(env, "part1", filepath.Join(core.TranslatedTextRootVariant(env, "part1", "neutral"), "x.json")); got != "neutral" {
		t.Fatalf("source neutral = %q", got)
	}
}
