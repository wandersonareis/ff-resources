package common

import (
	"path/filepath"
	"strings"
	"sync"
)

// WriteRecord é UMA tentativa de gravação observada: o destino, os bytes e o
// erro (nil = gravado).
type WriteRecord struct {
	Path  string
	Bytes int
	Err   error
}

type writeRecorder struct {
	mu    sync.Mutex
	stack [][]WriteRecord
}

func recorderFor(e *Env) *writeRecorder {
	return StoreFor(e, "writeRecorder", func() *writeRecorder { return &writeRecorder{} })
}

func (e *Env) recordWrites(fn func()) (records []WriteRecord) {
	rec := recorderFor(e)
	rec.mu.Lock()
	rec.stack = append(rec.stack, nil)
	idx := len(rec.stack) - 1
	rec.mu.Unlock()

	defer func() {
		rec.mu.Lock()
		records = rec.stack[idx]
		rec.stack = append(rec.stack[:idx], rec.stack[idx+1:]...)
		rec.mu.Unlock()
	}()

	fn()
	return nil
}

func (e *Env) deliverWrite(wr WriteRecord) {
	rec := recorderFor(e)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	for i := range rec.stack {
		rec.stack[i] = append(rec.stack[i], wr)
	}
}

// trimPathPrefix corta prefix de path quando casa (componente inteiro, não
// um prefixo de nome) e devolve o resto sem separador inicial.
func trimPathPrefix(path, prefix string) (string, bool) {
	if len(path) < len(prefix) || !strings.EqualFold(path[:len(prefix)], prefix) {
		return "", false
	}
	rest := path[len(prefix):]
	if rest == "" {
		return "", true
	}
	if rest[0] != filepath.Separator && rest[0] != '/' {
		return "", false
	}
	return strings.TrimLeft(rest, `/\`), true
}
