package textlint

import (
	"strings"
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
		"{TEXT_U3000}{TEXT_NORMAL}{END}{ESC}"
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
	// Quebra crua é bloqueante e pede correção manual; nunca vira {NL}.
	if !MandatoryClosure(IssueRawNewline) {
		t.Fatal("raw-newline deveria ser bloqueante")
	}
}

func TestFF13ItalicSpansLineBreak(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"nl", "{TEXT_ITALIC}a{NL:40:72}b{TEXT_NORMAL}"},
		{"line", "{TEXT_ITALIC}a{LINE}b{TEXT_NORMAL}"},
		{"open repeated", "{TEXT_ITALIC}a{TEXT_ITALIC}{NL:40:72}b{TEXT_NORMAL}"},
		{"end closes", "{TEXT_ITALIC}a{NL:40:72}b{END}{ESC}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if issues := Lint(tc.text, Options{Family: FamilyFF13}); len(issues) != 0 {
				t.Fatalf("issues = %v (%v)", codes(issues), issues)
			}
		})
	}
}

// O itálico do FF13 abre/fecha de verdade: {TEXT_ITALIC} abre e {TEXT_NORMAL}
// fecha. Não é paridade de toggles.
func TestFF13ItalicOpenClose(t *testing.T) {
	valid := []string{
		"{TEXT_ITALIC}x{END}",
		"{TEXT_ITALIC}x{TEXT_NORMAL}",
		"{TEXT_ITALIC}x{TEXT_NORMAL}{END}{ESC}",
	}
	for _, text := range valid {
		if issues := Lint(text, Options{Family: FamilyFF13}); len(issues) != 0 {
			t.Errorf("%q: issues=%v, queria nenhum", text, codes(issues))
		}
	}

	invalid := []struct {
		text string
		line int
	}{
		{"{TEXT_ITALIC}x", 1},
		{"{TEXT_NORMAL}x", 1},
		{"{TEXT_ITALIC}a{NL:40:72}b", 1},
		{"{TEXT_ITALIC}a{NL:40:72}{TEXT_ITALIC}b", 2},
	}
	for _, tc := range invalid {
		issues := Lint(tc.text, Options{Family: FamilyFF13})
		if countCode(issues, IssueUnpairedItalic) != 1 {
			t.Errorf("%q: issues=%v, queria 1 itálico sem par", tc.text, codes(issues))
			continue
		}
		for _, issue := range issues {
			if issue.Code == IssueUnpairedItalic && issue.Line != tc.line {
				t.Errorf("%q: issue=%+v, queria linha %d", tc.text, issue, tc.line)
			}
		}
	}
}

// A cor pode atravessar {NL}/{LINE}: o texto abre antes da quebra e só reseta
// no fim. O fechamento é cobrado no FIM do texto, não em cada quebra.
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

func TestFF13ColorOpenReset(t *testing.T) {
	valid := []string{
		"{CLR:00:00}x{END}",
		"{CLR:00:00}x{ESC}",
		"{CLR:00:00}x{CLR:F9:40:White}",
	}
	for _, text := range valid {
		if issues := Lint(text, Options{Family: FamilyFF13}); len(issues) != 0 {
			t.Errorf("%q: issues=%v, queria nenhum", text, codes(issues))
		}
	}

	unclosed := Lint("{CLR:00:00}x", Options{Family: FamilyFF13})
	if countCode(unclosed, IssueUnpairedColor) != 1 {
		t.Fatalf("issues=%v, queria 1 cor sem reset", codes(unclosed))
	}

	reopened := Lint("{CLR:00:00}x{CLR:FF:FF}y{END}", Options{Family: FamilyFF13})
	if countCode(reopened, IssueUnpairedColor) != 1 {
		t.Fatalf("issues=%v, queria 1 cor reaberta", codes(reopened))
	}
	if !strings.Contains(reopened[0].Message, "reaberta") {
		t.Fatalf("message=%q, queria aviso de reabertura", reopened[0].Message)
	}
}

func TestFF13TagAfterEnd(t *testing.T) {
	cases := []struct {
		name string
		text string
		want bool
	}{
		{"tag after esc", "{END}{ESC}{CLR:00:00}", true},
		{"end after end", "{END}{END}", true},
		{"italic after end", "{END}{TEXT_ITALIC}", true},
		{"end after esc", "{END}{ESC}{END}", true},
		{"art after end", "{END}{ART}texto{ESC}", false},
		{"art2 and line after end", "{END}{ART2}{LINE}{ESC}", false},
		{"esc after end", "{END}{ESC}", false},
		{"plain speaker", "{END}{ESC}Serah & Snow", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := Lint(tc.text, Options{Family: FamilyFF13})
			if got := hasCode(issues, IssueTagAfterEnd); got != tc.want {
				t.Fatalf("issues=%v, tag-after-end=%v, queria %v", codes(issues), got, tc.want)
			}
		})
	}
	if !MandatoryClosure(IssueTagAfterEnd) {
		t.Fatal("tag-after-end deveria ser bloqueante")
	}
}

func TestFF13TailLength(t *testing.T) {
	cases := []struct {
		n    int
		want IssueCode
	}{
		{30, ""},
		{31, IssueLongTail},
		{60, IssueLongTail},
		{61, IssueTailTooLong},
	}
	for _, tc := range cases {
		text := "{END}{ESC}" + strings.Repeat("a", tc.n)
		issues := Lint(text, Options{Family: FamilyFF13})
		if tc.want == "" {
			if len(issues) != 0 {
				t.Errorf("%d: issues=%v, queria nenhum", tc.n, codes(issues))
			}
			continue
		}
		if countCode(issues, tc.want) != 1 {
			t.Errorf("%d: issues=%v, queria 1 %s", tc.n, codes(issues), tc.want)
			continue
		}
		for _, issue := range issues {
			// O log de runtime traz um clip curto da cauda e a localização.
			if !strings.Contains(issue.Message, strings.Repeat("a", 10)) {
				t.Errorf("%d: mensagem deveria trazer o clip da cauda: %q", tc.n, issue.Message)
			}
			if !strings.Contains(issue.Message, "linha 1") || !strings.Contains(issue.Message, "offsets") {
				t.Errorf("%d: mensagem sem linha/offsets: %q", tc.n, issue.Message)
			}
		}
	}
	if !MandatoryClosure(IssueTailTooLong) {
		t.Fatal("tail-too-long deveria ser bloqueante")
	}
	if MandatoryClosure(IssueLongTail) {
		t.Fatal("long-tail deveria ser só aviso")
	}
}

func TestFF13TailSignals(t *testing.T) {
	text := "{END}{ESC}" + strings.Repeat("b", 31) + " & c, e d"
	issues := Lint(text, Options{Family: FamilyFF13})
	if countCode(issues, IssueLongTail) != 1 {
		t.Fatalf("issues=%v, queria 1 long-tail", codes(issues))
	}
	msg := issues[0].Message
	for _, want := range []string{"& sim", "conjunção sim", "pontuação sim", "tag(s)"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message=%q, queria conter %q", msg, want)
		}
	}
	if !strings.Contains(msg, "bbbb") {
		t.Errorf("mensagem deveria trazer o clip da cauda: %q", msg)
	}
}

func TestLintPairSuppressesSourceCodes(t *testing.T) {
	opts := Options{Family: FamilyFF13}
	text := "{END}{ESC}{CLR:00:00}"
	if issues := LintPair(text, text, opts); len(issues) != 0 {
		t.Fatalf("issues = %v, queria nenhum (suprimido pelo source)", codes(issues))
	}
	issues := LintPair("texto", text, opts)
	if countCode(issues, IssueTagAfterEnd) != 1 {
		t.Fatalf("issues = %v, queria 1 tag-after-end só no target", codes(issues))
	}

	long := "{END}{ESC}" + strings.Repeat("a", 31)
	if issues := LintPair(long, long, opts); len(issues) != 0 {
		t.Fatalf("issues = %v, queria nenhum (long-tail suprimido)", codes(issues))
	}
	if issues := LintPair("texto", long, opts); countCode(issues, IssueLongTail) != 1 {
		t.Fatalf("issues = %v, queria 1 long-tail só no target", codes(issues))
	}
}

func TestLintPairMultisetByCode(t *testing.T) {
	opts := Options{Family: FamilyFF13}
	source := "{TEXT_NORMAL}a"               // 1 unpaired-italic
	target := "{TEXT_NORMAL}a{TEXT_NORMAL}b" // 2 unpaired-italic
	issues := LintPair(source, target, opts)
	if countCode(issues, IssueUnpairedItalic) != 1 {
		t.Fatalf("issues = %v, queria sobrar 1 itálico sem par", codes(issues))
	}
}

func TestLintPairFormattingNotComparedToSource(t *testing.T) {
	opts := Options{Family: FamilyFF13}
	// O source válido não "autoriza" um itálico sem par no target: não há
	// comparação tag a tag, cada texto vale pela regra própria.
	issues := LintPair("{TEXT_ITALIC}x{TEXT_NORMAL}", "{TEXT_NORMAL}x", opts)
	if countCode(issues, IssueUnpairedItalic) != 1 {
		t.Fatalf("issues = %v, queria 1 itálico sem par do target", codes(issues))
	}
}

func TestLintPairRawNewline(t *testing.T) {
	opts := Options{Family: FamilyFF13}
	if issues := LintPair("a\nb", "a\r\nb", opts); len(issues) != 0 {
		t.Fatalf("issues = %v, queria nenhum (raw-newline do source suprime)", codes(issues))
	}
	issues := LintPair("texto", "a\nb", opts)
	if countCode(issues, IssueRawNewline) != 1 {
		t.Fatalf("issues = %v, queria 1 raw-newline", codes(issues))
	}
	if !MandatoryClosure(issues[0].Code) {
		t.Fatal("raw-newline do target deveria ser bloqueante")
	}
}

func TestLintPairNLRuns(t *testing.T) {
	opts := Options{Family: FamilyFF13}
	cases := []struct {
		name           string
		source, target string
		want           int
	}{
		// Run de 1 é livre: pode mover, remover ou acrescentar.
		{"source single target none", "a{NL:40:72}b", "ab", 0},
		{"source single target single", "a{NL:40:72}b", "a{NL:40:72}b", 0},
		{"source single target double", "a{NL:40:72}b", "a{NL:40:72}{NL:40:72}b", 1},
		// Padding (N >= 2) precisa bater contagem e ordem.
		{"padding ok", "a{NL:40:72}{NL:40:72}b", "a{NL:40:72}{NL:40:72}b", 0},
		{"padding short", "a{NL:40:72}{NL:40:72}b", "a{NL:40:72}b", 1},
		{"padding long", "a{NL:40:72}{NL:40:72}b", "a{NL:40:72}{NL:40:72}{NL:40:72}b", 1},
		{"padding triple ok", "a{NL:40:72}{NL:40:72}{NL:40:72}b",
			"a{NL:40:72}{NL:40:72}{NL:40:72}b", 0},
		{"padding order", "a{NL:40:72}{NL:40:72}b{NL:40:72}{NL:40:72}{NL:40:72}c",
			"a{NL:40:72}{NL:40:72}{NL:40:72}b{NL:40:72}{NL:40:72}c", 2},
		{"padding only in target", "a b", "a{NL:40:72}{NL:40:72}b", 1},
		{"tag splits run", "a{NL:40:72}{NL:40:72}b",
			"a{NL:40:72}{TEXT_ITALIC}{NL:40:72}b", 1},
		{"line counts as break", "a{LINE}{NL:40:72}b", "a{LINE}b", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := LintPair(tc.source, tc.target, opts)
			if got := countCode(issues, IssueNLMismatch); got != tc.want {
				t.Fatalf("issues = %v, queria %d nl-mismatch", codes(issues), tc.want)
			}
		})
	}
	if !MandatoryClosure(IssueNLMismatch) {
		t.Fatal("nl-mismatch deveria ser bloqueante")
	}
}

func TestLintPairControlTags(t *testing.T) {
	opts := Options{Family: FamilyFF13}
	cases := []struct {
		name                    string
		source, target          string
		missing, lenient, extra int
	}{
		{"same", "{ICON:F0:40:Clock}x", "{ICON:F0:40:Clock}y", 0, 0, 0},
		{"missing", "{ICON:F0:40:Clock}x", "y", 1, 0, 0},
		{"extra", "x", "{ICON:F0:40:Clock}y", 0, 0, 1},
		{"art required", "{ART}x{ESC}", "x{ESC}", 1, 0, 0},
		{"payload differs", "{BTN:F0:40:Cross}x", "{BTN:F0:40:Triangle}y", 1, 0, 1},
		{"multiset", "{B:FF}{B:FF}x", "{B:FF}y", 1, 0, 0},
		// Não estruturais: faltar é aviso, não bloqueia.
		{"raw missing", "{RAW:81:40}x", "y", 0, 1, 0},
		{"space missing", "{SPACE:85:60}x", "y", 0, 1, 0},
		{"end missing", "{END}x", "y", 0, 1, 0},
		{"esc missing", "{ESC}x", "y", 0, 1, 0},
		// SPACE/RAW comparam só presença: payload pode variar por idioma.
		{"raw payload differs", "{RAW:81:40}x", "{RAW:81:41}y", 0, 0, 0},
		{"space payload differs", "{SPACE:85:60}x", "{SPACE:85:61}y", 0, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := LintPair(tc.source, tc.target, opts)
			if got := countCode(issues, IssueControlTagMissing); got != tc.missing {
				t.Fatalf("issues = %v, queria %d control-tag-missing", codes(issues), tc.missing)
			}
			if got := countCode(issues, IssueControlTagMissingLenient); got != tc.lenient {
				t.Fatalf("issues = %v, queria %d control-tag-missing-lenient", codes(issues), tc.lenient)
			}
			if got := countCode(issues, IssueControlTagExtra); got != tc.extra {
				t.Fatalf("issues = %v, queria %d control-tag-extra", codes(issues), tc.extra)
			}
		})
	}
	if !MandatoryClosure(IssueControlTagMissing) {
		t.Fatal("control-tag-missing deveria ser bloqueante")
	}
	if MandatoryClosure(IssueControlTagMissingLenient) {
		t.Fatal("control-tag-missing-lenient deveria ser só aviso")
	}
	if MandatoryClosure(IssueControlTagExtra) {
		t.Fatal("control-tag-extra deveria ser só aviso")
	}
}

func TestLintPairFormattingTagsFree(t *testing.T) {
	opts := Options{Family: FamilyFF13}
	// Itálico e cor não são comparados ao source: o target pode abrir/fechar
	// à vontade (valendo as regras próprias) sem control-tag-missing/extra.
	cases := [][2]string{
		{"x", "{TEXT_ITALIC}y{TEXT_NORMAL}"},
		{"{CLR:F9:41:IceBlue}x{CLR:F9:40:White}", "y"},
		{"{TEXT_ITALIC}x{TEXT_NORMAL}", "y"},
	}
	for _, tc := range cases {
		if issues := LintPair(tc[0], tc[1], opts); len(issues) != 0 {
			t.Errorf("%q -> %q: issues = %v, formatação deveria ser livre",
				tc[0], tc[1], codes(issues))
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
