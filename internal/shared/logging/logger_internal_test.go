package loggingService

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLogDirectoryFallsBackToUserCache(t *testing.T) {
	root := t.TempDir()
	primary := filepath.Join(root, "arquivo-nao-dir")
	if err := os.WriteFile(primary, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(root, "cache")
	previousCache := userCacheDir
	userCacheDir = func() (string, error) { return cache, nil }
	t.Cleanup(func() {
		closeFiles()
		userCacheDir = previousCache
	})

	ResetForTest(primary)
	Info("fallback")
	want := filepath.Join(cache, "ff-resources", "logs", "ffx")
	if got := LogDir(); got != want {
		t.Fatalf("LogDir = %q, queria %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(want, logFilesInDir(want))); err != nil {
		t.Fatalf("arquivo de log ausente no fallback: %v", err)
	}
}

func logFilesInDir(dir string) string {
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if !entry.IsDir() && len(entry.Name()) > 4 && entry.Name()[len(entry.Name())-4:] == ".log" {
			return entry.Name()
		}
	}
	return ""
}
