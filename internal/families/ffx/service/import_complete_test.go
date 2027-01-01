package services

import (
	"testing"

	"ffresources/internal/families/ffx/builders"
	"ffresources/internal/shared/dto"
)

// A base do import completa as rows do pristine que a cópia em mods perdeu:
// o import grava por cima do binário existente e a poda do apply não pode
// abortar por faltar linha do original.
func TestCompleteStoreWithOriginalRestoresMissingRows(t *testing.T) {
	orig := dto.FileEntry{
		Metadata: hTestMeta().WithRowCount(3),
		Rows: []dto.TextRow{
			hRow(0, "a", "Um"),
			hRow(1, "b", "Dois"),
			hRow(2, "c", "Três"),
		},
	}
	store := dto.FileEntry{
		Metadata: hTestMeta().WithRowCount(1),
		Rows: []dto.TextRow{
			hRow(0, "a", "Um traduzido"),
		},
	}

	got := completeStoreWithOriginal(store, &orig)
	if len(got.Rows) != 3 {
		t.Fatalf("esperava 3 rows (1 da store + 2 do pristine), veio %d", len(got.Rows))
	}
	if got.Rows[0].Text["us"] != "Um traduzido" {
		t.Fatalf("texto da store não pode ser sobrescrito: %q", got.Rows[0].Text["us"])
	}
	if got.Rows[1].Text["us"] != "Dois" || got.Rows[2].Text["us"] != "Três" {
		t.Fatalf("rows do pristine ausentes: %+v", got.Rows[1:])
	}
	if got.Metadata.RowCount != 3 {
		t.Fatalf("RowCount devia acompanhar: %d", got.Metadata.RowCount)
	}
	if len(orig.Rows[1].Text) != 1 || orig.Rows[1].Text["us"] != "Dois" {
		t.Fatalf("pristine não pode ser mutado: %+v", orig.Rows[1].Text)
	}

	// Com a base completa a poda do apply passa (era o erro do import).
	if _, _, err := builders.PruneNotInOriginal(
		dto.Collection{"btl": got}, dto.Collection{"btl": orig},
	); err != nil {
		t.Fatalf("poda não deveria falhar com a base completada: %v", err)
	}
}

func TestCompleteStoreWithOriginalSemOriginalNaoMuda(t *testing.T) {
	store := dto.FileEntry{Metadata: hTestMeta().WithRowCount(1), Rows: []dto.TextRow{hRow(0, "a", "Um")}}
	got := completeStoreWithOriginal(store, nil)
	if len(got.Rows) != 1 || got.Rows[0].Text["us"] != "Um" {
		t.Fatalf("sem original a store deve passar intacta: %+v", got)
	}
}
