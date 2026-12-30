package menu

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	whitecommon "ffresources/internal/families/white/profile/common"
	whiteservice "ffresources/internal/families/white/service"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestRefreshMultiMenuFollowsActivePlatformSource(t *testing.T) {
	root := t.TempDir()
	dataRoot := filepath.Join(root, "data")
	unit := filepath.Join(dataRoot, "steam", "part1", "txtres", "resident", "book", "txtres_us.ztr")
	if err := os.MkdirAll(filepath.Dir(unit), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unit, []byte("ztr"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := whitecommon.EnvConfig{
		Platform:        whitecommon.PlatformWin32,
		Part:            "part1",
		DataBaseRaw:     dataRoot,
		ModsBaseRaw:     filepath.Join(root, "mods"),
		ExportsRoot:     filepath.Join(root, "mods", "exports"),
		DefaultLanguage: "us",
		TargetLanguage:  "br",
	}
	controller := NewController(whiteservice.NewForEnv(whitecommon.NewEnv(cfg)))
	exportItem := application.NewMenuItem("Exportar multi-escopo…")
	importItem := application.NewMenuItem("Importar multi-escopo…")
	controller.exportMultiItem = exportItem
	controller.importMultiItem = importItem

	controller.RefreshMultiMenu()
	if !exportItem.Enabled() || !importItem.Enabled() {
		t.Fatalf("Steam com data válida deveria habilitar os dois itens: export=%v import=%v",
			exportItem.Enabled(), importItem.Enabled())
	}

	x360Cfg := cfg
	x360Cfg.Platform = whitecommon.PlatformX360
	controller = NewController(whiteservice.NewForEnv(whitecommon.NewEnv(x360Cfg)))
	controller.exportMultiItem = exportItem
	controller.importMultiItem = importItem
	controller.RefreshMultiMenu()
	if exportItem.Enabled() || importItem.Enabled() {
		t.Fatalf("Xbox 360 sem pasta/data deveria desabilitar os dois itens: export=%v import=%v",
			exportItem.Enabled(), importItem.Enabled())
	}
	if !strings.Contains(exportItem.Tooltip(), "Xbox 360") {
		t.Fatalf("tooltip = %q, quer motivo do Xbox 360", exportItem.Tooltip())
	}
}
