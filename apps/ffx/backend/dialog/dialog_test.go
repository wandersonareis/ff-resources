package dialog

import (
	"os"
	"path/filepath"
	"testing"
)

// A pasta inicial precisa EXISTIR: o Wails aplica o caminho com os.Stat no
// config do seletor e, se não existir, o diálogo nem abre (o caso da saída
// sugerida do repack, <mods>/repack/<plataforma>, criada só no build).
func TestExistingDir(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "arquivo.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"pasta existente", root, root},
		{"pasta inexistente cai no ancestral", filepath.Join(root, "repack", "ps3"), root},
		{"arquivo abre na pasta dele", file, root},
		{"vazio", "   ", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := existingDir(tc.in); got != tc.want {
				t.Fatalf("existingDir(%q) = %q, quer %q", tc.in, got, tc.want)
			}
		})
	}
}
