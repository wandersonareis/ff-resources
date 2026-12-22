package textkey

import "testing"

// AddLine monta a chave (locale canonizado, hash e raw da linha) e ResolveAll
// devolve o dicionário inteiro ordenado com os textos resolvidos.
func TestBuilderAddLineAndResolveAll(t *testing.T) {
	b := NewBuilder()
	scope := Key{
		Title: "FFX", Version: "HD", Platform: "ps3",
		Path: "ffx_ps2/ffx/master/new_uspc/event/obj_ps3/az/azit0000/azit0000.bin",
	}
	texts := []string{"primeira", "repetida", "repetida", "última"}
	for i, text := range texts {
		scope.Order = uint64(i)
		key, _, err := b.AddLine(scope, "US", ContentHash(text), text)
		if err != nil {
			t.Fatalf("AddLine(%d): %v", i, err)
		}
		if key.Locale != "us" {
			t.Fatalf("locale = %q, quer canonizado %q", key.Locale, "us")
		}
		if key.Order != uint64(i) || key.Raw != text || key.XXH64 != ContentHash(text) {
			t.Fatalf("chave montada = %#v", key)
		}
	}
	if got := b.Dictionary().Len(); got != len(texts) {
		t.Fatalf("dicionário tem %d chaves, quer %d", got, len(texts))
	}
	if got := b.Pool().Len(); got != 3 {
		t.Fatalf("pool tem %d conteúdos, quer 3", got)
	}

	resolved, err := b.ResolveAll()
	if err != nil {
		t.Fatalf("ResolveAll: %v", err)
	}
	if len(resolved) != len(texts) {
		t.Fatalf("ResolveAll devolveu %d entradas, quer %d", len(resolved), len(texts))
	}
	for i, entry := range resolved {
		if entry.Key.Order != uint64(i) {
			t.Fatalf("entrada %d tem order %d (fora da ordem)", i, entry.Key.Order)
		}
		if entry.Text != texts[i] {
			t.Fatalf("entrada %d = %q, quer %q", i, entry.Text, texts[i])
		}
	}
}

// 10. Cópia source->target troca só o locale (hash/raw preservados); resolver
// us e br devolve os textos correspondentes; desfazer e promover a tradução
// preservam o hash.
func TestBuilderSourceTargetCopyAndPromote(t *testing.T) {
	src, dst := "us", "br"
	h := ContentHash("Hello!")
	base := Key{
		Title: "FF13", Version: "1", Platform: "pc", Part: "part1",
		Locale: src, Path: "txtres/event/ev_comn_020/txtres", Order: 5,
		XXH64: h, Raw: "Hello!",
		Src: &src, Dst: &dst,
	}
	b := NewBuilder()
	if _, _, err := b.AddLine(base, src, h, "Hello!"); err != nil {
		t.Fatalf("AddLine: %v", err)
	}

	target := base
	target.Locale = dst
	if _, err := b.Add(target, "Olá!"); err != nil {
		t.Fatalf("Add tradução: %v", err)
	}

	dict := b.Dictionary()
	cases := []struct {
		name   string
		key    Key
		locale string
		want   string
	}{
		{"source/us", base, "us", "Hello!"},
		{"target/br", target, "br", "Olá!"},
		{"target em us", target, "us", "Hello!"},
		{"source em br", base, "br", "Olá!"},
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

	// Desfazer: só o locale volta, a chave é a original e o hash não muda.
	undo := target
	undo.Locale = src
	if undo.String() != base.String() {
		t.Fatalf("desfazer não restaurou a chave:\n  %q\n  %q", undo.String(), base.String())
	}
	if undo.XXH64 != h {
		t.Fatalf("desfazer mudou o hash: %q", undo.XXH64)
	}

	// Promover a tradução: remove o par e mantém o hash.
	promoted := target
	promoted.Src, promoted.Dst = nil, nil
	if promoted.XXH64 != h {
		t.Fatalf("promover mudou o hash: %q", promoted.XXH64)
	}
	if _, err := b.Add(promoted, "Olá!"); err != nil {
		t.Fatalf("Add promovida: %v", err)
	}
	got, err := dict.Resolve(promoted, dst)
	if err != nil {
		t.Fatalf("Resolve promovida: %v", err)
	}
	if got != "Olá!" {
		t.Fatalf("Resolve promovida = %q, quer %q", got, "Olá!")
	}
}
