// Package textkey define a chave genérica de texto "gtk1": a identidade
// lógica de uma linha de texto, independente do índice posicional no arquivo.
//
// Uma chave carrega o escopo de origem (title, version, platform, part,
// locale, path, variant), a ordem dentro do escopo (Order), o XXH64 do
// texto-fonte (referência imutável de CONTEÚDO, nunca da posição) e o texto
// Raw. O par opcional Src/Dst marca a linha como lado de um par de idiomas.
// O kind do texto NÃO faz parte da chave: o app o infere do path.
//
// Formato canônico (campos separados por "|"):
//
//	gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>
//	gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>|src=<src>|dst=<dst>
//
// Campos dinâmicos são UTF-8 com percent-encoding mínimo e canônico: "%" e
// "|" viram "%25"/"%7C" e todo caractere de controle (C0, DEL e C1) vira %XX
// maiúsculo sobre os seus bytes UTF-8; espaço, unicode imprimível e "/"
// permanecem legíveis (importante em path). Order é decimal não negativo com
// exatamente 12 dígitos e xxh64 é hex minúsculo com exatamente 16. Parse é
// estrito: valida prefixo, contagem, order, xxh64 e par de idiomas, e canoniza
// o locale.
package textkey

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	// Prefix identifica a gramática da chave.
	Prefix = "gtk1"
	// Separator separa os campos.
	Separator = "|"
)

const (
	orderWidth   = 12
	hashWidth    = 16
	maxOrder     = 999_999_999_999 // 12 dígitos
	baseSegments = 11              // prefixo + 10 campos
	pairSegments = 13              // base + src= + dst=
)

// Erros sentinela: Parse/Validate embrulham (fmt.Errorf %w) com o detalhe.
var (
	ErrPrefix     = errors.New("textkey: prefixo inválido")
	ErrFieldCount = errors.New("textkey: contagem de campos inválida")
	ErrField      = errors.New("textkey: campo inválido")
	ErrOrder      = errors.New("textkey: order inválido")
	ErrHash       = errors.New("textkey: xxh64 inválido")
	ErrLocale     = errors.New("textkey: locale inválido")
	ErrPair       = errors.New("textkey: par de idiomas inválido")
)

// Key é a identidade lógica de uma linha de texto. Os campos de escopo
// separam unidades (arquivo/plataforma/versão); Order separa linhas dentro do
// escopo; XXH64 identifica o conteúdo; Raw desempata textos distintos que
// compartilham o mesmo hash no mesmo escopo (ex.: FF13).
type Key struct {
	// Escopo de origem.
	Title    string
	Version  string
	Platform string
	Part     string // pode ser vazio (arquivo sem part/variante)
	Locale   string // sempre canônico (ver CanonicalLocale)
	Path     string
	Variant  string // pode ser vazio

	// Order é a ordem dentro do escopo (na forma textual, 12 dígitos).
	Order uint64

	// XXH64 é o hash de CONTEÚDO do texto-fonte (16 hex minúsculos): a
	// referência imutável, que não depende de índice, path ou order.
	XXH64 string

	// Raw é a chave crua intrínseca do arquivo (ex.: ID do ZTR no FF13,
	// Name no FFX); pode ser vazio.
	Raw string

	// Src/Dst formam o par de idiomas opcional: os dois juntos ou nenhum.
	// Ponteiros distinguem ausente (nil) de presente e vazio ("").
	Src *string
	Dst *string
}

// Side é o lado de um par de idiomas ocupado pelo locale da chave.
type Side int

const (
	// SideNone indica chave sem par (idioma de referência).
	SideNone Side = iota
	// SideSource indica locale igual ao src do par.
	SideSource
	// SideTarget indica locale igual ao dst do par.
	SideTarget
)

// String devolve o nome estável do lado.
func (s Side) String() string {
	switch s {
	case SideSource:
		return "source"
	case SideTarget:
		return "target"
	default:
		return "none"
	}
}

// HasPair diz se a chave declara o par de idiomas (os dois campos presentes).
func (k Key) HasPair() bool { return k.Src != nil && k.Dst != nil }

// Side devolve o lado do par ocupado por Locale. Chave sem par (ou locale
// fora do par, que Validate rejeita) devolve SideNone.
func (k Key) Side() Side {
	if !k.HasPair() {
		return SideNone
	}
	if k.Locale == *k.Src {
		return SideSource
	}
	if k.Locale == *k.Dst {
		return SideTarget
	}
	return SideNone
}

// String devolve a forma canônica da chave. Para chaves válidas é a
// representação exata do formato gtk1 (campos vazios preservados, inclusive
// as terminações "|"). Chaves inválidas (ver Validate) também são
// representadas, mas o resultado não precisa ser parseável.
func (k Key) String() string {
	parts := []string{
		Prefix,
		escape(k.Title),
		escape(k.Version),
		escape(k.Platform),
		escape(k.Part),
		escape(k.Locale),
		escape(k.Path),
		escape(k.Variant),
		fmt.Sprintf("%0*d", orderWidth, k.Order),
		k.XXH64,
		escape(k.Raw),
	}
	if k.Src != nil {
		parts = append(parts, "src="+escape(*k.Src))
	}
	if k.Dst != nil {
		parts = append(parts, "dst="+escape(*k.Dst))
	}
	return strings.Join(parts, Separator)
}

// Validate confere os invariantes da representação canônica: campos
// dinâmicos em UTF-8 válido (controles são permitidos e escapados na forma
// textual), locale (e src/dst) já canonizados, order com no máximo 12
// dígitos, xxh64 em 16 hex minúsculos e par consistente (os dois campos
// juntos, src != dst e locale em {src,dst}).
func (k Key) Validate() error {
	if err := validateField("title", k.Title); err != nil {
		return err
	}
	if err := validateField("version", k.Version); err != nil {
		return err
	}
	if err := validateField("platform", k.Platform); err != nil {
		return err
	}
	if err := validateField("part", k.Part); err != nil {
		return err
	}
	if err := validateField("locale", k.Locale); err != nil {
		return err
	}
	if err := validateField("path", k.Path); err != nil {
		return err
	}
	if err := validateField("variant", k.Variant); err != nil {
		return err
	}
	if err := validateField("raw", k.Raw); err != nil {
		return err
	}
	if k.Src != nil {
		if err := validateField("src", *k.Src); err != nil {
			return err
		}
	}
	if k.Dst != nil {
		if err := validateField("dst", *k.Dst); err != nil {
			return err
		}
	}
	if k.Order > maxOrder {
		return fmt.Errorf("%w: %d excede %d dígitos", ErrOrder, k.Order, orderWidth)
	}
	if err := validateHash(k.XXH64); err != nil {
		return err
	}
	if canonical := CanonicalLocale(k.Locale); k.Locale != canonical {
		return fmt.Errorf("%w: locale %q não é canônico (use %q)", ErrLocale, k.Locale, canonical)
	}
	switch {
	case k.Src == nil && k.Dst == nil:
		return nil
	case k.Src == nil || k.Dst == nil:
		return fmt.Errorf("%w: src e dst devem vir juntos", ErrPair)
	}
	src, dst := *k.Src, *k.Dst
	if canonical := CanonicalLocale(src); src != canonical {
		return fmt.Errorf("%w: src %q não é canônico (use %q)", ErrLocale, src, canonical)
	}
	if canonical := CanonicalLocale(dst); dst != canonical {
		return fmt.Errorf("%w: dst %q não é canônico (use %q)", ErrLocale, dst, canonical)
	}
	if src == dst {
		return fmt.Errorf("%w: src e dst iguais (%q)", ErrPair, src)
	}
	if k.Locale != src && k.Locale != dst {
		return fmt.Errorf("%w: locale %q não é src nem dst (%q, %q)", ErrPair, k.Locale, src, dst)
	}
	return nil
}

// Parse lê a forma textual gtk1. É estrito: exige prefixo e contagem exatos,
// order/xxh64 na forma canônica e par completo e consistente; locale é
// canonizado (CanonicalLocale) e escapes hex são reescritos na forma
// canônica por String.
func Parse(s string) (Key, error) {
	parts := strings.Split(s, Separator)
	if parts[0] != Prefix {
		return Key{}, fmt.Errorf("%w: esperado %q, veio %q", ErrPrefix, Prefix, parts[0])
	}
	if len(parts) != baseSegments && len(parts) != pairSegments {
		return Key{}, fmt.Errorf("%w: esperado %d ou %d campos, veio %d", ErrFieldCount, baseSegments, pairSegments, len(parts))
	}

	var k Key
	var err error
	// 1..7: campos dinâmicos do escopo (locale no índice 5).
	if k.Title, err = parseField("title", parts[1]); err != nil {
		return Key{}, err
	}
	if k.Version, err = parseField("version", parts[2]); err != nil {
		return Key{}, err
	}
	if k.Platform, err = parseField("platform", parts[3]); err != nil {
		return Key{}, err
	}
	if k.Part, err = parseField("part", parts[4]); err != nil {
		return Key{}, err
	}
	if k.Locale, err = parseLocaleField("locale", parts[5]); err != nil {
		return Key{}, err
	}
	if k.Path, err = parseField("path", parts[6]); err != nil {
		return Key{}, err
	}
	if k.Variant, err = parseField("variant", parts[7]); err != nil {
		return Key{}, err
	}
	// 8..10: order, xxh64 e raw.
	if k.Order, err = parseOrder(parts[8]); err != nil {
		return Key{}, err
	}
	k.XXH64 = parts[9]
	if err := validateHash(k.XXH64); err != nil {
		return Key{}, err
	}
	if k.Raw, err = parseField("raw", parts[10]); err != nil {
		return Key{}, err
	}
	// 11..12: sufixo opcional do par, sempre no fim e nesta ordem.
	if len(parts) == pairSegments {
		srcEncoded, ok := strings.CutPrefix(parts[11], "src=")
		if !ok {
			return Key{}, fmt.Errorf("%w: sufixo 1 deve ser src=<locale>, veio %q", ErrPair, parts[11])
		}
		dstEncoded, ok := strings.CutPrefix(parts[12], "dst=")
		if !ok {
			return Key{}, fmt.Errorf("%w: sufixo 2 deve ser dst=<locale>, veio %q", ErrPair, parts[12])
		}
		src, err := parseLocaleField("src", srcEncoded)
		if err != nil {
			return Key{}, err
		}
		dst, err := parseLocaleField("dst", dstEncoded)
		if err != nil {
			return Key{}, err
		}
		k.Src, k.Dst = &src, &dst
	}
	if err := k.Validate(); err != nil {
		return Key{}, err
	}
	return k, nil
}

// Compare ordena chaves de forma determinística e total: primeiro o escopo
// (title, version, platform, part, locale, path, variant), depois order
// (numérico; como a forma textual tem 12 dígitos, equivale ao lexicográfico),
// xxh64, raw e, por fim, o par (ausente < presente; src; dst).
func Compare(a, b Key) int {
	if c := cmp.Compare(a.Title, b.Title); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Version, b.Version); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Platform, b.Platform); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Part, b.Part); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Locale, b.Locale); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Path, b.Path); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Variant, b.Variant); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Order, b.Order); c != 0 {
		return c
	}
	if c := cmp.Compare(a.XXH64, b.XXH64); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Raw, b.Raw); c != 0 {
		return c
	}
	if c := compareOptional(a.Src, b.Src); c != 0 {
		return c
	}
	return compareOptional(a.Dst, b.Dst)
}

// compareOptional ordena ponteiros com ausente antes de presente.
func compareOptional(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return cmp.Compare(*a, *b)
}

// parseOrder exige exatamente 12 dígitos decimais.
func parseOrder(s string) (uint64, error) {
	if len(s) != orderWidth {
		return 0, fmt.Errorf("%w: esperado %d dígitos, veio %q", ErrOrder, orderWidth, s)
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("%w: esperado decimal não negativo, veio %q", ErrOrder, s)
		}
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrOrder, err)
	}
	return n, nil
}

// validateHash exige exatamente 16 hex minúsculos.
func validateHash(h string) error {
	if len(h) != hashWidth {
		return fmt.Errorf("%w: esperado %d dígitos hex, veio %q", ErrHash, hashWidth, h)
	}
	for i := 0; i < len(h); i++ {
		c := h[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return fmt.Errorf("%w: esperado hex minúsculo, veio %q", ErrHash, h)
		}
	}
	return nil
}
