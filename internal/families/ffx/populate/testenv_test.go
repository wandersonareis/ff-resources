package populate

import "ffresources/internal/families/ffx/profile/common"

func testEnv(platform common.Platform) *common.Env {
	return common.NewEnv(common.EnvConfig{Platform: platform})
}
