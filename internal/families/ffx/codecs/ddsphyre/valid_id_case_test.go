package ddsphyre

import "testing"

func TestValidIDCaseInsensitivePrefix(t *testing.T) {
	cases := []struct {
		id   string
		want bool
	}{
		// Árvore extraída do PS3: GameData/PS3Data em maiúsculas.
		{"GameData/PS3Data/menu_us/GCM/worldmap", true},
		{"gamedata/ps3data/menu_us/gcm/worldmap", true},
		{"GAMEDATA/PS3DATA/x", true},
		// Fora do prefixo, traversal e sufixo continuam recusados.
		{"ffx_ps2/ffx/master/new_uspc/menu/macrodic", false},
		{"gamedata/ps3data/../x", false},
		{"/gamedata/ps3data/x", false},
		{"gamedata/ps3data/x.dds.phyre", false},
		{"", false},
	}
	for _, c := range cases {
		if got := ValidID(c.id); got != c.want {
			t.Errorf("ValidID(%q) = %v (esperado %v)", c.id, got, c.want)
		}
	}
}
