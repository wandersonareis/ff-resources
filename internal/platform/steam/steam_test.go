package steam

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func vdfQuote(value string) string {
	return `"` + strings.ReplaceAll(value, `\`, `\\`) + `"`
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%s): %v", path, err)
	}
}

func writeManifest(t *testing.T, steamRoot, installDir string) {
	t.Helper()
	content := "\"AppState\"\n{\n\t\"appid\"\t\t\"359870\"\n\t\"name\"\t\t\"Game\"\n\t\"installdir\"\t\t" + vdfQuote(installDir) + "\n}\n"
	writeFile(t, filepath.Join(steamRoot, "steamapps", "appmanifest_359870.acf"), content)
}

func TestParseKeyValuesNestedAndEscaped(t *testing.T) {
	root, err := ParseKeyValues("\"AppState\"\n{\n\t\"name\"\t\t\"A \\\"quoted\\\" name\"\n\t\"path\"\t\t\"D:\\\\Steam\"\n\t// comentário\n\t\"apps\"\n\t{\n\t\t\"359870\"\t\t\"1\"\n\t}\n}\n")
	if err != nil {
		t.Fatalf("ParseKeyValues: %v", err)
	}
	state := root.Child("appstate")
	if state == nil {
		t.Fatal("AppState não encontrado (case-insensitive)")
	}
	if got := state.ValueOf("name"); got != `A "quoted" name` {
		t.Fatalf("name = %q", got)
	}
	if got := state.ValueOf("path"); got != `D:\Steam` {
		t.Fatalf("path = %q", got)
	}
	if got := state.Child("apps").ValueOf("359870"); got != "1" {
		t.Fatalf("apps.359870 = %q", got)
	}
}

func TestParseKeyValuesRejectsMalformedInput(t *testing.T) {
	if _, err := ParseKeyValues("\"a\"\n{\n\"b\" \"c\"\n"); err == nil {
		t.Fatal("bloco não fechado deveria falhar")
	}
	if _, err := ParseKeyValues("\"a\" \"b\n"); err == nil {
		t.Fatal("aspas não fechadas deveriam falhar")
	}
}

func TestParseLibraryFoldersModernSkipsUnmounted(t *testing.T) {
	lib1 := filepath.Join(t.TempDir(), "Library 1")
	lib2 := filepath.Join(t.TempDir(), "Library 2")
	text := "\"libraryfolders\"\n{\n" +
		"\t\"0\"\n\t{\n\t\t\"path\"\t\t" + vdfQuote(lib1) + "\n\t\t\"mounted\"\t\t\"1\"\n\t}\n" +
		"\t\"1\"\n\t{\n\t\t\"path\"\t\t" + vdfQuote(lib2) + "\n\t\t\"mounted\"\t\t\"0\"\n\t}\n}\n"

	got := ParseLibraryFolders(text)
	want := normalizePath(lib1)
	if len(got) != 1 || got[0] != want {
		t.Fatalf("ParseLibraryFolders = %v, queria [%s]", got, want)
	}
}

func TestParseLibraryFoldersLegacyStringValues(t *testing.T) {
	lib := filepath.Join(t.TempDir(), "SteamLibrary")
	text := "\"LibraryFolders\"\n{\n\t\"1\"\t\t" + vdfQuote(lib) + "\n}\n"

	got := ParseLibraryFolders(text)
	want := normalizePath(lib)
	if len(got) != 1 || got[0] != want {
		t.Fatalf("ParseLibraryFolders = %v, queria [%s]", got, want)
	}
}

func TestParseAppManifest(t *testing.T) {
	manifest, err := ParseAppManifest("\"AppState\"\n{\n\t\"appid\"\t\t\"359870\"\n\t\"name\"\t\t\"FINAL FANTASY X/X-2 HD Remaster\"\n\t\"installdir\"\t\t\"FINAL FANTASY FFX&FFX-2 HD Remaster\"\n}\n")
	if err != nil {
		t.Fatalf("ParseAppManifest: %v", err)
	}
	if manifest.AppID != "359870" || manifest.InstallDir != "FINAL FANTASY FFX&FFX-2 HD Remaster" {
		t.Fatalf("manifest = %+v", manifest)
	}
}

func TestLocateFindsInstallDir(t *testing.T) {
	steamRoot := t.TempDir()
	installDir := "FINAL FANTASY FFX&FFX-2 HD Remaster"
	writeManifest(t, steamRoot, installDir)
	writeFile(t, filepath.Join(steamRoot, "steamapps", "common", installDir, "FFX.exe"), "")
	writeFile(t, filepath.Join(steamRoot, "config", "libraryfolders.vdf"), "\"libraryfolders\"\n{\n\t\"0\"\n\t{\n\t\t\"path\"\t\t"+vdfQuote(steamRoot)+"\n\t}\n}\n")

	got, ok := (Locator{Root: steamRoot}).Locate(359870)
	if !ok {
		t.Fatal("Locate não encontrou a instalação")
	}
	want := normalizePath(filepath.Join(steamRoot, "steamapps", "common", installDir))
	if got != want {
		t.Fatalf("Locate = %q, queria %q", got, want)
	}
}

func TestLocateAllAcrossLibraries(t *testing.T) {
	steamRoot := t.TempDir()
	lib1 := t.TempDir()
	lib2 := t.TempDir()
	writeManifest(t, lib1, "Game One")
	writeManifest(t, lib2, "Game Two")
	writeFile(t, filepath.Join(lib1, "steamapps", "common", "Game One", "game.exe"), "")
	writeFile(t, filepath.Join(lib2, "steamapps", "common", "Game Two", "game.exe"), "")
	writeFile(t, filepath.Join(steamRoot, "config", "libraryfolders.vdf"),
		"\"libraryfolders\"\n{\n"+
			"\t\"0\"\n\t{\n\t\t\"path\"\t\t"+vdfQuote(lib1)+"\n\t}\n"+
			"\t\"1\"\n\t{\n\t\t\"path\"\t\t"+vdfQuote(lib2)+"\n\t}\n}\n")

	got := (Locator{Root: steamRoot}).LocateAll(359870)
	if len(got) != 2 {
		t.Fatalf("LocateAll = %v, queria 2", got)
	}
	if got[0] != normalizePath(filepath.Join(lib1, "steamapps", "common", "Game One")) {
		t.Fatalf("primeiro = %q", got[0])
	}
	if got[1] != normalizePath(filepath.Join(lib2, "steamapps", "common", "Game Two")) {
		t.Fatalf("segundo = %q", got[1])
	}
}

func TestLocateFallsBackToSteamappsLibraryFolders(t *testing.T) {
	steamRoot := t.TempDir()
	library := t.TempDir()
	writeManifest(t, library, "Game")
	writeFile(t, filepath.Join(library, "steamapps", "common", "Game", "game.exe"), "")
	writeFile(t, filepath.Join(steamRoot, "steamapps", "libraryfolders.vdf"),
		"\"LibraryFolders\"\n{\n\t\"1\"\t\t"+vdfQuote(library)+"\n}\n")

	got, ok := (Locator{Root: steamRoot}).Locate(359870)
	if !ok {
		t.Fatal("Locate não usou steamapps/libraryfolders.vdf")
	}
	want := normalizePath(filepath.Join(library, "steamapps", "common", "Game"))
	if got != want {
		t.Fatalf("Locate = %q, queria %q", got, want)
	}
}

func TestLocateReturnsFalseWithoutManifestOrDirectory(t *testing.T) {
	steamRoot := t.TempDir()
	if _, ok := (Locator{Root: steamRoot}).Locate(359870); ok {
		t.Fatal("sem manifesto deveria devolver false")
	}

	writeManifest(t, steamRoot, "Missing Game")
	if _, ok := (Locator{Root: steamRoot}).Locate(359870); ok {
		t.Fatal("manifesto sem diretório deveria devolver false")
	}
}
