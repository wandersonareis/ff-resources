package core

import "path/filepath"

// IndexNameOf devolve o nome do arquivo do índice (o embutido usa o caminho
// virtual dentro do container do pai).
func IndexNameOf(idx *FilelistIndex) string {
	if idx.Virtual != "" {
		return filepath.Base(filepath.ToSlash(idx.Virtual))
	}
	return filepath.Base(filepath.ToSlash(idx.Path))
}
