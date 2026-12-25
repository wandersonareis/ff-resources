package common

import (
	"testing"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// withPlatform fixa a plataforma ativa do teste e restaura ao final.
func withPlatform(t *testing.T, p Platform) {
	t.Helper()
	prev := CurrentPlatform()
	SetCurrentPlatform(p)
	t.Cleanup(func() { SetCurrentPlatform(prev) })
}

func TestTextRowKeyOfScope(t *testing.T) {
	withPlatform(t, PlatformPS3)
	entry := dto.FileEntry{Metadata: dto.Metadata{
		Key: "ffx/event/obj_ps3/ze/zev001/zev001.bin",
		ID:  "zev001",
	}}
	row := dto.TextRow{Index: 7, Source: "Hello", Target: "Olá"}

	key, err := TextRowKeyOf(GameVersionFFX, entry, row, "US")
	if err != nil {
		t.Fatalf("TextRowKeyOf: %v", err)
	}
	if key.Title != "ffx" || key.Version != "ffx" || key.Platform != "ps3" ||
		key.Part != "" || key.Variant != "" || key.Locale != "us" ||
		key.Path != entry.Metadata.Key || key.Order != 7 ||
		key.XXH64 != textkey.ContentHash("Hello") || key.Raw != "" {
		t.Fatalf("chave fora do esperado: %q", key.String())
	}
	if !key.HasPair() || *key.Src != "us" || *key.Dst != "br" {
		t.Fatalf("par source/target ausente: %q", key.String())
	}

	// Lado alvo: a MESMA chave com só o locale trocado (hash do source).
	target, err := TextRowKeyOf(GameVersionFFX, entry, row, "br")
	if err != nil {
		t.Fatalf("TextRowKeyOf(target): %v", err)
	}
	if target.Locale != "br" || target.XXH64 != key.XXH64 {
		t.Fatalf("target mudou o hash: source=%q target=%q", key.String(), target.String())
	}
	src := key
	src.Locale = "br"
	if src.String() != target.String() {
		t.Fatalf("target difere do source além do locale:\n  %s\n  %s", src.String(), target.String())
	}

	// Idioma de referência não carrega o par e tem hash do próprio texto.
	row.Text = map[string]string{"jp": "こんにちは"}
	ref, err := TextRowKeyOf(GameVersionFFX, entry, row, "jp")
	if err != nil {
		t.Fatalf("TextRowKeyOf(ref): %v", err)
	}
	if ref.HasPair() || ref.XXH64 != textkey.ContentHash("こんにちは") {
		t.Fatalf("referência com par ou hash errado: %q", ref.String())
	}
}

func TestTextRowKeyOfRawAndVariant(t *testing.T) {
	withPlatform(t, PlatformSteam)
	entry := dto.FileEntry{Metadata: dto.Metadata{Key: "part1_u/unit/x.bin", ID: "x"}}
	row := dto.TextRow{Index: 0, Name: "name", Text: map[string]string{"us": "Line"}}

	key, err := TextRowKeyOf(GameVersionFFX2, entry, row, "us")
	if err != nil {
		t.Fatalf("TextRowKeyOf: %v", err)
	}
	if key.Title != "ffx2" || key.Version != "ffx2" || key.Path != "part1/unit/x.bin" ||
		key.Variant != "u" || key.Raw != "name" {
		t.Fatalf("path/variant/raw: %q", key.String())
	}
}

func TestTextKeyTitleCoversExpansions(t *testing.T) {
	cases := map[GameVersion]string{
		GameVersionFFX:         "ffx",
		GameVersionEternalCalm: "ffx",
		GameVersionFFX2:        "ffx2",
		GameVersionLastMiss:    "ffx2",
	}
	for version, want := range cases {
		if got := TextKeyTitle(version); got != want {
			t.Errorf("TextKeyTitle(%s) = %q, queria %q", version, got, want)
		}
	}
}

// Chunks diferentes do macro compartilham Metadata.Key; o gtk1 precisa do
// chunk no path para rows com mesmo Index/Name de chunks distintos não
// colidirem como divergência espúria.
func TestTextRowKeyOfMacroDistinguishesChunks(t *testing.T) {
	withPlatform(t, PlatformSteam)
	row := dto.TextRow{Index: 0, Name: "name", Text: map[string]string{"us": "Same"}}
	chunk := func(n int) dto.FileEntry {
		return dto.FileEntry{Metadata: dto.Metadata{
			Key: "ffx/menu/macrodic.dcp",
			ID:  dto.MacroChunkID(n),
		}}
	}

	a, err := TextRowKeyOf(GameVersionFFX, chunk(0), row, "us")
	if err != nil {
		t.Fatalf("chunk_00: %v", err)
	}
	b, err := TextRowKeyOf(GameVersionFFX, chunk(1), row, "us")
	if err != nil {
		t.Fatalf("chunk_01: %v", err)
	}
	if a.Path != "ffx/menu/macrodic.dcp#chunk_00" || b.Path != "ffx/menu/macrodic.dcp#chunk_01" {
		t.Fatalf("path sem chunk: %q / %q", a.Path, b.Path)
	}
	if a.String() == b.String() {
		t.Fatalf("chunks diferentes colidiram na mesma chave: %q", a.String())
	}
}
