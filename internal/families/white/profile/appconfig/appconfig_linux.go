//go:build linux

package appconfig

import (
	"os"
	"path/filepath"
)

// platformBaseDir devolve a pasta de configuracao do usuario no Linux
// (XDG_CONFIG_HOME ou ~/.config), em vez da pasta do executavel (que no
// AppImage/.deb e read-only).
func platformBaseDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(home, ".config")
	}
	return filepath.Join(configHome, "ff-resources", "ff13")
}

// platformDataBaseDir devolve a raiz de dados no Linux (XDG_DATA_HOME ou
// ~/.local/share, mesma base usada por profile/config.defaultDataDir), onde o
// layout data/ e mods/ e gravavel.
func platformDataBaseDir() string {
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
