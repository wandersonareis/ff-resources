package converter_test

import "ffresources/internal/families/ffx/profile/common"

func converterTestEnv() *common.Env {
	return common.NewEnv(common.EnvConfig{Version: common.GameVersionFFX})
}
