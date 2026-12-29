package xlsx

import (
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/artifact/tabular"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"

	"github.com/xuri/excelize/v2"
)

func v4Key(t *testing.T, locale string, order uint64, xxh64, raw string, pair bool) string {
	t.Helper()
	k := textkey.Key{
		Title:    "FF13",
		Version:  "hd",
		Platform: "win32",
		Part:     "part1",
		Locale:   textkey.CanonicalLocale(locale),
		Path:     "part1/txtres/ev001/txtres",
		Order:    order,
		XXH64:    xxh64,
		Raw:      raw,
	}
	if pair {
		src, dst := "us", "br"
		k.Src, k.Dst = &src, &dst
	}
	if err := k.Validate(); err != nil {
		t.Fatalf("chave do fixture inválida: %v", err)
	}
	return k.String()
}

func v4Collection(t *testing.T) (dto.Collection, string, string) {
	t.Helper()
	sourceHash := hash.Sum64Hex("Hello")
	jpHash := hash.Sum64Hex("こんにちは")
	us := v4Key(t, "us", 0, sourceHash, "", true)
	jp := v4Key(t, "jp", 1, jpHash, "name", false)
	return dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "part1/txtres/ev001/txtres", ID: "ev001"},
			Rows: []dto.TextRow{
				{
					Index:  0,
					Key:    us,
					Hash:   map[string]string{"us": sourceHash, "br": sourceHash, "jp": jpHash},
					Text:   map[string]string{"us": "Hello", "jp": "こんにちは"},
					Source: "Hello",
					Target: "Olá",
				},
				{Index: 1, Key: jp, Hash: map[string]string{"jp": jpHash}, Text: map[string]string{"jp": "こんにちは"}},
			},
		},
	}, us, jp
}

// A v4 grava o header mínimo na planilha, com text (B) quebrando linha e
// solto para edição, divergent (C) solto e a metadata (A, key) travada com
// validação só na coluna A.
func TestV4WorkbookShapeAndRoundTrip(t *testing.T) {
	c, us, _ := v4Collection(t)
	raw, err := NewXLSXFormatter().Marshal(c)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	f, err := excelize.OpenReader(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer f.Close()
	rows, err := f.GetRows("Sheet1")
	if err != nil {
		t.Fatalf("GetRows: %v", err)
	}
	if len(rows[0]) != tabular.ColCountV4 {
		t.Fatalf("header v4 = %v", rows[0])
	}
	for i, want := range tabular.HeaderV4 {
		if rows[0][i] != want {
			t.Fatalf("header[%d] = %q, queria %q", i, rows[0][i], want)
		}
	}

	style := func(cell string) *excelize.Style {
		t.Helper()
		id, err := f.GetCellStyle("Sheet1", cell)
		if err != nil {
			t.Fatalf("GetCellStyle(%s): %v", cell, err)
		}
		s, err := f.GetStyle(id)
		if err != nil {
			t.Fatalf("GetStyle(%s): %v", cell, err)
		}
		return s
	}
	if s := style("B2"); s.Alignment == nil || !s.Alignment.WrapText {
		t.Error("B2 (text) deveria ter WrapText")
	}
	if s := style("B2"); s.Protection != nil && s.Protection.Locked {
		t.Error("B2 (text) deveria estar destravada")
	}
	if s := style("C2"); s.Protection == nil || s.Protection.Locked {
		t.Error("C2 (divergent) deveria estar destravada")
	}
	if s := style("A2"); s.Protection != nil && !s.Protection.Locked {
		t.Error("A2 (key gtk1) deveria estar travada")
	}
	dvs, err := f.GetDataValidations("Sheet1")
	if err != nil {
		t.Fatalf("GetDataValidations: %v", err)
	}
	if len(dvs) != 1 || dvs[0].Sqref != "A:A" {
		t.Fatalf("validação v4 deveria ser A:A: %+v", dvs)
	}

	back, err := NewXLSXFormatter().Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	var entry dto.FileEntry
	for _, e := range back {
		if e.Metadata.Key == "part1/txtres/ev001/txtres" {
			entry = e
		}
	}
	if len(entry.Rows) != 1 {
		t.Fatalf("rows = %d, queria só a row com source", len(entry.Rows))
	}
	first := entry.Rows[0]
	if first.Key != us || first.Source != "Hello" || first.Target != "Olá" {
		t.Fatalf("row 0: %+v", first)
	}
	if first.Text["jp"] != "こんにちは" || first.Hash["br"] != hash.Sum64Hex("Hello") {
		t.Fatalf("row 0 textos/hashes: %+v", first)
	}
}

// Planilha v4 com chave inválida é ERRO (nunca reinterpretada como legado).
func TestV4RejectsMalformedKey(t *testing.T) {
	raw := manualWorkbookWithHeader(t, tabular.HeaderV4, []string{
		"0a75a91375b27d44#1|ev001", "Hello", "false",
	})
	if _, err := NewXLSXFormatter().Unmarshal(raw); err == nil ||
		!strings.Contains(err.Error(), "gtk1") {
		t.Fatalf("esperava erro de gtk1, veio: %v", err)
	}
}

// WriteVersion=2/3 continuam gravando as gramáticas antigas.
func TestV4WriteVersionLegacy(t *testing.T) {
	c, _, _ := v4Collection(t)
	for version, header := range map[int][]string{
		formatters.Version2: tabular.HeaderV2,
		formatters.Version3: tabular.HeaderV3,
	} {
		opts := formatters.DefaultOptions()
		opts.WriteVersion = version
		raw, err := NewXLSXFormatter().MarshalOptions(c, opts)
		if err != nil {
			t.Fatalf("marshal v%d: %v", version, err)
		}
		f, err := excelize.OpenReader(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatalf("open v%d: %v", version, err)
		}
		rows, err := f.GetRows("Sheet1")
		f.Close()
		if err != nil {
			t.Fatalf("rows v%d: %v", version, err)
		}
		for i, want := range header {
			if rows[0][i] != want {
				t.Fatalf("v%d header[%d] = %q, queria %q", version, i, rows[0][i], want)
			}
		}
	}
}
