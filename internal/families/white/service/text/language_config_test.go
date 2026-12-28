package text

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/images"
	"ffresources/internal/families/white/service/servicetest"
)

// writeLangConfig aponta o appconfig para um arquivo temporário com o source
// pedido e restaura o ambiente no fim do teste.
func writeLangConfig(t *testing.T, lang string) {
	t.Helper()
	path := filepath.Join(servicetest.TempDir(t), "ff13.config.json")
	data := []byte(`{"defaultLanguage":"` + lang + `","targetLanguage":"br"}`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(appconfig.EnvPath, path)
}

// TestScanDataDirUsesConfiguredSource: com source=jp, a unidade com _jp vira
// primária e a que só tem _us é ignorada (e some do inventário de /data).
func TestScanDataDirUsesConfiguredSource(t *testing.T) {
	writeLangConfig(t, "jp")
	root := servicetest.TempDir(t)
	dir := filepath.Join(root, "txtres")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a_us.ztr", "a_jp.ztr", "b_us.ztr"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte{}, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	units, others, err := ScanDataDir(config.LoadEnv(), root, parts.Get("part1"))
	if err != nil {
		t.Fatalf("ScanDataDir: %v", err)
	}
	if len(units) != 1 || units[0].ID != "txtres/a" {
		t.Fatalf("unidades = %+v, queria só txtres/a", units)
	}
	if units[0].PrimaryLang != "jp" || units[0].Primary != "txtres/a_jp.ztr" {
		t.Fatalf("primário = %q/%q, queria jp/txtres/a_jp.ztr", units[0].PrimaryLang, units[0].Primary)
	}
	for _, rel := range others {
		if rel == "txtres/a_us.ztr" || rel == "txtres/b_us.ztr" {
			t.Errorf("arquivo %s não deveria sobrar em others", rel)
		}
	}
}

// TestImageDataEntriesFiltersOnlyTaggedLanguages: imagens com sufixo de outro
// idioma somem; as neutras continuam.
func TestImageDataEntriesFiltersOnlyTaggedLanguages(t *testing.T) {
	writeLangConfig(t, "jp")
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))

	all := map[string]bool{
		"gui/title_us.win32.xgr": true,
		"gui/title_jp.win32.xgr": true,
		"gui/title.win32.xgr":    true,
	}
	entries := images.ImageDataEntries(config.LoadEnv(), "part1", all)
	got := map[string]bool{}
	for _, e := range entries {
		got[e.ID] = true
	}
	if got["gui/title_us.win32.xgr"] {
		t.Error("imagem _us deveria ter sido filtrada com source=jp")
	}
	if !got["gui/title_jp.win32.xgr"] {
		t.Error("imagem _jp deveria entrar com source=jp")
	}
	if !got["gui/title.win32.xgr"] {
		t.Error("imagem neutra deveria entrar sempre")
	}
}
