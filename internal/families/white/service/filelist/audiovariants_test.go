package filelist

// AudioVariants: as siglas de áudio REAIS da part. Robusto à presença de
// instalação — a descoberta (filelists do game root) e o fallback de convenção
// (parts.Siglas()) dão a mesma ordem canônica para as parts steam (u/c, a/v).

import (
	"slices"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
)

func TestAudioVariantsIncludeCanonical(t *testing.T) {
	servicetest.EnableMods(t)
	for _, tc := range []struct {
		part string
		want []string
	}{
		{"part1", []string{"u", "c"}},
		{"part2", []string{"u", "c"}},
		{"part3", []string{"a", "v"}},
	} {
		got := AudioVariants(config.LoadEnv(), tc.part)
		if len(got) == 0 {
			t.Errorf("%s: AudioVariants vazio", tc.part)
			continue
		}
		for _, w := range tc.want {
			if !slices.Contains(got, w) {
				t.Errorf("%s: AudioVariants %v não contém %q", tc.part, got, w)
			}
		}
		// Ordem canônica: a primeira sigla da part vem primeiro.
		if got[0] != tc.want[0] {
			t.Errorf("%s: esperava %q primeiro, veio %v", tc.part, tc.want[0], got)
		}
	}
}

// TestAudioVariantsDeterministic: duas chamadas devolvem o mesmo slice (cache).
func TestAudioVariantsDeterministic(t *testing.T) {
	servicetest.EnableMods(t)
	env := config.LoadEnv()
	a := AudioVariants(env, "part1")
	b := AudioVariants(env, "part1")
	if !slices.Equal(a, b) {
		t.Errorf("AudioVariants não determinístico: %v vs %v", a, b)
	}
}
