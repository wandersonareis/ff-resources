package services

import (
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/textlint"
)

func TestFFXLintOptionsCatalog(t *testing.T) {
	opts := ffxLintOptions(common.GameVersionFFX)
	cases := []struct {
		text string
		code textlint.IssueCode
	}{
		{"{CLR:RED}Oi{CLR:WHITE}", ""},
		{"{CLR:RED}Oi", textlint.IssueUnpairedColor},
		{"{CLR:FF}Oi", textlint.IssueUnknownValue},
		{"{PC:FF:TIDUS}Oi", textlint.IssueUnknownValue},
		{"{PC:01:TIDUS}Oi", ""},
		{"{MCR:s06:l40}Oi", ""},
		{"{TEXT_NORMAL}Oi", textlint.IssueUnpairedItalic},
	}
	for _, tc := range cases {
		issues := textlint.Lint(tc.text, opts)
		if tc.code == "" {
			if len(issues) != 0 {
				t.Errorf("%q: issues=%v, queria nenhum", tc.text, issues)
			}
			continue
		}
		found := false
		for _, issue := range issues {
			if issue.Code == tc.code {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%q: issues=%v, queria %s", tc.text, issues, tc.code)
		}
	}
}
