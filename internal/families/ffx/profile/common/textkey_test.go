package common

import (
	"strings"
	"testing"

	"ffresources/internal/shared/hash"
)

func TestSourceKeyBaseNormalizesSpaceTags(t *testing.T) {
	plain := SourceKeyBase("Are the Trials ahead?")
	spaced := SourceKeyBase("Are the{SPACE:0000} Trials ahead?")
	if plain == "" || plain != spaced {
		t.Fatalf("SourceKeyBase deve ignorar {SPACE:...}: %q vs %q", plain, spaced)
	}
	if plain != hash.Sum64Hex("Are the Trials ahead?") {
		t.Fatalf("SourceKeyBase = %q, queria o hash do texto normalizado", plain)
	}
	if got := SourceKeyBase("   "); got == "" {
		t.Fatal("espaços não são texto vazio para a chave (só o vazio exato é)")
	}
}

func TestSourceKeyEmptyHasNoKey(t *testing.T) {
	counts := map[string]int{}
	if got := SourceKey("", "", counts); got != "" {
		t.Fatalf("texto vazio não gera chave, veio %q", got)
	}
	if len(counts) != 0 {
		t.Fatalf("texto vazio não consome ocorrência: %v", counts)
	}
}

func TestSourceKeyOccurrence(t *testing.T) {
	counts := map[string]int{}
	base := SourceKeyBase("Save")
	first := SourceKey("Save", "", counts)
	second := SourceKey("Save", "", counts)
	if first != base+"#0" || second != base+"#1" {
		t.Fatalf("ocorrência = %q/%q, queria %q/#1", first, second, base+"#0")
	}
	if got := SourceKey("Save", "desc", counts); got != base+"#0|desc" {
		t.Fatalf("nome muda a fila de ocorrência: %q", got)
	}
	if got := SourceKey("Save", "desc", counts); got != base+"#1|desc" {
		t.Fatalf("segunda ocorrência do mesmo campo: %q", got)
	}
}

func TestSourceKeyNameSuffix(t *testing.T) {
	counts := map[string]int{}
	got := SourceKey("Sensor", "ability1", counts)
	base := SourceKeyBase("Sensor")
	if got != base+"#0|ability1" {
		t.Fatalf("chave = %q, esperado %q", got, base+"#0|ability1")
	}
	if strings.Count(got, "|") != 1 {
		t.Fatalf("chave deve ter um único separador de nome: %q", got)
	}
}

func TestSourceKeyWithBaseEmptySentinel(t *testing.T) {
	counts := map[string]int{}
	if got := SourceKeyWithBase("<empty>", "", counts); got != "<empty>#0" {
		t.Fatalf("sentinela = %q", got)
	}
	if got := SourceKeyWithBase("<empty>", "", counts); got != "<empty>#1" {
		t.Fatalf("segunda sentinela = %q", got)
	}
	if got := SourceKeyWithBase("", "", counts); got != "" {
		t.Fatalf("base vazia deve devolver chave vazia, veio %q", got)
	}
}
