package artifact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/families/white/service/text"
	formatters "ffresources/internal/shared/artifact"
	csvfmt "ffresources/internal/shared/artifact/csv"
	jsonfmt "ffresources/internal/shared/artifact/json"
	stringsfmt "ffresources/internal/shared/artifact/strings"
	xlsxfmt "ffresources/internal/shared/artifact/xlsx"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

func writeDedupeArtifact(t *testing.T, path, ext string, c dto.Collection) {
	t.Helper()
	f, ok := formatters.Get(ext)
	if !ok {
		t.Fatalf("formatter %s não registrado", ext)
	}
	opts := text.TextArtifactOptions()
	opts.DisableDedup = true
	if _, err := formatters.NewWriter(f, c, path, opts).Write(); err != nil {
		t.Fatalf("gravando %s: %v", ext, err)
	}
}

func dedupeCollection() (dto.Collection, string) {
	text := "texto repetido para dedupe"
	h := hash.Sum64Hex(text)
	entry := dto.FileEntry{
		Metadata: dto.Metadata{Key: "part1/unit", ID: "unit", RowCount: 2},
		Rows: []dto.TextRow{
			{Index: 0, Key: "k0", Name: "k0", Text: map[string]string{"us": text}, Hash: map[string]string{"us": h}},
			{Index: 1, Key: "k1", Name: "k1", Text: map[string]string{"us": text}, Hash: map[string]string{"us": h}},
		},
	}
	return dto.Collection{"part1/unit": entry}, h
}

func TestArtifactDedupeDupeFormats(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(servicetest.TempDir(t), "config.json"))
	dir := servicetest.TempDir(t)
	svc := &ArtifactService{}

	for _, ext := range []string{"json", "strings", "csv", "xlsx"} {
		t.Run(ext, func(t *testing.T) {
			c, h := dedupeCollection()
			path := filepath.Join(dir, "artifact."+ext)
			writeDedupeArtifact(t, path, ext, c)

			deduped, err := svc.DedupeArtifact(path)
			if err != nil {
				t.Fatalf("DedupeArtifact: %v", err)
			}
			if deduped.Overwritten {
				t.Fatal("primeira gravação não deveria estar marcada como sobrescrita")
			}
			if filepath.Base(deduped.Output) != "dedupe_artifact."+ext {
				t.Fatalf("output = %q", deduped.Output)
			}

			if ext != "xlsx" {
				raw, err := os.ReadFile(deduped.Output)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(raw), "$"+h) {
					t.Fatalf("esperava ref $%s na saída dedupe", h)
				}
			}

			expanded, err := svc.DupeArtifact(deduped.Output)
			if err != nil {
				t.Fatalf("DupeArtifact: %v", err)
			}
			if filepath.Base(expanded.Output) != "dupe_dedupe_artifact."+ext {
				t.Fatalf("output dupe = %q", expanded.Output)
			}

			f, ok := formatters.Get(ext)
			if !ok {
				t.Fatalf("formatter %s", ext)
			}
			opts := text.TextArtifactOptions()
			opts.StrictSource = false
			got, _, err := formatters.ReadInfo(f, expanded.Output, opts)
			if err != nil {
				t.Fatalf("lendo saída dupe: %v", err)
			}
			total := 0
			for _, entry := range got {
				total += len(entry.Rows)
				for _, row := range entry.Rows {
					if row.Text["us"] != "texto repetido para dedupe" {
						t.Fatalf("texto não expandido: %q", row.Text["us"])
					}
				}
			}
			if total != 2 {
				t.Fatalf("rows = %d", total)
			}

			again, err := svc.DedupeArtifact(path)
			if err != nil {
				t.Fatalf("segundo dedupe: %v", err)
			}
			if !again.Overwritten {
				t.Fatal("segunda gravação deveria ser marcada como sobrescrita")
			}
		})
	}
}

func TestArtifactDedupeRejectsPO(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(servicetest.TempDir(t), "config.json"))
	path := filepath.Join(servicetest.TempDir(t), "artifact.po")
	if err := os.WriteFile(path, []byte("msgid \"\"\nmsgstr \"\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := &ArtifactService{}
	if _, err := svc.DedupeArtifact(path); err == nil {
		t.Fatal("esperava erro para PO")
	}
}

func TestArtifactPrefixedPath(t *testing.T) {
	tests := []struct {
		path, prefix, want string
	}{
		{filepath.Join("tmp", "a.json"), ArtifactPrefixDedupe, filepath.Join("tmp", "dedupe_a.json")},
		{filepath.Join("tmp", "a.strings"), ArtifactPrefixDupe, filepath.Join("tmp", "dupe_a.strings")},
	}
	for _, tc := range tests {
		if got := ArtifactPrefixedPath(tc.path, tc.prefix); got != tc.want {
			t.Fatalf("ArtifactPrefixedPath = %q, want %q", got, tc.want)
		}
	}
}

// Referências explícitas para os formatters ficarem registrados mesmo quando
// o teste roda sozinho (-run).
var (
	_ formatters.Formatter = jsonfmt.JSONFormatter{}
	_ formatters.Formatter = stringsfmt.StringsFormatter{}
	_ formatters.Formatter = csvfmt.CSVFormatter{}
	_ formatters.Formatter = xlsxfmt.XLSXFormatter{}
)
