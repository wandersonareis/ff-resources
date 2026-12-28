package text

import (
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textlint"
)

func ff13TestLintOpts() textlint.Options {
	return textlint.Options{Family: textlint.FamilyFF13}
}

// TestLintTextRowFF13PairSuppressesSourceIssues: um problema que o SOURCE já
// tem não é erro da tradução; target-only bloqueia.
func TestLintTextRowFF13PairSuppressesSourceIssues(t *testing.T) {
	opts := ff13TestLintOpts()
	row := dto.TextRow{
		Index: 0, Name: "id1",
		Source: "{TEXT_ITALIC}origem",
		Target: "{TEXT_ITALIC}traducao",
	}
	if got := LintTextRowFF13(config.LoadEnv(), "part1", nil, "unit", "a.po", row, opts); len(got) != 0 {
		t.Fatalf("source com o mesmo problema deveria suprimir o target: %+v", got)
	}

	row = dto.TextRow{Index: 0, Name: "id1", Source: "origem", Target: "{TEXT_ITALIC}traducao"}
	got := LintTextRowFF13(config.LoadEnv(), "part1", nil, "unit", "a.po", row, opts)
	if len(got) != 1 || !got[0].Blocking {
		t.Fatalf("target-only deveria bloquear: %+v", got)
	}
}

// TestLintTextRowFF13RawNewlineBlocking: quebra crua é bloqueante.
func TestLintTextRowFF13RawNewlineBlocking(t *testing.T) {
	row := dto.TextRow{Index: 0, Name: "id1", Source: "abc", Target: "a\rb"}
	got := LintTextRowFF13(config.LoadEnv(), "part1", nil, "unit", "a.po", row, ff13TestLintOpts())
	if len(got) != 1 || !got[0].Blocking || !strings.Contains(got[0].Reason, "quebra de linha crua") {
		t.Fatalf("raw newline deveria bloquear: %+v", got)
	}
	if !textlint.MandatoryClosure(textlint.IssueRawNewline) {
		t.Fatal("raw-newline precisa ser MandatoryClosure")
	}
}

// TestLintTextRowFF13NLMismatchBlocking: run de 1 é livre; padding N>=2 do
// source precisa existir no target, na mesma ordem e contagem, e o descompasso
// é bloqueante.
func TestLintTextRowFF13NLMismatchBlocking(t *testing.T) {
	single := dto.TextRow{Index: 0, Name: "id1", Source: "a{NL:40:72}b", Target: "ab"}
	if got := LintTextRowFF13(config.LoadEnv(), "part1", nil, "unit", "a.po", single, ff13TestLintOpts()); len(got) != 0 {
		t.Fatalf("run de 1 não deveria ser comparado: %+v", got)
	}

	padding := dto.TextRow{Index: 0, Name: "id1", Source: "a{NL:40:72}{NL:40:72}b", Target: "ab"}
	got := LintTextRowFF13(config.LoadEnv(), "part1", nil, "unit", "a.po", padding, ff13TestLintOpts())
	if len(got) != 1 || !got[0].Blocking || !strings.Contains(got[0].Reason, "padding de quebra diferente") {
		t.Fatalf("nl-mismatch de padding deveria bloquear: %+v", got)
	}
	if !textlint.MandatoryClosure(textlint.IssueNLMismatch) {
		t.Fatal("nl-mismatch precisa ser MandatoryClosure")
	}
}

// TestMatchTextRowsLintPolicy: só Issue bloqueante impede a aplicação. Aviso
// (long-tail, control-tag-extra) é registrado em m.lint, mas a row entra.
func TestMatchTextRowsLintPolicy(t *testing.T) {
	content := &core.UnitContent{
		IDs:  []string{"id1"},
		Orig: map[string]string{"id1": "origem"},
		Cur:  map[string]string{"id1": "origem"},
	}
	opts := ff13TestLintOpts()
	cases := []struct {
		name        string
		unit        *core.TextUnit
		target      string
		wantChanged int
	}{
		// 40 runes depois de {END} passam do limite de aviso (30).
		{"long-tail aplica", &core.TextUnit{PrimaryLang: "us"}, "traduzido{END}" + strings.Repeat("a", 40), 1},
		{"control-tag-extra aplica", &core.TextUnit{PrimaryLang: "us"}, "traduzido{END}", 1},
		{"foreign-tag-bytes recusa", &core.TextUnit{PrimaryLang: "us"}, "{ICON:F0:4C:Boomerang}traduzido", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lintRow := func(row dto.TextRow) []dto.ImportRowIssue {
				return LintTextRowFF13(config.LoadEnv(), "part1", tc.unit, "unit", "a.po", row, opts)
			}
			m := matchTextRows("unit",
				[]dto.TextRow{{Index: 0, Name: "id1", Source: "origem", Target: tc.target}},
				content, false, lintRow)
			if m.changed != tc.wantChanged {
				t.Fatalf("changed = %d, quer %d (lint=%+v)", m.changed, tc.wantChanged, m.lint)
			}
			if tc.wantChanged == 1 && m.byKey["id1"] != tc.target {
				t.Fatalf("row não aplicada: %+v", m.byKey)
			}
			if len(m.lint) == 0 {
				t.Fatal("o aviso/erro do lint precisa ficar registrado em m.lint")
			}
		})
	}
}

// TestForeignTagBytesSourceSuppression: o multiset do SOURCE é descontado; só
// o excedente do target (mesma classe+bytes) bloqueia.
func TestForeignTagBytesSourceSuppression(t *testing.T) {
	us := &core.TextUnit{PrimaryLang: "us"}
	cases := []struct {
		name        string
		source      string
		target      string
		wantForeign int
	}{
		{"herdado não bloqueia", "{RAW:81:40}", "{RAW:81:40}texto", 0},
		{"só no target bloqueia", "texto", "{RAW:81:40}texto", 1},
		{"multiset 2 no target e 1 no source bloqueia 1", "{RAW:81:40}", "{RAW:81:40}{RAW:81:40}texto", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row := dto.TextRow{Index: 0, Name: "id1", Source: tc.source, Target: tc.target}
			got := LintTextRowFF13(config.LoadEnv(), "part1", us, "unit", "a.po", row, ff13TestLintOpts())
			foreign := 0
			for _, issue := range got {
				if !strings.Contains(issue.Reason, "não existe no destino") {
					continue
				}
				foreign++
				if !issue.Blocking {
					t.Fatalf("foreign-tag-bytes precisa bloquear: %+v", issue)
				}
			}
			if foreign != tc.wantForeign {
				t.Fatalf("foreign = %d, quer %d (%+v)", foreign, tc.wantForeign, got)
			}
		})
	}
}

// TestLintTextRowFF13ForeignTagBytes: o par tem de existir na tabela do
// JOGO/IDIOMA de destino. F0:4C é ICON no FF132 (part2) e não no FF131
// (part1); 81:40 só vale em destino jp.
func TestLintTextRowFF13ForeignTagBytes(t *testing.T) {
	opts := ff13TestLintOpts()
	us := &core.TextUnit{PrimaryLang: "us"}
	jp := &core.TextUnit{PrimaryLang: "jp"}

	icon := dto.TextRow{Index: 0, Name: "id1", Source: "texto", Target: "{ICON:F0:4C:Boomerang}x"}
	got := LintTextRowFF13(config.LoadEnv(), "part1", us, "unit", "a.po", icon, opts)
	if len(got) != 1 || !got[0].Blocking {
		t.Fatalf("ICON F0:4C no part1 deveria bloquear: %+v", got)
	}
	if !strings.Contains(got[0].Reason, "não existe no destino ff131/us") {
		t.Fatalf("motivo sem o destino: %q", got[0].Reason)
	}
	// No FF132 o par existe: nenhum foreign-tag-bytes.
	iconIn2 := dto.TextRow{Index: 0, Name: "id1", Source: "{ICON:F0:4C:Boomerang}", Target: "{ICON:F0:4C:Boomerang}x"}
	if got := LintTextRowFF13(config.LoadEnv(), "part2", us, "unit", "a.po", iconIn2, opts); len(got) != 0 {
		t.Fatalf("ICON F0:4C no part2 (FF132) não deveria bloquear: %+v", got)
	}

	raw := dto.TextRow{Index: 0, Name: "id1", Source: "texto", Target: "{RAW:81:40}x"}
	if got := LintTextRowFF13(config.LoadEnv(), "part1", us, "unit", "a.po", raw, opts); len(got) != 1 || !got[0].Blocking {
		t.Fatalf("RAW 81:40 só no target us deveria bloquear: %+v", got)
	}
	rawJP := dto.TextRow{Index: 0, Name: "id1", Source: "{RAW:81:40}", Target: "{RAW:81:40}x"}
	if got := LintTextRowFF13(config.LoadEnv(), "part1", jp, "unit", "a.po", rawJP, opts); len(got) != 0 {
		t.Fatalf("RAW 81:40 em jp deveria ser aceito: %+v", got)
	}
	named := dto.TextRow{Index: 0, Name: "id1", Source: "texto", Target: "{TEXT_U3000}x"}
	if got := LintTextRowFF13(config.LoadEnv(), "part1", us, "unit", "a.po", named, opts); len(got) != 1 || !got[0].Blocking {
		t.Fatalf("TEXT_U3000 só no target us deveria bloquear: %+v", got)
	}

	ok := dto.TextRow{Index: 0, Name: "id1", Source: "{CLR:F9:40:White}x{END}{ESC}", Target: "{CLR:F9:40:White}x{END}{ESC}"}
	if got := LintTextRowFF13(config.LoadEnv(), "part1", us, "unit", "a.po", ok, opts); len(got) != 0 {
		t.Fatalf("cor branca do us não deveria bloquear: %+v", got)
	}
}
