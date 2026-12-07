package service

import "ffresources/internal/shared/progress"

// deps concentra o que é compartilhado pelos domínios da façade. Hoje é só o
// emitter de progresso: New() cria UMA instância e a injeta em texto, imagens
// e export, para que um lote longo emita eventos no mesmo canal.
//
// O zero value de Service continua válido (testes/CLI): os domínios recebem
// nil e os lotes viram no-op.
type deps struct {
	progress *progress.Emitter
}

func newDeps() deps {
	return deps{progress: progress.NewEmitter(notifyWarn)}
}
