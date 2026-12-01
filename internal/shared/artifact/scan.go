package formatters

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/shared/dto"
)

// TextFormats é a ordem canônica dos formatos de texto suportados pelo
// import/export. A UI usa a mesma ordem no seletor.
var TextFormats = []string{"json", "strings", "csv", "xlsx", "po"}

// IsTextFormat diz se a extensão (com ou sem ponto) é um formato de texto
// suportado.
func IsTextFormat(ext string) bool {
	ext = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
	for _, f := range TextFormats {
		if f == ext {
			return true
		}
	}
	return false
}

// TextArtifact é um arquivo de texto encontrado na RAIZ de uma varredura.
type TextArtifact struct {
	// Rel é o nome do arquivo (a varredura é rasa; não há subpasta).
	Rel  string
	Path string
	Info os.FileInfo
}

// ListTextArtifacts lista SOMENTE os arquivos de texto no topo de root.
// Subpastas são ignoradas: a convenção é translated/text (FFX) ou
// translated/text/<part> (FF13), sem níveis extras. Raiz inexistente = lote
// vazio.
func ListTextArtifacts(root string) ([]TextArtifact, error) {
	if strings.TrimSpace(root) == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]TextArtifact, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue // subpasta ignorada por definição
		}
		if !IsTextFormat(filepath.Ext(entry.Name())) {
			continue
		}
		info, ierr := entry.Info()
		if ierr != nil {
			continue
		}
		out = append(out, TextArtifact{
			Rel:  entry.Name(),
			Path: filepath.Join(root, entry.Name()),
			Info: info,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Rel) < strings.ToLower(out[j].Rel)
	})
	return out, nil
}

// DetectTextFormats conta os formatos de texto no topo de root, SEM parsear
// os arquivos. Subpastas são ignoradas. O root é sempre parâmetro: o pacote
// compartilhado não conhece translated/, parts, versões nem jogos.
func DetectTextFormats(root string) ([]dto.BulkTextFormat, error) {
	artifacts, err := ListTextArtifacts(root)
	if err != nil {
		return nil, err
	}
	type acc struct {
		files  int
		newest int64
	}
	by := map[string]*acc{}
	for _, artifact := range artifacts {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(artifact.Rel)), ".")
		a := by[ext]
		if a == nil {
			a = &acc{}
			by[ext] = a
		}
		a.files++
		if mt := artifact.Info.ModTime().Unix(); mt > a.newest {
			a.newest = mt
		}
	}
	out := make([]dto.BulkTextFormat, 0, len(by))
	for _, format := range TextFormats {
		if a := by[format]; a != nil && a.files > 0 {
			out = append(out, dto.BulkTextFormat{
				Format: format,
				Files:  a.files,
				Newest: a.newest,
			})
		}
	}
	return out, nil
}
