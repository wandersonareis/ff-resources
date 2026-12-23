package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/service/servicetest"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

// TestExportArtifactBatchTabularV4 fecha o ciclo dos formatos do FF13:
// json/csv/xlsx exportam v4 (JSON com metadata; CSV/XLSX com key gtk1, text e
// divergent) e a releitura pelo formatter devolve Source (data/) e Target
// (mods/) — sem o alvo entrar em Text.
func TestExportArtifactBatchTabularV4(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))

	ids := []string{"id1"}
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "txtres", "txtres_us.ztr"),
		testZtrBlob(t, ids, []string{"Hello"}))
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", "txtres", "txtres_us.ztr"),
		testZtrBlob(t, ids, []string{"Ola"}))

	var svc ExportService
	for _, format := range []string{"json", "csv", "xlsx"} {
		t.Run(format, func(t *testing.T) {
			paths, err := svc.ExportArtifactBatch(
				[]ExportPlanItem{{Kind: "ztr"}}, "part1", nil, format, dto.ExportOptions{})
			if err != nil || len(paths) != 1 {
				t.Fatalf("export %s: %v (%v)", format, err, paths)
			}
			raw, err := os.ReadFile(paths[0])
			if err != nil {
				t.Fatal(err)
			}
			if format == "json" {
				out := string(raw)
				if !strings.Contains(out, `"format_version": 4`) ||
					!strings.Contains(out, `"source_lang": "us"`) ||
					!strings.Contains(out, `"target_lang": "br"`) {
					t.Fatalf("declaração v4 ausente:\n%s", out)
				}
			}
			if format == "csv" {
				if !strings.HasPrefix(string(raw), "key,text,divergent") {
					t.Fatalf("header v4 inesperado:\n%s", raw)
				}
				for _, forbidden := range []string{"row_key", "source", "target"} {
					if strings.Contains(strings.SplitN(string(raw), "\n", 2)[0], forbidden) {
						t.Fatalf("header v4 não pode ter %q:\n%s", forbidden, raw)
					}
				}
			}
			f, ok := formatters.Get(format)
			if !ok {
				t.Fatalf("formatter %s não registrado", format)
			}
			c, err := f.Unmarshal(raw)
			if err != nil {
				t.Fatalf("reler %s: %v", format, err)
			}
			var entry dto.FileEntry
			for _, e := range c {
				// O path do gtk1 é a unidade interna, sem a part (part1 é
				// campo próprio da chave): o metadata v4 não a duplica.
				// No JSON a metadata ainda traz o prefixo da part; nos
				// tabulares só o path.
				if e.Metadata.ID == "txtres/txtres" ||
					e.Metadata.Key == "txtres/txtres" ||
					strings.HasSuffix(e.Metadata.Key, "/txtres/txtres") {
					entry = e
				}
			}
			if len(entry.Rows) != 1 {
				t.Fatalf("entrada txtres/txtres: %+v", c)
			}
			row := entry.Rows[0]
			if row.Text["us"] != "Hello" || row.Source != "Hello" {
				t.Fatalf("fonte: %+v", row)
			}
			if row.Target != "Ola" {
				t.Fatalf("target=%q", row.Target)
			}
			if _, ok := row.Text["br"]; ok {
				t.Fatalf("alvo entrou em Text: %+v", row.Text)
			}
		})
	}
}
