package ddsphyre

import (
	"reflect"
	"testing"
)

func TestTwinIDs(t *testing.T) {
	got := TwinIDs(`GameData\PS3Data\Menu_US\GNM\a`)
	want := []string{
		"gamedata/ps3data/menu_us/gnm/a",
		"gamedata/ps3data/menu_us/d3d11/a",
		"gamedata/ps3data/menu_us/gcm/a",
		"gamedata/ps3data/menu_us/nvn/a",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TwinIDs = %#v (esperado %#v)", got, want)
	}
	if one := TwinIDs("gamedata/ps3data/menu_us/a"); len(one) != 1 || one[0] != "gamedata/ps3data/menu_us/a" {
		t.Fatalf("TwinIDs sem pasta de plataforma = %#v", one)
	}
}
