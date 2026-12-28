package common

import "errors"

// ErrVbfMissing é devolvido ao ler um arquivo que não está no overlay.
var ErrVbfMissing = errors.New("arquivo não disponível no .vbf")
