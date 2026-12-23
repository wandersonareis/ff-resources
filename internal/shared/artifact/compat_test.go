package formatters_test

import (
	"testing"

	formatters "ffresources/internal/shared/artifact"
)

// A política manter-ou-subir tem o piso v4 só para o v1 (sem gravador);
// v2/v3/v4 são mantidos.
func TestKeepVersion(t *testing.T) {
	for from, want := range map[int]int{1: 4, 2: 2, 3: 3, 4: 4} {
		if got := formatters.KeepVersion(from); got != want {
			t.Errorf("KeepVersion(%d) = %d, queria %d", from, got, want)
		}
	}
}

// OutputVersion nunca fica abaixo da versão mantida.
func TestOutputVersionNeverBelowKeep(t *testing.T) {
	cases := []struct{ from, requested, want int }{
		{1, 0, 4},
		{2, 0, 2},
		{3, 0, 3},
		{4, 0, 4},
		{3, 2, 3}, // pedir v2 não rebaixa a v3
		{2, 4, 4}, // pedir v4 sobe
		{4, 2, 4}, // v4 nunca desce
	}
	for _, c := range cases {
		if got := formatters.OutputVersion(c.from, c.requested); got != c.want {
			t.Errorf("OutputVersion(%d,%d) = %d, queria %d", c.from, c.requested, got, c.want)
		}
	}
}
