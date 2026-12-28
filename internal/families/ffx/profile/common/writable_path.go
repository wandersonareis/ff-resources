package common

import (
	"errors"
	"path/filepath"
	"strings"
)

// ErrVbfImmutable sinaliza tentativa de gravar DENTRO de um container .vbf.
var ErrVbfImmutable = errors.New("container .vbf é somente leitura")

// withinDir informa se target está dentro de dir (ou é o próprio dir).
func withinDir(dir, target string) bool {
	if dir == "" {
		return false
	}
	root := filepath.Clean(strings.ToLower(dir))
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
