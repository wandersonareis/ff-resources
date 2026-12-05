// Package apppresence expõe a presença de um app em execução para outros
// processos da suíte. No Windows usa um mutex nomeado; no Linux/macOS usa um
// flock em um arquivo de lock. A presença é liberada pelo kernel quando o
// processo termina (inclusive em crash).
package apppresence

import "errors"

const (
	LauncherInstanceID = "com.ffresources.launcher"
	FFXInstanceID      = "com.ffresources.ffx"
	FF13InstanceID     = "com.ffresources.ff13"
)

// ErrAlreadyRunning indica que outro processo já mantém a presença do ID.
var ErrAlreadyRunning = errors.New("app já está em execução")

// Guard mantém a presença aberta. Feche no shutdown do app.
type Guard struct {
	release func() error
}

// Close libera a presença. Deve ser chamado no shutdown do app.
func (g *Guard) Close() error {
	if g == nil || g.release == nil {
		return nil
	}
	return g.release()
}

// cleanup remove artefatos de teste. Em produção o lock é liberado ao fechar;
// o arquivo pode permanecer, pois apenas o flock define "está rodando".
func cleanup(instanceID string) {
	cleanupImpl(instanceID)
}
