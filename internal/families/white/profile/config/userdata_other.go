//go:build !linux

package config

// userDataBase mantém o layout histórico (<exe>/data) fora do Linux.
func userDataBase() string {
	return ""
}
