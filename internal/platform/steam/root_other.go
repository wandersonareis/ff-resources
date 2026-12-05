//go:build !windows && !linux && !darwin

package steam

func systemSteamRoots() []string {
	return nil
}
