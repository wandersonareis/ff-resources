package chunkmap

import "ffresources/internal/families/ffx/profile/common"

func chunkTestEnv(version common.GameVersion) *common.Env {
	return common.NewEnv(common.EnvConfig{Version: version})
}
