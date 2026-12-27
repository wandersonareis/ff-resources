//go:build linux

package config

import (
	"path/filepath"
	"testing"
)

func TestDefaultDataDirLinux(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("FF_RESOURCES_DATA", "")
	t.Setenv("FF_RESOURCES_MODS", "")

	wantData := filepath.Join(home, ".local", "share", "ff-resources", "ff13", "data")
	data, err := rawRoot("data")
	if err != nil {
		t.Fatalf("rawRoot(data): %v", err)
	}
	if data != wantData {
		t.Fatalf("rawRoot(data) = %q, queria %q", data, wantData)
	}
	mods, err := rawRoot("mods")
	if err != nil {
		t.Fatalf("rawRoot(mods): %v", err)
	}
	if want := filepath.Join(wantData, "mods"); mods != want {
		t.Fatalf("rawRoot(mods) = %q, queria %q", mods, want)
	}

	xdg := filepath.Join(home, "xdg-data")
	t.Setenv("XDG_DATA_HOME", xdg)
	wantData = filepath.Join(xdg, "ff-resources", "ff13", "data")
	data, err = rawRoot("data")
	if err != nil {
		t.Fatalf("rawRoot(data, XDG): %v", err)
	}
	if data != wantData {
		t.Fatalf("rawRoot(data, XDG) = %q, queria %q", data, wantData)
	}
}
