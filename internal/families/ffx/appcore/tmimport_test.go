package appcore

import (
	"testing"

	"ffresources/internal/shared/dto"
)

func TestApplyTargetsToCollection(t *testing.T) {
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			row(0, "a", "h1", "Sensor"),
			row(1, "b", "h2", "First Strike"),
		}},
	}
	tm := map[string]string{"h1": "Sensor (PT)"}

	got, n := applyTargetsToCollection(target, tm)
	if n != 1 {
		t.Fatalf("rows aplicadas = %d (esperado 1)", n)
	}
	rows := got["ev"].Rows
	if rows[0].Text["us"] != "Sensor (PT)" {
		t.Fatalf("row 0 = %q", rows[0].Text["us"])
	}
	if rows[1].Text["us"] != "First Strike" {
		t.Fatalf("row sem TM foi alterada: %q", rows[1].Text["us"])
	}
	if rows[0].Index != 0 || rows[0].Name != "a" {
		t.Fatalf("identidade da row perdida: %#v", rows[0])
	}
}

func TestApplyTargetsToCollectionEmptyAndMissing(t *testing.T) {
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			row(0, "a", "", "A"),   // sem hash
			row(1, "b", "h2", "B"), // hash sem alvo
			row(2, "c", "h3", "C"), // alvo vazio
		}},
	}
	tm := map[string]string{"h2": "", "h3": ""}
	if _, n := applyTargetsToCollection(target, tm); n != 0 {
		t.Fatalf("aplicou %d rows sem alvo", n)
	}
}
