// Pré-carga de versões em background: após a aba visualizada concluir a
// carga, as demais versões são aquecidas UMA A UMA (I/O de disco serial,
// sem disputa) para que a troca de aba caia no caminho rápido.
//
// Regras:
//   - idempotente: versão já pré-cargada (nesta árvore) é pulada;
//   - invalidação: GameFilesLocation novo zera o Set e ABORTA a fila
//     (a geração da árvore muda — o aquecimento serviu para a árvore
//     anterior);
//   - sem barra de progresso: é background, o tradutor nem vê; o registro
//     fica no arquivo de diagnóstico.
package services

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/logging"
)

func markPreloaded(env *common.Env, version common.GameVersion) (first bool) {
	state := stateFor(env)
	key := version.String()
	state.preloadMu.Lock()
	defer state.preloadMu.Unlock()
	if state.preloadedVersions[key] {
		return false
	}
	state.preloadedVersions[key] = true
	return true
}

// PreloadVersions aquece as versões indicadas em uma goroutine worker,
// sequencialmente. Chamada duplicada ignora as versões já aquecidas.
func (s *MetadataService) PreloadVersions(versions []common.GameVersion) {
	env := s.env()
	if env == nil {
		return
	}
	go func() {
		state := stateFor(env)
		gen := state.treeGeneration.Load()
		for _, version := range versions {
			if state.treeGeneration.Load() != gen {
				loggingService.Info("pré-carga abortada: a árvore de gamefiles mudou no meio")
				return
			}
			if err := s.preloadVersion(env, version, gen); err != nil {
				loggingService.Warn("pré-carga %s falhou", version)
			}
		}
	}()
}

// preloadVersion aquece UMA versão: store de eventos + inventário de cada
// kind + a ordem global dos ponteiros dos kinds dedupados (a passagem
// pesada de normalize — lê os originais dos arquivos traduzidos). gen é a
// geração da árvore capturada no início da fila: se mudar no meio, aborta.
func (s *MetadataService) preloadVersion(env *common.Env, version common.GameVersion, gen int64) error {
	if !markPreloaded(env, version) {
		return nil
	}
	if err := ensureVersionReady(env, version); err != nil {
		return err
	}
	if err := s.ensureEventsLoaded(env, version); err != nil {
		return err
	}
	state := stateFor(env)
	// KindImages fica de fora: não tem store nem coleção para aquecer — é
	// um walk do disco por ListEntries, e o walk não é memoizado.
	for _, kind := range []string{KindEvents, KindObjects, KindMacro, KindLockit, KindHelp} {
		if state.treeGeneration.Load() != gen {
			// A árvore mudou no meio da fila: os caches aquecidos serviam
			// à árvore anterior — aborta sem tocar no estado novo.
			return nil
		}
		if _, err := s.ListEntries(kind, version); err != nil {
			// kind sem árvore na versão (help/macro p/ lastmiss): segue.
			loggingService.Verbose("pré-carga %s/%s sem entries: %v", kind, version, err)
		}
	}
	for kind := range dedupViewKinds {
		if _, err := s.rawViewOf(env, kind, version); err != nil {
			loggingService.Verbose("pré-carga %s/%s sem view dedupada: %v", kind, version, err)
		}
	}
	loggingService.Info("pré-carga %s concluída — trocar de aba carrega do cache", version)
	return nil
}
