package text

import "ffresources/internal/shared/progress"

// TextService agrega as operações de text do White.
//
// O emitter de progresso é injetado pela façade; nil = sem progresso
// (testes e CLI), e os lotes viram no-op.
type TextService struct {
	progress *progress.Emitter
}

// NewTextService monta o serviço com a ponte de progresso (pode ser nil).
func NewTextService(p *progress.Emitter) TextService {
	return TextService{progress: p}
}
