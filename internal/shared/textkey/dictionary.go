package textkey

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
)

// O dicionário é o mapa Key -> célula de conteúdo do dedupe v2
// (DedupeVersion), e o seu contrato é o inverso do que se costuma esperar:
//
//   - CHAVES NÃO SÃO DEDUPLICADAS. Cada identidade lógica (escopo + path +
//     variant + order + hash + raw + locale) tem a sua entrada, mesmo que cem
//     arquivos tenham o texto 100% repetido: são cem chaves.
//   - CONTEÚDO É DEDUPLICADO. A célula guarda o texto literal na primeira
//     ocorrência de (locale, xxh64) no pool e uma referência ao hash nas
//     seguintes (o hash já mora na chave). Resolver troca a referência pelo
//     texto do pool.
//
// A listagem (Entries) é sempre ordenada por Key.String()/Compare, então a
// saída não depende da ordem de inserção.

// ErrDuplicateKey indica que a mesma chave recebeu conteúdo diferente.
var ErrDuplicateKey = errors.New("textkey: chave duplicada com conteúdo diferente")

// CellFormat versiona a forma textual de Cell (Cell.String).
const CellFormat = "cell1"

// CellKind distingue conteúdo literal de referência ao pool.
type CellKind uint8

const (
	// CellLiteral é a primeira ocorrência: a célula carrega o texto.
	CellLiteral CellKind = iota
	// CellRef é uma ocorrência repetida: a célula referencia o hash.
	CellRef
)

// String devolve o nome estável do kind.
func (k CellKind) String() string {
	switch k {
	case CellLiteral:
		return "literal"
	case CellRef:
		return "ref"
	default:
		return "unknown"
	}
}

// Cell é o conteúdo associado a uma chave.
type Cell struct {
	Kind CellKind
	// Text é o conteúdo em CellLiteral; vazio em CellRef.
	Text string
	// Hash é o xxh64 referenciado em CellRef; vazio em CellLiteral.
	Hash string
}

// IsLiteral diz se a célula carrega o texto literal.
func (c Cell) IsLiteral() bool { return c.Kind == CellLiteral }

// IsRef diz se a célula é uma referência ao pool.
func (c Cell) IsRef() bool { return c.Kind == CellRef }

// String devolve a forma textual estável da célula (CellFormat), lossless
// para diagnóstico: o texto literal vai entre aspas (strconv.Quote).
func (c Cell) String() string {
	switch c.Kind {
	case CellRef:
		return CellFormat + "|ref|" + c.Hash
	case CellLiteral:
		return CellFormat + "|lit|" + strconv.Quote(c.Text)
	default:
		return CellFormat + "|unknown"
	}
}

// Entry é um par chave/célula do dicionário.
type Entry struct {
	Key  Key
	Cell Cell
}

// Dictionary mapeia Key -> Cell com identidade canônica por Key.String().
// Todos os métodos são seguros para uso concorrente (mutex interno).
type Dictionary struct {
	mu      sync.RWMutex
	entries map[string]Entry
	pool    *ContentPool
}

// NewDictionary cria um dicionário com pool próprio.
func NewDictionary() *Dictionary {
	return NewDictionaryWithPool(NewContentPool())
}

// NewDictionaryWithPool cria um dicionário usando pool (nil cria um novo).
// É assim que dicionários diferentes compartilham a mesma tabela de conteúdo.
func NewDictionaryWithPool(pool *ContentPool) *Dictionary {
	if pool == nil {
		pool = NewContentPool()
	}
	return &Dictionary{entries: make(map[string]Entry), pool: pool}
}

// Pool devolve o pool de conteúdo do dicionário (imutável após a criação).
func (d *Dictionary) Pool() *ContentPool { return d.pool }

// Add associa key a text e devolve a célula gravada.
//
// A chave NÃO é deduplicada: cada Key distinta ganha a sua entrada. O conteúdo
// é deduplicado pelo pool: a primeira ocorrência de (key.Locale, key.XXH64)
// devolve CellLiteral e as seguintes CellRef.
//
// Re-adicionar a mesma chave com o mesmo conteúdo é idempotente (devolve a
// célula existente); com conteúdo diferente devolve ErrDuplicateKey sem tocar
// no pool. key precisa ser válida (Key.Validate).
func (d *Dictionary) Add(key Key, text string) (Cell, error) {
	if err := key.Validate(); err != nil {
		return Cell{}, err
	}
	id := key.String()
	d.mu.Lock()
	defer d.mu.Unlock()
	if existing, ok := d.entries[id]; ok {
		same, err := d.sameContent(existing.Cell, key, text)
		if err != nil {
			return Cell{}, err
		}
		if same {
			return existing.Cell, nil
		}
		return Cell{}, fmt.Errorf("%w: chave %q já tem outro conteúdo", ErrDuplicateKey, id)
	}
	cell, err := d.pool.Intern(key.Locale, key.XXH64, text)
	if err != nil {
		return Cell{}, err
	}
	d.entries[id] = Entry{Key: key, Cell: cell}
	return cell, nil
}

// sameContent informa se a célula existente representa text. Literal compara
// direto; referência resolve no pool do locale da chave.
func (d *Dictionary) sameContent(cell Cell, key Key, text string) (bool, error) {
	if cell.IsLiteral() {
		return cell.Text == text, nil
	}
	stored, err := d.pool.Resolve(key.Locale, key.XXH64)
	if err != nil {
		return false, err
	}
	return stored == text, nil
}

// Lookup devolve a célula de key e se a chave existe.
func (d *Dictionary) Lookup(key Key) (Cell, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	entry, ok := d.entries[key.String()]
	return entry.Cell, ok
}

// Len devolve o número de chaves (nunca o número de conteúdos distintos).
func (d *Dictionary) Len() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.entries)
}

// Entries devolve todas as entradas ordenadas por Compare (determinístico,
// independente da ordem de inserção).
func (d *Dictionary) Entries() []Entry {
	d.mu.RLock()
	out := make([]Entry, 0, len(d.entries))
	for _, entry := range d.entries {
		out = append(out, entry)
	}
	d.mu.RUnlock()
	slices.SortFunc(out, func(a, b Entry) int { return Compare(a.Key, b.Key) })
	return out
}

// Resolve devolve o texto de key. locale vazio usa key.Locale; qualquer locale
// é canonizado.
//
// A tupla (locale, key.XXH64) é consultada no pool primeiro: é o que permite o
// MESMO hash resolver "Hello!" em us e "Olá!" em br (source e target
// compartilham hash e trocam só o locale). Se a tupla não existe, uma célula
// literal responde pelo próprio texto e uma referência (ou chave ausente)
// devolve ErrUnresolvedRef.
func (d *Dictionary) Resolve(key Key, locale string) (string, error) {
	if locale == "" {
		locale = key.Locale
	}
	d.mu.RLock()
	entry, ok := d.entries[key.String()]
	pool := d.pool
	d.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("%w: chave %q ausente do dicionário", ErrUnresolvedRef, key.String())
	}
	text, err := pool.Resolve(locale, key.XXH64)
	if err == nil {
		return text, nil
	}
	if !errors.Is(err, ErrUnresolvedRef) {
		return "", err
	}
	if entry.Cell.IsLiteral() {
		return entry.Cell.Text, nil
	}
	return "", fmt.Errorf("%w: célula %s da chave %q", ErrUnresolvedRef, entry.Cell, key.String())
}
