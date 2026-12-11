//go:build !windows

package appconfig

import "os"

// fileAttributeReparsePoint fora do Windows: só o ModeSymlink do Go informa
// link, e ele já é coito por isReparsePoint antes desta chamada.
func fileAttributeReparsePoint(info os.FileInfo) bool {
	_ = info
	return false
}