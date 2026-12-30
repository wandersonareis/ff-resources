package menu

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	ffxcommon "ffresources/internal/families/ffx/profile/common"
	ffxservices "ffresources/internal/families/ffx/service"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestRefreshMultiMenuFollowsActivePlatformSource(t *testing.T) {
	root := t.TempDir()
	steamTree := filepath.Join(root, "steam")
	if err := os.MkdirAll(filepath.Join(steamTree, "ffx_ps2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(steamTree, "ffx_ps2", "marker.bin"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	modsRoot := filepath.Join(root, "mods")
	exportsRoot := filepath.Join(modsRoot, "exports")
	env := ffxcommon.NewEnv(ffxcommon.EnvConfig{
		Platform:    ffxcommon.PlatformSteam,
		Version:     ffxcommon.GameVersionFFX,
		ModsEnabled: true,
		ModsRoot:    modsRoot,
		ExportsRoot: exportsRoot,
		PlatformLocations: map[string]string{
			ffxcommon.PlatformSteam.String(): steamTree,
		},
	})
	controller := NewController(ffxservices.NewMetadataServiceForEnv(env, nil))
	exportItem := application.NewMenuItem("Exportar multi-escopo…")
	importItem := application.NewMenuItem("Importar multi-escopo…")
	controller.exportMultiItem = exportItem
	controller.importMultiItem = importItem

	controller.RefreshMultiMenu()
	if !exportItem.Enabled() || !importItem.Enabled() {
		t.Fatalf("Steam com árvore válida deveria habilitar os dois itens: export=%v import=%v",
			exportItem.Enabled(), importItem.Enabled())
	}

	ps3Env := ffxcommon.NewEnv(ffxcommon.EnvConfig{
		Platform:    ffxcommon.PlatformPS3,
		Version:     ffxcommon.GameVersionFFX,
		ModsEnabled: true,
		ModsRoot:    modsRoot,
		ExportsRoot: exportsRoot,
		PlatformLocations: map[string]string{
			ffxcommon.PlatformSteam.String(): steamTree,
		},
	})
	controller = NewController(ffxservices.NewMetadataServiceForEnv(ps3Env, nil))
	controller.exportMultiItem = exportItem
	controller.importMultiItem = importItem
	controller.RefreshMultiMenu()
	if exportItem.Enabled() || importItem.Enabled() {
		t.Fatalf("PS3 sem fonte deveria desabilitar os dois itens: export=%v import=%v",
			exportItem.Enabled(), importItem.Enabled())
	}
	if !strings.Contains(exportItem.Tooltip(), "fonte não configurada") {
		t.Fatalf("tooltip = %q, quer motivo de fonte não configurada", exportItem.Tooltip())
	}
}
