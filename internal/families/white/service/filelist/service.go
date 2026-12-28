package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
)

// FilelistService agrega as operações de filelist do White.
type FilelistService struct {
	envFn func() *common.Env
}

// SetEnvProvider injeta o provedor do Env da sessão.
func (s *FilelistService) SetEnvProvider(fn func() *common.Env) { s.envFn = fn }

func (s FilelistService) env() *common.Env {
	if s.envFn != nil {
		return s.envFn()
	}
	return config.LoadEnv()
}
