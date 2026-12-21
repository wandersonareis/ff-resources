package common

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func writeCommonTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// setupCommonLayers isola GameFilesRoot (raiz da plataforma) e data/common.
func setupCommonLayers(t *testing.T) (platformRoot, commonRoot string) {
	t.Helper()
	base := t.TempDir()
	platformRoot = filepath.Join(base, "data", "steam")
	commonRoot = filepath.Join(base, "data", "common")
	if err := os.MkdirAll(platformRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	oldRoot := GameFilesRoot
	oldDisable := DisableMods
	oldOverride := dataCommonDirOverride
	GameFilesRoot = platformRoot
	DisableMods = true
	dataCommonDirOverride = commonRoot
	t.Cleanup(func() {
		GameFilesRoot = oldRoot
		DisableMods = oldDisable
		dataCommonDirOverride = oldOverride
	})
	return platformRoot, commonRoot
}

func TestFileAccessorPlatformThenCommon(t *testing.T) {
	platformRoot, commonRoot := setupCommonLayers(t)
	writeCommonTestFile(t, filepath.Join(platformRoot, "ffx_ps2", "ffx", "both.bin"), "PLATFORM")
	writeCommonTestFile(t, filepath.Join(commonRoot, "ffx_ps2", "ffx", "both.bin"), "COMMON")
	writeCommonTestFile(t, filepath.Join(commonRoot, "ffx_ps2", "ffx", "only-common.bin"), "COMMON-ONLY")

	// Plataforma vence common em SourceData e SourcePreferred.
	for _, src := range []FileSource{SourceData, SourcePreferred} {
		acc, err := NewFileAccessorFrom("ffx_ps2/ffx/both.bin", src)
		if err != nil {
			t.Fatal(err)
		}
		if !acc.Exists {
			t.Fatalf("%s: both.bin devia existir", src)
		}
		if filepath.Clean(acc.ResolvedPath) != filepath.Join(platformRoot, "ffx_ps2", "ffx", "both.bin") {
			t.Fatalf("%s: resolveu %q, queria a cópia da plataforma", src, acc.ResolvedPath)
		}
		data, err := acc.ReadBytes()
		if err != nil || string(data) != "PLATFORM" {
			t.Fatalf("%s: leu %q, %v", src, data, err)
		}

		acc, err = NewFileAccessorFrom("ffx_ps2/ffx/only-common.bin", src)
		if err != nil {
			t.Fatal(err)
		}
		if !acc.Exists {
			t.Fatalf("%s: only-common.bin devia vir do common", src)
		}
		data, err = acc.ReadBytes()
		if err != nil || string(data) != "COMMON-ONLY" {
			t.Fatalf("%s: common leu %q, %v", src, data, err)
		}
	}

	// SourceMods não enxerga common.
	acc, err := NewFileAccessorFrom("ffx_ps2/ffx/only-common.bin", SourceMods)
	if err != nil {
		t.Fatal(err)
	}
	if acc.Exists {
		t.Fatal("SourceMods não podia ler data/common")
	}

	// Caminho com caixa canônica diferente resolve no common (CI).
	acc, err = NewFileAccessorFrom("ffx_ps2/FFX/ONLY-COMMON.BIN", SourceData)
	if err != nil {
		t.Fatal(err)
	}
	if !acc.Exists {
		t.Fatal("fallback CI no common falhou")
	}
}

func TestFileAccessorWithoutCommonKeepsCurrentBehavior(t *testing.T) {
	platformRoot, commonRoot := setupCommonLayers(t)
	_ = commonRoot
	writeCommonTestFile(t, filepath.Join(platformRoot, "ffx_ps2", "ffx", "a.bin"), "A")
	acc, err := NewFileAccessorFrom("ffx_ps2/ffx/missing.bin", SourceData)
	if err != nil {
		t.Fatal(err)
	}
	if acc.Exists {
		t.Fatal("arquivo ausente nas duas camadas não podia existir")
	}
}

func TestMergedListingPlatformThenCommon(t *testing.T) {
	platformRoot, commonRoot := setupCommonLayers(t)
	writeCommonTestFile(t, filepath.Join(platformRoot, "ffx_ps2", "ffx", "both.bin"), "P")
	writeCommonTestFile(t, filepath.Join(platformRoot, "ffx_ps2", "ffx", "sub", "p.bin"), "P")
	writeCommonTestFile(t, filepath.Join(commonRoot, "ffx_ps2", "ffx", "both.bin"), "C")
	writeCommonTestFile(t, filepath.Join(commonRoot, "ffx_ps2", "ffx", "only.bin"), "C")
	writeCommonTestFile(t, filepath.Join(commonRoot, "ffx_ps2", "ffx", "sub", "c.bin"), "C")

	dir := filepath.Join(platformRoot, "ffx_ps2", "ffx")
	entries, err := ReadDirMerged(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) != 2 || names[0] != "both.bin" || names[1] != "only.bin" {
		t.Fatalf("ReadDirMerged = %v, queria [both.bin only.bin]", names)
	}

	if _, err := StatMerged(filepath.Join(dir, "only.bin")); err != nil {
		t.Fatalf("StatMerged(common-only): %v", err)
	}
	if _, err := StatMerged(filepath.Join(dir, "SUB", "c.bin")); err != nil {
		t.Fatalf("StatMerged(common CI): %v", err)
	}

	var got []string
	WalkFilesMerged(filepath.Join(platformRoot, "ffx_ps2"), func(rel string, _ int64) {
		got = append(got, filepath.ToSlash(rel))
	})
	sort.Strings(got)
	want := []string{"ffx/both.bin", "ffx/only.bin", "ffx/sub/c.bin", "ffx/sub/p.bin"}
	if len(got) != len(want) {
		t.Fatalf("WalkFilesMerged = %v, queria %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("WalkFilesMerged = %v, queria %v", got, want)
		}
	}
}

func TestResolveSourceLocationAndHasLocalDataSeeCommon(t *testing.T) {
	platformRoot, commonRoot := setupCommonLayers(t)
	_ = platformRoot
	path := filepath.Join(commonRoot, "ffx_ps2", "ffx", "only.bin")
	writeCommonTestFile(t, path, "C")

	loc := ResolveSourceLocation("ffx_ps2/ffx/only.bin")
	if !loc.Exists || filepath.Clean(loc.Path) != filepath.Clean(path) {
		t.Fatalf("ResolveSourceLocation = %+v, queria o arquivo do common", loc)
	}
	if !HasLocalData() {
		t.Fatal("HasLocalData devia ver arquivo em data/common")
	}

	// Só plataforma vazia + common vazio => false.
	if err := os.RemoveAll(filepath.Join(commonRoot, "ffx_ps2")); err != nil {
		t.Fatal(err)
	}
	if HasLocalData() {
		t.Fatal("HasLocalData sem arquivos não podia ser true")
	}
}
