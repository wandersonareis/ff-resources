// ÍNDICE UNIFICADO DOS CONTAINERS DISPONÍVEIS da plataforma.
//
// Diferente de Populate (extração total de UMA fonte, usada pelos fixtures),
// o populate por lista precisa achar cada entrada da lista em QUALQUER
// container disponível: os 2 .vbf do Steam, os 3 .vbf de conteúdo do NSW
// (FFX_Data, FFX2_Data, Common_Data), os dois conjuntos PSARC do PS3
// (FFX_Data.psarc + FFX-2_Data.psarc) ou as partes do PS4 (P1..P13 + P1..P8),
// mais os arquivos SOLTOS de raízes explícitas (caso do LocKit do PS3, que
// vive fora do PSARC no USRDIR).
//
// Regras de casamento: chave normalizada (minúsculas, "/"), prefixo de raiz
// do container removido (common_data/ etc.), primeira ocorrência ganha
// (mesma regra do psarc.Set), container tem prioridade sobre solto.
package populate

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
)

// Ref é um arquivo localizado num container (ou solto): caminho nativo com a
// caixa real da fonte, tamanho descomprimido e leitura sob demanda.
type Ref struct {
	native string
	size   uint64
	read   func() ([]byte, error)
}

// NativeRel é o caminho relativo com a caixa REAL da fonte.
func (r *Ref) NativeRel() string { return r.native }

// Size é o tamanho descomprimido segundo o índice da fonte.
func (r *Ref) Size() uint64 { return r.size }

// Read materializa os bytes do arquivo (vbf.Read/psarc.Read/leitura de disco).
func (r *Ref) Read() ([]byte, error) { return r.read() }

// Index é o retrato aberto de todos os containers da plataforma. Deve ser
// fechado (Close) ao fim do uso: mantém os arquivos handles abertos.
type Index struct {
	platform common.Platform
	byRel    map[string]*Ref
	closers  []io.Closer
}

// BuildIndex abre TODAS as fontes da plataforma encontradas em roots (vazio =
// CandidateRoots) e indexa entradas de todos os containers. looseRoots são
// raízes de arquivos soltos (arvore extraída/dump USRDIR): só os subdiretórios
// ffx_data/ffx-2_data são varridos, e solto só entra quando o container não
// tem o caminho. Sem nenhuma fonte (container ou solto com arquivo), devolve
// ErrNoSource.
func BuildIndex(platform common.Platform, roots, looseRoots []string) (*Index, error) {
	ix := &Index{platform: platform, byRel: make(map[string]*Ref)}
	sources := FindSources(platform, roots...)
	for _, src := range sources {
		if err := ix.addSource(src); err != nil {
			ix.Close()
			return nil, err
		}
	}
	for _, root := range looseRoots {
		if strings.TrimSpace(root) == "" {
			continue
		}
		ix.addLooseRoot(root)
	}
	if len(ix.byRel) == 0 {
		return nil, ErrNoSource
	}
	return ix, nil
}

// addSource abre um container (ou conjunto) e indexa suas entradas.
func (ix *Index) addSource(src Source) error {
	switch src.Kind {
	case KindVBF:
		for _, path := range src.Paths {
			a, err := vbf.Open(path)
			if err != nil {
				return fmt.Errorf("abrindo %s: %w", filepath.Base(path), err)
			}
			ix.closers = append(ix.closers, a)
			for _, name := range a.Paths() {
				e, ok := a.Entry(name)
				if !ok {
					continue
				}
				rel := stripContainerPrefix(e.Path)
				key := normalizeRelKey(rel)
				if _, dup := ix.byRel[key]; dup {
					continue // primeira ocorrência ganha
				}
				entryName := e.Path
				arc := a
				ix.byRel[key] = &Ref{
					native: rel,
					size:   e.Size,
					read:   func() ([]byte, error) { return arc.Read(entryName) },
				}
			}
		}
		return nil
	case KindPSARC:
		set, err := psarc.OpenSet(src.Paths)
		if err != nil {
			return fmt.Errorf("abrindo PSARC %s: %w", filepath.Base(src.Paths[0]), err)
		}
		ix.closers = append(ix.closers, set)
		for _, name := range set.Names() {
			rel := strings.TrimPrefix(filepath.ToSlash(name), "/")
			if rel == "" {
				continue
			}
			if _, isDir, ok := set.Stat(name); !ok || isDir {
				continue
			}
			key := normalizeRelKey(rel)
			if _, dup := ix.byRel[key]; dup {
				continue
			}
			size, _, _ := set.Stat(name)
			entryName := name
			s := set
			ix.byRel[key] = &Ref{
				native: rel,
				size:   size,
				read:   func() ([]byte, error) { return s.Read(entryName) },
			}
		}
		return nil
	default:
		return fmt.Errorf("tipo de container desconhecido: %q", src.Kind)
	}
}

// looseTopDirs são os únicos subdiretórios de uma raiz solta varridos pelo
// índice (o LocKit do PS3 mora neles; o resto do USRDIR — MetaMenu, selfs,
// psarc-us/jp — não é árvore de jogo servida ao populate).
var looseTopDirs = map[string]bool{"ffx_data": true, "ffx-2_data": true}

// addLooseRoot indexa os arquivos soltos sob os subdiretórios ffx_data/
// ffx-2_data de root, sem sobrescrever o que os containers já têm.
func (ix *Index) addLooseRoot(root string) {
	for _, top := range looseTopDirsList(root) {
		_ = filepath.WalkDir(top, func(path string, d os.DirEntry, err error) error {
			if err != nil || d == nil || d.IsDir() {
				return nil
			}
			rel, rerr := filepath.Rel(root, path)
			if rerr != nil {
				return nil
			}
			relSlash := filepath.ToSlash(rel)
			key := normalizeRelKey(relSlash)
			if _, dup := ix.byRel[key]; dup {
				return nil
			}
			info, ierr := d.Info()
			if ierr != nil {
				return nil
			}
			abs := path
			ix.byRel[key] = &Ref{
				native: relSlash,
				size:   uint64(info.Size()),
				read:   func() ([]byte, error) { return os.ReadFile(abs) },
			}
			return nil
		})
	}
}

// looseTopDirsList resolve os subdiretórios ffx_data/ffx-2_data de root sem
// diferenciar caixa (o dump PS3 usa FFX_Data).
func looseTopDirsList(root string) []string {
	var out []string
	for _, want := range []string{"ffx_data", "ffx-2_data"} {
		if p, ok := common.FindEntryCI(root, want); ok {
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				out = append(out, p)
			}
		}
	}
	return out
}

// Lookup acha um arquivo pelo caminho relativo (caixa ignorada, prefixo de
// container já removido do lado do índice).
func (ix *Index) Lookup(rel string) (*Ref, bool) {
	ref, ok := ix.byRel[normalizeRelKey(rel)]
	return ref, ok
}

// Len é o total de arquivos indexados.
func (ix *Index) Len() int { return len(ix.byRel) }

// Keys devolve os caminhos nativos indexados, ordenados (diagnóstico/gerador).
func (ix *Index) Keys() []string {
	out := make([]string, 0, len(ix.byRel))
	for _, ref := range ix.byRel {
		out = append(out, ref.native)
	}
	sort.Strings(out)
	return out
}

// Close fecha os containers abertos.
func (ix *Index) Close() {
	for _, c := range ix.closers {
		_ = c.Close()
	}
	ix.closers = nil
}
