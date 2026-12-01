package formatters

import (
	"os"
	"path/filepath"
	"testing"
)

func writeScanFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListTextArtifactsIsShallow(t *testing.T) {
	root := t.TempDir()
	writeScanFile(t, filepath.Join(root, "a.json"))
	writeScanFile(t, filepath.Join(root, "b.po"))
	writeScanFile(t, filepath.Join(root, "sub", "c.json"))
	writeScanFile(t, filepath.Join(root, "ignore.txt"))

	artifacts, err := ListTextArtifacts(root)
	if err != nil {
		t.Fatalf("ListTextArtifacts: %v", err)
	}
	if len(artifacts) != 2 {
		t.Fatalf("artifacts = %+v, esperado só a.json e b.po", artifacts)
	}
	if artifacts[0].Rel != "a.json" || artifacts[1].Rel != "b.po" {
		t.Fatalf("ordem = %v", []string{artifacts[0].Rel, artifacts[1].Rel})
	}
}

func TestDetectTextFormatsIsShallow(t *testing.T) {
	root := t.TempDir()
	writeScanFile(t, filepath.Join(root, "a.json"))
	writeScanFile(t, filepath.Join(root, "b.po"))
	writeScanFile(t, filepath.Join(root, "sub", "c.json"))
	writeScanFile(t, filepath.Join(root, "sub", "d.po"))

	formats, err := DetectTextFormats(root)
	if err != nil {
		t.Fatalf("DetectTextFormats: %v", err)
	}
	if len(formats) != 2 || formats[0].Format != "json" || formats[1].Format != "po" {
		t.Fatalf("formats = %+v, esperado json+po", formats)
	}
	if formats[0].Files != 1 || formats[1].Files != 1 {
		t.Fatalf("contagem = %+v, esperado 1 de cada (sub/ ignorada)", formats)
	}
}
