package appcore

import (
	"testing"

	"ffresources/internal/shared/dto"
)

func row(index int, name, hash, text string) dto.TextRow {
	return dto.TextRow{
		Index: index,
		Name:  name,
		Hash:  map[string]string{"us": hash},
		Text:  map[string]string{"us": text},
	}
}

func TestReconcileBySourceReordersMatches(t *testing.T) {
	// O alvo tem as linhas em outra ordem que o artefato: o casamento por
	// hash tem de acertar cada texto na position correta do alvo.
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			row(0, "first", "h1", "Sensor"),
			row(1, "second", "h2", "First Strike"),
		}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			{Index: 0, Name: "first", Hash: map[string]string{"us": "h2"}, Source: "First Strike", Target: "Primeiro Golpe", Text: map[string]string{"us": "First Strike"}},
			{Index: 1, Name: "second", Hash: map[string]string{"us": "h1"}, Source: "Sensor", Target: "Sensor (PT)", Text: map[string]string{"us": "Sensor"}},
		}},
	}
	got, n := reconcileBySource(target, art)
	if n != 2 {
		t.Fatalf("casamentos = %d (esperado 2)", n)
	}
	rows := got["ev"].Rows
	if rows[0].Text["us"] != "Sensor (PT)" || rows[1].Text["us"] != "Primeiro Golpe" {
		t.Fatalf("textos fora de posição: %#v", rows)
	}
	if rows[0].Index != 0 || rows[0].Name != "first" {
		t.Fatalf("identidade do alvo perdida: %#v", rows[0])
	}
}

func TestReconcileBySourceGuard(t *testing.T) {
	// Mesmo hash, texto-fonte diferente no alvo: não aplica (divergência).
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{row(0, "a", "h1", "texto novo no alvo")}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			{Index: 0, Name: "a", Hash: map[string]string{"us": "h1"}, Source: "texto antigo", Target: "tradução", Text: map[string]string{"us": "texto antigo"}},
		}},
	}
	got, n := reconcileBySource(target, art)
	if n != 0 {
		t.Fatalf("aplicou apesar da fonte divergente (%d)", n)
	}
	if got["ev"].Rows[0].Text["us"] != "texto novo no alvo" {
		t.Fatal("o alvo foi alterado")
	}
}

func TestReconcileBySourceIgnoresRowsWithoutTarget(t *testing.T) {
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{row(0, "a", "h1", "A")}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			{Index: 0, Name: "a", Hash: map[string]string{"us": "h1"}, Source: "A", Text: map[string]string{"us": "A"}},
		}},
	}
	got, n := reconcileBySource(target, art)
	if n != 0 {
		t.Fatalf("casou row sem Target (%d)", n)
	}
	if got["ev"].Rows[0].Text["us"] != "A" {
		t.Fatal("texto alterado indevidamente")
	}
}

func TestReconcileBySourceWithoutHashKeepsTarget(t *testing.T) {
	// Artefato v1/sem hash: não casa nada; o chamador segue no posicional.
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{row(0, "a", "h1", "A")}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			{Index: 0, Name: "a", Target: "T", Text: map[string]string{"us": "A"}},
		}},
	}
	if _, n := reconcileBySource(target, art); n != 0 {
		t.Fatalf("casou sem hash (%d)", n)
	}
}
