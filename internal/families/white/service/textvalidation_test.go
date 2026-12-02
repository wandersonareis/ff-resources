package service

import "testing"

// TestCanonicalTextSpace garante que a grafia antiga do espaço U+3000 é
// normalizada para a forma canônica usada pelo decode novo.
func TestCanonicalTextSpace(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"A{RAW:81:40}B", "A{TEXT_U3000}B"},
		{"A{raw:81:40}B", "A{TEXT_U3000}B"},
		{"A{RAW:81:40:Space}B", "A{TEXT_U3000}B"},
		{"A{TEXT_U3000}B", "A{TEXT_U3000}B"},
		{"A{RAW:FF:82}B", "A{RAW:FF:82}B"},
	}
	for _, c := range cases {
		if got := canonicalTextSpace(c.in); got != c.want {
			t.Errorf("canonicalTextSpace(%q) = %q; queria %q", c.in, got, c.want)
		}
	}
}
