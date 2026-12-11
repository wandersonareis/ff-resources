package appcore

import (
	"testing"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

// row é uma row de binário: identidade posicional + hash de conteúdo.
func row(index int, name, hashHex, text string) dto.TextRow {
	return dto.TextRow{
		Index: index,
		Name:  name,
		Hash:  map[string]string{"us": hashHex},
		Text:  map[string]string{"us": text},
	}
}

// binRow é uma row do BINÁRIO alvo com o hash real do texto.
func binRow(index int, name, text string) dto.TextRow {
	return row(index, name, hash.Sum64Hex(text), text)
}

// artRow é uma row do ARTEFATO: referência (source) + a tradução (target).
func artRow(index int, name, text, target string) dto.TextRow {
	r := binRow(index, name, text)
	r.Source = text
	r.Target = target
	return r
}

func TestReconcileBySourceReordersMatches(t *testing.T) {
	// O alvo tem as linhas em outra ORDEM que o artefato: a chave (hash do
	// `us` + ocorrência) acerta cada texto na posição correta do alvo.
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			binRow(0, "", "Sensor"),
			binRow(1, "", "First Strike"),
		}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			artRow(0, "", "First Strike", "Primeiro Golpe"),
			artRow(1, "", "Sensor", "Sensor (PT)"),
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
	if rows[0].Index != 0 || rows[0].Name != "" {
		t.Fatalf("identidade do alvo perdida: %#v", rows[0])
	}
}

// A ocorrência da chave desempata texto repetido entre plataformas com
// quantidades diferentes de linhas: a linha que só o Steam tem não desloca a
// segunda ocorrência ("Same#1") do PS3.
func TestReconcileBySourceOccurrenceAcrossPlatforms(t *testing.T) {
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			binRow(0, "", "Same"),
			binRow(1, "", "Same"),
		}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			artRow(0, "", "Extra line the PS3 does not have", "Linha extra"),
			artRow(1, "", "Same", "Mesmo 0"),
			artRow(2, "", "Same", "Mesmo 1"),
		}},
	}
	got, n := reconcileBySource(target, art)
	if n != 2 {
		t.Fatalf("casamentos = %d (esperado 2)", n)
	}
	rows := got["ev"].Rows
	if rows[0].Text["us"] != "Mesmo 0" || rows[1].Text["us"] != "Mesmo 1" {
		t.Fatalf("ocorrência trocada: %#v", rows)
	}
}

func TestReconcileBySourceGuard(t *testing.T) {
	// Texto-fonte diferente no alvo: não aplica (divergência).
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{binRow(0, "a", "texto novo no alvo")}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{artRow(0, "a", "texto antigo", "tradução")}},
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
		"ev": dto.FileEntry{Rows: []dto.TextRow{binRow(0, "a", "A")}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			{Index: 0, Name: "a", Hash: map[string]string{"us": hash.Sum64Hex("A")}, Source: "A", Text: map[string]string{"us": "A"}},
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

// Artefato v2 (sem Key) casa pela chave RECALCULADA do source — a mesma
// função do export. Row sem texto-fonte nenhum não tem chave e não casa.
func TestReconcileBySourceComputesKeyWhenMissing(t *testing.T) {
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{binRow(0, "a", "A"), binRow(1, "b", "")}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			{Index: 0, Name: "a", Target: "T", Text: map[string]string{"us": "A"}},
			{Index: 1, Name: "b", Target: "U"},
		}},
	}
	got, n := reconcileBySource(target, art)
	if n != 1 {
		t.Fatalf("casamentos = %d (esperado 1: só a row com source)", n)
	}
	if got["ev"].Rows[0].Text["us"] != "T" {
		t.Fatalf("tradução da row com source perdida: %#v", got["ev"].Rows[0])
	}
	if got["ev"].Rows[1].Text["us"] != "" {
		t.Fatalf("row sem source foi aplicada: %#v", got["ev"].Rows[1])
	}
}

// A chave explícita do artefato v3 manda: é ela que casa entre plataformas,
// inclusive a ocorrência (#1) do texto repetido.
func TestReconcileBySourceUsesArtifactKey(t *testing.T) {
	const text = "Same line"
	target := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{binRow(0, "", text), binRow(1, "", text)}},
	}
	art := dto.Collection{
		"ev": dto.FileEntry{Rows: []dto.TextRow{
			{Index: 3, Key: hash.Sum64Hex(text) + "#1", Target: "Segunda", Text: map[string]string{"us": text}},
		}},
	}
	got, n := reconcileBySource(target, art)
	if n != 1 {
		t.Fatalf("casamentos = %d (esperado 1)", n)
	}
	if got["ev"].Rows[1].Text["us"] != "Segunda" {
		t.Fatalf("a chave #1 não caiu na segunda ocorrência: %#v", got["ev"].Rows)
	}
	if got["ev"].Rows[0].Text["us"] != text {
		t.Fatalf("a ocorrência #0 não devia ser tocada: %#v", got["ev"].Rows[0])
	}
}
