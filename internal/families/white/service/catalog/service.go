package catalog

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
)

// CatalogService serve o catálogo de tags do editor de texto.
type CatalogService struct {
	envFn func() *common.Env
}

// SetEnvProvider injeta o provedor do Env da sessão.
func (s *CatalogService) SetEnvProvider(fn func() *common.Env) { s.envFn = fn }

func (s CatalogService) env() *common.Env {
	if s.envFn != nil {
		return s.envFn()
	}
	return config.LoadEnv()
}
