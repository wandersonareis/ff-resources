package textkey

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sync"
)

// DedupeVersion identifica o contrato de dedupe de CONTEÚDO deste pacote:
//
//	v2: o pool é indexado por (locale canônico, xxh64). A primeira ocorrência
//	    armazena o texto; as seguintes viram referência ao hash. Texto
//	    diferente na mesma tupla é erro de colisão, nunca substituição.
//
// A versão é do CONTEÚDO, não da chave: o formato gtk1 (Prefix) continua o
// mesmo e cem chaves distintas podem compartilhar uma única entrada do pool.
const DedupeVersion = 2

// Erros sentinela do dedupe v2, para errors.Is.
var (
	// ErrHashCollision indica que (locale, xxh64) já armazena outro texto.
	ErrHashCollision = errors.New("textkey: colisão de hash de conteúdo")
	// ErrUnresolvedRef indica que a referência (ou a chave) não tem entrada
	// no pool.
	ErrUnresolvedRef = errors.New("textkey: referência de conteúdo não resolvida")
)

// ContentID é a identidade de uma entrada do pool: locale canônico + xxh64.
type ContentID struct {
	Locale string
	Hash   string
}

// HashCollision descreve a primeira colisão observada em uma tupla do pool:
// a tupla (Locale, Hash) já armazenava Stored e recebeu Incoming.
type HashCollision struct {
	Locale   string
	Hash     string
	Stored   string
	Incoming string
}

// ContentPool é a tabela de conteúdo do dedupe v2, indexada por
// (locale, xxh64). Ela não conhece chaves: o mesmo texto em cem paths
// diferentes ocupa uma entrada só.
//
// Todos os métodos são seguros para uso concorrente (mutex interno).
type ContentPool struct {
	mu         sync.RWMutex
	texts      map[ContentID]string
	collisions map[ContentID]HashCollision
}

// NewContentPool cria um pool vazio.
func NewContentPool() *ContentPool {
	return &ContentPool{
		texts:      make(map[ContentID]string),
		collisions: make(map[ContentID]HashCollision),
	}
}

// Intern registra text sob (locale, hash) e devolve a célula correspondente:
// a primeira ocorrência devolve CellLiteral com o texto; a mesma tupla com
// texto idêntico devolve CellRef. Se a tupla já armazena texto DIFERENTE,
// devolve ErrHashCollision (errors.Is) sem substituir nada.
//
// O hash é validado (16 hex minúsculos) e o locale é canonizado
// (CanonicalLocale), então "EN" e "us" caem na mesma tupla.
func (p *ContentPool) Intern(locale, hash, text string) (Cell, error) {
	if err := validateHash(hash); err != nil {
		return Cell{}, err
	}
	id := ContentID{Locale: CanonicalLocale(locale), Hash: hash}
	p.mu.Lock()
	defer p.mu.Unlock()
	if stored, ok := p.texts[id]; ok {
		if stored == text {
			return Cell{Kind: CellRef, Hash: hash}, nil
		}
		if _, seen := p.collisions[id]; !seen {
			p.collisions[id] = HashCollision{
				Locale: id.Locale, Hash: id.Hash, Stored: stored, Incoming: text,
			}
		}
		return Cell{}, fmt.Errorf("%w: locale %q hash %s já armazena %q, veio %q",
			ErrHashCollision, id.Locale, id.Hash, stored, text)
	}
	p.texts[id] = text
	return Cell{Kind: CellLiteral, Text: text}, nil
}

// Resolve devolve o texto armazenado em (locale, hash). Locale é canonizado.
// Tupla ausente devolve ErrUnresolvedRef.
func (p *ContentPool) Resolve(locale, hash string) (string, error) {
	id := ContentID{Locale: CanonicalLocale(locale), Hash: hash}
	p.mu.RLock()
	text, ok := p.texts[id]
	p.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("%w: locale %q hash %s", ErrUnresolvedRef, id.Locale, hash)
	}
	return text, nil
}

// Len devolve o número de tuplas (locale, hash) distintas no pool.
func (p *ContentPool) Len() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.texts)
}

// HashCollisions devolve as colisões observadas, ordenadas por locale e hash
// (determinístico, independente da ordem de inserção). Colisões nunca alteram
// o texto armazenado; a lista serve de diagnóstico.
func (p *ContentPool) HashCollisions() []HashCollision {
	p.mu.RLock()
	out := make([]HashCollision, 0, len(p.collisions))
	for _, c := range p.collisions {
		out = append(out, c)
	}
	p.mu.RUnlock()
	slices.SortFunc(out, func(a, b HashCollision) int {
		if c := cmp.Compare(a.Locale, b.Locale); c != 0 {
			return c
		}
		return cmp.Compare(a.Hash, b.Hash)
	})
	return out
}
