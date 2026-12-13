// POPULATE POR LISTA — complemento da árvore pristine de data/<plataforma>.
//
// A fonte da verdade do que popular é a lista congelada embutida da
// plataforma (ver list.go): para cada entrada, os bytes vêm dos containers
// DISPONÍVEIS da plataforma ativa (BuildIndex) — nunca de outra árvore em
// disco. O populate é por COMPLEMENTO: arquivo que já existe com o tamanho
// esperado é pulado; tamanho divergente é recopiado ("reparado"); arquivo
// novo é gravado com escrita atômica (tmp+rename). Antes de gravar, o
// xxh64 dos bytes da fonte é conferido contra a lista: divergência =
// fonte não-pristine (PSARC recriado com tradução, .vbf appendado por
// ferramenta externa, dump de revisão diferente) e o arquivo NÃO é escrito.
//
// Todas as versões do jogo são populadas (a lista já contém FFX e FFX-2);
// a função não conhece aba/versão ativa.
package populate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/profile/common"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

// listSampleCap limita as amostras de faltantes/divergentes guardadas no
// resultado (o total sempre vai em Missing/Divergent).
const listSampleCap = 12

// ListOptions controla um populate/preview por lista.
type ListOptions struct {
	// Roots limita a busca de containers (vazio = CandidateRoots).
	Roots []string
	// LooseRoots são raízes de arquivos soltos indexadas como fallback
	// (PS3: EffectiveRoot do dump, onde mora o LocKit fora do PSARC).
	LooseRoots []string
	// Dest é o destino do preview (para contar existentes). Ignorado pelo
	// populate, que recebe o destino por parâmetro.
	Dest string
	// Entries substitui a lista embutida (testes e gerador). Nil = embutida.
	Entries []ListEntry
	// OnFile é chamado por arquivo gravado/reparado (progresso).
	OnFile func(rel string, size int64)
}

// ListResult resume um populate/preview por lista.
type ListResult struct {
	// Total é o tamanho da lista da plataforma.
	Total int
	// Found é quantos da lista existem nos containers disponíveis.
	Found int
	// Missing é quantos da lista NÃO foram achados em nenhum container.
	Missing     int
	MissingList []string // amostra (cap listSampleCap)
	// Existing é quantos já existiam no destino com o tamanho esperado
	// (pulados, sem reler a fonte).
	Existing int
	// ToWrite é quantos seriam gravados agora (preview): ausentes +
	// existentes com tamanho divergente. BytesToWrite soma os tamanhos.
	ToWrite      int
	BytesToWrite int64
	// Written/Repaired são os gravados agora (populate).
	Written  int
	Repaired int
	// BytesWritten soma os bytes gravados agora.
	BytesWritten int64
	// Divergent é quantos a fonte entregou com hash ≠ lista (fonte
	// não-pristine); esses arquivos não são escritos.
	Divergent     int
	DivergentList []string // amostra
	// Failed lista "path: motivo" de erros de leitura/escrita.
	Failed []string
}

// resolveEntries devolve a lista a usar: override explícito ou embutida.
func resolveEntries(platform common.Platform, opts ListOptions) ([]ListEntry, error) {
	if opts.Entries != nil {
		return opts.Entries, nil
	}
	return LoadList(platform)
}

// PreviewList conta o que um populate por lista faria, SEM gravar nem ler
// payload: abre os containers só para indexar (índice em memória) e confere
// existência/tamanho dos destinos atuais.
func PreviewList(platform common.Platform, opts ListOptions) (ListResult, error) {
	entries, err := resolveEntries(platform, opts)
	if err != nil {
		return ListResult{}, err
	}
	ix, err := BuildIndex(platform, opts.Roots, opts.LooseRoots)
	if err != nil {
		return ListResult{}, err
	}
	defer ix.Close()

	res := ListResult{Total: len(entries)}
	for _, e := range entries {
		if _, ok := ix.Lookup(e.Rel); !ok {
			res.Missing++
			if len(res.MissingList) < listSampleCap {
				res.MissingList = append(res.MissingList, e.Rel)
			}
			continue
		}
		res.Found++
		if opts.Dest != "" && destHasSize(opts.Dest, e) {
			res.Existing++
			continue
		}
		res.ToWrite++
		res.BytesToWrite += int64(e.Size)
	}
	return res, nil
}

// PopulateList materializa, por complemento, os arquivos da lista da
// plataforma em dest, lendo os bytes dos containers disponíveis. Arquivo
// existente com tamanho esperado é pulado sem tocar na fonte; tamanho
// divergente é reparado; hash da fonte ≠ lista recusa a escrita.
func PopulateList(platform common.Platform, dest string, opts ListOptions) (ListResult, error) {
	if strings.TrimSpace(dest) == "" {
		return ListResult{}, fmt.Errorf("destino vazio")
	}
	entries, err := resolveEntries(platform, opts)
	if err != nil {
		return ListResult{}, err
	}
	ix, err := BuildIndex(platform, opts.Roots, opts.LooseRoots)
	if err != nil {
		return ListResult{}, err
	}
	defer ix.Close()

	res := ListResult{Total: len(entries)}
	for _, e := range entries {
		ref, ok := ix.Lookup(e.Rel)
		if !ok {
			res.Missing++
			if len(res.MissingList) < listSampleCap {
				res.MissingList = append(res.MissingList, e.Rel)
			}
			continue
		}
		res.Found++

		target, serr := safeJoin(dest, e.Rel)
		if serr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, serr))
			continue
		}
		repair := false
		if st, statErr := os.Stat(target); statErr == nil && !st.IsDir() {
			if uint64(st.Size()) == e.Size {
				res.Existing++
				continue // complemento: já existe íntegro o bastante (tamanho)
			}
			repair = true // tamanho divergente: truncado/corrompido → recopia
		}

		data, rerr := ref.Read()
		if rerr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, rerr))
			continue
		}
		if got := xxhash.Sum64(data); got != e.Hash {
			res.Divergent++
			if len(res.DivergentList) < listSampleCap {
				res.DivergentList = append(res.DivergentList, e.Rel)
			}
			continue
		}
		if werr := writeAtomic(target, data); werr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, werr))
			continue
		}
		if repair {
			res.Repaired++
		} else {
			res.Written++
		}
		res.BytesWritten += int64(len(data))
		if opts.OnFile != nil {
			opts.OnFile(e.Rel, int64(len(data)))
		}
	}
	return res, nil
}

// destHasSize informa se dest/e.Rel existe com o tamanho da lista.
func destHasSize(dest string, e ListEntry) bool {
	target, err := safeJoin(dest, e.Rel)
	if err != nil {
		return false
	}
	st, err := os.Stat(target)
	return err == nil && !st.IsDir() && uint64(st.Size()) == e.Size
}

// writeAtomic grava data em target via temporário no mesmo diretório +
// rename, para um populate interrompido não deixar arquivo truncado no
// destino (complemento futuro trataria o parcial como ausente pelo tamanho,
// mas não deixar rastro é melhor).
func writeAtomic(target string, data []byte) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("criando diretório: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".populate-*")
	if err != nil {
		return fmt.Errorf("criando temporário: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }() // no-op depois do rename
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("gravando temporário: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("ajustando permissões: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("fechando temporário: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		// Windows pode recusar rename sobre destino existente (reparo).
		if rerr := os.Remove(target); rerr == nil {
			if rerr2 := os.Rename(tmpName, target); rerr2 == nil {
				return nil
			} else {
				err = rerr2
			}
		}
		return fmt.Errorf("renomeando temporário: %w", err)
	}
	return nil
}
