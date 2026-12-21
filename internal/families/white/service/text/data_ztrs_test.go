package text

import (
	"reflect"
	"testing"

	"ffresources/internal/families/white/service/core"
)

func TestDataZtrsForUnitOrdersByLanguageAndCanonicalAudio(t *testing.T) {
	u := &core.TextUnit{
		ID:    "txtres/event/ev_x/txtres",
		Langs: []string{"us", "jp"},
		Files: map[string]string{"us": "txtres/event/ev_x/txtres_us.ztr", "jp": "txtres/event/ev_x/txtres_jp.ztr"},
		Sources: map[string]core.UnitFile{
			"us": {Rel: "txtres/event/ev_x/txtres_us.ztr", Container: "ztr"},
			"jp": {Rel: "txtres/event/ev_x/txtres_jp.ztr", Container: "wpd"},
		},
	}
	membership := map[string][]string{
		"txtres/event/ev_x/txtres_us.ztr": {"c", "u", "U", ""},
		"txtres/event/ev_x/txtres_jp.ztr": {"v", "a"},
	}

	got := dataZtrsForUnit(u, membership, []string{"a", "v", "u", "c"})
	if len(got) != 2 {
		t.Fatalf("ztrs = %#v, quer 2", got)
	}
	if got[0].Lang != "us" || got[0].Rel != "txtres/event/ev_x/txtres_us.ztr" ||
		got[0].Container != "ztr" || !reflect.DeepEqual(got[0].Variants, []string{"u", "c"}) {
		t.Errorf("ztr us = %#v", got[0])
	}
	if got[1].Lang != "jp" || got[1].Container != "wpd" ||
		!reflect.DeepEqual(got[1].Variants, []string{"a", "v"}) {
		t.Errorf("ztr jp = %#v", got[1])
	}
}

func TestDataZtrsForUnitNeutralWithoutMembership(t *testing.T) {
	u := &core.TextUnit{
		ID:    "txtres/zone/z002/txtres",
		Files: map[string]string{"us": "txtres/zone/z002/txtres_us.ztr"},
		Sources: map[string]core.UnitFile{
			"us": {Rel: "txtres/zone/z002/txtres_us.ztr", Container: "ztr"},
		},
	}
	got := dataZtrsForUnit(u, map[string][]string{}, []string{"u", "c"})
	if len(got) != 1 {
		t.Fatalf("ztrs = %#v, quer 1", got)
	}
	if got[0].Variants != nil {
		t.Errorf("sem membership deveria ficar neutro (nil), veio %#v", got[0].Variants)
	}
}
