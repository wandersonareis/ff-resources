package export

// Testes do export multi: escopo por plataforma, merge com common, ContentOnly
// (order diferente), divergência de hash, combinação inexistente e escopos
// incompatíveis. Tudo em raiz temporária; nenhum mod real é tocado.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/servicetest"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

func setupMultiExport(t *testing.T) string {
	t.Helper()
	root := servicetest.TempDir(t)
	cfg := filepath.Join(root, "ff13.config.json")
	if err := os.WriteFile(cfg, []byte(
		`{"platform":"win32","defaultLanguage":"us","targetLanguage":"br","layoutVersion":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FF_RESOURCES_CONFIG", cfg)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	return root
}

func writeMultiUnit(t *testing.T, root, platform, part, unitID string, ids, texts []string) {
	t.Helper()
	sub := common.DataSubdir(common.ParsePlatform(platform))
	servicetest.WriteFile(t, filepath.Join(root, "data", sub, part, unitID+"_us.ztr"),
		testZtrBlob(t, ids, texts))
}

func readMultiArtifact(t *testing.T, path string) dto.Collection {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	c, err := f.Unmarshal(raw)
	if err != nil {
		t.Fatalf("reler %s: %v", filepath.Base(path), err)
	}
	return c
}

func artifactPlatform(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]struct {
		Metadata struct {
			Platform string `json:"platform"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, entry := range doc {
		return entry.Metadata.Platform
	}
	return ""
}

func artifactPlatforms(t *testing.T, path string) map[string]int {
	t.Helper()
	c := readMultiArtifact(t, path)
	out := map[string]int{}
	for _, entry := range c {
		for _, row := range entry.Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				t.Fatalf("chave não gtk1 em %s: %v", filepath.Base(path), err)
			}
			out[k.Platform]++
		}
	}
	return out
}

// 1 part × 2 plataformas × 1 variante, merge=false: 2 artefatos, cada um com a
// plataforma REAL do escopo (nunca a ativa carimbada).
func TestExportMultiPerScope(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1", "id2"}, []string{"Hello", "World"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id1", "id2"}, []string{"Hello", "World"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "ps3"}, Variants: []string{"u"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 2 {
		t.Fatalf("arquivos = %v, quer 2", res.Files)
	}
	for _, file := range res.Files {
		seen := artifactPlatforms(t, file)
		switch {
		case strings.Contains(filepath.Base(file), "_steam."):
			if seen["win32"] == 0 || seen["ps3"] != 0 {
				t.Fatalf("%s: plataformas %v, quer só win32", filepath.Base(file), seen)
			}
			if got := artifactPlatform(t, file); got != "win32" {
				t.Fatalf("metadata.platform = %q, quer win32", got)
			}
		case strings.Contains(filepath.Base(file), "_ps3."):
			if seen["ps3"] == 0 || seen["win32"] != 0 {
				t.Fatalf("%s: plataformas %v, quer só ps3", filepath.Base(file), seen)
			}
		}
	}
}

// merge=true + dedupePlatforms: linhas idênticas viram common; a exclusiva de
// uma plataforma mantém a plataforma real; metadata.platform é multi.
func TestExportMultiMergeCommon(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1", "id2"}, []string{"Hello", "World"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id1", "id2", "id3"}, []string{"Hello", "World", "Só PS3"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "ps3"}, Variants: []string{"u"},
		Merge: true, DedupePlatforms: true,
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 1 {
		t.Fatalf("arquivos = %v, quer 1", res.Files)
	}
	if res.Common == 0 {
		t.Fatalf("nenhuma linha common: %+v", res)
	}
	if res.Specific == 0 {
		t.Fatalf("nenhuma linha específica (id3 do ps3): %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["common"] == 0 {
		t.Fatalf("sem platform common: %v", seen)
	}
	if seen["ps3"] == 0 {
		t.Fatalf("a linha exclusiva do ps3 perdeu a plataforma: %v", seen)
	}
	if got := artifactPlatform(t, res.Files[0]); got != "multi" {
		t.Fatalf("metadata.platform = %q, quer multi", got)
	}
}

// Order diferente entre plataformas: NÃO vira common; conta ContentOnly.
func TestExportMultiContentOnly(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1", "id2"}, []string{"Hello", "World"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id2", "id1"}, []string{"World", "Hello"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "ps3"}, Variants: []string{"u"},
		Merge: true, DedupePlatforms: true,
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if res.Common != 0 {
		t.Fatalf("order diferente não pode virar common: %+v", res)
	}
	if res.ContentOnly == 0 {
		t.Fatalf("esperado ContentOnly: %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["common"] != 0 || seen["win32"] == 0 || seen["ps3"] == 0 {
		t.Fatalf("plataformas = %v, quer as reais sem common", seen)
	}
}

// Hash divergente na mesma identidade: divergência, linhas separadas.
func TestExportMultiDivergence(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1"}, []string{"Hello"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id1"}, []string{"Ola"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "ps3"}, Variants: []string{"u"},
		Merge: true, DedupePlatforms: true,
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if res.Divergences == 0 || res.Common != 0 {
		t.Fatalf("esperado divergência sem common: %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["win32"] == 0 || seen["ps3"] == 0 {
		t.Fatalf("as duas plataformas deveriam ficar: %v", seen)
	}
}

// Combinação inexistente: pulo reportado, sem erro fatal quando outra existe.
func TestExportMultiMissingScope(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1"}, []string{"Hello"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "x360"}, Variants: []string{"u"},
	})
	if err != nil {
		t.Fatalf("x360 ausente não pode ser erro fatal com win32 válido: %v", err)
	}
	if res.Skipped != 1 {
		t.Fatalf("skipped = %d, quer 1: %+v", res.Skipped, res.Scopes)
	}
	found := false
	for _, sc := range res.Scopes {
		if sc.Platform == "x360" && sc.Skipped == 1 && sc.Reason != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("x360 deveria estar reportado como pulado: %+v", res.Scopes)
	}

	// Sem nenhuma combinação válida: erro.
	if _, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"x360"}, Variants: []string{"u"},
	}); err == nil {
		t.Fatal("nenhuma combinação válida deveria ser erro")
	}
}

// Escopos incompatíveis (mesmo path/raw/order/locale em parts diferentes) no
// merge: erro.
func TestMergedScopeProblem(t *testing.T) {
	base := textkey.Key{
		Title: "ff13", Version: "hd", Part: "part1", Locale: "us", Path: "txtres/x",
		Order: 0, Raw: "id1", Platform: "win32", XXH64: hash.Sum64Hex("Hello"),
	}
	other := base
	other.Part = "part2"
	c := dto.Collection{
		"a": {Rows: []dto.TextRow{{Key: base.String()}}},
		"b": {Rows: []dto.TextRow{{Key: other.String()}}},
	}
	if err := mergedScopeProblem(c); err == nil {
		t.Fatal("parts diferentes no mesmo escopo deveriam ser erro")
	}
	// Mesmo jogo/versão/part: ok.
	c2 := dto.Collection{
		"a": {Rows: []dto.TextRow{{Key: base.String()}}},
		"b": {Rows: []dto.TextRow{{Key: strings.Replace(base.String(), "win32", "ps3", 1)}}},
	}
	if err := mergedScopeProblem(c2); err != nil {
		t.Fatalf("multi-plataforma do mesmo escopo não é incompatível: %v", err)
	}
}
