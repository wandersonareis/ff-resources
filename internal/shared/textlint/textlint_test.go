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
		"{NL:40:72}{TEXT_ITALIC}a{TEXT_ITALIC}{ICON:F0:40:Clock}{B:FF}{RAW:81:40}" +
		"{TEXT_U3000}"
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
		{"{TEXT_U3000:X}", IssueMalformedTag},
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

func TestFF13ItalicSpansLineBreak(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"nl", "{TEXT_ITALIC}Os treze dias depois que despertamos{NL:40:72}foram o começo do fim.{TEXT_ITALIC}{END}{ESC}"},
		{"line", "{TEXT_ITALIC}a{LINE}b{TEXT_ITALIC}"},
		{"multiple", "{TEXT_ITALIC}a{TEXT_ITALIC}{NL:40:72}{TEXT_NORMAL}b{TEXT_NORMAL}"},
		{"controls", "{END}{ESC}{TEXT_ITALIC}a{NL:40:72}b{TEXT_ITALIC}{END}{ESC}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if issues := Lint(tc.text, Options{Family: FamilyFF13}); len(issues) != 0 {
				t.Fatalf("issues = %v (%v)", codes(issues), issues)
			}
		})
	}
}

func TestFF13ItalicParityAcrossLineBreak(t *testing.T) {
	cases := []struct {
		name string
		text string
		line int
	}{
		{"unclosed before break", "{TEXT_ITALIC}a{NL:40:72}b", 1},
		{"odd across breaks", "{TEXT_ITALIC}a{NL:40:72}{TEXT_ITALIC}b{NL:40:72}{TEXT_ITALIC}c", 3},
		{"controls do not close", "{TEXT_ITALIC}a{END}{ESC}", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := Lint(tc.text, Options{Family: FamilyFF13})
			if countCode(issues, IssueUnpairedItalic) != 1 {
				t.Fatalf("issues = %v, queria 1 itálico sem par", codes(issues))
			}
			for _, issue := range issues {
				if issue.Code == IssueUnpairedItalic && issue.Line != tc.line {
					t.Fatalf("issue = %+v, queria linha %d", issue, tc.line)
				}
			}
		})
	}
}

// A cor pode atravessar {NL}/{LINE}: o texto original do jogo abre antes da
// quebra e só reseta no fim. O fechamento é cobrado no FIM do texto, não em
// cada quebra — senão o próprio original vira "cor sem reset".
func TestFF13ColorSpansLineBreak(t *testing.T) {
	issues := Lint("{CLR:F9:41:IceBlue}a{NL:40:72}b{CLR:F9:40:White}", Options{Family: FamilyFF13})
	if len(issues) != 0 {
		t.Fatalf("issues = %v, queria nenhum com reset no fim", codes(issues))
	}

	unclosed := Lint("{CLR:F9:41:IceBlue}a{NL:40:72}b", Options{Family: FamilyFF13})
	if countCode(unclosed, IssueUnpairedColor) != 1 {
		t.Fatalf("issues = %v, queria 1 cor sem reset", codes(unclosed))
	}
	for _, issue := range unclosed {
		if issue.Code == IssueUnpairedColor && issue.Line != 1 {
			t.Fatalf("issue = %+v, queria linha da abertura (1)", issue)
		}
	}
}

func TestDisabled(t *testing.T) {
	for _, family := range []Family{FamilyFF13, FamilyFFX} {
		if issues := Lint("{FOO}", Options{Family: family, Disabled: true}); len(issues) != 0 {
			t.Fatalf("family %v: issues = %v, queria nenhum com lint desabilitado", family, codes(issues))
		}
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

// Cor e itálico podem atravessar TEXT_NEWLINE; só precisam fechar até o fim
// do texto. Sem isso, o fechamento depois da quebra era contado como "sem
// par" (e o abre antes da quebra como "sem reset").
func TestFFXTagsSpanLineBreak(t *testing.T) {
	valid := []string{
		"{CLR:RED}a{TEXT_NEWLINE}b{CLR:WHITE}",
		"{TEXT_ITALIC}a{TEXT_NEWLINE}b{TEXT_NORMAL}",
	}
	for _, text := range valid {
		if issues := Lint(text, Options{Family: FamilyFFX}); len(issues) != 0 {
			t.Errorf("%q: issues=%v, queria nenhum", text, codes(issues))
		}
	}

	unclosed := []struct {
		text string
		want IssueCode
	}{
		{"{CLR:RED}a{TEXT_NEWLINE}b", IssueUnpairedColor},
		{"{TEXT_ITALIC}a{TEXT_NEWLINE}b", IssueUnpairedItalic},
	}
	for _, tc := range unclosed {
		issues := Lint(tc.text, Options{Family: FamilyFFX})
		if countCode(issues, tc.want) != 1 {
			t.Errorf("%q: issues=%v, queria 1 %s", tc.text, codes(issues), tc.want)
		}
		for _, issue := range issues {
			if issue.Code == tc.want && issue.Line != 1 {
				t.Errorf("%q: issue=%+v, queria linha da abertura (1)", tc.text, issue)
			}
		}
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
