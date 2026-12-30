package po

import "testing"

// O mesmo Metadata.ID (path da unidade) em metadata.key de parts diferentes
// não pode fundir as entradas do PO.
func TestUnmarshalSameIDDifferentKeyStaySeparate(t *testing.T) {
	raw := []byte("msgid \"\"\n" +
		"msgstr \"\"\n" +
		"\"X-Format-Version: 3\\n\"\n" +
		"\"X-Source-Language: us\\n\"\n" +
		"\"X-Target-Language: br\\n\"\n" +
		"\n" +
		"#: part1_u/txtres/unit/txtres:0\n" +
		"msgctxt \"txtres/unit/txtres|0\"\n" +
		"msgid \"Hello1\"\n" +
		"msgstr \"Ola1\"\n" +
		"\n" +
		"#: part2_u/txtres/unit/txtres:0\n" +
		"msgctxt \"txtres/unit/txtres|0\"\n" +
		"msgid \"Hello2\"\n" +
		"msgstr \"Ola2\"\n")
	c, err := unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(c) != 2 {
		t.Fatalf("entradas = %d, queria 2: %+v", len(c), c.SortedKeys())
	}
	targets := map[string]string{}
	for _, e := range c {
		if len(e.Rows) != 1 {
			t.Fatalf("rows = %d, queria 1 por part: %+v", len(e.Rows), e.Rows)
		}
		targets[e.Metadata.Key] = e.Rows[0].Target
	}
	if targets["part1_u/txtres/unit/txtres"] != "Ola1" ||
		targets["part2_u/txtres/unit/txtres"] != "Ola2" {
		t.Fatalf("targets por key = %v", targets)
	}
}
