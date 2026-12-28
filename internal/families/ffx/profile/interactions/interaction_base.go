package interactions

import (
	"fmt"
	"path/filepath"
	"strings"
)

type interactionBase struct {
	targetDir string
	config    ISetAppConfig
	configKey string
}

func (e *interactionBase) GetTargetDirectory() string {
	return e.targetDir
}

// seedTargetDirectory carrega o caminho no snapshot (sem persistir nem
// criar diretórios): vazio continua vazio - nunca vira o cwd via Abs("").
func (e *interactionBase) seedTargetDirectory(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		e.targetDir = ""
		return
	}
	if abs, err := filepath.Abs(path); err == nil {
		e.targetDir = abs
		return
	}
	e.targetDir = path
}

func (e *interactionBase) SetTargetDirectory(path string) error {
	fullPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("error when obtaining the absolute path: %v", err)
	}

	e.targetDir = fullPath

	if e.config != nil {
		e.config.SetLocation(e.configKey, fullPath)
	}

	return nil
}
