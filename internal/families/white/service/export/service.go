package export

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/shared/progress"
)

// ExportService agrega as operações de export do White.
type ExportService struct {
	progress *progress.Emitter
	envFn    func() *common.Env
}

// NewExportService monta o serviço com a ponte de progresso (pode ser nil).
func NewExportService(p *progress.Emitter) ExportService {
	return ExportService{progress: p}
}

// SetEnvProvider injeta o provedor do Env da sessão.
func (s *ExportService) SetEnvProvider(fn func() *common.Env) { s.envFn = fn }

func (s ExportService) env() *common.Env {
	if s.envFn != nil {
		return s.envFn()
	}
	return config.LoadEnv()
}
