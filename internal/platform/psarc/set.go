package psarc

// SET MULTI-ARCHIVE — o PS4 não tem um FFX_Data.psarc: a árvore é dividida em
// FFX_Data_P1..P13 (e FFX-2_Data_P1..P8). O Set abre as partes na ordem
// natural e responde como um archive só: nomes/diretórios são a UNIÃO dos
// índices e a primeira parte que declara um nome vence.
//
// O PS3 continua usando um Set de uma parte só (mesmo caminho de código), e
// a leitura nunca depende de qual parte contém o arquivo: o índice
// achatado guarda o archive dono de cada entrada.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// PartError descreve uma parte que não pôde ser aberta (arquivo vazio,
// header inválido, arquivo truncado). O Set segue com as demais.
type PartError struct {
	Path string
	Err  error
}

func (e PartError) Error() string { return fmt.Sprintf("%s: %v", e.Path, e.Err) }

// Set é um conjunto ordenado de PSARC lido como uma árvore só.
type Set struct {
	archives []*Archive
	paths    []string
	skipped  []PartError

	entries []Entry
	owners  []*Archive
	locals  []int

	names  []string
	byName map[string]int

	modTime time.Time
	size    int64
}

// OpenSet abre as partes (ordenadas naturalmente) e monta o índice unificado.
// Partes ilegíveis são puladas e ficam em Skipped; erro só quando NENHUMA
// parte abre.
func OpenSet(paths []string) (*Set, error) {
	s := &Set{byName: make(map[string]int, 1024)}
	for _, p := range SortParts(append([]string(nil), paths...)) {
		a, err := Open(p)
		if err != nil {
			s.skipped = append(s.skipped, PartError{Path: p, Err: err})
			continue
		}
		s.archives = append(s.archives, a)
		s.paths = append(s.paths, p)
		if st, serr := os.Stat(p); serr == nil {
			s.size += st.Size()
		}
		if a.ModTime().After(s.modTime) {
			s.modTime = a.ModTime()
		}
		for i := 1; i < len(a.Entries); i++ {
			name := a.Entries[i].Name
			if name == "" {
				continue
			}
			key := normName(name)
			if _, exists := s.byName[key]; exists {
				continue // primeira parte ganha
			}
			idx := len(s.entries)
			e := a.Entries[i]
			e.Index = idx
			s.entries = append(s.entries, e)
			s.owners = append(s.owners, a)
			s.locals = append(s.locals, i)
			s.byName[key] = idx
			s.names = append(s.names, name)
		}
	}
	if len(s.archives) == 0 {
		return nil, fmt.Errorf("psarc: nenhuma das %d parte(s) pôde ser aberta", len(paths))
	}
	return s, nil
}

// Path devolve o caminho da primeira parte (é o que a UI exibe; o Set pode
// ter várias).
func (s *Set) Path() string {
	if len(s.paths) == 0 {
		return ""
	}
	return s.paths[0]
}

// Paths devolve todas as partes abertas (cópia).
func (s *Set) Paths() []string { return append([]string(nil), s.paths...) }

// Parts devolve o número de partes abertas.
func (s *Set) Parts() int { return len(s.archives) }

// Skipped devolve as partes que não abriram.
func (s *Set) Skipped() []PartError { return append([]PartError(nil), s.skipped...) }

// Size é a soma dos tamanhos em disco das partes abertas.
func (s *Set) Size() int64 { return s.size }

// ModTime é o mtime mais recente entre as partes (carimbo do overlay).
func (s *Set) ModTime() time.Time { return s.modTime }

// Names devolve a tabela de nomes unificada (primeira ocorrência).
func (s *Set) Names() []string { return append([]string(nil), s.names...) }

// EntriesCount devolve o total de arquivos indexados (sem a tabela de nomes).
func (s *Set) EntriesCount() int { return len(s.entries) }

// Lookup resolve um nome/path para o índice global do Set.
func (s *Set) Lookup(name string) (int, bool) {
	i, ok := s.byName[normName(name)]
	return i, ok
}

// EntryAt devolve a entrada global i (cópia).
func (s *Set) EntryAt(i int) Entry {
	if i < 0 || i >= len(s.entries) {
		return Entry{}
	}
	return s.entries[i]
}

// Read lê uma entrada pelo nome.
func (s *Set) Read(name string) ([]byte, error) {
	i, ok := s.Lookup(name)
	if !ok {
		return nil, fmt.Errorf("psarc: %q não encontrado", name)
	}
	return s.ReadEntry(i)
}

// ReadEntry descomprime a entrada global i no archive dono.
func (s *Set) ReadEntry(i int) ([]byte, error) {
	if i < 0 || i >= len(s.entries) {
		return nil, fmt.Errorf("psarc: entrada %d fora da faixa", i)
	}
	return s.owners[i].ReadEntry(s.locals[i])
}

// Stat consulta um nome no conjunto (primeira parte que o declara).
func (s *Set) Stat(name string) (size uint64, isDir, ok bool) {
	for _, a := range s.archives {
		if size, isDir, ok = a.Stat(name); ok {
			return size, isDir, true
		}
	}
	return 0, false, false
}

// Children devolve os filhos imediatos de um diretório, unindo as partes e
// deduplicando por nome (a primeira ocorrência define; diretório vence).
func (s *Set) Children(dir string) []Child {
	index := make(map[string]int, 16)
	out := make([]Child, 0, 16)
	for _, a := range s.archives {
		for _, c := range a.Children(dir) {
			key := strings.ToLower(c.Name)
			if i, exists := index[key]; exists {
				if c.IsDir {
					out[i].IsDir = true
				}
				continue
			}
			index[key] = len(out)
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// FilesUnder devolve os arquivos (relativos normalizados) sob um diretório,
// unindo as partes sem duplicar.
func (s *Set) FilesUnder(dir string) []string {
	seen := make(map[string]bool, 64)
	out := make([]string, 0, 64)
	for _, a := range s.archives {
		for _, name := range a.FilesUnder(dir) {
			if seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// Close fecha todas as partes (idempotente). O índice em memória continua
// válido; leituras depois do Close falham como em Archive.
func (s *Set) Close() error {
	var firstErr error
	for _, a := range s.archives {
		if err := a.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// SortParts ordena os paths pela numeração de parte (P1, P2, …, P10) e, nos
// nomes sem número, em ordem alfabética. É a ordem que define "primeira
// ocorrência ganha" no Set.
func SortParts(paths []string) []string {
	out := append([]string(nil), paths...)
	sort.SliceStable(out, func(i, j int) bool {
		ni, oki := partNumber(out[i])
		nj, okj := partNumber(out[j])
		if oki && okj && ni != nj {
			return ni < nj
		}
		if oki != okj {
			return oki
		}
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})
	return out
}

// partNumber extrai o N de "..._P<N>.psarc" (0,false quando não é parte).
func partNumber(path string) (int, bool) {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, ".psarc") {
		return 0, false
	}
	stem := strings.TrimSuffix(base, ".psarc")
	i := strings.LastIndex(stem, "_p")
	if i < 0 || i+2 >= len(stem) {
		return 0, false
	}
	n, err := strconv.Atoi(stem[i+2:])
	if err != nil {
		return 0, false
	}
	return n, true
}
