//go:build linux

package common

import (
	"path/filepath"
	"testing"
)

func TestGetExecDirLinuxUsaXDG(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")

	want := filepath.Join(home, ".local", "share", "ff-resources", "ffx")
	if got := GetExecDir(); got != want {
		t.Fatalf("GetExecDir (default) = %q, queria %q", got, want)
	}

	xdg := filepath.Join(home, "xdg-data")
	t.Setenv("XDG_DATA_HOME", xdg)
	want = filepath.Join(xdg, "ff-resources", "ffx")
	if got := GetExecDir(); got != want {
		t.Fatalf("GetExecDir (XDG_DATA_HOME) = %q, queria %q", got, want)
	}
}
