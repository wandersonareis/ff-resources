// Package populate é o motor NEUTRO de popular a árvore pristine de data/
// de um app a partir dos containers do jogo, guiado por uma lista congelada
// de arquivos esperados (caminho nativo + tamanho + xxh64 pristine de cada
// plataforma).
//
// O pacote não conhece jogo nenhum: cada família fornece (a) a lista
// embutida da plataforma e (b) um Index dos containers disponíveis
// (Lookup por caminho → bytes sob demanda). Preview e Populate são funções
// puras sobre (entries, Index, destino) e valem para qualquer família:
//
//   - a FONTE só é aceita se o xxh64 dos bytes lidos bater com a lista —
//     container com tradução inserida (VBF appendado, PSARC refeito,
//     filelist/whitebin regravado) entrega bytes cujo hash diverge e o
//     arquivo NÃO é escrito (Divergent). Nenhum formato de container tem
//     hash de conteúdo interno capaz de detectar isso: os hashes internos
//     são de caminho (VBF/PSARC), de cabeçalho (VBF) ou Adler32 do zlib
//     (PSARC/whitebin), e as ferramentas de inserção os recomputam — a
//     âncora pristine é a lista congelada, externa ao container.
//   - o DESTINO é conferido por tamanho E hash: existente com tamanho e
//     hash corretos é pulado (pristine); tamanho ou hash divergentes são
//     recopiados (Repaired) — cobre arquivo corrompido por extração/
//     disco ruim e árvore de outra plataforma replicada por cima, casos
//     em que só o tamanho não basta.
//   - toda escrita é atômica (tmp+rename no mesmo diretório) e conferida
//     relendo o arquivo gravado (hash pós-escrita): nada conta como
//     gravado sem o hash bater no disco.
//   - arquivos que NÃO estão na lista nunca são tocados (nem removidos):
//     o populate é por complemento, nunca limpa extras.
package populate

import (
	"errors"
	"io"
	"sort"
	"strings"
)

// ErrNoSource aparece quando nenhum container foi encontrado para montar o
// índice da plataforma (nenhuma fonte de bytes disponível).
var ErrNoSource = errors.New("nenhum container encontrado para a plataforma")

// Entry é uma linha da lista congelada: caminho NATIVO da plataforma
// (com "/" e a caixa real dela), tamanho descomprimido e xxh64 (seed 0)
// do conteúdo pristine.
type Entry struct {
	Rel  string
	Size uint64
	Hash uint64
}

// Ref é um arquivo localizado num container (ou solto): caminho nativo com
// a caixa real da fonte, tamanho descomprimido e leitura sob demanda.
type Ref struct {
	NativeRel string
	Size      uint64
	Read      func() ([]byte, error)
}

// Index é a fonte de bytes do populate/preview: resolve um caminho da
// lista para um Ref em qualquer container disponível da plataforma.
type Index interface {
	Lookup(rel string) (*Ref, bool)
	Close()
}

// KeyLower é a chave de casamento padrão: "/" como separador, sem barra
// inicial, minúsculas. Famílias com casamento próprio (ex.: token de
// plataforma do FF13) passam a sua função ao NewMapIndex.
func KeyLower(rel string) string {
	rel = strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	rel = strings.TrimPrefix(rel, "/")
	return strings.ToLower(rel)
}

// MapIndex é o Index em memória montado pelas famílias a partir dos
// containers da plataforma: a chave de cada entrada é key(NativeRel) e a
// primeira ocorrência de uma chave vence (mesma regra do psarc.Set).
type MapIndex struct {
	key     func(string) string
	byRel   map[string]*Ref
	closers []io.Closer
}

// NewMapIndex cria um índice vazio; key nil usa KeyLower.
func NewMapIndex(key func(string) string) *MapIndex {
	if key == nil {
		key = KeyLower
	}
	return &MapIndex{key: key, byRel: make(map[string]*Ref)}
}

// Add registra ref sob key(ref.NativeRel). Devolve false (sem tocar no
// índice) para ref vazio ou chave já ocupada — primeira ocorrência ganha.
func (ix *MapIndex) Add(ref *Ref) bool {
	if ref == nil || strings.TrimSpace(ref.NativeRel) == "" {
		return false
	}
	k := ix.key(ref.NativeRel)
	if _, dup := ix.byRel[k]; dup {
		return false
	}
	ix.byRel[k] = ref
	return true
}

// AddCloser registra um container aberto a fechar no Close do índice.
func (ix *MapIndex) AddCloser(c io.Closer) {
	if c != nil {
		ix.closers = append(ix.closers, c)
	}
}

// Lookup acha um arquivo pelo caminho relativo usando a chave da família.
func (ix *MapIndex) Lookup(rel string) (*Ref, bool) {
	ref, ok := ix.byRel[ix.key(rel)]
	return ref, ok
}

// Len é o total de arquivos indexados.
func (ix *MapIndex) Len() int { return len(ix.byRel) }

// Refs devolve os Refs indexados, ordenados pelo caminho nativo (fusão de
// índices parciais, ex.: discos de uma instalação multi-disco).
func (ix *MapIndex) Refs() []*Ref {
	out := make([]*Ref, 0, len(ix.byRel))
	for _, ref := range ix.byRel {
		out = append(out, ref)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].NativeRel < out[j].NativeRel })
	return out
}

// Keys devolve os caminhos nativos indexados, ordenados (diagnóstico).
func (ix *MapIndex) Keys() []string {
	out := make([]string, 0, len(ix.byRel))
	for _, ref := range ix.byRel {
		out = append(out, ref.NativeRel)
	}
	sort.Strings(out)
	return out
}

// Close fecha os containers registrados.
func (ix *MapIndex) Close() {
	for _, c := range ix.closers {
		_ = c.Close()
	}
	ix.closers = nil
}
