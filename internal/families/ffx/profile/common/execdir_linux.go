//go:build linux

package common

import (
	"os"
	"path/filepath"
)

// GetExecDir no Linux aponta para a pasta gravavel do usuario, pois o
// diretorio do executavel costuma ser read-only (AppImage/.deb). Respeita
// XDG_DATA_HOME; sem ele usa ~/.local/share.
func GetExecDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		exePath, _ := os.Executable()
		return filepath.Dir(exePath)
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataHome, "ff-resources", "ffx")
}
