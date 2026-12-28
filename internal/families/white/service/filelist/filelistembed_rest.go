package filelist

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	logging "ffresources/internal/shared/logging"
)

// readEmbeddedIndexRaw extrai e parseia o índice embutido sem cache. Usado
// pela descoberta normal (que cacheia) e pela descoberta de backup (que tem
// cache próprio).
func readEmbeddedIndexRaw(parent *core.FilelistIndex, virtual string, game fl.GameCode) (*fl.Collection, error) {
	if parent == nil || parent.Coll == nil {
		return nil, fmt.Errorf("indice pai invalido")
	}
	if parent.Container == "" {
		return nil, fmt.Errorf("container desconhecido para %s", parent.Path)
	}
	tmp, err := os.MkdirTemp("", "ff13-filelist")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	results, err := whitebin.ExtractFile(parent.Container, tmp, virtual, parent.Coll)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("indice embutido nao encontrado: %s", virtual)
	}
	raw, err := os.ReadFile(results[0].OutFile)
	if err != nil {
		return nil, err
	}
	coll, err := fl.Parse(raw, game)
	if err != nil {
		return nil, fmt.Errorf("parse do indice embutido %s: %w", virtual, err)
	}
	return coll, nil
}

// ReadEmbeddedIndex extrai o índice embutido (virtual) do container do pai e
// o parseia. O cache evita reextrair o mesmo índice a cada consulta.
func ReadEmbeddedIndex(env *common.Env, parent *core.FilelistIndex, virtual string, game fl.GameCode) (*fl.Collection, error) {
	if parent == nil || parent.Coll == nil {
		return nil, fmt.Errorf("indice pai invalido")
	}
	st := stateFor(env)
	key := parent.Path + "#" + virtual
	st.embeddedMu.Lock()
	if c, ok := st.embeddedCache[key]; ok {
		st.embeddedMu.Unlock()
		return c, nil
	}
	st.embeddedMu.Unlock()

	coll, err := readEmbeddedIndexRaw(parent, virtual, game)
	if err != nil {
		return nil, err
	}
	st.embeddedMu.Lock()
	st.embeddedCache[key] = coll
	st.embeddedMu.Unlock()
	return coll, nil
}

// filelistLoader separa a descoberta da ORIGEM da coleção: o caminho normal lê
// os índices do disco; a visão de backup lê os .bak do manifesto.
type filelistLoader interface {
	LoadDisk(env *common.Env, path string) (*fl.Collection, error)
	LoadEmbedded(env *common.Env, parent *core.FilelistIndex, virtual string) (*fl.Collection, error)
}

type liveFilelistLoader struct{ part string }

func (l liveFilelistLoader) LoadDisk(env *common.Env, path string) (*fl.Collection, error) {
	return LoadFilelist(env, path, l.part)
}

func (l liveFilelistLoader) LoadEmbedded(env *common.Env, parent *core.FilelistIndex, virtual string) (*fl.Collection, error) {
	return ReadEmbeddedIndex(env, parent, virtual, parts.Get(l.part).GameCode())
}

// DiscoverFilelists varre os índices em disco e, dentro deles, procura OUTROS
// filelists (entradas cujo nome é filelist*.bin). Cada um desses é extraído do
// white bin que o contém e lido — é assim que a cadeia de índices do FF13 é
// descoberta. bins mapeia a chave de par -> white bin em disco.
//
// Devolve todos os índices encontrados (nível 0 e embutidos).
func DiscoverFilelists(env *common.Env, p parts.Part, roots []common.FilelistRoot, bins map[string]string) []*core.FilelistIndex {
	return DiscoverFilelistsWith(env, p, roots, bins, liveFilelistLoader{part: p.ID()})
}

// DiscoverFilelistsWith é o motor de DiscoverFilelists com a origem das
// coleções injetada (vivo ou backup).
func DiscoverFilelistsWith(env *common.Env, p parts.Part, roots []common.FilelistRoot, bins map[string]string, loader filelistLoader) []*core.FilelistIndex {
	queue := make([]*core.FilelistIndex, 0, len(roots))
	out := make([]*core.FilelistIndex, 0, len(roots))
	seen := map[string]bool{}
	for _, r := range roots {
		// Sem white bin par não há de onde extrair índice embutido (é o
		// caso da cópia do índice em data/partN/filelist).
		if r.WhiteBin == "" {
			continue
		}
		coll, err := loader.LoadDisk(env, r.Path)
		if err != nil {
			continue
		}
		idx := &core.FilelistIndex{Path: r.Path, Container: r.WhiteBin, Level: 0, Coll: coll}
		queue = append(queue, idx)
		out = append(out, idx)
		seen[r.Path] = true
	}

	// Limite de profundidade: a cadeia é curta (índice global -> índice de
	// zona -> índice do dlc), mas um índice malformado não pode gerar laço.
	const maxLevel = 4
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.Level >= maxLevel {
			continue
		}
		for _, ep := range cur.Coll.Paths() {
			base := filepath.Base(ep)
			if !IsFilelistName(base) {
				continue
			}
			key, ok := p.PairKey(base)
			if !ok {
				continue
			}
			container := bins[key]
			if container == "" {
				// Sem white bin par em disco: nada a extrair deste índice.
				continue
			}
			id := cur.Path + "#" + ep
			if seen[id] {
				continue
			}
			coll, err := loader.LoadEmbedded(env, cur, ep)
			if err != nil {
				logging.Warn("filelist: indice embutido ilegivel")
				continue
			}
			seen[id] = true
			child := &core.FilelistIndex{
				Path:        id,
				Parent:      cur.Path,
				Virtual:     ep,
				Container:   container,
				IndexBin:    cur.Container,
				ParentIndex: cur,
				Level:       cur.Level + 1,
				Coll:        coll,
			}
			queue = append(queue, child)
			out = append(out, child)
		}
	}
	return out
}

// EmbeddedRoot resolve a raiz pedida pela UI: "caminho.do.indice" (índice em
// disco) ou "pai#caminho/virtual" (índice embutido). O pai pode ser, ele
// mesmo, um índice embutido — por isso o corte é no ÚLTIMO '#'.
func EmbeddedRoot(env *common.Env, p parts.Part, root string) (*core.FilelistIndex, error) {
	i := strings.LastIndex(root, "#")
	if i < 0 {
		coll, err := LoadFilelist(env, root, p.ID())
		if err != nil {
			return nil, err
		}
		return &core.FilelistIndex{Path: root, Container: PairOnDisk(p, root), Level: 0, Coll: coll}, nil
	}
	parentPath, virtual := root[:i], root[i+1:]
	parentIndex, err := EmbeddedRoot(env, p, parentPath)
	if err != nil {
		return nil, err
	}
	embedded, err := ReadEmbeddedIndex(env, parentIndex, virtual, p.GameCode())
	if err != nil {
		return nil, err
	}
	// Container do índice embutido = white bin que ele INDEXA (não onde o
	// arquivo dele mora: esse é o container do pai).
	container := ""
	if key, ok := p.PairKey(filepath.Base(virtual)); ok {
		container = PartBins(env, p)[key]
	}
	return &core.FilelistIndex{
		Path:        root,
		Parent:      parentPath,
		Virtual:     virtual,
		Container:   container,
		IndexBin:    parentIndex.Container,
		ParentIndex: parentIndex,
		Level:       parentIndex.Level + 1,
		Coll:        embedded,
	}, nil
}

// PartBins devolve o mapa chave -> white bin da part, com cache por processo
// (os arquivos do jogo não mudam durante a sessão).
func PartBins(env *common.Env, p parts.Part) map[string]string {
	st := stateFor(env)
	key := p.ID() + "|" + env.GameRoot(p.ID())
	st.binsMu.Lock()
	defer st.binsMu.Unlock()
	if m, ok := st.binsCache[key]; ok {
		return m
	}
	_, bins := ScanPartFiles(env, p)
	st.binsCache[key] = bins
	return bins
}
