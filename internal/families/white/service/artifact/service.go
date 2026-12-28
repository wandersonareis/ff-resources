package artifact

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
)

// ArtifactService opera os artefatos de importação (dedupe/dupe).
type ArtifactService struct {
	envFn func() *common.Env
}

// SetEnvProvider injeta o provedor do Env da sessão.
func (s *ArtifactService) SetEnvProvider(fn func() *common.Env) { s.envFn = fn }

func (s ArtifactService) env() *common.Env {
	if s.envFn != nil {
		return s.envFn()
	}
	return config.LoadEnv()
}
