//go:build server

package apppresence

// No modo server não há presença de desktop: vários processos podem servir
// instâncias independentes.
func Acquire(instanceID string) (*Guard, error) { return &Guard{}, nil }

func IsRunning(instanceID string) bool { return false }

func cleanupImpl(instanceID string) {}
