package chunkmap_test

import "ffresources/internal/families/ffx/profile/common"

func chunkmapTestEnv(version common.GameVersion) *common.Env {
	return common.NewEnv(common.EnvConfig{Version: version})
}
