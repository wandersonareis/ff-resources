package steam

import (
	"fmt"
	"os"
)

// AppManifest é o subconjunto do appmanifest_<id>.acf que interessa.
type AppManifest struct {
	AppID      string
	Name       string
	InstallDir string
}

// ParseAppManifest lê o installdir do AppState.
func ParseAppManifest(text string) (AppManifest, error) {
	root, err := ParseKeyValues(text)
	if err != nil {
		return AppManifest{}, err
	}
	state := root.Child("AppState")
	if state == nil {
		state = root
	}
	manifest := AppManifest{
		AppID:      state.ValueOf("appid"),
		Name:       state.ValueOf("name"),
		InstallDir: state.ValueOf("installdir"),
	}
	if manifest.InstallDir == "" {
		return manifest, fmt.Errorf("steam: appmanifest sem installdir")
	}
	return manifest, nil
}

func readAppManifest(path string) (AppManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return AppManifest{}, err
	}
	return ParseAppManifest(string(data))
}
