package textkey

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"sync"
	"testing"
)

// dedupeKey monta uma chave válida de escopo FF13 com o conteúdo dado.
func dedupeKey(path string, order uint64, locale, text string) Key {
	return Key{
		Title:    "FF13",
		Version:  "1",
		Platform: "pc",
		Part:     "part1",
		Locale:   locale,
		Path:     path,
		Order:    order,
		XXH64:    ContentHash(text),
		Raw:      text,
	}
}

// 1. Cem conteúdos idênticos em 100 paths distintos: 100 chaves no
// dicionário (nenhuma colapsada), 1 texto literal + 99 referências, todas
// resolvendo para o mesmo texto.
func TestDictionaryRepeatedContentDistinctPaths(t *testing.T) {
	const n = 100
	const text = "texto cem vezes repetido"
	dict := NewDictionary()
	keys := make([]Key, 0, n)
	for i := 0; i < n; i++ {
		key := dedupeKey(fmt.Sprintf("txtres/book/arquivo_%03d/txtres", i), uint64(i), "us", text)
		cell, err := dict.Add(key, text)
		if err != nil {
			t.Fatalf("Add(%d): %v", i, err)
		}
		if i == 0 && !cell.IsLiteral() {
			t.Fatalf("primeira célula = %#v, quer literal", cell)
		}
		if i > 0 && !cell.IsRef() {
			t.Fatalf("célula %d = %#v, quer referência", i, cell)
		}
		keys = append(keys, key)
	}
	if got := dict.Len(); got != n {
		t.Fatalf("dicionário tem %d chaves, quer %d (criação de chave não deduplica)", got, n)
	}
	if got := dict.Pool().Len(); got != 1 {
		t.Fatalf("pool tem %d conteúdos, quer 1", got)
	}

	entries := dict.Entries()
	if len(entries) != n {
		t.Fatalf("Entries() tem %d entradas, quer %d", len(entries), n)
	}
	literals, refs := 0, 0
	for _, entry := range entries {
		switch entry.Cell.Kind {
		case CellLiteral:
			literals++
		case CellRef:
			refs++
		}
	}
	if literals != 1 || refs != n-1 {
		t.Fatalf("%d literais e %d referências, quer 1 e %d", literals, refs, n-1)
	}

	seen := make(map[string]struct{}, n)
	for _, entry := range entries {
		id := entry.Key.String()
		if _, dup := seen[id]; dup {
			t.Fatalf("chave colapsada: %q", id)
		}
		seen[id] = struct{}{}
	}
	for _, key := range keys {
		got, err := dict.Resolve(key, key.Locale)
		if err != nil {
			t.Fatalf("Resolve(%q): %v", key.String(), err)
		}
		if got != text {
			t.Fatalf("Resolve(%q) = %q, quer %q", key.String(), got, text)
		}
	}
}

// 2. A colisão de hash chega pelo dicionário: chaves distintas, mesma tupla
// (locale, hash), texto diferente -> ErrHashCollision sem substituir nada.
func TestDictionaryHashCollision(t *testing.T) {
	dict := NewDictionary()
	first := dedupeKey("a/x", 1, "us", "Hello!")
	if _, err := dict.Add(first, "Hello!"); err != nil {
		t.Fatalf("Add primeira: %v", err)
	}
	second := first
	second.Path = "b/x"
	second.Raw = "Olá!"
	if _, err := dict.Add(second, "Olá!"); !errors.Is(err, ErrHashCollision) {
		t.Fatalf("Add com texto diferente: err = %v, quer ErrHashCollision", err)
	}
	if dict.Len() != 1 {
		t.Fatalf("dicionário tem %d chaves, quer 1 (a colisão não pode inserir)", dict.Len())
	}
	got, err := dict.Resolve(first, "us")
	if err != nil || got != "Hello!" {
		t.Fatalf("Resolve = (%q, %v), quer (%q, nil)", got, err, "Hello!")
	}
}

// 3. Mesmo hash em locales diferentes não colide; o dicionário resolve o
// texto certo por locale, mesmo com source e target compartilhando o hash.
func TestDictionaryLocaleSensitivity(t *testing.T) {
	us, br := "us", "br"
	dict := NewDictionary()
	source := dedupeKey("path/x", 3, us, "Hello!")
	source.Src, source.Dst = &us, &br
	target := source
	target.Locale = br
	if _, err := dict.Add(source, "Hello!"); err != nil {
		t.Fatalf("Add source: %v", err)
	}
	if _, err := dict.Add(target, "Olá!"); err != nil {
		t.Fatalf("Add target: %v", err)
	}

	cases := []struct {
		name   string
		key    Key
		locale string
		want   string
	}{
		{"source/us", source, "us", "Hello!"},
		{"target/br", target, "br", "Olá!"},
		{"target em us", target, "us", "Hello!"},
		{"source em br", source, "br", "Olá!"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := dict.Resolve(tc.key, tc.locale)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if got != tc.want {
				t.Fatalf("Resolve = %q, quer %q", got, tc.want)
			}
		})
	}
}

// 4. Chave ausente e referência órfã (sem entrada no pool) devolvem
// ErrUnresolvedRef.
func TestDictionaryUnresolved(t *testing.T) {
	missing := dedupeKey("path/missing", 1, "us", "fantasma")
	dict := NewDictionary()
	if _, err := dict.Resolve(missing, "us"); !errors.Is(err, ErrUnresolvedRef) {
		t.Fatalf("Resolve de chave ausente: err = %v, quer ErrUnresolvedRef", err)
	}

	// Referência apontando para hash que o pool não tem.
	orphan := NewDictionaryWithPool(NewContentPool())
	orphan.entries[missing.String()] = Entry{
		Key:  missing,
		Cell: Cell{Kind: CellRef, Hash: missing.XXH64},
	}
	if _, err := orphan.Resolve(missing, "us"); !errors.Is(err, ErrUnresolvedRef) {
		t.Fatalf("Resolve de referência órfã: err = %v, quer ErrUnresolvedRef", err)
	}
}

// 5. Re-adicionar a mesma chave com o mesmo conteúdo é idempotente; com
// conteúdo diferente é ErrDuplicateKey sem tocar no pool.
func TestDictionaryDuplicateKey(t *testing.T) {
	dict := NewDictionary()
	key := dedupeKey("path/dup", 7, "us", "conteúdo")
	first, err := dict.Add(key, "conteúdo")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if !first.IsLiteral() {
		t.Fatalf("primeira célula = %#v, quer literal", first)
	}
	again, err := dict.Add(key, "conteúdo")
	if err != nil {
		t.Fatalf("re-add idempotente: %v", err)
	}
	if again != first {
		t.Fatalf("re-add mudou a célula: %#v, quer %#v", again, first)
	}
	if dict.Len() != 1 || dict.Pool().Len() != 1 {
		t.Fatalf("estado após idempotência: %d chaves, %d conteúdos", dict.Len(), dict.Pool().Len())
	}

	if _, err := dict.Add(key, "outro conteúdo"); !errors.Is(err, ErrDuplicateKey) {
		t.Fatalf("Add com conteúdo diferente: err = %v, quer ErrDuplicateKey", err)
	}
	if dict.Len() != 1 || dict.Pool().Len() != 1 {
		t.Fatalf("estado após duplicata: %d chaves, %d conteúdos", dict.Len(), dict.Pool().Len())
	}
	if got, err := dict.Resolve(key, "us"); err != nil || got != "conteúdo" {
		t.Fatalf("Resolve = (%q, %v), quer (%q, nil)", got, err, "conteúdo")
	}

	// Re-add de uma chave que ficou como referência também é idempotente.
	refKey := dedupeKey("path/dup2", 8, "us", "conteúdo")
	refCell, err := dict.Add(refKey, "conteúdo")
	if err != nil || !refCell.IsRef() {
		t.Fatalf("Add segunda chave = (%#v, %v), quer referência sem erro", refCell, err)
	}
	againRef, err := dict.Add(refKey, "conteúdo")
	if err != nil {
		t.Fatalf("re-add de referência: %v", err)
	}
	if againRef != refCell {
		t.Fatalf("re-add mudou a referência: %#v, quer %#v", againRef, refCell)
	}
}

// 6. Embaralhamento determinístico: inserir em ordem aleatória e listar via
// Entries() devolve exatamente a sequência ordenada original; todas resolvem.
func TestDictionaryEntriesDeterministic(t *testing.T) {
	const n = 60
	lines := make([]Key, 0, n)
	for i := 0; i < n; i++ {
		text := fmt.Sprintf("linha %02d", i%10) // conteúdos repetidos
		lines = append(lines, dedupeKey(fmt.Sprintf("path/%02d", i%7), uint64(i), "us", text))
	}
	slices.SortFunc(lines, Compare)

	shuffled := slices.Clone(lines)
	r := rand.New(rand.NewSource(42))
	r.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	dict := NewDictionary()
	for _, key := range shuffled {
		if _, err := dict.Add(key, key.Raw); err != nil {
			t.Fatalf("Add(%q): %v", key.String(), err)
		}
	}

	entries := dict.Entries()
	if len(entries) != n {
		t.Fatalf("Entries() tem %d entradas, quer %d", len(entries), n)
	}
	for i := range lines {
		if got := Compare(entries[i].Key, lines[i]); got != 0 {
			t.Fatalf("Entries()[%d] fora da ordem original (Compare = %d)", i, got)
		}
		if i > 0 && Compare(entries[i-1].Key, entries[i].Key) >= 0 {
			t.Fatalf("Entries() não é estritamente ordenado no índice %d", i)
		}
	}
	for _, entry := range entries {
		got, err := dict.Resolve(entry.Key, entry.Key.Locale)
		if err != nil {
			t.Fatalf("Resolve(%q): %v", entry.Key.String(), err)
		}
		if got != entry.Key.Raw {
			t.Fatalf("Resolve(%q) = %q, quer %q", entry.Key.String(), got, entry.Key.Raw)
		}
	}
}

// 7. Reconstrução: para cada chave, Parse(key.String()) devolve a mesma chave
// e o dicionário reconstruído resolve ao mesmo texto.
func TestDictionaryRebuildFromKeyStrings(t *testing.T) {
	const n = 30
	original := NewDictionary()
	for i := 0; i < n; i++ {
		text := fmt.Sprintf("texto %02d", i%4)
		key := dedupeKey(fmt.Sprintf("path/%02d/x", i%5), uint64(i), "us", text)
		if _, err := original.Add(key, text); err != nil {
			t.Fatalf("Add(%d): %v", i, err)
		}
	}

	rebuilt := NewDictionary()
	for _, entry := range original.Entries() {
		parsed, err := Parse(entry.Key.String())
		if err != nil {
			t.Fatalf("Parse(%q): %v", entry.Key.String(), err)
		}
		if !reflect.DeepEqual(parsed, entry.Key) {
			t.Fatalf("Parse(String()) divergiu:\n  veio %#v\n  quer %#v", parsed, entry.Key)
		}
		want, err := original.Resolve(entry.Key, entry.Key.Locale)
		if err != nil {
			t.Fatalf("Resolve original: %v", err)
		}
		if _, err := rebuilt.Add(parsed, want); err != nil {
			t.Fatalf("Add reconstruída: %v", err)
		}
		got, err := rebuilt.Resolve(parsed, parsed.Locale)
		if err != nil {
			t.Fatalf("Resolve reconstruída: %v", err)
		}
		if got != want {
			t.Fatalf("Resolve reconstruída = %q, quer %q", got, want)
		}
	}
	if rebuilt.Len() != original.Len() || rebuilt.Pool().Len() != original.Pool().Len() {
		t.Fatalf("reconstrução divergiu: %d/%d chaves e %d/%d conteúdos",
			rebuilt.Len(), original.Len(), rebuilt.Pool().Len(), original.Pool().Len())
	}
}

// 8. Concorrência: Adds paralelos não perdem chaves nem conteúdos e o
// resultado é determinístico (verificado pela resolução, não pelo
// escalonamento). Rode com -race quando o ambiente permitir.
func TestDictionaryConcurrentAdd(t *testing.T) {
	const n = 200
	keys := make([]Key, 0, n)
	for i := 0; i < n; i++ {
		keys = append(keys, dedupeKey(
			fmt.Sprintf("path/%03d", i%17), uint64(i), "us", fmt.Sprintf("texto %02d", i%13)))
	}

	dict := NewDictionary()
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for _, key := range keys {
		wg.Add(1)
		go func(k Key) {
			defer wg.Done()
			if _, err := dict.Add(k, k.Raw); err != nil {
				errs <- err
			}
		}(key)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("Add concorrente: %v", err)
	}
	if dict.Len() != n {
		t.Fatalf("dicionário tem %d chaves, quer %d", dict.Len(), n)
	}
	entries := dict.Entries()
	for i := 1; i < len(entries); i++ {
		if Compare(entries[i-1].Key, entries[i].Key) >= 0 {
			t.Fatalf("Entries() não ordenado após concorrência no índice %d", i)
		}
	}
	for _, entry := range entries {
		got, err := dict.Resolve(entry.Key, entry.Key.Locale)
		if err != nil {
			t.Fatalf("Resolve(%q): %v", entry.Key.String(), err)
		}
		if got != entry.Key.Raw {
			t.Fatalf("Resolve(%q) = %q, quer %q", entry.Key.String(), got, entry.Key.Raw)
		}
	}

	// A mesma chave em paralelo: idempotente, uma entrada.
	key := dedupeKey("same/key", 1, "us", "mesmo")
	var wg2 sync.WaitGroup
	errs2 := make(chan error, n)
	for i := 0; i < n; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			if _, err := dict.Add(key, "mesmo"); err != nil {
				errs2 <- err
			}
		}()
	}
	wg2.Wait()
	close(errs2)
	for err := range errs2 {
		t.Fatalf("Add concorrente da mesma chave: %v", err)
	}
	if _, ok := dict.Lookup(key); !ok {
		t.Fatal("chave concorrente não foi inserida")
	}
}

// 9. Texto vazio e só-espaços no dicionário: hashes canônicos distintos, sem
// fallback posicional, e a resolução devolve o texto original.
func TestDictionaryEmptyAndWhitespace(t *testing.T) {
	empty, spaces := ContentHash(""), ContentHash("   ")
	if empty == spaces {
		t.Fatal("texto vazio e só-espaços não podem compartilhar o hash")
	}
	dict := NewDictionary()
	emptyKey := dedupeKey("path/empty", 1, "us", "")
	spaceKey := dedupeKey("path/spaces", 1, "us", "   ")
	if _, err := dict.Add(emptyKey, ""); err != nil {
		t.Fatalf("Add vazio: %v", err)
	}
	if _, err := dict.Add(spaceKey, "   "); err != nil {
		t.Fatalf("Add espaços: %v", err)
	}
	for _, tc := range []struct {
		key  Key
		want string
	}{{emptyKey, ""}, {spaceKey, "   "}} {
		got, err := dict.Resolve(tc.key, "us")
		if err != nil {
			t.Fatalf("Resolve(%q): %v", tc.key.String(), err)
		}
		if got != tc.want {
			t.Fatalf("Resolve(%q) = %q, quer %q", tc.key.String(), got, tc.want)
		}
	}

	// Mesmo path/order, conteúdo diferente: chave diferente pelo hash.
	other := emptyKey
	other.Raw, other.XXH64 = "   ", spaces
	if other.String() == emptyKey.String() {
		t.Fatal("conteúdo diferente não pode colapsar na mesma chave")
	}
	if _, err := dict.Add(other, "   "); err != nil {
		t.Fatalf("Add outra chave: %v", err)
	}
	got, err := dict.Resolve(other, "us")
	if err != nil || got != "   " {
		t.Fatalf("Resolve = (%q, %v), quer (%q, nil)", got, err, "   ")
	}
}

func TestCellString(t *testing.T) {
	lit := Cell{Kind: CellLiteral, Text: "Olá \"mundo\""}
	ref := Cell{Kind: CellRef, Hash: ContentHash("x")}
	if got := lit.String(); got != CellFormat+`|lit|"Olá \"mundo\""` {
		t.Fatalf("literal = %q", got)
	}
	if got := ref.String(); got != CellFormat+"|ref|"+ref.Hash {
		t.Fatalf("ref = %q", got)
	}
	if got := CellKind(99).String(); got != "unknown" {
		t.Fatalf("kind desconhecido = %q", got)
	}
}
