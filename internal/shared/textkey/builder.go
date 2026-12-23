package textkey

// Builder combina o pool de conteúdo e o dicionário no fluxo de linhas:
// adicionar (locale, hash, texto) -> chave e resolver o dicionário inteiro.
// O pool pode ser compartilhado entre builders (NewBuilderWithPool).
type Builder struct {
	dict *Dictionary
}

// NewBuilder cria um builder com pool próprio.
func NewBuilder() *Builder {
	return NewBuilderWithPool(NewContentPool())
}

// NewBuilderWithPool cria um builder usando pool (nil cria um novo).
func NewBuilderWithPool(pool *ContentPool) *Builder {
	return &Builder{dict: NewDictionaryWithPool(pool)}
}

// Dictionary devolve o dicionário do builder.
func (b *Builder) Dictionary() *Dictionary { return b.dict }

// Pool devolve o pool de conteúdo do builder.
func (b *Builder) Pool() *ContentPool { return b.dict.Pool() }

// Add associa uma chave completa a text (mesmo contrato de Dictionary.Add).
func (b *Builder) Add(key Key, text string) (Cell, error) {
	return b.dict.Add(key, text)
}

// AddLine adiciona uma linha de texto: scope traz o escopo de origem e o
// Order, e locale/hash/text completam a identidade (locale é canonizado;
// XXH64 e Raw vêm do hash e do texto). Devolve a chave montada.
//
// Se scope trouxer o par Src/Dst, locale precisa ser um dos dois
// (Key.Validate). Para traduzir uma chave já existente sem perder o raw/hash
// do source, use AddTranslation.
func (b *Builder) AddLine(scope Key, locale, hash, text string) (Key, Cell, error) {
	key := scope
	key.Locale = CanonicalLocale(locale)
	key.XXH64 = hash
	key.Raw = text
	cell, err := b.dict.Add(key, text)
	if err != nil {
		return Key{}, Cell{}, err
	}
	return key, cell, nil
}

// AddTranslation adiciona a tradução de uma chave existente: a chave mantém
// escopo, order, hash e raw do source e troca só o locale. O texto traduzido
// mora no pool sob (locale, hash), então source e target compartilham o hash.
func (b *Builder) AddTranslation(key Key, locale, text string) (Key, Cell, error) {
	translated := key
	translated.Locale = CanonicalLocale(locale)
	cell, err := b.dict.Add(translated, text)
	if err != nil {
		return Key{}, Cell{}, err
	}
	return translated, cell, nil
}

// ResolvedEntry é uma chave do dicionário com o texto resolvido no seu locale.
type ResolvedEntry struct {
	Key  Key
	Text string
}

// ResolveAll resolve o dicionário inteiro na ordem de Entries (Compare). A
// primeira referência não resolvida interrompe e devolve ErrUnresolvedRef.
func (b *Builder) ResolveAll() ([]ResolvedEntry, error) {
	entries := b.dict.Entries()
	out := make([]ResolvedEntry, 0, len(entries))
	for _, entry := range entries {
		text, err := b.dict.Resolve(entry.Key, entry.Key.Locale)
		if err != nil {
			return nil, err
		}
		out = append(out, ResolvedEntry{Key: entry.Key, Text: text})
	}
	return out, nil
}
