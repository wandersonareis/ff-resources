package textlint

import (
	"testing"
)

func codes(issues []Issue) []IssueCode {
	out := make([]IssueCode, len(issues))
	for i, is := range issues {
		out[i] = is.Code
	}
	return out
}

func hasCode(issues []Issue, want IssueCode) bool {
	for _, is := range issues {
		if is.Code == want {
			return true
		}
	}
	return false
}

func countCode(issues []Issue, want IssueCode) int {
	n := 0
	for _, is := range issues {
		if is.Code == want {
			n++
		}
	}
	return n
}

func TestFF13Valid(t *testing.T) {
	text := "{CLR:F9:41:IceBlue}Oi{TEXT_ITALIC}x{TEXT_NORMAL}{CLR:F9:40:White}" +
		"{NL:40:72}{TEXT_ITALIC}a{TEXT_ITALIC}{ICON:F0:40:Clock}{B:FF}{RAW:81:40}"
	issues := Lint(text, Options{Family: FamilyFF13})
	if len(issues) != 0 {
		t.Fatalf("issues = %v (%v)", codes(issues), issues)
	}
}

func TestFF13Unpaired(t *testing.T) {
	issues := Lint("{CLR:F9:41:IceBlue}Oi{TEXT_ITALIC}x", Options{Family: FamilyFF13})
	if !hasCode(issues, IssueUnpairedColor) || !hasCode(issues, IssueUnpairedItalic) {
		t.Fatalf("issues = %v", codes(issues))
	}
}

func TestFF13UnknownMalformedEmptyAndUnclosed(t *testing.T) {
	cases := []struct {
		text string
		want IssueCode
	}{
		{"{FOO}", IssueUnknownTag},
		{"{COLOR:RED}", IssueUnknownTag},
		{"{CLR:F9}", IssueMalformedTag},
		{"{CLR:F9:GG}", IssueMalformedTag},
		{"{TEXT_ITALIC:X}", IssueMalformedTag},
		{"{}", IssueEmptyTag},
		{"{   }", IssueEmptyTag},
		{"a {CLR:F9:40", IssueUnclosedTag},
	}
	for _, tc := range cases {
		issues := Lint(tc.text, Options{Family: FamilyFF13})
		if !hasCode(issues, tc.want) {
			t.Errorf("%q: issues=%v, queria %s", tc.text, codes(issues), tc.want)
		}
	}
}

func TestFF13CatalogCallback(t *testing.T) {
	opts := Options{
		Family: FamilyFF13,
		FixedValue: func(inner string) bool {
			return inner == "CLR:F9:40:White" || inner == "TEXT_NORMAL"
		},
	}
	issues := Lint("{CLR:F9:41:IceBlue}x", opts)
	if !hasCode(issues, IssueUnknownValue) {
		t.Fatalf("issues = %v", codes(issues))
	}
}

func TestFF13ColorResetCallback(t *testing.T) {
	opts := Options{
		Family: FamilyFF13,
		ColorReset: func(inner string) bool {
			return inner == "CLR:F9:40:Whatever"
		},
	}
	issues := Lint("{CLR:F9:40:Whatever}x", opts)
	if hasCode(issues, IssueUnpairedColor) {
		t.Fatalf("reset por callback não foi aceito: %v", codes(issues))
	}
}

func TestFF13RawNewlines(t *testing.T) {
	for _, text := range []string{"a\nb", "a\rb", "a\r\nb"} {
		issues := Lint(text, Options{Family: FamilyFF13})
		if countCode(issues, IssueRawNewline) != 1 {
			t.Errorf("%q: issues=%v, queria 1 raw-newline", text, codes(issues))
		}
	}
}

func TestFF13LineBreakResetsState(t *testing.T) {
	issues := Lint("{TEXT_ITALIC}a{NL:40:72}b{TEXT_ITALIC}", Options{Family: FamilyFF13})
	if countCode(issues, IssueUnpairedItalic) != 2 {
		t.Fatalf("issues = %v, queria 2 itálicos sem par (um por linha)", codes(issues))
	}
}

func TestFFXValid(t *testing.T) {
	text := "{CLR:RED}Oi{CLR:WHITE}{TEXT_ITALIC}x{TEXT_NORMAL}{TEXT_NEWLINE}" +
		"{PC:01:TIDUS}{BUTTON:01:X}{ICON:80:Clock}{MCR:s06:l40}{MACRO:s01:l02}" +
		"{CMD:01:02}{UNKOP:2C:??}{HEX:01:02}{PUA:ABC:CHAR}{\\n}"
	issues := Lint(text, Options{Family: FamilyFFX})
	if len(issues) != 0 {
		t.Fatalf("issues = %v (%v)", codes(issues), issues)
	}
}

func TestFFXUnpaired(t *testing.T) {
	issues := Lint("{CLR:RED}Oi{TEXT_ITALIC}x", Options{Family: FamilyFFX})
	if !hasCode(issues, IssueUnpairedColor) || !hasCode(issues, IssueUnpairedItalic) {
		t.Fatalf("issues = %v", codes(issues))
	}
}

func TestFFXNormalWithoutItalic(t *testing.T) {
	issues := Lint("{TEXT_NORMAL}x", Options{Family: FamilyFFX})
	if !hasCode(issues, IssueUnpairedItalic) {
		t.Fatalf("issues = %v", codes(issues))
	}
}

func TestFFXUnknownMalformed(t *testing.T) {
	cases := []struct {
		text string
		want IssueCode
	}{
		{"{NL:40:72}", IssueUnknownTag},
		{"{text_italic}", IssueUnknownTag},
		{"{PC:01}", IssueMalformedTag},
		{"{CLR}", IssueMalformedTag},
		{"{TEXT_ITALIC:1}", IssueMalformedTag},
		{"{HEX:1:2}", IssueMalformedTag},
		{"{UNKOP:??}", IssueMalformedTag},
	}
	for _, tc := range cases {
		issues := Lint(tc.text, Options{Family: FamilyFFX})
		if !hasCode(issues, tc.want) {
			t.Errorf("%q: issues=%v, queria %s", tc.text, codes(issues), tc.want)
		}
	}
}

func TestFFXFixedCatalogCallback(t *testing.T) {
	opts := Options{
		Family: FamilyFFX,
		FixedValue: func(inner string) bool {
			return inner == "PC:01:TIDUS" || inner == "CLR:WHITE"
		},
	}
	issues := Lint("{PC:FF:TIDUS}", opts)
	if !hasCode(issues, IssueUnknownValue) {
		t.Fatalf("issues = %v", codes(issues))
	}
	issues = Lint("{CLR:BLUE}", opts)
	if !hasCode(issues, IssueUnknownValue) {
		t.Fatalf("issues = %v", codes(issues))
	}
}

func TestFFXRawNewlineAndTagLineBreak(t *testing.T) {
	issues := Lint("a\nb", Options{Family: FamilyFFX})
	if countCode(issues, IssueRawNewline) != 1 {
		t.Fatalf("issues = %v", codes(issues))
	}
	issues = Lint("a{TEXT_NEWLINE}b", Options{Family: FamilyFFX})
	if hasCode(issues, IssueRawNewline) {
		t.Fatalf("tag de quebra virou raw-newline: %v", codes(issues))
	}
}

func TestNilCallbacksAcceptCatalog(t *testing.T) {
	if issues := Lint("{CLR:BLUE}{CLR:WHITE}", Options{Family: FamilyFFX}); len(issues) != 0 {
		t.Fatalf("sem callback não deveria validar catálogo: %v", codes(issues))
	}
	if issues := Lint("{CLR:F9:41:IceBlue}{CLR:F9:40:White}", Options{Family: FamilyFF13}); len(issues) != 0 {
		t.Fatalf("sem callback não deveria validar catálogo: %v", codes(issues))
	}
}
