package common

import "time"

// FileStamp é o carimbo físico de um binário: o que define o conteúdo no
// disco (caminho resolvido, tamanho, mtime).
type FileStamp struct {
	Path    string
	Size    int64
	ModTime time.Time
}
