package services

import (
	"fmt"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

func keyRow(index int, us string) dto.TextRow {
	return dto.TextRow{Index: index, Text: map[string]string{common.DefaultLocalization: us}}
}

// TestMergeEventBySteamKeys cobre o caso dome0100: o Steam tem 2 linhas
// extras no início, a tradução espelha o Steam e o original PS3 não tem as
// extras (e tem 1 linha só dele). O dicionário por hash do us casa a fala
// certa sem usar índice.
func TestMergeEventBySteamKeys(t *testing.T) {
	orig := make([]dto.TextRow, 30)
	for i := range orig {
		orig[i] = keyRow(i, fmt.Sprintf("EN %02d", i))
	}
	steam := make([]dto.TextRow, 0, 31)
	steam = append(steam, keyRow(0, "Installing… 1"), keyRow(1, "Installing… 2"))
	for i := 0; i < 29; i++ {
		steam = append(steam, keyRow(i+2, fmt.Sprintf("EN %02d", i)))
	}
	cur := make([]dto.TextRow, 0, 31)
	cur = append(cur, keyRow(0, "Instalando… 1"), keyRow(1, "Instalando… 2"))
	for i := 0; i < 29; i++ {
		cur = append(cur, keyRow(i+2, fmt.Sprintf("PT %02d", i)))
	}

	merged, diag, ok := mergeEventBySteamKeys(
		entryRef{kind: KindEvents, id: "dome0100", version: common.GameVersionFFX},
		dto.FileEntry{Rows: cur},
		dto.FileEntry{Rows: steam},
		dto.FileEntry{Rows: orig},
	)
	if !ok {
		t.Fatal("ponte deveria aceitar (cobertura alta)")
	}
	if len(merged.Rows) != 30 {
		t.Fatalf("rows = %d, esperado 30", len(merged.Rows))
	}
	if len(diag.onlyInMods) != 2 || len(diag.onlyInData) != 1 {
		t.Fatalf("diag = %d extras / %d faltando, esperado 2/1", len(diag.onlyInMods), len(diag.onlyInData))
	}
	first := merged.Rows[0]
	if first.Index != 0 {
		t.Fatalf("primeira row index lógico = %d, esperado 0 (original)", first.Index)
	}
	if first.SaveIndex == nil || *first.SaveIndex != 2 {
		t.Fatalf("primeira row saveIndex = %v, esperado 2 (slot do mod)", first.SaveIndex)
	}
	if got := first.Text[common.DefaultLocalization]; got != "PT 00" {
		t.Fatalf("traduzido = %q, esperado PT 00", got)
	}
	if got := first.Original[common.DefaultLocalization]; got != "EN 00" {
		t.Fatalf("original = %q, esperado EN 00", got)
	}
	last := merged.Rows[len(merged.Rows)-1]
	if !last.MissingInTranslated || last.Original[common.DefaultLocalization] != "EN 29" {
		t.Fatalf("última row = %+v, esperado EN 29 sem tradução", last)
	}
}

// TestMergeEventBySteamKeysDuplicated usa a ocorrência para desempatar textos
// repetidos ("Save"/"Cancel") sem embaralhar.
func TestMergeEventBySteamKeysDuplicated(t *testing.T) {
	orig := []dto.TextRow{keyRow(0, "Save"), keyRow(1, "Cancel"), keyRow(2, "Save")}
	steam := []dto.TextRow{keyRow(0, "Save"), keyRow(1, "Cancel"), keyRow(2, "Save")}
	cur := []dto.TextRow{keyRow(0, "Salvar A"), keyRow(1, "Cancelar"), keyRow(2, "Salvar B")}

	merged, _, ok := mergeEventBySteamKeys(entryRef{kind: KindEvents}, dto.FileEntry{Rows: cur}, dto.FileEntry{Rows: steam}, dto.FileEntry{Rows: orig})
	if !ok {
		t.Fatal("ponte deveria aceitar")
	}
	want := []string{"Salvar A", "Cancelar", "Salvar B"}
	for i, w := range want {
		if got := merged.Rows[i].Text[common.DefaultLocalization]; got != w {
			t.Fatalf("row %d = %q, esperado %q", i, got, w)
		}
	}
}

// TestMergeEventBySteamKeysLowCoverage rejeita quando o Steam não é a fonte
// (nenhum hash casa) — o chamador cai no fallback por tags.
func TestMergeEventBySteamKeysLowCoverage(t *testing.T) {
	orig := []dto.TextRow{keyRow(0, "Alpha"), keyRow(1, "Beta")}
	steam := []dto.TextRow{keyRow(0, "Completely different"), keyRow(1, "Also different")}
	cur := []dto.TextRow{keyRow(0, "X"), keyRow(1, "Y")}
	if _, _, ok := mergeEventBySteamKeys(entryRef{kind: KindEvents}, dto.FileEntry{Rows: cur}, dto.FileEntry{Rows: steam}, dto.FileEntry{Rows: orig}); ok {
		t.Fatal("cobertura 0 deveria rejeitar a ponte")
	}
}
