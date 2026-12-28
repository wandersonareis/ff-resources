package services

import (
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	formatters "ffresources/internal/shared/artifact"
)

func newTestEnv(t *testing.T, cfg common.EnvConfig) *common.Env {
	t.Helper()
	env := common.NewEnv(cfg)
	t.Cleanup(env.Close)
	t.Cleanup(func() { CloseVbfArchives(env) })
	return env
}

func envWithMods(t *testing.T, env *common.Env, enabled bool) *common.Env {
	t.Helper()
	cfg := env.Config()
	cfg.ModsEnabled = enabled
	return newTestEnv(t, cfg)
}

func newSvcTestEnv(root string, platform common.Platform, version common.GameVersion, modsEnabled bool) *common.Env {
	return common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    platform,
		Version:     version,
		ModsEnabled: modsEnabled,
	})
}

func testArtifactOptions() formatters.Options {
	return newSvcTestEnv("", common.PlatformSteam, common.GameVersionFFX, true).ArtifactOptions(nil)
}

func testTextArtifactOptions(version common.GameVersion) formatters.Options {
	return newSvcTestEnv("", common.PlatformSteam, version, true).TextArtifactOptions(version, nil)
}

func envWithRoot(t *testing.T, env *common.Env, root string) *common.Env {
	t.Helper()
	cfg := env.Config()
	cfg.Root = root
	return newTestEnv(t, cfg)
}

func envWithPlatform(t *testing.T, env *common.Env, platform common.Platform) *common.Env {
	t.Helper()
	cfg := env.Config()
	cfg.Platform = platform
	return newTestEnv(t, cfg)
}

func envWithGameExe(t *testing.T, env *common.Env, exe string) *common.Env {
	t.Helper()
	cfg := env.Config()
	cfg.GameExeLocation = exe
	return newTestEnv(t, cfg)
}
