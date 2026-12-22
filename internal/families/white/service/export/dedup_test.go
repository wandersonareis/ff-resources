package export

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// testZtrBlob monta um .ztr com os IDs/linhas pedidos (charset do part1).
func testZtrBlob(t *testing.T, ids []string, texts []string) []byte {
	t.Helper()
	ks, err := core.TextCodec("part1")
	if err != nil {
		t.Fatalf("TextCodec: %v", err)
	}
	lines, err := ks.EncodeLines(texts)
	if err != nil {
		t.Fatalf("EncodeLines: %v", err)
	}
	blob, err := ztr.WriteTie(&ztr.File{IDs: ids, Lines: lines}, ztr.Compressed, ztr.TieMinLast)
	if err != nil {
		t.Fatalf("WriteTie: %v", err)
	}
	return blob
}

// TestExportArtifactDedupAndMetadata confere que o FF13 usa o MESMO motor de
// serialização do shared: metadata por unidade (key/id/row_count/files) e o
// formato v4 autocontido (source/target literais, sem ref de dedup), com a
// identidade gtk1 na chave da row.
func TestExportArtifactDedupAndMetadata(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))

	ids := []string{"id1"}
	texts := []string{"Repetido no jogo inteiro"}
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "a", "txtres_us.ztr"), testZtrBlob(t, ids, texts))
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", "b", "txtres_us.ztr"), testZtrBlob(t, ids, texts))

	var svc ExportService
	paths, err := svc.ExportArtifactBatch([]ExportPlanItem{{Kind: "ztr"}}, "part1", nil, "json", dto.ExportOptions{})
	if err != nil {
		t.Fatalf("ExportArtifactBatch: %v", err)
	}
	if len(paths) != 1 {
		t.Fatalf("paths: %v", paths)
	}
	raw, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}

	var doc map[string]struct {
		Metadata struct {
			Key           string            `json:"key"`
			ID            string            `json:"id"`
			RowCount      int               `json:"row_count"`
			Files         map[string]string `json:"files"`
			FormatVersion int               `json:"format_version"`
			SourceLang    string            `json:"source_lang"`
			TargetLang    string            `json:"target_lang"`
		} `json:"metadata"`
		Rows []struct {
			Key    string            `json:"key"`
			Source string            `json:"source"`
			Target string            `json:"target"`
			Text   map[string]string `json:"text"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(doc) != 2 {
		t.Fatalf("entradas: %d, quer 2 (%s)", len(doc), raw)
	}

	for id, entry := range doc {
		if entry.Metadata.Key == "" || entry.Metadata.ID == "" {
			t.Errorf("%s: metadata incompleta: %+v", id, entry.Metadata)
		}
		if entry.Metadata.RowCount != 1 {
			t.Errorf("%s: row_count=%d, quer 1", id, entry.Metadata.RowCount)
		}
		if len(entry.Metadata.Files) == 0 {
			t.Errorf("%s: metadata.files vazio", id)
		}
		if entry.Metadata.FormatVersion != 4 {
			t.Errorf("%s: format_version=%d, quer 4", id, entry.Metadata.FormatVersion)
		}
		if entry.Metadata.SourceLang != "us" || entry.Metadata.TargetLang != "br" {
			t.Errorf("%s: par %q→%q, quer us→br", id, entry.Metadata.SourceLang, entry.Metadata.TargetLang)
		}
		if len(entry.Rows) != 1 {
			t.Fatalf("%s: rows=%d", id, len(entry.Rows))
		}
		if _, err := textkey.Parse(entry.Rows[0].Key); err != nil {
			t.Errorf("%s: row key=%q não é gtk1: %v", id, entry.Rows[0].Key, err)
		}
		// v4 é autocontido: o texto repetido fica literal nos dois arquivos.
		if got := entry.Rows[0].Source; got != "Repetido no jogo inteiro" {
			t.Errorf("%s: source=%q, quer o texto literal", id, got)
		}
		if got, ok := entry.Rows[0].Text["us"]; ok {
			t.Errorf("%s: o source não entra no mapa text: %q", id, got)
		}
	}
}
