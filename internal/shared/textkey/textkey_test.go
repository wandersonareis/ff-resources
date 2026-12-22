package textkey

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func ptr(s string) *string { return &s }

func mustParse(t *testing.T, s string) Key {
	t.Helper()
	k, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return k
}

// replaceSegment troca um segmento (índice 0 = prefixo) da forma textual.
func replaceSegment(t *testing.T, s string, index int, value string) string {
	t.Helper()
	parts := strings.Split(s, Separator)
	if index < 0 || index >= len(parts) {
		t.Fatalf("segmento %d fora de %q", index, s)
	}
	parts[index] = value
	return strings.Join(parts, Separator)
}

func sampleKey() Key {
	return Key{
		Title:    "FFX",
		Version:  "HD",
		Platform: "ps3",
		Part:     "",
		Locale:   "us",
		Path:     "ffx_ps2/ffx/master/new_uspc/event/obj_ps3/az/azit0000/azit0000.bin",
		Variant:  "",
		Order:    7,
		XXH64:    ContentHash("fala do evento"),
		Raw:      "fala do evento",
	}
}

func withoutOrder(k Key) Key {
	k.Order = 0
	return k
}

func withoutLocale(k Key) Key {
	k.Locale = ""
	return k
}

// 1. Round-trip: Parse(String(k)) == k, com e sem par, campos vazios, raw
// vazio, path com "/", campos com "|", "%", espaços e unicode.
func TestParseRoundTrip(t *testing.T) {
	pair := sampleKey()
	pair.Locale = "br"
	pair.Src, pair.Dst = ptr("us"), ptr("br")

	special := Key{
		Title:    "FF | X % 100",
		Version:  "v1 ü",
		Platform: "PC",
		Part:     "part 1",
		Locale:   "xx-yy",
		Path:     "zone/z004/txtres/ac/ac_bodm_230/txtres",
		Variant:  "v a r",
		Order:    999_999_999_999,
		XXH64:    ContentHash("Olá, mundo ✓ 100% | fim"),
		Raw:      "Olá, mundo ✓ 100% | fim",
	}

	empty := Key{XXH64: ContentHash("")}

	emptyPair := sampleKey()
	emptyPair.Part = ""
	emptyPair.Variant = ""
	emptyPair.Raw = ""
	emptyPair.Locale = "jp"
	emptyPair.Src, emptyPair.Dst = ptr("jp"), ptr("br")

	controls := sampleKey()
	controls.Title = "FF\tX"
	controls.Part = "part\r1"
	controls.Path = "a\nb\x7f\u0080\u009f/c"
	controls.Variant = "v\t1"
	controls.Raw = "linha 1\r\nlinha 2\ttab\x00nul\x7fdel\u0080c1\u009f"
	controls.XXH64 = ContentHash(controls.Raw)

	cases := []struct {
		name string
		key  Key
	}{
		{"sem par", sampleKey()},
		{"com par", pair},
		{"campos especiais", special},
		{"tudo vazio", empty},
		{"par com raw vazio", emptyPair},
		{"controles", controls},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.key.String()
			wantSegments := baseSegments
			if tc.key.HasPair() {
				wantSegments = pairSegments
			}
			if got := len(strings.Split(s, Separator)); got != wantSegments {
				t.Fatalf("String() = %q tem %d segmentos, quer %d", s, got, wantSegments)
			}
			parsed := mustParse(t, s)
			if !reflect.DeepEqual(parsed, tc.key) {
				t.Fatalf("round-trip divergiu:\n  veio %#v\n  quer %#v", parsed, tc.key)
			}
			if again := parsed.String(); again != s {
				t.Fatalf("String(Parse(%q)) = %q", s, again)
			}
		})
	}
}

// 2. Controles: tab, newline, CR, DEL e C1 são percent-encoded em %XX
// maiúsculo sobre os bytes UTF-8, a codificação é injetora e o round-trip
// Parse(String(k)) == k vale para qualquer campo.
func TestControlEscaping(t *testing.T) {
	values := []struct {
		name  string
		value string
		want  string
	}{
		{"tab", "a\tb", "a%09b"},
		{"newline", "a\nb", "a%0Ab"},
		{"cr", "a\rb", "a%0Db"},
		{"crlf", "a\r\nb", "a%0D%0Ab"},
		{"nul", "a\x00b", "a%00b"},
		{"del", "a\x7fb", "a%7Fb"},
		{"c1-80", "a\u0080b", "a%C2%80b"},
		{"c1-9f", "a\u009fb", "a%C2%9Fb"},
		{"mix", "x\t\n\r\x00\x7f\u0080\u009f|%y", "x%09%0A%0D%00%7F%C2%80%C2%9F%7C%25y"},
		{"imprimível", "Olá, mundo ✓ 100% / fim", "Olá, mundo ✓ 100%25 / fim"},
	}
	for _, tc := range values {
		t.Run(tc.name, func(t *testing.T) {
			if got := escape(tc.value); got != tc.want {
				t.Fatalf("escape(%q) = %q, quer %q", tc.value, got, tc.want)
			}
			if got, err := parseField("x", tc.want); err != nil || got != tc.value {
				t.Fatalf("parseField(%q) = %q, %v; quer %q", tc.want, got, err, tc.value)
			}

			k := sampleKey()
			k.Title = "T" + tc.value
			k.Path = "dir/" + tc.value + "/f.bin"
			k.Variant = tc.value
			k.Raw = tc.value
			k.XXH64 = ContentHash(tc.value)
			s := k.String()
			for _, r := range s {
				if isControl(r) {
					t.Fatalf("String() ainda tem controle cru %U em %q", r, s)
				}
			}
			if parsed := mustParse(t, s); !reflect.DeepEqual(parsed, k) {
				t.Fatalf("round-trip divergiu:\n  veio %#v\n  quer %#v", parsed, k)
			}
		})
	}

	// Injetividade: valores distintos nunca colapsam no mesmo campo canônico.
	distinct := []string{
		"\n", "%0A", "%0a", "|", "%7C", "\u0080", "%C2%80", "\t", "%09",
		"a", "a\n", "a\t", "\x00", "%00",
	}
	seen := make(map[string]string, len(distinct))
	for _, v := range distinct {
		e := escape(v)
		if prev, ok := seen[e]; ok && prev != v {
			t.Fatalf("%q e %q colidem no mesmo escape %q", prev, v, e)
		}
		seen[e] = v
	}
}

// Canônica: String() de chave parseada é idêntica à entrada canônica;
// entradas não canônicas são rejeitadas (order/hash) ou canonizadas (locale e
// caixa do escape), conforme documentado.
func TestCanonicalForm(t *testing.T) {
	base := sampleKey().String()
	if got := mustParse(t, base).String(); got != base {
		t.Fatalf("String(Parse(base)) = %q, quer %q", got, base)
	}

	// Locale não canônico é canonizado no Parse (regra documentada).
	parsed := mustParse(t, replaceSegment(t, base, 5, "PT_br"))
	if parsed.Locale != "br" {
		t.Fatalf("locale = %q, quer %q", parsed.Locale, "br")
	}
	if parsed.String() == replaceSegment(t, base, 5, "PT_br") {
		t.Fatal("String() deveria reescrever o locale na forma canônica")
	}

	// Order curto e hash maiúsculo são rejeitados (regra documentada).
	if _, err := Parse(replaceSegment(t, base, 8, "7")); !errors.Is(err, ErrOrder) {
		t.Fatalf("order curto: err = %v, quer ErrOrder", err)
	}
	if _, err := Parse(replaceSegment(t, base, 9, strings.ToUpper(mustParse(t, base).XXH64))); !errors.Is(err, ErrHash) {
		t.Fatalf("hash maiúsculo: err = %v, quer ErrHash", err)
	}

	// Escape hex em caixa baixa é aceito e reescrito como %7C.
	k := sampleKey()
	k.Path = "a|b/c"
	s := k.String()
	if !strings.Contains(s, "a%7Cb/c") {
		t.Fatalf("String() = %q, quer escape canônico em a%%7Cb/c", s)
	}
	lowered := strings.Replace(s, "a%7Cb", "a%7cb", 1)
	parsed = mustParse(t, lowered)
	if parsed.Path != "a|b/c" {
		t.Fatalf("path = %q, quer %q", parsed.Path, "a|b/c")
	}
	if parsed.String() != s {
		t.Fatalf("String(Parse(%q)) = %q, quer %q", lowered, parsed.String(), s)
	}
}

// 3. Inválidos: prefixo, contagem, par, order, hash, separador cru, escape
// malformado e UTF-8 inválido.
func TestParseInvalid(t *testing.T) {
	base := sampleKey().String()
	hashUpper := strings.ToUpper(mustParse(t, base).XXH64)

	cases := []struct {
		name string
		in   string
		want error
	}{
		{"prefixo errado", replaceSegment(t, base, 0, "gtk2"), ErrPrefix},
		{"vazia", "", ErrPrefix},
		{"12 campos", base + "|src=us", ErrFieldCount},
		{"sufixo inválido", base + "|src=us|dstt=br", ErrPair},
		{"src igual dst", base + "|src=us|dst=us", ErrPair},
		{"locale fora do par", replaceSegment(t, base, 5, "jp") + "|src=us|dst=br", ErrPair},
		{"par incompleto", base + "|dst=br", ErrFieldCount},
		{"order negativo", replaceSegment(t, base, 8, "-00000000007"), ErrOrder},
		{"order 13 dígitos", replaceSegment(t, base, 8, "0000000000007"), ErrOrder},
		{"order curto", replaceSegment(t, base, 8, "7"), ErrOrder},
		{"order não numérico", replaceSegment(t, base, 8, "00000000000x"), ErrOrder},
		{"hash não hex", replaceSegment(t, base, 9, "0123456789abcdeg"), ErrHash},
		{"hash 17 dígitos", replaceSegment(t, base, 9, "0123456789abcdef0"), ErrHash},
		{"hash maiúsculo", replaceSegment(t, base, 9, hashUpper), ErrHash},
		{"hash curto", replaceSegment(t, base, 9, "1234"), ErrHash},
		{"separador cru no raw", base + "|solto", ErrFieldCount},
		{"escape inválido", replaceSegment(t, base, 10, "texto%zz"), ErrField},
		{"escape incompleto", replaceSegment(t, base, 10, "texto%"), ErrField},
		{"utf8 inválido cru", replaceSegment(t, base, 10, "texto\xffsolto"), ErrField},
		{"escape de utf8 inválido", replaceSegment(t, base, 10, "texto%FFsolto"), ErrField},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.in)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Parse(%q) err = %v, quer %v", tc.in, err, tc.want)
			}
		})
	}
}

// 4. Independência de índice: mudar Order não muda nenhum outro campo, com
// paths reais do FFX.
func TestOrderIsIndependentOfIdentity(t *testing.T) {
	paths := []string{
		"ffx_ps2/ffx/master/new_uspc/event/obj_ps3/az/azit0000/azit0000.bin",
		"ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2",
		"FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			a := sampleKey()
			a.Path = path
			a.Order = 3
			b := a
			b.Order = 999

			if a.Order == b.Order {
				t.Fatal("Order deveria diferir")
			}
			if a.String() == b.String() {
				t.Fatal("chaves com Order diferente não podem ser iguais")
			}
			if !reflect.DeepEqual(withoutOrder(a), withoutOrder(b)) {
				t.Fatalf("Order mudou outros campos:\n  %#v\n  %#v", a, b)
			}
			for _, k := range []Key{a, b} {
				if got := mustParse(t, k.String()); !reflect.DeepEqual(got, k) {
					t.Fatalf("round-trip:\n  veio %#v\n  quer %#v", got, k)
				}
			}
		})
	}
}

// 5. Desempate por raw (FF13): mesmo path/order/hash com raw diferente gera
// chaves diferentes; mesmo raw com order diferente também.
func TestRawTieBreak(t *testing.T) {
	paths := []string{
		"zone/z004/txtres/ac/ac_bodm_230/txtres",
		"txtres/resident/book/txtres",
		"txtres/event/ev_comn_020/txtres",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			base := Key{
				Title: "FF13", Version: "1", Platform: "pc", Part: "part1",
				Locale: "us", Path: path, Order: 3,
				XXH64: ContentHash("mesmo texto"), Raw: "mesmo texto",
			}
			otherRaw := base
			otherRaw.Raw = "outro texto"
			if base.String() == otherRaw.String() {
				t.Fatal("raw diferente deveria gerar chave diferente")
			}
			if base.XXH64 != otherRaw.XXH64 || base.Order != otherRaw.Order || base.Path != otherRaw.Path {
				t.Fatal("só o raw deveria diferir")
			}

			otherOrder := base
			otherOrder.Order = 4
			if base.String() == otherOrder.String() {
				t.Fatal("order diferente deveria gerar chave diferente")
			}
			if base.Raw != otherOrder.Raw || base.XXH64 != otherOrder.XXH64 {
				t.Fatal("só o order deveria diferir")
			}
		})
	}
}

// 6. Copiar source->target troca só o locale; desfazer restaura; promover a
// tradução (target -> src sem par) mantém o hash.
func TestPairCopyAndPromote(t *testing.T) {
	src, dst := "us", "br"
	original := sampleKey()
	original.Locale = src
	original.Src, original.Dst = ptr(src), ptr(dst)
	original.XXH64 = ContentHash("texto original")
	original.Raw = "texto original"

	if got := original.Side(); got != SideSource {
		t.Fatalf("Side() = %v, quer source", got)
	}

	target := original
	target.Locale = dst
	if got := target.Side(); got != SideTarget {
		t.Fatalf("Side() = %v, quer target", got)
	}
	if !reflect.DeepEqual(withoutLocale(original), withoutLocale(target)) {
		t.Fatal("copiar para o alvo mudou campos além do locale")
	}
	if target.XXH64 != original.XXH64 {
		t.Fatal("copiar não pode mudar o hash de conteúdo")
	}

	back := target
	back.Locale = src
	if got := back.Side(); got != SideSource {
		t.Fatalf("Side() após desfazer = %v, quer source", got)
	}
	if !reflect.DeepEqual(back, original) {
		t.Fatalf("desfazer não restaurou a chave:\n  veio %#v\n  quer %#v", back, original)
	}

	promoted := target
	promoted.Locale = src
	promoted.Src, promoted.Dst = nil, nil
	if got := promoted.Side(); got != SideNone {
		t.Fatalf("Side() promovida = %v, quer none", got)
	}
	if promoted.XXH64 != target.XXH64 {
		t.Fatal("promover a tradução não pode mudar o hash")
	}
	if got := len(strings.Split(promoted.String(), Separator)); got != baseSegments {
		t.Fatalf("promovida tem %d segmentos, quer %d", got, baseSegments)
	}
}

// 7. Separação por versão/plataforma: mesmas linhas em escopos diferentes
// geram chaves diferentes.
func TestScopeSeparation(t *testing.T) {
	base := sampleKey()
	variants := []struct {
		name   string
		mutate func(*Key)
	}{
		{"platform", func(k *Key) { k.Platform = "ps4" }},
		{"title", func(k *Key) { k.Title = "FFX-2" }},
		{"version", func(k *Key) { k.Version = "v2" }},
	}
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			other := base
			v.mutate(&other)
			if other.String() == base.String() {
				t.Fatal("escopo diferente deveria gerar chave diferente")
			}
			if other.Path != base.Path || other.Order != base.Order || other.XXH64 != base.XXH64 || other.Raw != base.Raw {
				t.Fatal("só o campo de escopo deveria diferir")
			}
		})
	}
}

// 8. Cem arquivos 100% repetidos: mesmo texto/hash, 100 paths distintos, 100
// chaves distintas (sem dedupe na criação).
func TestRepeatedContentDistinctPaths(t *testing.T) {
	const n = 100
	text := "texto repetido"
	h := ContentHash(text)
	seen := make(map[string]struct{}, n)
	for i := 0; i < n; i++ {
		k := sampleKey()
		k.Path = fmt.Sprintf("txtres/resident/book/arquivo_%03d/txtres", i)
		k.XXH64, k.Raw = h, text
		s := k.String()
		if _, dup := seen[s]; dup {
			t.Fatalf("chave duplicada para path %q: %q", k.Path, s)
		}
		seen[s] = struct{}{}
		parsed := mustParse(t, s)
		if parsed.XXH64 != h || parsed.Raw != text {
			t.Fatalf("conteúdo perdido no round-trip: %#v", parsed)
		}
	}
	if len(seen) != n {
		t.Fatalf("%d chaves, quer %d", len(seen), n)
	}
}

// 9. Ordenação/embaralhamento: embaralhar e ordenar por Compare (e por
// String) recupera a sequência original, com linhas repetidas idênticas.
func TestCompareSorting(t *testing.T) {
	const n = 60
	line := func(order uint64) Key {
		text := fmt.Sprintf("linha %d", order)
		return Key{
			Title: "FF13", Version: "1.0", Platform: "pc", Part: "part1",
			Locale: "us", Path: "txtres/event/ev_comn_020/txtres",
			Order: order, XXH64: ContentHash(text), Raw: text,
		}
	}
	original := make([]Key, 0, n)
	for i := 0; i < n; i++ {
		original = append(original, line(uint64(i/2))) // pares idênticos
	}

	shuffle := func(in []Key) []Key {
		out := slices.Clone(in)
		r := rand.New(rand.NewSource(7))
		r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
		return out
	}

	byCompare := shuffle(original)
	slices.SortFunc(byCompare, Compare)
	for i := range original {
		if !reflect.DeepEqual(byCompare[i], original[i]) {
			t.Fatalf("ordem por Compare no índice %d:\n  veio %#v\n  quer %#v", i, byCompare[i], original[i])
		}
	}

	byString := shuffle(original)
	slices.SortFunc(byString, func(a, b Key) int { return strings.Compare(a.String(), b.String()) })
	for i := range original {
		if !reflect.DeepEqual(byString[i], original[i]) {
			t.Fatalf("ordem por String no índice %d:\n  veio %#v\n  quer %#v", i, byString[i], original[i])
		}
	}

	for i := range original {
		if got := Compare(original[i], original[i]); got != 0 {
			t.Fatalf("Compare(k, k) = %d, quer 0", got)
		}
		for j := range original {
			got, rev := Compare(original[i], original[j]), Compare(original[j], original[i])
			if got != -rev {
				t.Fatalf("Compare não antisimétrico em (%d, %d): %d vs %d", i, j, got, rev)
			}
		}
	}
}

// 10. Texto vazio e só-espaços: a chave existe e usa o hash do conteúdo
// canônico (nunca fallback posicional).
func TestEmptyAndWhitespaceContent(t *testing.T) {
	empty := ContentHash("")
	spaces := ContentHash("   ")
	if empty == spaces {
		t.Fatal("texto vazio e só-espaços não podem compartilhar o hash")
	}
	for _, h := range []string{empty, spaces} {
		if len(h) != hashWidth {
			t.Fatalf("hash %q não tem %d dígitos", h, hashWidth)
		}
		for _, c := range h {
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				t.Fatalf("hash %q não é hex minúsculo", h)
			}
		}
	}
	if again := ContentHash(""); again != empty {
		t.Fatalf("hash de texto vazio instável: %q vs %q", again, empty)
	}

	base := sampleKey()
	base.Raw, base.XXH64 = "", empty
	k1 := mustParse(t, base.String())
	base.Path = "outro/arquivo.bin"
	k2 := mustParse(t, base.String())
	if k1.XXH64 != k2.XXH64 {
		t.Fatal("mesmo conteúdo (vazio) deveria manter o mesmo hash")
	}
	if k1.String() == k2.String() {
		t.Fatal("paths diferentes não podem colapsar na mesma chave")
	}

	base.Raw, base.XXH64 = "   ", spaces
	k3 := mustParse(t, base.String())
	if k3.XXH64 == empty {
		t.Fatal("só-espaços não pode cair no hash do texto vazio")
	}
	if k3.Raw != "   " {
		t.Fatalf("raw = %q, quer três espaços", k3.Raw)
	}
}

func TestValidateDirect(t *testing.T) {
	valid := sampleKey()
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() de chave válida: %v", err)
	}

	bigOrder := sampleKey()
	bigOrder.Order = maxOrder + 1
	badHash := sampleKey()
	badHash.XXH64 = "xyz"
	badLocale := sampleKey()
	badLocale.Locale = "US"
	halfPair := sampleKey()
	halfPair.Src = ptr("us")
	samePair := sampleKey()
	samePair.Src, samePair.Dst = ptr("us"), ptr("us")
	outsidePair := sampleKey()
	outsidePair.Locale = "jp"
	outsidePair.Src, outsidePair.Dst = ptr("us"), ptr("br")
	control := sampleKey()
	control.Raw = "a\nb"
	if err := control.Validate(); err != nil {
		t.Fatalf("controle no raw deveria ser válido (escapado na forma textual): %v", err)
	}
	invalidUTF8 := sampleKey()
	invalidUTF8.Raw = "a\xffb"

	cases := []struct {
		name string
		key  Key
		want error
	}{
		{"order 13 dígitos", bigOrder, ErrOrder},
		{"hash inválido", badHash, ErrHash},
		{"locale não canônico", badLocale, ErrLocale},
		{"par incompleto", halfPair, ErrPair},
		{"src igual dst", samePair, ErrPair},
		{"locale fora do par", outsidePair, ErrPair},
		{"utf8 inválido", invalidUTF8, ErrField},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.key.Validate(); !errors.Is(err, tc.want) {
				t.Fatalf("Validate() = %v, quer %v", err, tc.want)
			}
		})
	}
}

func TestSideString(t *testing.T) {
	cases := []struct {
		side Side
		want string
	}{
		{SideNone, "none"},
		{SideSource, "source"},
		{SideTarget, "target"},
	}
	for _, tc := range cases {
		if got := tc.side.String(); got != tc.want {
			t.Fatalf("Side(%d).String() = %q, quer %q", tc.side, got, tc.want)
		}
	}
}
