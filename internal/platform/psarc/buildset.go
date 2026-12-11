package psarc

// REPACK DO CONJUNTO (PS4) — as partes são um archive só para leitura, mas
// cada arquivo em disco é independente. O build agrupa as substituições pelo
// archive DONO (primeira parte ganha), reescreve só as partes que têm algo a
// substituir e, por padrão, COPIA as demais: o conjunto de saída fica pronto
// para uso sem recomprimir (nem reler) os GBs das partes intocadas.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SetBuildOptions controla o repack das partes.
type SetBuildOptions struct {
	BuildOptions
	// CopyUntouched copia para outDir as partes sem substituições (default
	// do app: conjunto completo). false grava só as partes reescritas.
	CopyUntouched bool
	// Progress (opcional) reporta o progresso em BYTES: written é o
	// acumulado do conjunto, total a estimativa que o build vai gravar
	// (PlannedBytes) e part o nome da parte em escrita. Chamado no início de
	// cada parte e a cada bloco gravado — o chamador aplica o throttle.
	Progress func(part string, written, total int64)
}

// SetBuildResult resume o repack do conjunto.
type SetBuildResult struct {
	OutDir string
	// Parts são as partes reescritas (com substituições).
	Parts []BuildResult
	// Copied são as partes copiadas sem alteração.
	Copied []string
	// Skipped são as partes intocadas que não foram gravadas.
	Skipped []string
	// Ignored são os caminhos do mods que não existem no conjunto.
	Ignored []string
	// Replaced é o total de entradas substituídas.
	Replaced int
	// BytesWritten é o total gravado (partes reescritas + cópias).
	BytesWritten int64
}

// Archives devolve os archives abertos do conjunto (ordem das partes).
func (s *Set) Archives() []*Archive { return append([]*Archive(nil), s.archives...) }

// Owner resolve um nome para o archive dono e o índice LOCAL nele.
func (s *Set) Owner(name string) (*Archive, int, bool) {
	i, ok := s.Lookup(name)
	if !ok {
		return nil, 0, false
	}
	return s.owners[i], s.locals[i], true
}

// PlannedBytes devolve quanto o repack gravaria em outDir para as
// substituições dadas: as partes reescritas (tamanho estimado = tamanho atual
// + diferença das substituições) e, com copyUntouched, as partes copiadas.
//
// Estimativa sem ler payload: só TOC e os bytes das substituições.
func (s *Set) PlannedBytes(replacements map[string][]byte, copyUntouched bool) int64 {
	perPart := s.groupReplacements(replacements)
	var total int64
	for _, a := range s.archives {
		st, err := os.Stat(a.Path())
		var size int64
		if err == nil {
			size = st.Size()
		}
		repl := perPart[a.Path()]
		if len(repl) == 0 {
			if copyUntouched {
				total += size
			}
			continue
		}
		// Diferença entre o tamanho atual das entradas substituídas e o
		// tamanho dos novos dados (o padding/alinhamento pode variar pouco).
		for local, data := range repl {
			if local < 0 || local >= len(a.Entries) {
				continue
			}
			size += int64(len(data)) - int64(a.Entries[local].Size)
		}
		total += size
	}
	return total
}

// groupReplacements resolve os nomes para (archive → índice local → bytes),
// mantendo a primeira ocorrência e listando os nomes sem contraparte.
func (s *Set) groupReplacements(replacements map[string][]byte) map[string]map[int][]byte {
	out := make(map[string]map[int][]byte, len(s.archives))
	for name, data := range replacements {
		a, local, ok := s.Owner(name)
		if !ok || local <= 0 {
			continue
		}
		m := out[a.Path()]
		if m == nil {
			m = make(map[int][]byte, 4)
			out[a.Path()] = m
		}
		m[local] = data
	}
	return out
}

// MissingReplacements devolve os nomes do mods que não existem no conjunto
// (ordenados). É o que o preview mostra como "ignorado".
func (s *Set) MissingReplacements(replacements map[string][]byte) []string {
	var missing []string
	for name := range replacements {
		if _, _, ok := s.Owner(name); !ok {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	return missing
}

// BuildSet reempacota as partes afetadas em outDir, copiando (ou não) as
// demais. Cada arquivo de saída mantém o basename da parte de origem.
func (s *Set) BuildSet(replacements map[string][]byte, outDir string, opts SetBuildOptions) (SetBuildResult, error) {
	if strings.TrimSpace(outDir) == "" {
		return SetBuildResult{}, fmt.Errorf("psarc: pasta de saída vazia")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return SetBuildResult{}, err
	}
	planned := s.PlannedBytes(replacements, opts.CopyUntouched)
	if planned > 0 {
		if err := CheckFreeSpace(outDir, planned); err != nil {
			return SetBuildResult{}, err
		}
	}

	res := SetBuildResult{OutDir: outDir, Ignored: s.MissingReplacements(replacements)}
	perPart := s.groupReplacements(replacements)
	// written é o acumulado do CONJUNTO; o OnWrite conta por parte, então a
	// base de cada parte é somada aqui.
	var written int64
	report := func(part string) {
		if opts.Progress != nil {
			opts.Progress(part, written, planned)
		}
	}
	for _, a := range s.archives {
		src := a.Path()
		base := filepath.Base(src)
		dest := filepath.Join(outDir, base)
		if samePath(src, dest) {
			return SetBuildResult{}, fmt.Errorf("psarc: a saída %s sobrescreveria a parte de origem", dest)
		}
		repl := perPart[src]
		report(base)
		if len(repl) == 0 {
			if !opts.CopyUntouched {
				res.Skipped = append(res.Skipped, base)
				continue
			}
			before := written
			if err := copyFile(src, dest, func(n int64) {
				written += n
				report(base)
			}); err != nil {
				return SetBuildResult{}, fmt.Errorf("psarc: copiando %s: %w", base, err)
			}
			if st, err := os.Stat(dest); err == nil {
				// O stat é a verdade: corrige a contagem lógica do writer.
				written = before + st.Size()
			}
			res.BytesWritten += written - before
			res.Copied = append(res.Copied, base)
			continue
		}
		before := written
		partOpts := opts.BuildOptions
		partOpts.OnWrite = func(n int64) {
			written += n
			report(base)
		}
		part, err := buildArchive(a, repl, dest, partOpts)
		if err != nil {
			return SetBuildResult{}, err
		}
		written = before + part.BytesWritten
		res.Parts = append(res.Parts, part)
		res.Replaced += part.Replaced
		res.BytesWritten += part.BytesWritten
	}
	return res, nil
}

// samePath compara dois caminhos como o sistema de arquivos (Windows sem
// caixa).
func samePath(a, b string) bool {
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return false
	}
	return strings.EqualFold(filepath.Clean(aa), filepath.Clean(bb))
}

// copyFile copia src → dest em streaming (preserva o conteúdo; o mtime é o da
// cópia, como um cp comum). onBytes (opcional) recebe cada bloco aceito pela
// saída — é o progresso das partes intocadas.
func copyFile(src, dest string, onBytes func(int64)) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dest + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			out.Close()
			os.Remove(tmp)
		}
	}()
	w := &countingWriter{w: out, on: onBytes}
	if _, err := io.Copy(w, in); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	ok = true
	return nil
}
