package formatters_test

import (
	"os"
	"path/filepath"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	_ "ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	"ffresources/testdata/ffx/tempdir"
)

func TestLanguagePairSuffix(t *testing.T) {
	got, err := formatters.LanguagePairSuffix(" us ", "BR")
	if err != nil {
		t.Fatalf("LanguagePairSuffix: %v", err)
	}
	if got != "_US_BR" {
		t.Fatalf("suffix = %q, quer %q", got, "_US_BR")
	}
}

// TestArtifactNameFileName confere a convenção única do nome canônico:
// escopo (bulk/um/subconjunto), prefixo, qualificadores do app na ordem e
// a plataforma SEMPRE por último, antes da extensão.
func TestArtifactNameFileName(t *testing.T) {
	cases := []struct {
		name string
		spec formatters.ArtifactNameSpec
		want string
	}{
		{"bulk com versão (FFX)", formatters.ArtifactNameSpec{Base: "events", LangSuffix: "_US_BR", Qualifiers: []string{"ffx"}, Platform: "ps3"}, "events_all_localizations_US_BR_ffx_ps3.json"},
		{"uma entrada (FFX)", formatters.ArtifactNameSpec{Base: "event", IDs: []string{"azit0000"}, LangSuffix: "_US_BR", Qualifiers: []string{"ffx2"}, Platform: "steam"}, "event_azit0000_all_localizations_US_BR_ffx2_steam.json"},
		{"subconjunto", formatters.ArtifactNameSpec{Base: "events", IDs: []string{"a0000", "b0000", "c0000"}, LangSuffix: "_US_BR", Qualifiers: []string{"ffx"}, Platform: "ps4"}, "events_sel_3_a0000_all_localizations_US_BR_ffx_ps4.json"},
		{"prefixo tree_", formatters.ArtifactNameSpec{Prefix: "tree_", Base: "help", LangSuffix: "_US_BR", Qualifiers: []string{"ffx"}, Platform: "nsw"}, "tree_help_all_localizations_US_BR_ffx_nsw.json"},
		{"bulk com part (FF13)", formatters.ArtifactNameSpec{Base: "resident", LangSuffix: "_US_BR", Qualifiers: []string{"part1"}, Platform: "x360"}, "resident_all_localizations_US_BR_part1_x360.json"},
		{"id com barra vira underscore", formatters.ArtifactNameSpec{Base: "resident", IDs: []string{"txtres/resident/book/txtres"}, LangSuffix: "_US_BR", Qualifiers: []string{"part1"}, Platform: "ps3"}, "resident_txtres_resident_book_txtres_all_localizations_US_BR_part1_ps3.json"},
		{"win32 normaliza para steam", formatters.ArtifactNameSpec{Base: "text", LangSuffix: "_US_BR", Qualifiers: []string{"part2"}, Platform: "win32"}, "text_all_localizations_US_BR_part2_steam.json"},
		{"sem par legado", formatters.ArtifactNameSpec{Base: "events", Qualifiers: []string{"_ffx_"}, Platform: "PS3"}, "events_all_localizations_ffx_ps3.json"},
	}
	for _, c := range cases {
		got, err := c.spec.FileName(".json")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s: nome = %q, quer %q", c.name, got, c.want)
		}
	}
}

func TestArtifactNameFileNameRejectsInvalid(t *testing.T) {
	cases := []formatters.ArtifactNameSpec{
		{Base: "", Platform: "ps3"},
		{Base: "events", Platform: ""},
		{Base: "events", Platform: "ps 3"},
		{Base: "events", Platform: "../ps3"},
		{Base: "events", Platform: "-ps3"},
		{Base: "events", LangSuffix: "US_BR", Platform: "ps3"},
		{Base: "a/b", Platform: "ps3"},
		{Base: "events", IDs: []string{""}, Platform: "ps3"},
		{Base: "events", Qualifiers: []string{"a/b"}, Platform: "ps3"},
	}
	for i, spec := range cases {
		if _, err := spec.FileName(".json"); err == nil {
			t.Errorf("caso %d (%+v): queria erro", i, spec)
		}
	}
}

// TestExportTextWritesCanonicalPath confere a escrita compartilhada: raiz +
// subdir + nome canônico, extensão trocada pelo formato, arquivo gravado.
func TestExportTextWritesCanonicalPath(t *testing.T) {
	root := tempdir.TempDir(t)
	coll := dto.Collection{
		"k1": {Metadata: dto.Metadata{Key: "k1", ID: "k1", RowCount: 1},
			Rows: []dto.TextRow{{Index: 0, Text: map[string]string{"us": "hello"}, Hash: map[string]string{"us": "h1"}}}},
	}
	spec := formatters.ArtifactNameSpec{Base: "macro_dictionary", LangSuffix: "_US_BR", Qualifiers: []string{"ffx"}, Platform: "ps3"}
	path, err := formatters.ExportText(formatters.ExportTextRequest{
		Root: root, Subdir: "macrodic", Name: spec, Format: "json",
		Collection: coll, Options: formatters.DefaultOptions(),
	})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	want := filepath.Join(root, "macrodic", "macro_dictionary_all_localizations_US_BR_ffx_ps3.json")
	if path != want {
		t.Fatalf("path = %q, quer %q", path, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("arquivo não gravado: %v", err)
	}
	// ResolveExportPath é a mesma resolução, sem escrever.
	resolved, err := formatters.ResolveExportPath(root, "macrodic", spec)
	if err != nil || resolved != want {
		t.Fatalf("resolve = %q, %v; quer %q", resolved, err, want)
	}
}

func TestLanguagePairSuffixRejectsInvalidPairs(t *testing.T) {
	cases := [][2]string{
		{"us", "us"},
		{"u", "br"},
		{"usa", "br"},
		{"us", "b1"},
		{"", "br"},
		{"us", ""},
	}
	for _, c := range cases {
		if got, err := formatters.LanguagePairSuffix(c[0], c[1]); err == nil {
			t.Fatalf("LanguagePairSuffix(%q, %q) = %q, queria erro", c[0], c[1], got)
		}
	}
}
