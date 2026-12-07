package services

import (
	"fmt"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

func alignEventRow(index int, tag, text string) dto.TextRow {
	return dto.TextRow{Index: index, Text: map[string]string{common.DefaultLocalization: tag + text}}
}

// TestAlignEventRowsLeadingInserts cobre o caso real (dome0100): a tradução
// Steam tem 2 linhas extras no início e o original PS3 tem 1 linha a menos no
// fim. O alinhamento tem de achar o deslocamento 2.
func TestAlignEventRowsLeadingInserts(t *testing.T) {
	orig := make([]dto.TextRow, 30)
	for i := range orig {
		orig[i] = alignEventRow(i, tagFor(i), "EN")
	}
	cur := make([]dto.TextRow, 0, 31)
	cur = append(cur,
		alignEventRow(0, "{TIME:00}{SPACE:01}{VAR:01}:{VAR:02}", "PT"),
		alignEventRow(1, "{TIME:00}{SPACE:01}{VAR:01}:0{VAR:02}", "PT"),
	)
	for i := 0; i < 29; i++ {
		cur = append(cur, alignEventRow(i+2, tagFor(i), "PT"))
	}

	delta, ok := alignEventRows(cur, orig)
	if !ok || delta != 2 {
		t.Fatalf("alignEventRows = (%d, %v), esperado (2, true)", delta, ok)
	}
}

// TestAlignEventRowsKeepsTailExtras garante que linhas extras no FIM não
// deslocam nada (o caso comum dos arquivos já alinhados).
func TestAlignEventRowsKeepsTailExtras(t *testing.T) {
	orig := make([]dto.TextRow, 10)
	cur := make([]dto.TextRow, 12)
	for i := range orig {
		orig[i] = alignEventRow(i, tagFor(i), "EN")
		cur[i] = alignEventRow(i, tagFor(i), "PT")
	}
	cur[10] = alignEventRow(10, "{EXTRA:01}", "PT")
	cur[11] = alignEventRow(11, "{EXTRA:02}", "PT")

	delta, ok := alignEventRows(cur, orig)
	if ok || delta != 0 {
		t.Fatalf("alignEventRows = (%d, %v), esperado (0, false)", delta, ok)
	}
}

// TestWithOriginalAlinhaDome0100 valida o efeito na tabela: as 2 linhas extras
// do Steam ficam de fora e a linha i da tradução recebe o Original i-2.
func TestWithOriginalAlinhaDome0100(t *testing.T) {
	orig := make([]dto.TextRow, 30)
	for i := range orig {
		orig[i] = alignEventRow(i, tagFor(i), "EN")
	}
	cur := make([]dto.TextRow, 0, 31)
	cur = append(cur,
		alignEventRow(0, "{TIME:00}{SPACE:01}{VAR:01}:{VAR:02}", "PT"),
		alignEventRow(1, "{TIME:00}{SPACE:01}{VAR:01}:0{VAR:02}", "PT"),
	)
	for i := 0; i < 29; i++ {
		cur = append(cur, alignEventRow(i+2, tagFor(i), "PT"))
	}
	entry := dto.FileEntry{Metadata: dto.Metadata{ID: "dome0100"}, Rows: cur}

	merged, diag := withOriginal(entryRef{kind: KindEvents, id: "dome0100", version: common.GameVersionFFX}, entry, dto.FileEntry{Rows: orig})

	if len(diag.onlyInMods) != 2 || len(diag.onlyInData) != 1 {
		t.Fatalf("diag = %d extras, %d faltando; esperado 2 e 1", len(diag.onlyInMods), len(diag.onlyInData))
	}
	if len(merged.Rows) != 30 {
		t.Fatalf("rows = %d, esperado 30 (2 extras ignoradas, 1 original sem tradução)", len(merged.Rows))
	}
	// A primeira linha visível é a tradução da row 0 do original (índice 2 no
	// binário do Steam), com o Original certo.
	first := merged.Rows[0]
	if first.Index != 2 {
		t.Fatalf("primeira row index = %d, esperado 2", first.Index)
	}
	if got := first.Original[common.DefaultLocalization]; got != tagFor(0)+"EN" {
		t.Fatalf("Original da primeira row = %q, esperado o da row 0", got)
	}
	for _, r := range merged.Rows {
		if r.Index == 0 || r.Index == 1 {
			t.Fatalf("linha extra do Steam (index %d) não deveria aparecer", r.Index)
		}
	}
	var missing *dto.TextRow
	for i := range merged.Rows {
		if merged.Rows[i].MissingInTranslated {
			missing = &merged.Rows[i]
			break
		}
	}
	if missing == nil {
		t.Fatal("a row do original sem tradução deveria vir marcada")
	}
	if missing.Index != 29 {
		t.Fatalf("row sem tradução index = %d, esperado 29", missing.Index)
	}
}

func tagFor(i int) string {
	return "{MCR:s06:l" + fmt.Sprintf("%02d", i) + ":\"N\"}{TEXT_NEWLINE}"
}

// TestShiftAccepted cobre a confiança: dome0100 (3→18) e stbv0000 (0→9)
// aceitam; swin0400 (23→26, tags repetidas) NÃO pode virar deslocamento.
func TestShiftAccepted(t *testing.T) {
	cases := []struct {
		zero, best, overlap int
		want                bool
	}{
		{3, 18, 29, true},   // dome0100
		{0, 9, 9, true},     // stbv0000
		{23, 26, 47, false}, // swin0400: melhora pequena em tags repetidas
		{0, 2, 5, false},    // poucas rows
		{10, 10, 10, false}, // empate com o posicional
		{0, 0, 0, false},
	}
	for _, c := range cases {
		if got := shiftAccepted(c.zero, c.best, c.overlap); got != c.want {
			t.Fatalf("shiftAccepted(%d,%d,%d) = %v, esperado %v", c.zero, c.best, c.overlap, got, c.want)
		}
	}
}
