package filelist

import (
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
)

// InjectSourcesForTest coloca um índice de fontes no cache da part e devolve o
// cleanup. Existe para os testes de integração dos outros pacotes: sem o jogo
// instalado o cache real viria vazio.
func InjectSourcesForTest(part string, src *core.SourceIndex) func() {
	key := config.NormalizePart(part) + "|" + config.GameRoot(config.NormalizePart(part))
	sourcesMu.Lock()
	sourcesCache[key] = src
	sourcesMu.Unlock()
	return func() {
		sourcesMu.Lock()
		delete(sourcesCache, key)
		sourcesMu.Unlock()
	}
}
