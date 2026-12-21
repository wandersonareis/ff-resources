package dataoverlay

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOverlayPlatformWinsAndCommonCompletes(t *testing.T) {
	base := t.TempDir()
	platform := filepath.Join(base, "steam")
	common := filepath.Join(base, "common")
	writeFile(t, filepath.Join(platform, "a.txt"), "platform-a")
	writeFile(t, filepath.Join(platform, "sub", "b.txt"), "platform-b")
	writeFile(t, filepath.Join(common, "a.txt"), "common-a")
	writeFile(t, filepath.Join(common, "c.txt"), "common-c")
	writeFile(t, filepath.Join(common, "sub", "b.txt"), "common-b")
	writeFile(t, filepath.Join(common, "sub", "d.txt"), "common-d")

	ov := New(platform, common, platform)
	if ov.Len() != 2 {
		t.Fatalf("Len = %d, queria 2 (dedupe)", ov.Len())
	}

	for rel, want := range map[string]string{
		"a.txt":     "platform-a",
		"sub/b.txt": "platform-b",
		"c.txt":     "common-c",
		"sub/d.txt": "common-d",
	} {
		data, entry, err := ov.ReadFile(rel)
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", rel, err)
		}
		if string(data) != want {
			t.Fatalf("ReadFile(%s) = %q, queria %q", rel, data, want)
		}
		if rel == "a.txt" && entry.Root != platform {
			t.Fatalf("a.txt root = %q, queria plataforma", entry.Root)
		}
		if rel == "c.txt" && entry.Root != common {
			t.Fatalf("c.txt root = %q, queria common", entry.Root)
		}
	}
	if _, ok := ov.File("nao-existe.txt"); ok {
		t.Fatal("arquivo inexistente não podia resolver")
	}

	entries, err := ov.ReadDir("sub")
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	byName := map[string]Entry{}
	for _, e := range entries {
		names = append(names, e.Name)
		byName[e.Name] = e
	}
	sort.Strings(names)
	if len(names) != 2 || names[0] != "b.txt" || names[1] != "d.txt" {
		t.Fatalf("ReadDir(sub) = %v, queria [b.txt d.txt]", names)
	}
	if byName["b.txt"].Root != platform || byName["d.txt"].Root != common {
		t.Fatalf("roots errados: %+v", byName)
	}

	var walked []string
	err = ov.WalkFiles("", func(e Entry) error {
		walked = append(walked, e.Rel+"@"+filepath.Base(e.Root))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	wantWalk := []string{"a.txt@steam", "c.txt@common", "sub/b.txt@steam", "sub/d.txt@common"}
	if len(walked) != len(wantWalk) {
		t.Fatalf("WalkFiles = %v, queria %v", walked, wantWalk)
	}
	for i := range wantWalk {
		if walked[i] != wantWalk[i] {
			t.Fatalf("WalkFiles[%d] = %q, queria %q", i, walked[i], wantWalk[i])
		}
	}
}

func TestOverlayMissingRootIsNoop(t *testing.T) {
	base := t.TempDir()
	common := filepath.Join(base, "common")
	writeFile(t, filepath.Join(common, "only.txt"), "ok")
	ov := New(filepath.Join(base, "nao-existe"), common)
	if data, _, err := ov.ReadFile("only.txt"); err != nil || string(data) != "ok" {
		t.Fatalf("fallback com raiz ausente falhou: %q %v", data, err)
	}
	if _, err := New(filepath.Join(base, "nao-existe")).ReadDir(""); err == nil {
		t.Fatal("ReadDir sem nenhuma raiz existente devia devolver erro")
	}
}

func TestOverlayRejectsParentEscape(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	writeFile(t, filepath.Join(root, "x.txt"), "x")
	writeFile(t, filepath.Join(base, "secret.txt"), "secret")
	ov := New(root)
	if _, _, err := ov.ReadFile("../secret.txt"); err == nil {
		t.Fatal("caminho com .. devia ser recusado")
	}
}
