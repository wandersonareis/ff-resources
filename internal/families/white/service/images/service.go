package images

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/shared/progress"
)

// ImageService agrega as operações de images do White.
type ImageService struct {
	progress *progress.Emitter
	envFn    func() *common.Env
}

// NewImageService monta o serviço com a ponte de progresso (pode ser nil).
func NewImageService(p *progress.Emitter) ImageService {
	return ImageService{progress: p}
}

// SetEnvProvider injeta o provedor do Env da sessão.
func (s *ImageService) SetEnvProvider(fn func() *common.Env) { s.envFn = fn }

func (s ImageService) env() *common.Env {
	if s.envFn != nil {
		return s.envFn()
	}
	return config.LoadEnv()
}
