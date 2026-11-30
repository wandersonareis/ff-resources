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
	prev := common.GameFilesRoot
	common.GameFilesRoot = root
	t.Cleanup(func() { common.GameFilesRoot = prev })

	edits := filepath.Join(root, common.ModsFolder, "edits")
	if err := os.MkdirAll(edits, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(edits, common.WithVersionSuffixFor("events_all_localizations.json", common.GameVersionFFX))
	if err := os.WriteFile(legacy, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := DefaultEventsJSONPath(common.GameVersionFFX)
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
	newPath := filepath.Join(edits, common.WithVersionSuffixFor("events_all_localizations"+current+".json", common.GameVersionFFX))
	if err := os.WriteFile(newPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = DefaultEventsJSONPath(common.GameVersionFFX)
	if err != nil {
		t.Fatalf("new path: %v", err)
	}
	if got != newPath {
		t.Fatalf("new = %q, quer %q", got, newPath)
	}
}
