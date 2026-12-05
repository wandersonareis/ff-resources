//go:build darwin

package steam

import (
	"os"
	"path/filepath"
)

func systemSteamRoots() []string {
	home, _ := os.UserHomeDir()
	if home == "" {
		return nil
	}
	return []string{filepath.Join(home, "Library", "Application Support", "Steam")}
}
