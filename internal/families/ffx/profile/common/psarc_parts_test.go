package common

import "testing"

func TestPS4DataBaseNameVersions(t *testing.T) {
	cases := map[GameVersion]string{
		GameVersionFFX:         "FFX_Data",
		GameVersionEternalCalm: "FFX_Data",
		GameVersionFFX2:        "FFX-2_Data",
		GameVersionLastMiss:    "FFX-2_Data",
	}
	for version, want := range cases {
		if got := PS4DataBaseName(version); got != want {
			t.Fatalf("PS4DataBaseName(%s) = %q (esperado %q)", version.String(), got, want)
		}
	}
}
