package csv

import (
	"reflect"
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
)

// Round-trip bulk v4: 2 entradas voltam com a key completa na Metadata (o id
// do mapa é derivado do path) e textos/hashes preservados pelo gtk1.
func TestUnmarshalRoundTripBulk(t *testing.T) {
	c := dto.Collection{}
	one := dto.FileEntry{
		Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/az/azit0000/azit0000.bin", ID: "azit0000"},
		Rows: []dto.TextRow{
			{Index: 0, Text: map[string]string{"us": "Primeira frase do evento"},
				Hash: map[string]string{"us": "aaaa0000aaaa0000"}},
			{Index: 1, Name: "game",
				Text: map[string]string{"us": "Frase com, vírgula e \"aspas\""},
				Hash: map[string]string{"us": "bbbb1111bbbb1111"}},
		},
	}
	one.Metadata = one.Metadata.WithRowCount(len(one.Rows))
	two := dto.FileEntry{
		Metadata: dto.Metadata{Key: "ffx/menu/macrodic.dcp", ID: "chunk_07"},
		Rows: []dto.TextRow{
			{Index: 3, Name: "name_simplified",
				Text: map[string]string{"us": "你好世界"},
				Hash: map[string]string{"us": "cccc2222cccc2222"}},
		},
	}
	two.Metadata = two.Metadata.WithRowCount(len(two.Rows))
	c["azit0000"] = one
	c["chunk_07"] = two

	raw, err := NewCSVFormatter().Marshal(c)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), "ffx/event/obj_ps3/az/azit0000/azit0000.bin") {
		t.Fatal("coluna key (gtk1) deveria carregar a metadata.key no path")
	}
	// O hash do gtk1 é hex bare, 16 chars, entre os separadores "|".
	if !strings.Contains(string(raw), "|aaaa0000aaaa0000|") {
		t.Fatal("gtk1 deveria carregar o xxh64 da row")
	}
	// O mesmo no modo sem dedup.
	noDedupRaw, err := CSVFormatterNoDedup{}.Marshal(c)
	if err != nil {
		t.Fatalf("marshal no-dedup: %v", err)
	}
	if !strings.Contains(string(noDedupRaw), "|cccc2222cccc2222|") {
		t.Fatal("gtk1 (no-dedup) deveria carregar o xxh64 da row")
	}

	got, err := NewCSVFormatter().Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("entradas: %d, esperado 2", len(got))
	}
	byPath := make(map[string]dto.FileEntry, len(got))
	for _, entry := range got {
		byPath[entry.Metadata.Key] = entry
	}
	for _, want := range c {
		entry, ok := byPath[want.Metadata.Key]
		if !ok {
			t.Fatalf("entrada %s sumiu", want.Metadata.Key)
		}
		for i, row := range want.Rows {
			for lang, text := range row.Text {
				if got := entry.Rows[i].Text[lang]; got != text {
					t.Errorf("%s row %d %s: %q != %q", want.Metadata.Key, i, lang, got, text)
				}
				// O DTO volta com hex PURO, extraído do gtk1.
				if got := entry.Rows[i].Hash[lang]; got != row.Hash[lang] {
					t.Errorf("%s row %d %s: hash %q != %q", want.Metadata.Key, i, lang, got, row.Hash[lang])
				}
			}
		}
	}
}

// A ordem das linhas por idioma é alfabética e a linha do alvo (br) é a
// última. As colunas source/target viraram booleanos de declaração: uma linha
// source=true (o fonte) e uma target=true (o alvo) por arquivo. Gramática v3
// pedida explicitamente (a escrita padrão agora é v4).
func TestMarshalLanguageOrderAlphabeticalTargetLast(t *testing.T) {
	c := dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "part1/txtres/ev001/txtres", ID: "ev001"},
			Rows: []dto.TextRow{{
				Index: 0,
				Text: map[string]string{
					"us": "Hello", "sp": "Hola", "fr": "Bonjour", "ch": "你好",
				},
				Hash:   map[string]string{"us": "aaaa0000aaaa0000", "sp": "bbbb1111bbbb1111", "fr": "cccc2222cccc2222", "ch": "dddd3333dddd3333"},
				Source: "Hello",
				Target: "Ola",
			}},
		},
	}
	v3opts := formatters.DefaultOptions()
	v3opts.WriteVersion = formatters.Version3
	raw, err := NewCSVFormatter().MarshalOptions(c, v3opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 6 {
		t.Fatalf("linhas = %d, queria header + 5 idiomas (4 de jogo + alvo):\n%s", len(lines), raw)
	}
	if lines[0] != strings.Join(tabular.HeaderV3, ",") {
		t.Fatalf("header v3 = %q", lines[0])
	}
	var got []string
	for _, line := range lines[1:] {
		fields := strings.Split(line, ",")
		if len(fields) < tabular.ColCountV3 {
			t.Fatalf("linha malformada: %q", line)
		}
		got = append(got, fields[tabular.ColLang])
		switch fields[tabular.ColLang] {
		case "us":
			if fields[tabular.ColV2Source] != "true" || fields[tabular.ColV2Target] != "false" {
				t.Fatalf("us deveria declarar source=true: %q", line)
			}
		case "br":
			if fields[tabular.ColV2Target] != "true" || fields[tabular.ColV2Source] != "false" {
				t.Fatalf("br deveria declarar target=true: %q", line)
			}
			if fields[tabular.ColText] != "Ola" {
				t.Fatalf("alvo = %q, queria Ola", fields[tabular.ColText])
			}
		default:
			if fields[tabular.ColV2Source] == "true" || fields[tabular.ColV2Target] == "true" {
				t.Fatalf("referência %q não pode declarar source/target", line)
			}
		}
	}
	want := []string{"ch", "fr", "sp", "us", "br"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ordem dos idiomas = %v, queria %v\n%s", got, want, raw)
	}
}

// Linha sem key é rejeitada com instrução clara (formato antigo não tem
// compat: nada de adapter).
func TestUnmarshalRejeitaLinhaSemKey(t *testing.T) {
	raw := "key,id,name,index,lang,hash,text,source,target,divergent\n" +
		",azit0000,,0,us,aaaa0000aaaa0000,Texto sem key,,,false\n"
	if _, err := NewCSVFormatter().Unmarshal([]byte(raw)); err == nil ||
		!strings.Contains(err.Error(), "metadata.key") {
		t.Fatalf("esperava erro citando metadata.key, veio: %v", err)
	}
}

// Política estrita do import: hash sem o prefixo $ é artefato do formato
// antigo — erro claro mandando re-exportar (a mesma régua do .strings).
func TestUnmarshalRejeitaHashSemPrefixo(t *testing.T) {
	raw := "key,id,name,index,lang,hash,text,source,target,divergent\n" +
		"ffx/event/obj_ps3/az/azit0000/azit0000.bin,azit0000,,0,us,aaaa0000aaaa0000,Texto,,,false\n"
	if _, err := NewCSVFormatter().Unmarshal([]byte(raw)); err == nil ||
		!strings.Contains(err.Error(), "prefixo $") {
		t.Fatalf("esperava erro citando prefixo $, veio: %v", err)
	}
}

// Célula de hash vazia é tolerada: artefato feito à mão — o import recalcula
// o hash pelo texto.
func TestUnmarshalToleraHashVazio(t *testing.T) {
	raw := "key,id,name,index,lang,hash,text,source,target,divergent\n" +
		"ffx/event/obj_ps3/az/azit0000/azit0000.bin,azit0000,,0,us,,Texto feito à mão,Texto feito à mão,Texto feito à mão,false\n"
	got, err := NewCSVFormatter().Unmarshal([]byte(raw))
	if err != nil {
		t.Fatalf("hash vazio deveria ser tolerado: %v", err)
	}
	entry, ok := got["azit0000"]
	if !ok || len(entry.Rows) != 1 {
		t.Fatalf("row sumiu no import de artefato manual: %+v", got)
	}
	if got := entry.Rows[0].Text["us"]; got != "Texto feito à mão" {
		t.Errorf("texto %q != %q", got, "Texto feito à mão")
	}
	if got := entry.Rows[0].Hash["us"]; got != "" {
		t.Errorf("hash deveria voltar vazio para o serviço recalcular, veio %q", got)
	}
	if got := entry.Rows[0].Source; got != "Texto feito à mão" {
		t.Errorf("source %q != %q", got, "Texto feito à mão")
	}
	if got := entry.Rows[0].Target; got != "Texto feito à mão" {
		t.Errorf("target %q != %q", got, "Texto feito à mão")
	}
}

// TestArtifactLine: a row expõe a linha física do registro CSV.
func TestArtifactLine(t *testing.T) {
	raw := "key,id,name,index,lang,hash,text,source,target,divergent\n" +
		"ffx/events/ev001.bin,ev001,,0,us,,Hello,Hello,Ola,false\n"
	c, err := NewCSVFormatter().Unmarshal([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	row := c["ev001"].Rows[0]
	if got := row.ArtifactLine(); got != 2 {
		t.Fatalf("ArtifactLine() = %d, queria 2", got)
	}
}
