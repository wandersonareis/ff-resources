package formatters_test

import (
	"testing"

	formatters "ffresources/internal/shared/artifact"
)

func TestLanguagePairSuffix(t *testing.T) {
	got, err := formatters.LanguagePairSuffix(" us ", "BR")
	if err != nil {
		t.Fatalf("LanguagePairSuffix: %v", err)
	}
	if got != "_US_BR" {
		t.Fatalf("suffix = %q, quer %q", got, "_US_BR")
	}
}

func TestLanguagePairSuffixRejectsInvalidPairs(t *testing.T) {
	cases := [][2]string{
		{"us", "us"},
		{"u", "br"},
		{"usa", "br"},
		{"us", "b1"},
		{"", "br"},
		{"us", ""},
	}
	for _, c := range cases {
		if got, err := formatters.LanguagePairSuffix(c[0], c[1]); err == nil {
			t.Fatalf("LanguagePairSuffix(%q, %q) = %q, queria erro", c[0], c[1], got)
		}
	}
}
