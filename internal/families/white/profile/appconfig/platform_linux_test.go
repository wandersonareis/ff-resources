//go:build linux

package appconfig

import (
	"path/filepath"
	"testing"
)

func TestPlatformBaseDirsLinux(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")

	if got, want := platformBaseDir(), filepath.Join(home, ".config", "ff-resources", "ff13"); got != want {
		t.Fatalf("platformBaseDir = %q, queria %q", got, want)
	}
	if got, want := platformDataBaseDir(), filepath.Join(home, ".local", "share", "ff-resources", "ff13"); got != want {
		t.Fatalf("platformDataBaseDir = %q, queria %q", got, want)
	}
	if got, want := execDir(), platformDataBaseDir(); got != want {
		t.Fatalf("execDir = %q, queria %q", got, want)
	}

	cfg := filepath.Join(home, "xdg-config")
	data := filepath.Join(home, "xdg-data")
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("XDG_DATA_HOME", data)
	if got, want := platformBaseDir(), filepath.Join(cfg, "ff-resources", "ff13"); got != want {
		t.Fatalf("platformBaseDir (XDG) = %q, queria %q", got, want)
	}
	if got, want := platformDataBaseDir(), filepath.Join(data, "ff-resources", "ff13"); got != want {
		t.Fatalf("platformDataBaseDir (XDG) = %q, queria %q", got, want)
	}
}
