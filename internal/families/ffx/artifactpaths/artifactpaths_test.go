package artifactpaths

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/testdata/ffx/tempdir"
)

func TestDefaultEventsJSONPathPrefersNewAndFallsBack(t *testing.T) {
	root := tempdir.TempDir(t)
	env := common.NewEnv(common.EnvConfig{Root: root, Platform: common.PlatformSteam, Version: common.GameVersionFFX, ModsEnabled: true})

	exports := env.ModsExportsDir()
	if err := os.MkdirAll(exports, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(exports, common.WithVersionSuffixFor("events_all_localizations.json", common.GameVersionFFX))
	if err := os.WriteFile(legacy, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := DefaultEventsJSONPath(env, common.GameVersionFFX)
	if err != nil {
		t.Fatalf("legacy fallback: %v", err)
	}
	if got != legacy {
		t.Fatalf("legacy = %q, quer %q", got, legacy)
	}

	current, err := common.ArtifactLanguageSuffix()
	if err != nil {
		t.Fatal(err)
	}
	// Canônico novo: plataforma (steam, o default do processo) por último,
	// antes da extensão — preferência sobre qualquer legado.
	newPath := filepath.Join(exports, "events_all_localizations"+current+"_ffx_steam.json")
	if err := os.WriteFile(newPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = DefaultEventsJSONPath(env, common.GameVersionFFX)
	if err != nil {
		t.Fatalf("new path: %v", err)
	}
	if got != newPath {
		t.Fatalf("new = %q, quer %q", got, newPath)
	}
}
