package parts

import "testing"

// O seletor pede o executável pelo NOME exato de cada part.
func TestExeNameOf(t *testing.T) {
	want := map[string]string{
		"part1": "FFXiiiLauncher.exe",
		"part2": "FFXiii2Launcher.exe",
		"part3": "LRFF13.exe",
	}
	for part, name := range want {
		if got := ExeNameOf(part); got != name {
			t.Errorf("%s: %q, quer %q", part, got, name)
		}
	}
	if got := ExeNameOf("lixo"); got != want["part1"] {
		t.Errorf("id inválido: %q, quer %q", got, want["part1"])
	}
}
