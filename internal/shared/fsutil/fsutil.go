// Package fsutil contém utilidades de filesystem neutras (sem jogo).
package fsutil

import (
	"fmt"
	"os"
	"strings"
)

// EnsureDirs garante que cada diretório exista, criando os pais. Caminhos
// vazios são ignorados; a operação é idempotente.
func EnsureDirs(dirs ...string) error {
	for _, dir := range dirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("criando %s: %w", dir, err)
		}
	}
	return nil
}
