// Package dataoverlay implementa a leitura em camadas ordenadas de diretórios
// de dados: a primeira raiz que tem o caminho vence e as seguintes só
// complementam o que falta (ex.: data/<plataforma> → data/common).
//
// A lógica é neutra de jogo/família: as raízes são diretórios comuns com o
// mesmo layout interno. Raízes ausentes são ignoradas (sem erro e sem criar
// diretório), e a comparação de caminhos para deduplicação é sem caixa.
package dataoverlay

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Overlay é uma lista ordenada de raízes de mesmo layout (prioridade =
// ordem). A primeira raiz é a de maior precedência.
type Overlay struct {
	roots []string
}

// New limpa, descarta vazios e deduplica (sem caixa) preservando a ordem.
func New(roots ...string) *Overlay {
	o := &Overlay{roots: make([]string, 0, len(roots))}
	seen := map[string]bool{}
	for _, root := range roots {
		root = strings.TrimSpace(root)
		if root == "" {
			continue
		}
		root = filepath.Clean(root)
		key := strings.ToLower(root)
		if seen[key] {
			continue
		}
		seen[key] = true
		o.roots = append(o.roots, root)
	}
	return o
}

// Roots devolve as raízes ordenadas (cópia).
func (o *Overlay) Roots() []string {
	if o == nil {
		return nil
	}
	return append([]string(nil), o.roots...)
}

// Len é o total de raízes não vazias.
func (o *Overlay) Len() int {
	if o == nil {
		return 0
	}
	return len(o.roots)
}

// Entry descreve um arquivo/diretório localizado numa das raízes.
type Entry struct {
	Rel   string // relativo à raiz, com "/"
	Abs   string // caminho absoluto/limpo no disco
	Root  string // raiz de origem
	Name  string
	IsDir bool
	Size  int64
}

// cleanRel normaliza um caminho relativo com "/" e sem barra inicial.
func cleanRel(rel string) string {
	rel = filepath.ToSlash(strings.TrimSpace(rel))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "." {
		return ""
	}
	return rel
}

// absIn monta root/rel recusando caminhos que escapam da raiz.
func absIn(root, rel string) (string, bool) {
	if rel == "" {
		return root, true
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "" || part == "." || part == ".." {
			return "", false
		}
	}
	target := filepath.Join(root, filepath.FromSlash(rel))
	back, err := filepath.Rel(root, target)
	if err != nil || back == ".." || strings.HasPrefix(back, ".."+string(filepath.Separator)) {
		return "", false
	}
	return target, true
}

// File procura o primeiro arquivo regular rel nas raízes (ordem de
// precedência). Diretório com o nome do arquivo não conta.
func (o *Overlay) File(rel string) (Entry, bool) {
	if o == nil {
		return Entry{}, false
	}
	rel = cleanRel(rel)
	if rel == "" {
		return Entry{}, false
	}
	for _, root := range o.roots {
		abs, ok := absIn(root, rel)
		if !ok {
			continue
		}
		st, err := os.Stat(abs)
		if err != nil || st.IsDir() {
			continue
		}
		return Entry{Rel: rel, Abs: abs, Root: root, Name: filepath.Base(abs), Size: st.Size()}, true
	}
	return Entry{}, false
}

// ReadFile lê o conteúdo do primeiro arquivo rel (mesma precedência de File).
func (o *Overlay) ReadFile(rel string) ([]byte, Entry, error) {
	entry, ok := o.File(rel)
	if !ok {
		return nil, Entry{}, fs.ErrNotExist
	}
	data, err := os.ReadFile(entry.Abs)
	if err != nil {
		return nil, Entry{}, err
	}
	return data, entry, nil
}

// Stat devolve o info do primeiro caminho rel (arquivo ou diretório) que
// existe nas raízes.
func (o *Overlay) Stat(rel string) (os.FileInfo, string, bool) {
	if o == nil {
		return nil, "", false
	}
	rel = cleanRel(rel)
	for _, root := range o.roots {
		abs, ok := absIn(root, rel)
		if !ok {
			continue
		}
		st, err := os.Stat(abs)
		if err == nil {
			return st, root, true
		}
	}
	return nil, "", false
}

// ReadDir lista os filhos de rel mesclando as raízes: entradas da raiz de
// maior precedência vencem pelo nome sem caixa; as demais são anexadas. Se
// nenhuma raiz tiver o diretório devolve fs.ErrNotExist.
func (o *Overlay) ReadDir(rel string) ([]Entry, error) {
	if o == nil {
		return nil, fs.ErrNotExist
	}
	rel = cleanRel(rel)
	byName := map[string]Entry{}
	foundDir := false
	for _, root := range o.roots {
		abs, ok := absIn(root, rel)
		if !ok {
			continue
		}
		ents, err := os.ReadDir(abs)
		if err != nil {
			continue
		}
		foundDir = true
		for _, de := range ents {
			key := strings.ToLower(de.Name())
			if _, exists := byName[key]; exists {
				continue
			}
			entryRel := de.Name()
			if rel != "" {
				entryRel = rel + "/" + de.Name()
			}
			entryAbs := filepath.Join(abs, de.Name())
			var size int64
			if !de.IsDir() {
				if info, ierr := de.Info(); ierr == nil {
					size = info.Size()
				}
			}
			byName[key] = Entry{
				Rel:   entryRel,
				Abs:   entryAbs,
				Root:  root,
				Name:  de.Name(),
				IsDir: de.IsDir(),
				Size:  size,
			}
		}
	}
	if !foundDir {
		return nil, fs.ErrNotExist
	}
	out := make([]Entry, 0, len(byName))
	for _, e := range byName {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// WalkFiles percorre os ARQUIVOS sob rel (ou a raiz inteira, rel vazio) em
// todas as raízes, com dedupe sem caixa e precedência pela ordem. O callback
// recebe cada arquivo uma única vez, em ordem de caminho relativo.
func (o *Overlay) WalkFiles(rel string, fn func(Entry) error) error {
	if o == nil {
		return nil
	}
	rel = cleanRel(rel)
	seen := map[string]bool{}
	var out []Entry
	for _, root := range o.roots {
		base, ok := absIn(root, rel)
		if !ok {
			continue
		}
		st, err := os.Stat(base)
		if err != nil || !st.IsDir() {
			continue
		}
		_ = filepath.WalkDir(base, func(abs string, d fs.DirEntry, werr error) error {
			if werr != nil || d == nil || d.IsDir() {
				return nil
			}
			relAbs, rerr := filepath.Rel(base, abs)
			if rerr != nil {
				return nil
			}
			fileRel := filepath.ToSlash(relAbs)
			if rel != "" {
				fileRel = rel + "/" + fileRel
			}
			key := strings.ToLower(fileRel)
			if seen[key] {
				return nil
			}
			seen[key] = true
			var size int64
			if info, ierr := d.Info(); ierr == nil {
				size = info.Size()
			}
			out = append(out, Entry{
				Rel:  fileRel,
				Abs:  abs,
				Root: root,
				Name: d.Name(),
				Size: size,
			})
			return nil
		})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Rel) < strings.ToLower(out[j].Rel) })
	for _, e := range out {
		if err := fn(e); err != nil {
			if errors.Is(err, fs.SkipAll) {
				return nil
			}
			return err
		}
	}
	return nil
}
