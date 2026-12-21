package populate

import (
	"os"
	"path/filepath"
	"testing"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

func entry(rel string, body []byte) Entry {
	return Entry{Rel: rel, Size: uint64(len(body)), Hash: xxhash.Sum64(body)}
}

func splitIndex(t *testing.T, files map[string][]byte) Index {
	t.Helper()
	ix := NewMapIndex(nil)
	for rel, body := range files {
		rel, body := rel, body
		ix.Add(&Ref{NativeRel: rel, Size: uint64(len(body)), Read: func() ([]byte, error) { return body, nil }})
	}
	t.Cleanup(ix.Close)
	return ix
}

func TestSplitCommonRules(t *testing.T) {
	a := []byte("same")
	b := []byte("diff")
	steam := []Entry{entry("same.bin", a), entry("diff.bin", a), entry("two.bin", a), entry("only.bin", a)}
	ps3 := []Entry{entry("same.bin", a), entry("diff.bin", b), entry("two.bin", a)}
	ps4 := []Entry{entry("same.bin", a), entry("diff.bin", a), entry("two.bin", a)}
	nsw := []Entry{entry("same.bin", a), entry("diff.bin", a)}

	platform, common := SplitCommon(steam, [][]Entry{steam, ps3, ps4, nsw}, KeyLower)
	if len(common) != 1 || common[0].Rel != "same.bin" {
		t.Fatalf("common = %+v, queria só same.bin", common)
	}
	gotPlatform := map[string]bool{}
	for _, e := range platform {
		gotPlatform[e.Rel] = true
	}
	for _, want := range []string{"diff.bin", "two.bin", "only.bin"} {
		if !gotPlatform[want] {
			t.Fatalf("falta %s na plataforma: %+v", want, platform)
		}
	}

	// Só duas listas: idêntico em ambas é common; divergente não.
	p2, c2 := SplitCommon([]Entry{entry("x.bin", a), entry("y.bin", a)}, [][]Entry{
		{entry("x.bin", a), entry("y.bin", a)},
		{entry("x.bin", a), entry("y.bin", b)},
	}, KeyLower)
	if len(c2) != 1 || c2[0].Rel != "x.bin" || len(p2) != 1 || p2[0].Rel != "y.bin" {
		t.Fatalf("duas listas: platform=%+v common=%+v", p2, c2)
	}

	// Plataforma única: nada de common.
	p1, c1 := SplitCommon([]Entry{entry("x.bin", a)}, [][]Entry{{entry("x.bin", a)}}, KeyLower)
	if len(c1) != 0 || len(p1) != 1 {
		t.Fatalf("plataforma única: platform=%+v common=%+v", p1, c1)
	}
}

func TestPopulateSplitWritesAndOverride(t *testing.T) {
	base := t.TempDir()
	dest := filepath.Join(base, "steam")
	commonDest := filepath.Join(base, "common")
	dataPlatform := []byte("PLATFORM")
	dataCommon := []byte("COMMON")
	ix := splitIndex(t, map[string][]byte{
		"plat.bin":   dataPlatform,
		"common.bin": dataCommon,
	})
	platformEntries := []Entry{entry("plat.bin", dataPlatform)}
	commonEntries := []Entry{entry("common.bin", dataCommon)}

	prev, err := PreviewSplit(platformEntries, commonEntries, ix, dest, commonDest)
	if err != nil {
		t.Fatal(err)
	}
	if prev.Total != 2 || prev.ToWrite != 2 || prev.CommonTotal != 1 || prev.CommonToWrite != 1 {
		t.Fatalf("preview = %+v", prev)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("preview não devia criar dest")
	}
	if _, err := os.Stat(commonDest); !os.IsNotExist(err) {
		t.Fatal("preview não devia criar commonDest")
	}

	res, err := PopulateSplit(platformEntries, commonEntries, ix, dest, commonDest, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Written != 2 || res.CommonWritten != 1 || res.CommonTotal != 1 {
		t.Fatalf("populate = %+v", res)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "plat.bin")); string(got) != string(dataPlatform) {
		t.Fatalf("plat.bin = %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(commonDest, "common.bin")); string(got) != string(dataCommon) {
		t.Fatalf("common.bin = %q", got)
	}

	// Override manual na plataforma vence common e não é tocado nem copiado
	// para common.
	manual := []byte("MANUAL")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "common.bin"), manual, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(commonDest); err != nil {
		t.Fatal(err)
	}
	res, err = PopulateSplit(platformEntries, commonEntries, ix, dest, commonDest, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Overrides != 1 || res.CommonWritten != 0 || res.Written != 0 {
		t.Fatalf("override: %+v", res)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "common.bin")); string(got) != string(manual) {
		t.Fatalf("override foi alterado: %q", got)
	}
	if _, err := os.Stat(filepath.Join(commonDest, "common.bin")); !os.IsNotExist(err) {
		t.Fatal("override na plataforma não devia gravar em common")
	}

	// Common corrompido é reparado quando não há override.
	if err := os.Remove(filepath.Join(dest, "common.bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(commonDest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(commonDest, "common.bin"), []byte("XXXXXX"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = PopulateSplit(platformEntries, commonEntries, ix, dest, commonDest, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.CommonRepaired != 1 || res.Repaired != 1 {
		t.Fatalf("reparo de common: %+v", res)
	}
	if got, _ := os.ReadFile(filepath.Join(commonDest, "common.bin")); string(got) != string(dataCommon) {
		t.Fatalf("common reparado = %q", got)
	}
}

func TestPopulateSplitNoCommonDoesNotCreateCommonDir(t *testing.T) {
	base := t.TempDir()
	dest := filepath.Join(base, "steam")
	commonDest := filepath.Join(base, "common")
	data := []byte("ONLY")
	ix := splitIndex(t, map[string][]byte{"only.bin": data})
	res, err := PopulateSplit([]Entry{entry("only.bin", data)}, nil, ix, dest, commonDest, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Written != 1 || res.CommonTotal != 0 {
		t.Fatalf("resultado = %+v", res)
	}
	if _, err := os.Stat(commonDest); !os.IsNotExist(err) {
		t.Fatal("sem entradas comuns o common não devia ser criado")
	}
}
