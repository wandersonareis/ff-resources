//go:build windows

package steam

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func systemSteamRoots() []string {
	var out []string
	add := func(path string) {
		if strings.TrimSpace(path) != "" {
			out = append(out, path)
		}
	}

	if value, ok := readRegistryValue(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"); ok {
		add(value)
	}
	if value, ok := readRegistryValue(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamExe"); ok {
		add(filepath.Dir(value))
	}
	if value, ok := readRegistryValue(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"); ok {
		add(value)
	}
	if value, ok := readRegistryValue(registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath"); ok {
		add(value)
	}

	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if base := strings.TrimSpace(os.Getenv(env)); base != "" {
			add(filepath.Join(base, "Steam"))
		}
	}
	return out
}

func readRegistryValue(hive registry.Key, path, name string) (string, bool) {
	key, err := registry.OpenKey(hive, path, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer key.Close()

	value, _, err := key.GetStringValue(name)
	if err != nil || strings.TrimSpace(value) == "" {
		return "", false
	}
	return value, true
}
