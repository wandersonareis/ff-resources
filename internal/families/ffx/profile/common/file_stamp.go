package common

import "time"

// FileStamp é o carimbo físico de um binário: o que define o conteúdo no
// disco (caminho resolvido, tamanho, mtime). O auto-reload dos formatos usa
// a comparação de carimbos para detectar binário modificado externamente
// (tradução copiada/editada manualmente em mods/) e recarregar na próxima
// leitura, sem reiniciar o app.
type FileStamp struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// StampFileFrom carimba o caminho relativo ao GameFilesRoot resolvido na
// árvore indicada. ok=false quando o arquivo não existe (ou erro de stat) —
// o chamador trata ausência como "sem carimbo".
func StampFileFrom(rel string, src FileSource) (FileStamp, bool) {
	acc, err := NewFileAccessorFrom(rel, src)
	if err != nil || !acc.Exists {
		return FileStamp{}, false
	}
	return FileStamp{
		Path:    acc.ResolvedPath,
		Size:    acc.Size,
		ModTime: acc.Info.ModTime(),
	}, true
}

// StampFile é StampFileFrom na árvore preferida (mods-first) — a mesma
// resolução da leitura normal dos formatos.
func StampFile(rel string) (FileStamp, bool) {
	return StampFileFrom(rel, SourcePreferred)
}
