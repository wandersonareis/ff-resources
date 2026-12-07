package images

import "ffresources/internal/shared/progress"

// ImageService agrega as operações de images do White.
//
// O emitter de progresso é injetado pela façade; nil = sem progresso
// (testes e CLI), e os lotes viram no-op.
type ImageService struct {
	progress *progress.Emitter
}

// NewImageService monta o serviço com a ponte de progresso (pode ser nil).
func NewImageService(p *progress.Emitter) ImageService {
	return ImageService{progress: p}
}
