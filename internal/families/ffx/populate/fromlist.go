// POPULATE POR LISTA — complemento da árvore pristine de data/<plataforma>.
//
// A fonte da verdade do que popular é a lista congelada embutida da
// plataforma (ver list.go): para cada entrada, os bytes vêm dos containers
// DISPONÍVEIS da plataforma ativa (BuildIndex) — nunca de outra árvore em
// disco. O motor (preview/populate, conferência de hash na fonte e no
// destino, escrita atômica + verificação pós-escrita) é o compartilhado
// internal/shared/populate; aqui ficam só o carregamento da lista do FFX e
// a adaptação das opções desta família.
//
// Todas as versões do jogo são populadas (a lista já contém FFX e FFX-2);
// a função não conhece aba/versão ativa.
package populate

import (
	"fmt"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	sharedpop "ffresources/internal/shared/populate"
)

// ListOptions controla um populate/preview por lista.
type ListOptions struct {
	// Roots limita a busca de containers (vazio = CandidateRoots).
	Roots []string
	// LooseRoots são raízes de arquivos soltos indexadas como fallback
	// (PS3: EffectiveRoot do dump, onde mora o LocKit fora do PSARC).
	LooseRoots []string
	// Dest é o destino do preview (para conferir existentes por tamanho+hash).
	// Ignorado pelo populate, que recebe o destino por parâmetro.
	Dest string
	// Entries substitui a lista embutida (testes e gerador). Nil = embutida.
	Entries []ListEntry
	// OnFile é chamado por arquivo gravado/reparado (progresso).
	OnFile func(rel string, size int64)
}

// ListResult resume um populate/preview por lista (ver sharedpop.Result).
type ListResult = sharedpop.Result

// resolveEntries devolve a lista a usar: override explícito ou embutida.
func resolveEntries(platform common.Platform, opts ListOptions) ([]ListEntry, error) {
	if opts.Entries != nil {
		return opts.Entries, nil
	}
	return LoadList(platform)
}

// PreviewList conta o que um populate por lista faria, SEM gravar nem ler
// payload dos containers: abre os containers só para indexar (índice em
// memória) e confere existência/tamanho/hash dos destinos atuais.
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
	return sharedpop.Preview(entries, ix, opts.Dest)
}

// PopulateList materializa, por complemento, os arquivos da lista da
// plataforma em dest, lendo os bytes dos containers disponíveis. Arquivo
// pristine no destino (tamanho+hash) é pulado sem tocar na fonte; arquivo
// não-pristine é reparado; hash da fonte ≠ lista recusa a escrita.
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
	return sharedpop.Populate(entries, ix, dest, sharedpop.Options{OnFile: opts.OnFile})
}
