package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/shared/progress"
)

// TextService agrega as operações de text do White.
type TextService struct {
	progress       *progress.Emitter
	envFn          func() *common.Env
	maxSearchFiles int
}

// NewTextService monta o serviço com a ponte de progresso (pode ser nil).
func NewTextService(p *progress.Emitter) TextService {
	return TextService{progress: p, maxSearchFiles: 100}
}

// SetMaxSearchFiles ajusta o limite de arquivos no resultado da busca
// (testes/diagnóstico; 0 mantém o default 100).
func (s *TextService) SetMaxSearchFiles(n int) { s.maxSearchFiles = n }

func (s TextService) maxSearchFilesOrDefault() int {
	if s.maxSearchFiles > 0 {
		return s.maxSearchFiles
	}
	return 100
}

// SetEnvProvider injeta o provedor do Env da sessão.
func (s *TextService) SetEnvProvider(fn func() *common.Env) { s.envFn = fn }

func (s TextService) env() *common.Env {
	if s.envFn != nil {
		return s.envFn()
	}
	return config.LoadEnv()
}
