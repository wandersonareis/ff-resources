package strings_test

import (
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	ffxmetadata "ffresources/internal/families/ffx/profile/metadata"
	formatters "ffresources/internal/shared/artifact"
	fmtstrings "ffresources/internal/shared/artifact/strings"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

func v4Key(t *testing.T, locale string, order uint64, xxh64, raw string, pair bool) string {
	t.Helper()
	k := textkey.Key{
		Title:    "FFX",
		Version:  "ffx",
		Platform: "steam",
		Locale:   textkey.CanonicalLocale(locale),
		Path:     "ffx/event/obj_ps3/ev001/ev001.bin",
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

// O .strings v4 mantém a gramática v3 com version=4 e k=<gtk1> POR LINHA de
// idioma: o locale do k= é o lang da linha, o target difere do source só no
// locale (mesmo hash) e a referência não tem par e usa o hash do próprio
// texto. A leitura devolve a chave source na row e a referência sem par.
func TestV4WritesGTK1AndRoundTrips(t *testing.T) {
	sourceHash := hash.Sum64Hex("Hello")
	jpHash := hash.Sum64Hex("こんにちは")
	spHash := hash.Sum64Hex("Hola")
	us := v4Key(t, "us", 0, sourceHash, "", true)
	jp := v4Key(t, "jp", 1, jpHash, "name", false)
	c := dto.Collection{
		"ev001": {
			Metadata: ffxmetadata.NewEventMetadata("ev001", common.GameVersionFFX).WithRowCount(2),
			Rows: []dto.TextRow{
				{
					Index:  0,
					Key:    us,
					Hash:   map[string]string{"us": sourceHash, "jp": jpHash, "sp": spHash},
					Text:   map[string]string{"us": "Hello", "jp": "こんにちは", "sp": "Hola"},
					Source: "Hello",
					Target: "Olá",
				},
				{Index: 1, Key: jp, Hash: map[string]string{"jp": jpHash}, Text: map[string]string{"jp": "こんにちは"}},
			},
		},
	}
	raw, err := fmtstrings.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	out := string(raw)
	if !strings.Contains(out, "version=4 source=us target=br") {
		t.Fatalf("header v4 ausente:\n%s", out)
	}

	// Cada k= tem o locale igual ao lang da linha.
	byLang := map[string]textkey.Key{}
	for line := range strings.SplitSeq(out, "\n") {
		if !strings.HasPrefix(line, "ev001:") || !strings.Contains(line, "k=") {
			continue
		}
		before, _, ok := strings.Cut(line, "║")
		if !ok {
			t.Fatalf("linha sem separador: %q", line)
		}
		fields := strings.Split(before, ":")
		lang := fields[len(fields)-1]
		var rawKey string
		for _, f := range fields {
			if rest, ok := strings.CutPrefix(f, "k="); ok {
				rawKey = rest
			}
		}
		k, err := textkey.Parse(rawKey)
		if err != nil {
			t.Fatalf("k= da linha %q não é gtk1: %v", line, err)
		}
		if k.Locale != lang {
			t.Fatalf("linha %s com k= locale %q (deveria ser o lang da linha)", lang, k.Locale)
		}
		byLang[lang] = k
	}
	if len(byLang) != 4 { // jp, sp, us e br
		t.Fatalf("idiomas com k=: %v", byLang)
	}
	usKey, brKey := byLang["us"], byLang["br"]
	if usKey.XXH64 != brKey.XXH64 {
		t.Fatalf("target deveria herdar o hash do source: %q != %q", usKey.XXH64, brKey.XXH64)
	}
	if !usKey.HasPair() || !brKey.HasPair() || *usKey.Src != *brKey.Src || *usKey.Dst != *brKey.Dst {
		t.Fatalf("par do target deveria ser o do source: %+v vs %+v", usKey, brKey)
	}
	if jpKey := byLang["jp"]; jpKey.HasPair() || jpKey.XXH64 != jpHash {
		t.Fatalf("referência deveria ser sem par e com hash próprio: %+v", jpKey)
	}

	back, err := fmtstrings.Unmarshal(raw)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	rows := back["ev001"].Rows
	if len(rows) != 1 {
		t.Fatalf("rows = %d, queria só a row com source", len(rows))
	}
	if rows[0].Key != us || rows[0].Source != "Hello" || rows[0].Target != "Olá" {
		t.Fatalf("row 0: %+v", rows[0])
	}
	if rows[0].Text["jp"] != "こんにちは" || rows[0].Text["sp"] != "Hola" {
		t.Fatalf("row 0 referências: %+v", rows[0].Text)
	}

	// Round-trip: re-marshalar o DTO lido reproduz o arquivo.
	again, err := fmtstrings.Marshal(back)
	if err != nil {
		t.Fatalf("re-Marshal: %v", err)
	}
	if string(again) != out {
		t.Fatalf("round-trip divergiu:\n--- antes ---\n%s\n--- depois ---\n%s", out, again)
	}
}

// No modo chave (FF13), o name da linha continua o nome intrínseco (ID do
// ZTR): a leitura v4 não o troca pelo gtk1, então o round-trip é estável.
func TestV4IdentityKeyKeepsNameStable(t *testing.T) {
	sourceHash := hash.Sum64Hex("Hello")
	us := v4Key(t, "us", 0, sourceHash, "", true)
	c := dto.Collection{
		"ev001": {
			Metadata: ffxmetadata.NewEventMetadata("ev001", common.GameVersionFFX).WithRowCount(1),
			Rows: []dto.TextRow{{
				Index: 0, Name: "ztr-id", Key: us,
				Hash: map[string]string{"us": sourceHash}, Text: map[string]string{"us": "Hello"},
				Source: "Hello", Target: "Olá",
			}},
		},
	}
	opts := formatters.DefaultOptions()
	opts.Identity = dto.IdentityKey
	raw, err := fmtstrings.MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("MarshalOptions: %v", err)
	}
	if !strings.Contains(string(raw), ":ztr-id:k="+us+":") {
		t.Fatalf("name deveria continuar ztr-id:\n%s", raw)
	}
	back, err := (fmtstrings.StringsFormatter{}).UnmarshalOptions(raw, opts)
	if err != nil {
		t.Fatalf("UnmarshalOptions: %v", err)
	}
	if got := back["ev001"].Rows[0].Name; got != "ztr-id" {
		t.Fatalf("name relido = %q, queria ztr-id", got)
	}
	again, err := fmtstrings.MarshalOptions(back, opts)
	if err != nil {
		t.Fatalf("re-Marshal: %v", err)
	}
	if string(again) != string(raw) {
		t.Fatalf("round-trip não estável:\n%s\n---\n%s", raw, again)
	}
}

// v4 malformada: header version=4 sem k= na linha, ou k= que não é gtk1.
func TestV4RejectsMalformedLines(t *testing.T) {
	for _, line := range []string{
		"ev001:0:us║$" + hash.Sum64Hex("Hi") + " = Hi",
		"ev001:k=0a75a91375b27d44#1:0:us║$" + hash.Sum64Hex("Hi") + " = Hi",
	} {
		raw := "/*key=ffx/events/ev001/ev001.bin row_count=1 version=4 source=us target=br*/\n" + line + "\n"
		if _, err := fmtstrings.Unmarshal([]byte(raw)); err == nil {
			t.Fatalf("esperava erro de v4 para %q", line)
		}
	}
}

// WriteVersion=3 mantém a gramática v3 (k= só no modo posicional).
func TestV4WriteVersion3KeepsLegacy(t *testing.T) {
	legacy := "0a75a91375b27d44#1|azit0000"
	c := dto.Collection{
		"azit0000": {
			Metadata: ffxmetadata.NewEventMetadata("azit0000", common.GameVersionFFX).WithRowCount(1),
			Rows: []dto.TextRow{{
				Index: 0,
				Key:   legacy,
				Hash:  map[string]string{"us": "Hello"},
				Text:  map[string]string{"us": "Hello"},
			}},
		},
	}
	opts := formatters.DefaultOptions()
	opts.WriteVersion = formatters.Version3
	raw, err := fmtstrings.MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("MarshalOptions v3: %v", err)
	}
	out := string(raw)
	if !strings.Contains(out, "version=3 source=us target=br") || !strings.Contains(out, ":k="+legacy+":") {
		t.Fatalf("v3 inesperada:\n%s", out)
	}
}
