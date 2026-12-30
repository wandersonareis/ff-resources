package strings

import (
	"testing"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

func multiBlockKey(t *testing.T, part, platform, variant, raw string, order uint64, locale, source string) string {
	t.Helper()
	src, dst := "us", "br"
	k := textkey.Key{
		Title:    "ff13",
		Version:  "hd",
		Platform: platform,
		Part:     part,
		Locale:   textkey.CanonicalLocale(locale),
		Path:     "txtres/unit/txtres",
		Variant:  variant,
		Order:    order,
		XXH64:    textkey.ContentHash(source),
		Raw:      raw,
		Src:      &src,
		Dst:      &dst,
	}
	if err := k.Validate(); err != nil {
		t.Fatalf("chave do fixture inválida: %v", err)
	}
	return k.String()
}

func multiBlockEntry(t *testing.T, metaKey, part, platform, variant, raw, source, target string) dto.FileEntry {
	t.Helper()
	usKey := multiBlockKey(t, part, platform, variant, raw, 0, "us", source)
	return dto.FileEntry{
		Metadata: dto.Metadata{Key: metaKey, ID: "txtres/unit/txtres"},
		Rows: []dto.TextRow{{
			Index:  0,
			Name:   raw,
			Key:    usKey,
			Source: source,
			Target: target,
			Hash:   map[string]string{"us": hash.Sum64Hex(source)},
			Text:   map[string]string{"us": source},
		}},
	}
}

// Blocos com o MESMO id de linha (path da unidade) mas metadata.key de parts
// diferentes (artefato multi-escopo) não podem fundir entradas: cada
// metadata.key vira uma entrada própria com as suas rows.
func TestMultiBlockSameLineIDDifferentKeysStaySeparate(t *testing.T) {
	c := dto.Collection{
		"p1": multiBlockEntry(t, "part1_u/txtres/unit/txtres", "part1", "common", "u", "id1", "Hello", "Ola1"),
		"p2": multiBlockEntry(t, "part2_u/txtres/unit/txtres", "part2", "ps3", "u", "id1", "Hello", "Ola2"),
	}
	raw, err := Marshal(c)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	back, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(back) != 2 {
		t.Fatalf("entradas = %d, queria 2 (parts separadas): %+v", len(back), back.SortedKeys())
	}
	byKey := map[string]dto.FileEntry{}
	for _, e := range back {
		byKey[e.Metadata.Key] = e
	}
	p1, ok := byKey["part1_u/txtres/unit/txtres"]
	if !ok || len(p1.Rows) != 1 || p1.Rows[0].Target != "Ola1" {
		t.Fatalf("part1 = %+v (ok=%v)", p1, ok)
	}
	p2, ok := byKey["part2_u/txtres/unit/txtres"]
	if !ok || len(p2.Rows) != 1 || p2.Rows[0].Target != "Ola2" {
		t.Fatalf("part2 = %+v (ok=%v)", p2, ok)
	}
}

// Blocos do MESMO metadata.key (ex.: common + specific de plataforma no
// artefato multi) são a mesma entrada: as rows somam.
func TestMultiBlockSameKeyMerges(t *testing.T) {
	c := dto.Collection{
		"p1common": multiBlockEntry(t, "part1_u/txtres/unit/txtres", "part1", "common", "u", "idCommon", "Hello", "OlaC"),
		"p1steam":  multiBlockEntry(t, "part1_u/txtres/unit/txtres", "part1", "steam", "u", "idSteam", "Hello", "OlaS"),
	}
	raw, err := Marshal(c)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	back, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(back) != 1 {
		t.Fatalf("entradas = %d, queria 1 (mesmo metadata.key): %+v", len(back), back.SortedKeys())
	}
	var entry dto.FileEntry
	for _, e := range back {
		entry = e
	}
	if len(entry.Rows) != 2 {
		t.Fatalf("rows = %d, queria 2: %+v", len(entry.Rows), entry.Rows)
	}
}

// A mesma raw em plataformas diferentes (linhas específicas divergentes) são
// rows distintas no mesmo metadata.key - a identidade v4 inclui a plataforma.
func TestMultiBlockSameRawDifferentPlatformsStayDistinct(t *testing.T) {
	c := dto.Collection{
		"p1steam": multiBlockEntry(t, "part1_u/txtres/unit/txtres", "part1", "steam", "u", "id1", "Hello", "Steam"),
		"p1ps3":   multiBlockEntry(t, "part1_u/txtres/unit/txtres", "part1", "ps3", "u", "id1", "Hello", "Ps3"),
	}
	raw, err := Marshal(c)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	back, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(back) != 1 {
		t.Fatalf("entradas = %d, queria 1 (mesmo metadata.key): %+v", len(back), back.SortedKeys())
	}
	var entry dto.FileEntry
	for _, e := range back {
		entry = e
	}
	if len(entry.Rows) != 2 {
		t.Fatalf("rows = %d, queria 2 (uma por plataforma): %+v", len(entry.Rows), entry.Rows)
	}
	targets := map[string]string{}
	for _, r := range entry.Rows {
		k, err := textkey.Parse(r.Key)
		if err != nil {
			t.Fatalf("chave da row não é gtk1: %q (%v)", r.Key, err)
		}
		targets[k.Platform] = r.Target
	}
	if targets["steam"] != "Steam" || targets["ps3"] != "Ps3" {
		t.Fatalf("targets por plataforma = %v", targets)
	}
}
