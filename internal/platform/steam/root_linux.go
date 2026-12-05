//go:build linux

package steam

import (
	"os"
	"path/filepath"
)

func systemSteamRoots() []string {
	home, _ := os.UserHomeDir()
	var out []string

	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		out = append(out, filepath.Join(xdg, "Steam"))
	}
	if home != "" {
		out = append(out,
			filepath.Join(home, ".steam", "steam"),
			filepath.Join(home, ".steam", "root"),
			filepath.Join(home, ".local", "share", "Steam"),
			filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
			filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", "data", "Steam"),
		)
	}
	return out
}
