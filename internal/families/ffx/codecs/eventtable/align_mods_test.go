package eventtable_test

import (
	"os"
	"path/filepath"
	"testing"

	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/eventtable"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/testdata/ffx/tempdir"
)

// AlignModsLocalizations trunca só as cópias em mods/ dos demais idiomas que
// já existem e estão mais longas que o corte estrutural do save — sem criar
// binário novo (a cópia antiga longa ressuscitaria as órfãs na fusão da
// leitura, que usa o máximo entre os idiomas).
func TestAlignModsLocalizationsTruncatesOnlyExistingLongerCopies(t *testing.T) {
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Skipf("charsets: %v", err)
	}
	const kind = eventtable.KindBattleText
	const id = "bika00_03"
	rel, ok := eventtable.RelPath(kind, id)
	if !ok {
		t.Fatalf("relpath desconhecido para %s/%s", kind, id)
	}

	tmp := tempdir.TempDir(t)
	prevRoot, prevDisable := common.GameFilesRoot, common.DisableMods
	common.GameFilesRoot = tmp
	common.DisableMods = true
	t.Cleanup(func() {
		common.GameFilesRoot = prevRoot
		common.DisableMods = prevDisable
	})

	// Fonte pristine (só existência): o alinhamento só grava o que o jogo carrega.
	for _, loc := range []string{"us", "jp", "fr"} {
		p := filepath.Join(tmp, filepath.FromSlash(common.GetLocalizationRootForVersion(common.GameVersionFFX2, loc)), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte{0}, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mk := func(text string) *event.LocalizedFieldStringObject {
		obj := event.NewLocalizedFieldStringObject()
		j := event.NewEmptyFieldString(ffxencoding.GetCharsetForLanguage("jp"), common.GameVersionFFX2)
		j.SetRegularString(text)
		obj.SetLocalizedContent("jp", j)
		return obj
	}
	kept := []*event.LocalizedFieldStringObject{mk("まもる")}
	old := []*event.LocalizedFieldStringObject{mk("まもる"), mk("よぶんいち"), mk("よぶんに")}

	jpMods := filepath.Join(common.ModsDirFor(), filepath.FromSlash(common.GetLocalizationRootForVersion(common.GameVersionFFX2, "jp")), filepath.FromSlash(rel))
	buf, err := event.EncodeLocalizedStrings(old, "jp", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("codificar jp antigo: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(jpMods), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jpMods, buf, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := eventtable.AlignModsLocalizations(kind, common.GameVersionFFX2, id, kept); err != nil {
		t.Fatalf("alinhar: %v", err)
	}

	raw, err := os.ReadFile(jpMods)
	if err != nil {
		t.Fatalf("ler jp alinhado: %v", err)
	}
	fields, err := event.FromFieldStringData(raw, ffxencoding.GetCharsetForLanguage("jp"), common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("decodificar jp alinhado: %v", err)
	}
	if len(fields) != 1 || fields[0].GetRegularString() != "まもる" {
		t.Errorf("jp em mods = %d rows, esperado só a linha mantida", len(fields))
	}

	// Idioma sem cópia em mods continua sem binário (nunca criar).
	frMods := filepath.Join(common.ModsDirFor(), filepath.FromSlash(common.GetLocalizationRootForVersion(common.GameVersionFFX2, "fr")), filepath.FromSlash(rel))
	if _, err := os.Stat(frMods); !os.IsNotExist(err) {
		t.Errorf("cópia fr em mods não deveria existir (err=%v)", err)
	}

	// Idempotente: alinhar de novo não muda nada nem erra.
	if err := eventtable.AlignModsLocalizations(kind, common.GameVersionFFX2, id, kept); err != nil {
		t.Fatalf("alinhar de novo: %v", err)
	}
}
