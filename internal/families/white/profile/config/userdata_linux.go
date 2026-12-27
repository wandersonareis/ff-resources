//go:build linux

package config

import (
	"os"
	"path/filepath"
)

// userDataBase devolve a raiz XDG de dados do FF13 no Linux. O executavel
// instalado por .deb/AppImage vive em diretorio read-only.
func userDataBase() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataHome, "ff-resources", "ff13")
}
