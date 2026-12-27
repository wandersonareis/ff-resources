//go:build !linux && !server

package appupdater

// installSupportIssue é no-op fora do Linux: Windows e macOS mantêm o fluxo
// normal do updater do Wails.
func installSupportIssue() error { return nil }
