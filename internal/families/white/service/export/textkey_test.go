package export

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// TestExportTextKeyFields trava o gtk1 do export do FF13: title/version,
// plataforma real, part, path da unidade (sem part duplicada), variante de
// áudio, order da linha, raw = ID do ZTR e xxh64 do conteúdo. A linha do
// alvo no CSV é a MESMA chave com o locale trocado (hash igual).
func TestExportTextKeyFields(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "config.json"))

	unitID := "txtres/resident/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	servicetest.WriteFile(t, filepath.Join(root, "mods", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Ola", "Mundo"}))

	var svc ExportService

	// JSON: uma chave por row, no lado source.
	paths, err := svc.ExportArtifactBatch([]ExportPlanItem{{Kind: "ztr"}}, "part1", nil,
		"json", dto.ExportOptions{Variant: "u"})
	if err != nil || len(paths) != 1 {
		t.Fatalf("export json: %v (%v)", err, paths)
	}
	raw, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]struct {
		Metadata struct {
			ID string `json:"id"`
		} `json:"metadata"`
		Rows []struct {
			Key    string `json:"key"`
			Source string `json:"source"`
			Target string `json:"target"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("json: %v", err)
	}
	var rowKey string
	for _, entry := range doc {
		if entry.Metadata.ID != unitID {
			continue
		}
		for _, row := range entry.Rows {
			if row.Target == "Ola" {
				rowKey = row.Key
			}
		}
	}
	if rowKey == "" {
		t.Fatalf("row do alvo ausente no JSON:\n%s", raw)
	}
	k, err := textkey.Parse(rowKey)
	if err != nil {
		t.Fatalf("chave do JSON %q não é gtk1: %v", rowKey, err)
	}
	if k.Title != "ff13" || k.Version != "hd" || k.Platform != "win32" {
		t.Errorf("title/version/platform = %q/%q/%q, quer ff13/hd/win32", k.Title, k.Version, k.Platform)
	}
	if k.Part != "part1" || k.Path != unitID || k.Variant != "u" {
		t.Errorf("part/path/variant = %q/%q/%q, quer part1/%s/u", k.Part, k.Path, k.Variant, unitID)
	}
	if k.Locale != "us" || k.Order != 0 || k.Raw != "id1" {
		t.Errorf("locale/order/raw = %q/%d/%q, quer us/0/id1", k.Locale, k.Order, k.Raw)
	}
	if k.XXH64 != textkey.ContentHash("Hello") {
		t.Errorf("xxh64 = %q, quer o hash do pristine", k.XXH64)
	}

	// CSV: a linha do alvo carrega o mesmo hash no locale do alvo.
	paths, err = svc.ExportArtifactBatch([]ExportPlanItem{{Kind: "ztr"}}, "part1", nil,
		"csv", dto.ExportOptions{Variant: "u"})
	if err != nil || len(paths) != 1 {
		t.Fatalf("export csv: %v (%v)", err, paths)
	}
	raw, err = os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	var srcKey, dstKey textkey.Key
	for _, rec := range records[1:] {
		key, err := textkey.Parse(rec[0])
		if err != nil {
			t.Fatalf("chave do CSV %q não é gtk1: %v", rec[0], err)
		}
		switch rec[1] {
		case "Hello":
			srcKey = key
		case "Ola":
			dstKey = key
		}
	}
	if srcKey.Locale != "us" || dstKey.Locale != "br" {
		t.Fatalf("locales = %q/%q, quer us/br", srcKey.Locale, dstKey.Locale)
	}
	if dstKey.XXH64 != srcKey.XXH64 {
		t.Errorf("hash do alvo = %q, quer o do source (%q)", dstKey.XXH64, srcKey.XXH64)
	}
	if dstKey.Raw != srcKey.Raw || dstKey.Path != srcKey.Path || dstKey.Order != srcKey.Order {
		t.Errorf("alvo perdeu a identidade do source: %+v vs %+v", dstKey, srcKey)
	}
	// A chave do alvo é EXATAMENTE a do source com o locale trocado.
	want := srcKey
	want.Locale = "br"
	if dstKey.String() != want.String() {
		t.Errorf("chave do alvo = %q, quer %q", dstKey.String(), want.String())
	}
}
