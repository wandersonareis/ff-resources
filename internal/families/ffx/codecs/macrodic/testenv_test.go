package macrodic_test

import (
	"ffresources/internal/families/ffx/profile/common"
)

func macroTestEnv(version common.GameVersion) *common.Env {
	return common.NewEnv(common.EnvConfig{Version: version})
}
