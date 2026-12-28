package event_test

import "ffresources/internal/families/ffx/profile/common"

func eventTestEnv(version common.GameVersion) *common.Env {
	return common.NewEnv(common.EnvConfig{Version: version})
}

func eventTestEnvAt(root string, version common.GameVersion) *common.Env {
	return common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    common.PlatformSteam,
		Version:     version,
		ModsEnabled: true,
	})
}
