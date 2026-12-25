package formatters

import (
	"testing"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

func contentRow(key, locale, text string) dto.TextRow {
	k := textkey.Key{
		Title: "ff13", Version: "hd", Platform: "steam", Part: "part1",
		Locale: locale, Path: "txtres/resident/book/txtres", Variant: "u",
		Order: 0, Raw: key, XXH64: hash.Sum64Hex(text),
	}
	return dto.TextRow{
		Index: 0, Key: k.String(), Name: key,
		Source: text, Text: map[string]string{locale: text},
		Hash: map[string]string{locale: hash.Sum64Hex(text)},
	}
}

func TestDedupeContentCollectionInternsRepeatedText(t *testing.T) {
	c := dto.Collection{
		"a": {Metadata: dto.Metadata{Key: "part1/a", ID: "a"}, Rows: []dto.TextRow{
			contentRow("id1", "us", "Repetido"),
		}},
		"b": {Metadata: dto.Metadata{Key: "part1/b", ID: "b"}, Rows: []dto.TextRow{
			contentRow("id2", "us", "Repetido"),
		}},
	}
	steps := 0
	st, warnings := DedupeContentCollection(c, "us", "br", func() { steps++ })
	if len(warnings) != 0 {
		t.Fatalf("warnings: %v", warnings)
	}
	if st.Literals != 1 || st.Refs != 1 || st.UniqueContents != 1 {
		t.Fatalf("stats = %+v, quer literals=1 refs=1 unique=1", st)
	}
	if steps != 2 {
		t.Fatalf("steps = %d, quer 2", steps)
	}
}
