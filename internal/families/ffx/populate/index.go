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
// O mapa em si é o sharedpop.MapIndex; aqui fica a alimentação dele a
// partir de VBF/PSARC/soltos desta família.
package populate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
	sharedpop "ffresources/internal/shared/populate"
)

// Ref é um arquivo localizado num container (ou solto) — ver sharedpop.Ref.
type Ref = sharedpop.Ref

// Index é o retrato aberto de todos os containers da plataforma. Deve ser
// fechado (Close) ao fim do uso: mantém os arquivos handles abertos.
type Index struct {
	platform common.Platform
	ix       *sharedpop.MapIndex
}

// BuildIndex abre TODAS as fontes da plataforma encontradas em roots (vazio =
// CandidateRoots) e indexa entradas de todos os containers. looseRoots são
// raízes de arquivos soltos (arvore extraída/dump USRDIR): só os subdiretórios
// ffx_data/ffx-2_data são varridos, e solto só entra quando o container não
// tem o caminho. Sem nenhuma fonte (container ou solto com arquivo), devolve
// ErrNoSource.
func BuildIndex(platform common.Platform, roots, looseRoots []string) (*Index, error) {
	ix := &Index{platform: platform, ix: sharedpop.NewMapIndex(normalizeRelKey)}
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
	if ix.Len() == 0 {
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
			ix.ix.AddCloser(a)
			for _, name := range a.Paths() {
				e, ok := a.Entry(name)
				if !ok {
					continue
				}
				rel := stripContainerPrefix(e.Path)
				entryName := e.Path
				arc := a
				ix.ix.Add(&Ref{
					NativeRel: rel,
					Size:      e.Size,
					Read:      func() ([]byte, error) { return arc.Read(entryName) },
				})
			}
		}
		return nil
	case KindPSARC:
		set, err := psarc.OpenSet(src.Paths)
		if err != nil {
			return fmt.Errorf("abrindo PSARC %s: %w", filepath.Base(src.Paths[0]), err)
		}
		ix.ix.AddCloser(set)
		for _, name := range set.Names() {
			rel := strings.TrimPrefix(filepath.ToSlash(name), "/")
			if rel == "" {
				continue
			}
			if _, isDir, ok := set.Stat(name); !ok || isDir {
				continue
			}
			entryName := name
			s := set
			size, _, _ := set.Stat(name)
			ix.ix.Add(&Ref{
				NativeRel: rel,
				Size:      size,
				Read:      func() ([]byte, error) { return s.Read(entryName) },
			})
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
			info, ierr := d.Info()
			if ierr != nil {
				return nil
			}
			abs := path
			ix.ix.Add(&Ref{
				NativeRel: relSlash,
				Size:      uint64(info.Size()),
				Read:      func() ([]byte, error) { return os.ReadFile(abs) },
			})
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
func (ix *Index) Lookup(rel string) (*Ref, bool) { return ix.ix.Lookup(rel) }

// Len é o total de arquivos indexados.
func (ix *Index) Len() int { return ix.ix.Len() }

// Keys devolve os caminhos nativos indexados, ordenados (diagnóstico/gerador).
func (ix *Index) Keys() []string { return ix.ix.Keys() }

// Close fecha os containers abertos.
func (ix *Index) Close() { ix.ix.Close() }
