package textkey

import (
	"errors"
	"sync"
	"testing"
)

// Intern deduplica por (locale, hash): a primeira ocorrência é literal e as
// demais são referência; o locale é canonizado antes de entrar na tupla.
func TestPoolInternDeduplicates(t *testing.T) {
	pool := NewContentPool()
	h := ContentHash("texto repetido")

	first, err := pool.Intern("us", h, "texto repetido")
	if err != nil {
		t.Fatalf("Intern primeira: %v", err)
	}
	if !first.IsLiteral() || first.Text != "texto repetido" || first.Hash != "" {
		t.Fatalf("primeira célula = %#v, quer literal com o texto", first)
	}

	second, err := pool.Intern("us", h, "texto repetido")
	if err != nil {
		t.Fatalf("Intern segunda: %v", err)
	}
	if !second.IsRef() || second.Hash != h || second.Text != "" {
		t.Fatalf("segunda célula = %#v, quer referência a %q", second, h)
	}

	// "EN" é alias canônico de "us": mesma tupla, mesma referência.
	alias, err := pool.Intern("EN", h, "texto repetido")
	if err != nil {
		t.Fatalf("Intern alias: %v", err)
	}
	if !alias.IsRef() {
		t.Fatalf("alias = %#v, quer referência", alias)
	}
	if pool.Len() != 1 {
		t.Fatalf("pool tem %d tuplas, quer 1", pool.Len())
	}

	got, err := pool.Resolve("us", h)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != "texto repetido" {
		t.Fatalf("Resolve = %q, quer %q", got, "texto repetido")
	}
}

// 2. Mesmo hash e mesmo locale com textos diferentes: ErrHashCollision, sem
// substituir o texto armazenado.
func TestPoolHashCollision(t *testing.T) {
	pool := NewContentPool()
	h := ContentHash("Hello!")
	if _, err := pool.Intern("us", h, "Hello!"); err != nil {
		t.Fatalf("Intern primeira: %v", err)
	}
	if _, err := pool.Intern("us", h, "Olá!"); !errors.Is(err, ErrHashCollision) {
		t.Fatalf("Intern com texto diferente: err = %v, quer ErrHashCollision", err)
	}
	got, err := pool.Resolve("us", h)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != "Hello!" {
		t.Fatalf("colisão substituiu o texto: %q", got)
	}

	collisions := pool.HashCollisions()
	if len(collisions) != 1 {
		t.Fatalf("%d colisões registradas, quer 1", len(collisions))
	}
	c := collisions[0]
	if c.Locale != "us" || c.Hash != h || c.Stored != "Hello!" || c.Incoming != "Olá!" {
		t.Fatalf("colisão = %#v", c)
	}
}

// 3. O mesmo hash em locales diferentes NÃO colide: a resolução é por locale.
func TestPoolLocaleSensitivity(t *testing.T) {
	pool := NewContentPool()
	h := ContentHash("Hello!")
	if _, err := pool.Intern("us", h, "Hello!"); err != nil {
		t.Fatalf("Intern us: %v", err)
	}
	if _, err := pool.Intern("br", h, "Olá!"); err != nil {
		t.Fatalf("locale diferente não pode colidir: %v", err)
	}
	if pool.Len() != 2 {
		t.Fatalf("pool tem %d tuplas, quer 2", pool.Len())
	}
	for locale, want := range map[string]string{"us": "Hello!", "br": "Olá!", "PT-BR": "Olá!"} {
		got, err := pool.Resolve(locale, h)
		if err != nil {
			t.Fatalf("Resolve(%q): %v", locale, err)
		}
		if got != want {
			t.Fatalf("Resolve(%q) = %q, quer %q", locale, got, want)
		}
	}
}

// 4. Referência sem entrada no pool é erro, nunca resolução silenciosa.
func TestPoolUnresolved(t *testing.T) {
	pool := NewContentPool()
	if _, err := pool.Resolve("us", ContentHash("fantasma")); !errors.Is(err, ErrUnresolvedRef) {
		t.Fatalf("Resolve ausente: err = %v, quer ErrUnresolvedRef", err)
	}
	// Hash inválido não entra no pool.
	if _, err := pool.Intern("us", "xyz", "texto"); !errors.Is(err, ErrHash) {
		t.Fatalf("Intern hash inválido: err = %v, quer ErrHash", err)
	}
	if pool.Len() != 0 {
		t.Fatalf("pool tem %d tuplas, quer 0", pool.Len())
	}
}

// 9. Texto vazio e só-espaços têm hash canônico próprio (sem fallback
// posicional) e resolvem de volta ao texto original.
func TestPoolEmptyAndWhitespace(t *testing.T) {
	pool := NewContentPool()
	empty, spaces := ContentHash(""), ContentHash("   ")
	if empty == spaces {
		t.Fatal("texto vazio e só-espaços não podem compartilhar o hash")
	}
	if _, err := pool.Intern("us", empty, ""); err != nil {
		t.Fatalf("Intern vazio: %v", err)
	}
	if _, err := pool.Intern("us", spaces, "   "); err != nil {
		t.Fatalf("Intern espaços: %v", err)
	}
	if pool.Len() != 2 {
		t.Fatalf("pool tem %d tuplas, quer 2", pool.Len())
	}
	cases := []struct{ hash, want string }{{empty, ""}, {spaces, "   "}}
	for _, tc := range cases {
		got, err := pool.Resolve("us", tc.hash)
		if err != nil {
			t.Fatalf("Resolve(%q): %v", tc.hash, err)
		}
		if got != tc.want {
			t.Fatalf("Resolve(%q) = %q, quer %q", tc.hash, got, tc.want)
		}
	}
}

// 8. Pool concorrente: inserções paralelas da mesma tupla convergem para uma
// entrada e todas resolvem o mesmo texto (resultado independente do
// escalonamento).
func TestPoolConcurrentIntern(t *testing.T) {
	const workers = 64
	pool := NewContentPool()
	h := ContentHash("mesmo texto")
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := pool.Intern("us", h, "mesmo texto"); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("Intern concorrente: %v", err)
	}
	if pool.Len() != 1 {
		t.Fatalf("pool tem %d tuplas, quer 1", pool.Len())
	}
	got, err := pool.Resolve("us", h)
	if err != nil || got != "mesmo texto" {
		t.Fatalf("Resolve = (%q, %v), quer (%q, nil)", got, err, "mesmo texto")
	}
}
