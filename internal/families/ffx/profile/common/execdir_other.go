//go:build !linux

package common

import (
	"os"
	"path/filepath"
)

func GetExecDir() string {
	exePath, _ := os.Executable()
	return filepath.Dir(exePath)
}
