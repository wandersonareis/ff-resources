package modslayout

import (
	"path/filepath"
	"testing"
)

func TestLayoutDefaultPaths(t *testing.T) {
	root := filepath.Join(t.TempDir(), FolderName)
	l := New(root, "ps3", "")

	if got, want := l.Root(), root; got != want {
		t.Fatalf("Root = %q, esperado %q", got, want)
	}
	if got, want := l.PlatformDir(), filepath.Join(root, "ps3"); got != want {
		t.Fatalf("PlatformDir = %q, esperado %q", got, want)
	}
	if got, want := l.TranslatedDir(), filepath.Join(root, TranslatedDir); got != want {
		t.Fatalf("TranslatedDir = %q, esperado %q", got, want)
	}
	if got, want := l.ImagesDir(), filepath.Join(root, ImagesDir); got != want {
		t.Fatalf("ImagesDir = %q, esperado %q", got, want)
	}
	if got, want := l.ExportsRoot(), filepath.Join(root, ExportsDir); got != want {
		t.Fatalf("ExportsRoot = %q, esperado %q", got, want)
	}
	if got, want := l.ExportsDir(), filepath.Join(root, ExportsDir); got != want {
		t.Fatalf("ExportsDir = %q, esperado %q (sem subpasta de plataforma)", got, want)
	}
	if got, want := l.PathFor(`ffx_ps2/ffx/master/a.bin`), filepath.Join(root, "ps3", "ffx_ps2", "ffx", "master", "a.bin"); got != want {
		t.Fatalf("PathFor = %q, esperado %q", got, want)
	}
}

// A raiz de exportação configurada é GLOBAL e ÚNICA: o mesmo root (sem
// subpasta) serve todas as plataformas — quem separa é o nome do arquivo.
func TestLayoutReportsGlobalExportsRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), FolderName)
	exports := filepath.Join(t.TempDir(), "exports-custom")

	ps3 := New(root, "ps3", exports)
	ps4 := New(root, "ps4", exports)
	if got := ps3.ExportsRoot(); got != exports {
		t.Fatalf("ExportsRoot ps3 = %q, esperado %q", got, exports)
	}
	if got := ps4.ExportsRoot(); got != exports {
		t.Fatalf("ExportsRoot ps4 = %q, esperado %q", got, exports)
	}
	if got := ps3.ExportsDir(); got != exports {
		t.Fatalf("ExportsDir ps3 = %q, esperado %q (a raiz, sem plataforma)", got, exports)
	}
	if got := ps4.ExportsDir(); got != exports {
		t.Fatalf("ExportsDir ps4 = %q, esperado %q (a raiz, sem plataforma)", got, exports)
	}
}

// O segmento de binário pode ser composto (NSW: "nsw/<TITLE_ID>/romfs")
// sem arrastar nada para os artefatos de exportação, que ficam direto na
// <ExportsRoot> (a plataforma vai no nome do arquivo).
func TestLayoutBinarySegmentSeparateFromPlatform(t *testing.T) {
	root := filepath.Join(t.TempDir(), FolderName)
	l := NewWithBinarySegment(root, "nsw", filepath.Join("nsw", "0100FE500D0CA000", "romfs"), "")

	if got, want := l.Platform(), "nsw"; got != want {
		t.Fatalf("Platform = %q, esperado %q", got, want)
	}
	if got, want := l.BinarySegment(), filepath.Join("nsw", "0100FE500D0CA000", "romfs"); got != want {
		t.Fatalf("BinarySegment = %q, esperado %q", got, want)
	}
	if got, want := l.PlatformDir(), filepath.Join(root, "nsw", "0100FE500D0CA000", "romfs"); got != want {
		t.Fatalf("PlatformDir = %q, esperado %q", got, want)
	}
	if got, want := l.PathFor(`ffx_ps2/ffx/master/a.bin`), filepath.Join(root, "nsw", "0100FE500D0CA000", "romfs", "ffx_ps2", "ffx", "master", "a.bin"); got != want {
		t.Fatalf("PathFor = %q, esperado %q", got, want)
	}
	if got, want := l.ExportsDir(), filepath.Join(root, ExportsDir); got != want {
		t.Fatalf("ExportsDir = %q, esperado %q (sem o prefixo do binário)", got, want)
	}

	// Segmento vazio volta ao platform (New delega nisso).
	def := NewWithBinarySegment(root, "ps3", "  ", "")
	if got, want := def.BinarySegment(), "ps3"; got != want {
		t.Fatalf("BinarySegment default = %q, esperado %q", got, want)
	}
	if got, want := def.PathFor(`ffx_data/a.bin`), filepath.Join(root, "ps3", "ffx_data", "a.bin"); got != want {
		t.Fatalf("PathFor default = %q, esperado %q", got, want)
	}
}

func TestLayoutEmptyRoot(t *testing.T) {
	l := New("  ", "ps3", "")
	for name, got := range map[string]string{
		"PlatformDir":   l.PlatformDir(),
		"TranslatedDir": l.TranslatedDir(),
		"ImagesDir":     l.ImagesDir(),
		"ExportsRoot":   l.ExportsRoot(),
		"ExportsDir":    l.ExportsDir(),
		"PathFor":       l.PathFor("ffx_ps2/a.bin"),
	} {
		if got != "" {
			t.Errorf("%s = %q, esperado vazio", name, got)
		}
	}
}

func TestDefaults(t *testing.T) {
	root := filepath.Join(t.TempDir(), FolderName)
	if got, want := DefaultTranslatedDir(root), filepath.Join(root, TranslatedDir); got != want {
		t.Fatalf("DefaultTranslatedDir = %q, esperado %q", got, want)
	}
	if got, want := DefaultExportsDir(root), filepath.Join(root, ExportsDir); got != want {
		t.Fatalf("DefaultExportsDir = %q, esperado %q", got, want)
	}
	if got := DefaultTranslatedDir(""); got != "" {
		t.Fatalf("DefaultTranslatedDir(vazio) = %q, esperado vazio", got)
	}
	if got := DefaultExportsDir(""); got != "" {
		t.Fatalf("DefaultExportsDir(vazio) = %q, esperado vazio", got)
	}
}
