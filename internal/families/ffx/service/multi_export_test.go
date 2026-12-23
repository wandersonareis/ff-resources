package services

// Testes do export multi do FFX: escopo por versão×plataforma, merge com
// common, ContentOnly (order diferente), divergência de hash, combinação
// inexistente e escopos incompatíveis. Tudo em raiz temporária; nenhum mod
// real é tocado.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	jsonfmt "ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
	"ffresources/testdata/ffx/tempdir"
)

// setupMultiExport aponta exports/ e as árvores das plataformas para temp.
func setupMultiExport(t *testing.T) string {
	t.Helper()
	tmp := tempdir.TempDir(t)
	for _, name := range []string{"exports", "tree_steam", "tree_ps3"} {
		if err := os.MkdirAll(filepath.Join(tmp, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cfg := interactions.NewAppConfig()
	cfg.SetGameVersion(common.GameVersionFFX)
	cfg.SetLocation("ModsLocation", filepath.Join(tmp, "mods"))
	cfg.SetLocation("ExportsLocation", filepath.Join(tmp, "exports"))
	interactions.NewInteractionServiceWithConfig(cfg)
	// Depois da injeção: o applyConfig da plataforma ativa (Steam) regrava a
	// localização dela com o default <exec>/data/steam.
	cfg.SetPlatformLocation(common.PlatformSteam, filepath.Join(tmp, "tree_steam"))
	cfg.SetPlatformLocation(common.PlatformPS3, filepath.Join(tmp, "tree_ps3"))
	return tmp
}

// writeTreeEvent grava um binário de evento na árvore de UMA plataforma.
func writeTreeEvent(t *testing.T, root string, platform common.Platform, version common.GameVersion, id string, texts []string) {
	t.Helper()
	prevRoot, prevPlatform := common.GameFilesRoot, common.CurrentPlatform()
	common.SetGameFilesRoot(root)
	common.SetCurrentPlatform(platform)
	defer func() {
		common.SetGameFilesRoot(prevRoot)
		common.SetCurrentPlatform(prevPlatform)
	}()
	writeEventBinary(t, version, false, id, texts)
}

// readMultiArtifact relê um artefato v4 do export multi.
func readMultiArtifact(t *testing.T, path string) dto.Collection {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := jsonfmt.JSONFormatter{}.Unmarshal(raw)
	if err != nil {
		t.Fatalf("reler %s: %v", filepath.Base(path), err)
	}
	return c
}

// artifactPlatform devolve o metadata.platform do primeiro registro (o DTO
// não carrega esse campo: é informativo no documento v4).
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

// artifactPlatforms conta as plataformas das chaves gtk1 do artefato.
func artifactPlatforms(t *testing.T, path string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, entry := range readMultiArtifact(t, path) {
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

// 2 plataformas (steam+ps3) com merge=false: 2 artefatos com platform real.
func TestExportMultiPerScopeReal(t *testing.T) {
	tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello", "World"})
	writeTreeEvent(t, filepath.Join(tmp, "tree_ps3"), common.PlatformPS3, common.GameVersionFFX, "azit0000", []string{"Hello", "World"})

	res, err := NewMetadataService(nil).ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps3"},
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
			if seen["steam"] == 0 || seen["ps3"] != 0 {
				t.Fatalf("%s: plataformas %v, quer só steam", filepath.Base(file), seen)
			}
			if got := artifactPlatform(t, file); got != "steam" {
				t.Fatalf("metadata.platform = %q, quer steam", got)
			}
		case strings.Contains(filepath.Base(file), "_ps3."):
			if seen["ps3"] == 0 || seen["steam"] != 0 {
				t.Fatalf("%s: plataformas %v, quer só ps3", filepath.Base(file), seen)
			}
			if got := artifactPlatform(t, file); got != "ps3" {
				t.Fatalf("metadata.platform = %q, quer ps3", got)
			}
		}
	}
}

// merge=true + dedupePlatforms: linhas idênticas viram common; a exclusiva de
// uma plataforma mantém a plataforma real; metadata.platform é multi.
func TestExportMultiMergeCommon(t *testing.T) {
	tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello", "World"})
	writeTreeEvent(t, filepath.Join(tmp, "tree_ps3"), common.PlatformPS3, common.GameVersionFFX, "azit0000", []string{"Hello", "World", "Só PS3"})

	res, err := NewMetadataService(nil).ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps3"},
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
		t.Fatalf("nenhuma linha específica (Só PS3): %+v", res)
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

// Order/arquivo diferente com o mesmo texto: NÃO vira common; conta
// ContentOnly (conteúdo compartilhado, identidade diferente).
func TestExportMultiContentOnly(t *testing.T) {
	tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "zaa001", []string{"Hello"})
	writeTreeEvent(t, filepath.Join(tmp, "tree_ps3"), common.PlatformPS3, common.GameVersionFFX, "zbb001", []string{"Hello"})

	res, err := NewMetadataService(nil).ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps3"},
		Merge: true, DedupePlatforms: true,
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if res.Common != 0 {
		t.Fatalf("identidade diferente não pode virar common: %+v", res)
	}
	if res.ContentOnly == 0 {
		t.Fatalf("esperado ContentOnly: %+v", res)
	}
	if res.Divergences != 0 {
		t.Fatalf("mesmo texto não é divergência: %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["common"] != 0 || seen["steam"] == 0 || seen["ps3"] == 0 {
		t.Fatalf("plataformas = %v, quer as reais sem common", seen)
	}
}

// Hash divergente na mesma identidade: divergência, linhas separadas.
func TestExportMultiDivergence(t *testing.T) {
	tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello"})
	writeTreeEvent(t, filepath.Join(tmp, "tree_ps3"), common.PlatformPS3, common.GameVersionFFX, "azit0000", []string{"Ola"})

	res, err := NewMetadataService(nil).ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps3"},
		Merge: true, DedupePlatforms: true,
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if res.Divergences == 0 || res.Common != 0 {
		t.Fatalf("esperado divergência sem common: %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["steam"] == 0 || seen["ps3"] == 0 {
		t.Fatalf("as duas plataformas deveriam ficar: %v", seen)
	}
}

// Plataforma sem árvore: pulo reportado, sem erro fatal quando outra existe.
func TestExportMultiMissingScope(t *testing.T) {
	tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello"})

	svc := NewMetadataService(nil)
	res, err := svc.ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps4"},
	})
	if err != nil {
		t.Fatalf("ps4 ausente não pode ser erro fatal com steam válido: %v", err)
	}
	if res.Skipped != 1 {
		t.Fatalf("skipped = %d, quer 1: %+v", res.Skipped, res.Scopes)
	}
	found := false
	for _, sc := range res.Scopes {
		if sc.Platform == "ps4" && sc.Skipped == 1 && sc.Reason != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("ps4 deveria estar reportado como pulado: %+v", res.Scopes)
	}

	// Sem nenhuma combinação válida: erro.
	if _, err := svc.ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"ps4"},
	}); err == nil {
		t.Fatal("nenhuma combinação válida deveria ser erro")
	}
}

// Escopos incompatíveis (mesmo path/raw/order/locale em versões diferentes)
// no merge: erro.
func TestMergedScopeProblem(t *testing.T) {
	base := textkey.Key{
		Title: "ffx", Version: "ffx", Locale: "us", Path: "ffx/event/x",
		Order: 0, Raw: "id1", Platform: "steam", XXH64: hash.Sum64Hex("Hello"),
	}
	other := base
	other.Version = "ffx2"
	c := dto.Collection{
		"a": {Rows: []dto.TextRow{{Key: base.String()}}},
		"b": {Rows: []dto.TextRow{{Key: other.String()}}},
	}
	if err := mergedScopeProblem(c); err == nil {
		t.Fatal("versões diferentes no mesmo escopo deveriam ser erro")
	}
	// Mesmo jogo/versão: multi-plataforma é o eixo permitido.
	c2 := dto.Collection{
		"a": {Rows: []dto.TextRow{{Key: base.String()}}},
		"b": {Rows: []dto.TextRow{{Key: strings.Replace(base.String(), "steam", "ps3", 1)}}},
	}
	if err := mergedScopeProblem(c2); err != nil {
		t.Fatalf("multi-plataforma do mesmo escopo não é incompatível: %v", err)
	}
}
