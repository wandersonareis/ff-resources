package export

import "ffresources/internal/shared/progress"

// ExportService agrega as operações de export do White.
//
// O emitter de progresso é injetado pela façade; nil = sem progresso
// (testes e CLI), e os lotes viram no-op.
type ExportService struct {
	progress *progress.Emitter
}

// NewExportService monta o serviço com a ponte de progresso (pode ser nil).
func NewExportService(p *progress.Emitter) ExportService {
	return ExportService{progress: p}
}
