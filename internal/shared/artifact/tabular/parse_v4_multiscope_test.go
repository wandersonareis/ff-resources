package tabular

import (
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/textkey"
)

func v4RowKey(t *testing.T, part, platform, locale string, order uint64, source string) string {
	t.Helper()
	src, dst := "us", "br"
	k := textkey.Key{
		Title:    "ff13",
		Version:  "hd",
		Platform: platform,
		Part:     part,
		Locale:   textkey.CanonicalLocale(locale),
		Path:     "txtres/unit/txtres",
		Order:    order,
		XXH64:    textkey.ContentHash(source),
		Raw:      "id1",
		Src:      &src,
		Dst:      &dst,
	}
	if err := k.Validate(); err != nil {
		t.Fatalf("chave do fixture inválida: %v", err)
	}
	return k.String()
}

// Mesmo path de unidade em parts diferentes: o parser v4 separa por
// (part, variante, path) e não funde as entradas.
func TestParseV4SeparatesPartsSamePath(t *testing.T) {
	rows := []Row{
		{Line: 2, Fields: []string{v4RowKey(t, "part1", "common", "us", 0, "Hello"), "Hello", "false"}},
		{Line: 3, Fields: []string{v4RowKey(t, "part1", "common", "br", 0, "Hello"), "Ola1", "false"}},
		{Line: 4, Fields: []string{v4RowKey(t, "part2", "common", "us", 0, "Hello"), "Hello", "false"}},
		{Line: 5, Fields: []string{v4RowKey(t, "part2", "common", "br", 0, "Hello"), "Ola2", "false"}},
	}
	c, _, err := ParseV4Info(rows, formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(c) != 2 {
		t.Fatalf("entradas = %d, queria 2: %+v", len(c), c.SortedKeys())
	}
	targets := map[string]string{}
	for _, e := range c {
		if len(e.Rows) != 1 {
			t.Fatalf("rows = %d, queria 1 por part: %+v", len(e.Rows), e.Rows)
		}
		k, err := textkey.Parse(e.Rows[0].Key)
		if err != nil {
			t.Fatalf("row key: %v", err)
		}
		targets[k.Part] = e.Rows[0].Target
	}
	if targets["part1"] != "Ola1" || targets["part2"] != "Ola2" {
		t.Fatalf("targets por part = %v", targets)
	}
}
