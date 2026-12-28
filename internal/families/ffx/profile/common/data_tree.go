package common

import (
	"io/fs"
	"path/filepath"
)

// DataPlatformDir devolve <exec>/data/<plataforma>.
func DataPlatformDir(platform Platform) string {
	return filepath.Join(GetExecDir(), DirData, platform.String())
}

// DirHasFiles informa se dir tem ao menos um ARQUIVO (recursivo, parando na
// primeira ocorrência). Diretório inexistente ou só com subpastas vazias
// devolve false.
func DirHasFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d == nil {
			return nil
		}
		if !d.IsDir() {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}
