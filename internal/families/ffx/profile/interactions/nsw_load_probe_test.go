package interactions

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

func TestNSWLoadProbe(t *testing.T) {
	romfs := os.Getenv("FFX_NSW_ROMFS")
	if romfs == "" {
		t.Skip("FFX_NSW_ROMFS ausente")
	}
	if got := common.DetectPlatform(romfs); got != common.PlatformNSW {
		t.Errorf("DetectPlatform(romfs) = %s, esperado nsw", got)
	}
	if p, ok := NormalizeGameRomfs(romfs); !ok || p != romfs {
		t.Errorf("NormalizeGameRomfs = (%q,%v)", p, ok)
	}

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"Locations":{"GameFilesLocation":"` + filepath.ToSlash(dir) + `/data","ModsLocation":"` + filepath.ToSlash(dir) + `/data/mods"},
	          "GameVersion":"ffx","Platform":"nsw","GameExeLocation":"` + filepath.ToSlash(romfs) + `","LayoutVersion":3,"EnableMods":true,"Theme":"dark"}`
	if err := os.WriteFile(filepath.Join(dir, "config", "config.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &AppConfig{filePath: filepath.Join(dir, "config", "config.json")}
	if err := c.FromJson(); err != nil {
		t.Logf("FromJson: %v", err)
	}
	if got := c.GetPlatform(); got != common.PlatformNSW {
		t.Errorf("plataforma carregada = %s", got)
	}
	// O JSON guarda o caminho como veio (o app escreve a forma do seletor
	// nativo); a comparação ignora a diferença de separador.
	if got := c.GetGameExeLocation(); filepath.ToSlash(got) != filepath.ToSlash(romfs) {
		t.Errorf("GameExeLocation = %q, esperado %q", got, romfs)
	}
	// No NSW a árvore pristine é LOCAL (<app>/data/nsw): o dump NUNCA é o
	// caminho ativo — o container seria lido como árvore solta.
	got := c.GetLocation("GameFilesLocation")
	if got == "" {
		t.Error("GameFilesLocation vazio")
	} else {
		t.Logf("GameFilesLocation = %s", got)
		if filepath.Base(got) != common.PlatformNSW.String() {
			t.Errorf("GameFilesLocation = %q, esperado <app>/data/nsw", got)
		}
	}
}
