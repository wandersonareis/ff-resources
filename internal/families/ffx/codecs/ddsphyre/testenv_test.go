package ddsphyre

import "ffresources/internal/families/ffx/profile/common"

func ddsTestEnv(root string, modsEnabled bool) *common.Env {
	return ddsTestEnvFor(root, common.GameVersionFFX, modsEnabled)
}

func ddsTestEnvFor(root string, version common.GameVersion, modsEnabled bool) *common.Env {
	return common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    common.PlatformSteam,
		Version:     version,
		ModsEnabled: modsEnabled,
	})
}

func envWithMods(env *common.Env, enabled bool) *common.Env {
	cfg := env.Config()
	cfg.ModsEnabled = enabled
	return common.NewEnv(cfg)
}
