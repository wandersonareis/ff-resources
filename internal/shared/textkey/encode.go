package textkey

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// O percent-encoding dos campos dinâmicos é mínimo e canônico: só o que
// colidiria com a gramática ou não é imprimível precisa de escape. São
// escapados "%" e "|" (separador e o próprio escape) e todo caractere de
// controle (C0, DEL e C1), sempre como %XX MAIÚSCULO sobre os bytes UTF-8 do
// caractere. Espaço, unicode imprimível e "/" ficam legíveis (path).

const hexDigits = "0123456789ABCDEF"

// isControl diz se o rune é um caractere de controle: C0 (U+0000–U+001F),
// DEL (U+007F) ou C1 (U+0080–U+009F).
func isControl(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)
}

// writePercent grava o byte como %XX maiúsculo.
func writePercent(b *strings.Builder, c byte) {
	b.WriteByte('%')
	b.WriteByte(hexDigits[c>>4])
	b.WriteByte(hexDigits[c&0x0f])
}

// escape codifica um valor de campo na forma canônica.
func escape(s string) string {
	if !needsEscape(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			// Byte inválido: passa direto e Validate rejeita a chave. String
			// é total, então nunca entra em pânico com UTF-8 inválido.
			b.WriteByte(s[i])
			i++
			continue
		}
		if r == '%' || r == '|' || isControl(r) {
			for _, c := range []byte(s[i : i+size]) {
				writePercent(&b, c)
			}
		} else {
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// needsEscape informa se o campo tem algo a escapar (fast path: a maioria dos
// campos/textos não tem).
func needsEscape(s string) bool {
	for _, r := range s {
		if r == '%' || r == '|' || isControl(r) {
			return true
		}
	}
	return false
}

// parseField decodifica um campo dinâmico e valida o conteúdo. Escapes hex
// são aceitos em qualquer caixa (%7c) e a forma canônica (%7C) é reescrita
// por String; qualquer %XX válido é decodificado (o mínimo é regra de
// escrita, não de leitura). Controles crus também são aceitos na leitura e
// reescapados por String.
func parseField(name, encoded string) (string, error) {
	var b strings.Builder
	b.Grow(len(encoded))
	for i := 0; i < len(encoded); i++ {
		c := encoded[i]
		if c != '%' {
			b.WriteByte(c)
			continue
		}
		if i+2 >= len(encoded) {
			return "", fmt.Errorf("%w: %s: escape %% incompleto em %q", ErrField, name, encoded)
		}
		hi, okHi := unhex(encoded[i+1])
		lo, okLo := unhex(encoded[i+2])
		if !okHi || !okLo {
			return "", fmt.Errorf("%w: %s: escape inválido %q em %q", ErrField, name, encoded[i:i+3], encoded)
		}
		b.WriteByte(hi<<4 | lo)
		i += 2
	}
	decoded := b.String()
	if err := validateField(name, decoded); err != nil {
		return "", err
	}
	return decoded, nil
}

// parseLocaleField decodifica e canoniza um campo de idioma.
func parseLocaleField(name, encoded string) (string, error) {
	raw, err := parseField(name, encoded)
	if err != nil {
		return "", err
	}
	return CanonicalLocale(raw), nil
}

// validateField exige UTF-8 válido. Caracteres de controle são permitidos no
// valor lógico: a forma textual (String) os percent-encoda.
func validateField(name, value string) error {
	if !utf8.ValidString(value) {
		return fmt.Errorf("%w: %s não é UTF-8 válido", ErrField, name)
	}
	return nil
}

// unhex converte um dígito hex (qualquer caixa).
func unhex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}
