package builders_test

import "ffresources/internal/families/ffx/profile/common"

func testEnv(version common.GameVersion) *common.Env {
	return common.NewEnv(common.EnvConfig{Version: version})
}
