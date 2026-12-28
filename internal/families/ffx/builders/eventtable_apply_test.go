package builders

import (
	"testing"

	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/eventtable"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

// O motor de apply (4 fases) resolve a ref "$hash" do view dedupado contra
// a def do lote E propaga a edição por índice de texto para todas as
// cópias do ESCOPO — o que impede o literal "$abc…" de chegar ao binário
// e alinha os gêmeos entre arquivos.
func TestApplyTextDTOResolvesRefsAndPropagates(t *testing.T) {
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Skipf("charsets: %v", err)
	}
	charset := ffxencoding.GetCharsetForLanguage(common.DefaultLocalization)

	const orig = "Texto de batalha repetido entre arquivos"
	const defText = "Tradução da def"
	bare := hash.Sum64Hex(orig)

	str := func(us string) *event.LocalizedFieldStringObject {
		fs := event.NewEmptyFieldString(testEnv(common.GameVersionFFX2), charset, common.GameVersionFFX2)
		fs.SetRegularString(us)
		return event.NewLocalizedFieldStringObjectWithContent(common.DefaultLocalization, fs)
	}
	files := map[string]*eventtable.File{
		"bika00_00": {Kind: eventtable.KindBattleText, ID: "bika00_00", Version: common.GameVersionFFX2,
			Strings: []*event.LocalizedFieldStringObject{str(orig), str(orig)}},
		// A cópia em OUTRO arquivo (o def do lote alcança gêmeos fora do
		// lote pelo índice pré-estado).
		"bika00_01": {Kind: eventtable.KindBattleText, ID: "bika00_01", Version: common.GameVersionFFX2,
			Strings: []*event.LocalizedFieldStringObject{str(orig)}},
	}
	scope := TableApplyScope{
		Ids:        []string{"bika00_00", "bika00_01"},
		StringsFor: func(id string) []*event.LocalizedFieldStringObject { return files[id].Strings },
		Save:       func(id string) error { return nil },
	}

	// Payload do display: def literal editada + cópia do MESMO arquivo em
	// ref do MESMO ponteiro.
	defRow := dto.TextRow{
		Index: 0,
		Hash:  map[string]string{common.DefaultLocalization: bare},
		Text:  map[string]string{common.DefaultLocalization: defText},
	}
	refRow := dto.TextRow{
		Index: 1,
		Hash:  map[string]string{common.DefaultLocalization: bare},
		Text:  map[string]string{common.DefaultLocalization: hash.Prefix(bare)},
	}
	if _, isRef := refBare(refRow, hash.Prefix(bare)); !isRef {
		t.Fatalf("setup: cópia não casa como ref")
	}

	c := dto.Collection{"bika00_00": {Rows: []dto.TextRow{defRow, refRow}}}
	if err := applyTextDTO(eventtable.KindBattleText, c, nil, scope); err != nil {
		t.Fatalf("apply: %v", err)
	}
	for _, id := range []string{"bika00_00", "bika00_01"} {
		for i := range files[id].Strings {
			got := files[id].Strings[i].GetLocalizedContent(common.DefaultLocalization).GetRegularString()
			if got != defText {
				t.Fatalf("%s[%d]: %q, esperava a def propagada %q", id, i, got, defText)
			}
		}
	}
}

// A divergence in the same apply batch is a self-target and must be excluded
// from the def's frozen pre-state group, regardless of sorted entry order.
func TestApplyTextDTODivergentCopyStaysIndependent(t *testing.T) {
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Skipf("charsets: %v", err)
	}
	charset := ffxencoding.GetCharsetForLanguage(common.DefaultLocalization)
	const original = "Same original across def and copies"
	const defText = "Translation A from the definition"
	const divergentText = "Translation B for this copy"

	str := func(us string) *event.LocalizedFieldStringObject {
		fs := event.NewEmptyFieldString(testEnv(common.GameVersionFFX2), charset, common.GameVersionFFX2)
		fs.SetRegularString(us)
		return event.NewLocalizedFieldStringObjectWithContent(common.DefaultLocalization, fs)
	}
	files := map[string]*eventtable.File{
		// Deliberately sort the divergent entry BEFORE the def: correctness
		// must come from the pre-state exclusion, not write order.
		"aaa_divergent":  {Kind: eventtable.KindBattleText, ID: "aaa_divergent", Version: common.GameVersionFFX2, Strings: []*event.LocalizedFieldStringObject{str(original)}},
		"zzz_definition": {Kind: eventtable.KindBattleText, ID: "zzz_definition", Version: common.GameVersionFFX2, Strings: []*event.LocalizedFieldStringObject{str(original)}},
		"zzz_reference":  {Kind: eventtable.KindBattleText, ID: "zzz_reference", Version: common.GameVersionFFX2, Strings: []*event.LocalizedFieldStringObject{str(original)}},
		"zzz_twin":       {Kind: eventtable.KindBattleText, ID: "zzz_twin", Version: common.GameVersionFFX2, Strings: []*event.LocalizedFieldStringObject{str(original)}},
	}
	scope := TableApplyScope{
		Ids:        []string{"aaa_divergent", "zzz_definition", "zzz_reference", "zzz_twin"},
		StringsFor: func(id string) []*event.LocalizedFieldStringObject { return files[id].Strings },
		Save:       func(string) error { return nil },
	}
	bare := hash.Sum64Hex(original)
	c := dto.Collection{
		"aaa_divergent": {Rows: []dto.TextRow{{
			Index: 0, Hash: map[string]string{"us": bare},
			Text: map[string]string{"us": divergentText}, Divergent: true,
		}}},
		"zzz_definition": {Rows: []dto.TextRow{{
			Index: 0, Hash: map[string]string{"us": bare}, Text: map[string]string{"us": defText},
		}}},
		"zzz_reference": {Rows: []dto.TextRow{{
			Index: 0, Hash: map[string]string{"us": bare}, Text: map[string]string{"us": hash.Prefix(bare)},
		}}},
	}
	if err := applyTextDTO(eventtable.KindBattleText, c, nil, scope); err != nil {
		t.Fatalf("apply: %v", err)
	}
	for id, want := range map[string]string{
		"aaa_divergent":  divergentText,
		"zzz_definition": defText,
		"zzz_reference":  defText,
		"zzz_twin":       defText,
	} {
		got := files[id].Strings[0].GetLocalizedContent(common.DefaultLocalization).GetRegularString()
		if got != want {
			t.Errorf("%s[0] = %q, esperado %q", id, got, want)
		}
	}
}

// Orphan ref: ref cuja def não está no lote nem no escopo não escreve
// literal e mantém a célula como está (identidade — o save não corrompe).
func TestApplyTextDTOOrphanRefKeepsCurrent(t *testing.T) {
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Skipf("charsets: %v", err)
	}
	charset := ffxencoding.GetCharsetForLanguage(common.DefaultLocalization)
	const orig = "Texto repetido cujo def está em outro arquivo"
	bare := hash.Sum64Hex(orig)

	str := func(us string) *event.LocalizedFieldStringObject {
		fs := event.NewEmptyFieldString(testEnv(common.GameVersionFFX2), charset, common.GameVersionFFX2)
		fs.SetRegularString(us)
		return event.NewLocalizedFieldStringObjectWithContent(common.DefaultLocalization, fs)
	}
	f := &eventtable.File{Kind: eventtable.KindBattleText, ID: "bika00_02", Version: common.GameVersionFFX2,
		Strings: []*event.LocalizedFieldStringObject{str(orig), str("Segmento vizinho intacto")}}
	scope := TableApplyScope{
		Ids:        []string{"bika00_02"},
		StringsFor: func(id string) []*event.LocalizedFieldStringObject { return f.Strings },
		Save:       func(id string) error { return nil },
	}
	refRow := dto.TextRow{
		Index: 0,
		Hash:  map[string]string{common.DefaultLocalization: bare},
		Text:  map[string]string{common.DefaultLocalization: hash.Prefix(bare)},
	}
	// Lote com def de OUTRO ponteiro: a ref do setup fica órfã.
	other := dto.TextRow{
		Index: 1,
		Hash:  map[string]string{common.DefaultLocalization: hash.Sum64Hex("Texto de outra row")},
		Text:  map[string]string{common.DefaultLocalization: "Texto de outra row"},
	}
	c := dto.Collection{"bika00_02": {Rows: []dto.TextRow{refRow, other}}}
	if err := applyTextDTO(eventtable.KindBattleText, c, nil, scope); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if got := f.Strings[0].GetLocalizedContent(common.DefaultLocalization).GetRegularString(); got != orig {
		t.Fatalf("ref órfã não pode tocar a célula: %q (esperava %q)", got, orig)
	}
}

// Somente o save estrutural pode interpretar rows ausentes como delete. O
// apply comum (import/codec avulso) continua text-only e não regrava sem edits.
func TestApplyTextDTOSaveDeletesBlankRowsAndForcesWrite(t *testing.T) {
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Skipf("charsets: %v", err)
	}
	charset := ffxencoding.GetCharsetForLanguage(common.DefaultLocalization)
	str := func(us string) *event.LocalizedFieldStringObject {
		fs := event.NewEmptyFieldString(testEnv(common.GameVersionFFX2), charset, common.GameVersionFFX2)
		fs.SetRegularString(us)
		return event.NewLocalizedFieldStringObjectWithContent(common.DefaultLocalization, fs)
	}
	newFile := func() *eventtable.File {
		return &eventtable.File{Kind: eventtable.KindBattleText, ID: "bika00_03", Version: common.GameVersionFFX2,
			Strings: []*event.LocalizedFieldStringObject{str("primeira"), str("segunda"), str(""), str("")}}
	}
	c := dto.Collection{"bika00_03": {Rows: []dto.TextRow{
		{Index: 0, Text: map[string]string{common.DefaultLocalization: "primeira"}},
		{Index: 1, Text: map[string]string{common.DefaultLocalization: "segunda"}},
	}}}

	t.Run("save estrutural compacta e grava", func(t *testing.T) {
		f := newFile()
		saved := 0
		scope := TableApplyScope{
			Ids:        []string{"bika00_03"},
			StringsFor: func(string) []*event.LocalizedFieldStringObject { return f.Strings },
			SetStrings: func(_ string, strings []*event.LocalizedFieldStringObject) { f.Strings = strings },
			Save:       func(string) error { saved++; return nil },
		}
		if err := applyTextDTOForSave(eventtable.KindBattleText, c, nil, scope); err != nil {
			t.Fatalf("save: %v", err)
		}
		if len(f.Strings) != 2 || saved != 1 {
			t.Fatalf("rows=%d saves=%d, esperava 2 e 1", len(f.Strings), saved)
		}
		for i, want := range []string{"primeira", "segunda"} {
			if got := f.Strings[i].GetLocalizedString(common.DefaultLocalization); got != want {
				t.Errorf("row %d = %q, esperada %q", i, got, want)
			}
		}
	})

	t.Run("apply comum não infere delete", func(t *testing.T) {
		f := newFile()
		saved := 0
		scope := TableApplyScope{
			Ids:        []string{"bika00_03"},
			StringsFor: func(string) []*event.LocalizedFieldStringObject { return f.Strings },
			Save:       func(string) error { saved++; return nil },
		}
		if err := applyTextDTO(eventtable.KindBattleText, c, nil, scope); err != nil {
			t.Fatalf("apply: %v", err)
		}
		if len(f.Strings) != 4 || saved != 0 {
			t.Fatalf("rows=%d saves=%d, esperava 4 e 0", len(f.Strings), saved)
		}
	})
}
