package text

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// TestFF13RowKeyFields trava a montagem do gtk1 do FF13: escopo do metadata
// (part + variante), path da unidade sem part nem sufixo de idioma, order da
// linha, raw = ID do ZTR e hash de CONTEÚDO (o target é a mesma chave com o
// locale trocado).
func TestFF13RowKeyFields(t *testing.T) {
	setupTextImportRoot(t)
	opts := TextArtifactOptions(config.LoadEnv())
	if opts.RowKey == nil {
		t.Fatal("TextArtifactOptions sem o hook RowKey do FF13")
	}
	entry := dto.FileEntry{Metadata: dto.Metadata{
		Key: "part1_u/txtres/resident/txtres",
		ID:  "txtres/resident/txtres",
	}}
	jp := "こんにちは"
	row := dto.TextRow{
		Index:  7,
		Name:   "id42",
		Source: "Hello",
		Target: "Ola",
		Text:   map[string]string{"us": "Hello", "jp": jp, "br": "Ola"},
		Hash: map[string]string{
			"us": textkey.ContentHash("Hello"),
			"jp": textkey.ContentHash(jp),
		},
	}

	mustKey := func(locale string) textkey.Key {
		t.Helper()
		raw, err := opts.RowKey(entry, row, locale)
		if err != nil {
			t.Fatalf("RowKey(%s): %v", locale, err)
		}
		k, err := textkey.Parse(raw)
		if err != nil {
			t.Fatalf("RowKey(%s) = %q não é gtk1: %v", locale, raw, err)
		}
		return k
	}

	source := mustKey("us")
	if source.Title != "ff13" || source.Version != "hd" {
		t.Errorf("title/version = %q/%q, quer ff13/hd", source.Title, source.Version)
	}
	if source.Platform != common.ArtifactPlatform(common.PlatformWin32) {
		t.Errorf("platform = %q, quer %q", source.Platform, common.ArtifactPlatform(common.PlatformWin32))
	}
	if source.Part != "part1" || source.Variant != "u" {
		t.Errorf("part/variant = %q/%q, quer part1/u", source.Part, source.Variant)
	}
	if source.Path != "txtres/resident/txtres" {
		t.Errorf("path = %q, quer a unidade sem part e sem idioma", source.Path)
	}
	if source.Locale != "us" || source.Order != 7 || source.Raw != "id42" {
		t.Errorf("locale/order/raw = %q/%d/%q, quer us/7/id42", source.Locale, source.Order, source.Raw)
	}
	if source.XXH64 != textkey.ContentHash("Hello") {
		t.Errorf("xxh64 = %q, quer o hash do texto-fonte", source.XXH64)
	}
	if !source.HasPair() || *source.Src != "us" || *source.Dst != "br" {
		t.Errorf("par = %v/%v, quer us/br", source.Src, source.Dst)
	}

	target := mustKey("br")
	if target.Locale != "br" || target.XXH64 != source.XXH64 || target.Raw != source.Raw {
		t.Errorf("target = %+v, quer mesma chave do source com locale br e mesmo hash", target)
	}
	if target.Path != source.Path || target.Order != source.Order || !target.HasPair() {
		t.Errorf("target perdeu o escopo/par do source: %+v", target)
	}

	ref := mustKey("jp")
	if ref.Locale != "jp" || ref.HasPair() {
		t.Errorf("referência = %+v, quer locale jp sem par", ref)
	}
	if ref.XXH64 != textkey.ContentHash(jp) {
		t.Errorf("xxh64 da referência = %q, quer o hash do texto dela", ref.XXH64)
	}
}

// TestTextImportV4ReconcilesByGTK1Raw importa artefatos v4 (JSON e CSV) cujo
// key é gtk1 e cujo Name está vazio: a reconciliação é pela chave (path/part do
// gtk1 no lugar do metadata), mas o ID gravado no ZTR vem do campo raw.
func TestTextImportV4ReconcilesByGTK1Raw(t *testing.T) {
	for _, format := range []string{"json", "csv"} {
		t.Run(format, func(t *testing.T) {
			root := setupTextImportRoot(t)
			unitID := "txtres/resident/book/txtres"
			servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
				testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))

			opts := TextArtifactOptions(config.LoadEnv())
			key, err := opts.RowKey(
				dto.FileEntry{Metadata: dto.Metadata{Key: "part1/" + unitID, ID: unitID}},
				dto.TextRow{Index: 0, Name: "id1", Source: "Hello", Target: "Ola"}, "us")
			if err != nil {
				t.Fatalf("RowKey: %v", err)
			}
			artifact := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "resident."+format)
			f, ok := formatters.Get(format)
			if !ok {
				t.Fatalf("formatter %s não registrado", format)
			}
			if _, err := formatters.NewWriter(f, textUnitCollection(
				unitID, "part1",
				// Name vazio de propósito: só a chave carrega a identidade.
				dto.TextRow{Index: 0, Key: key, Target: "Ola"},
			), artifact, opts).Write(); err != nil {
				t.Fatalf("gravando %s: %v", format, err)
			}

			changed, err := (&TextService{}).ImportFile("part1", artifact,
				common.TextImportOptions{WriteMods: true})
			if err != nil {
				t.Fatalf("ImportFile: %v", err)
			}
			// O artefato neutro roda uma vez por áudio do part1 (u e c): a
			// MESMA row v4 é aplicada nos dois alvos.
			if changed != 2 {
				t.Fatalf("changed = %d, quer 2 (a row v4 casa pelo gtk1 em cada áudio)", changed)
			}
			raw, err := os.ReadFile(filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr"))
			if err != nil {
				t.Fatalf("mods não gravado: %v", err)
			}
			if got := decodeUnitText(t, raw); len(got) != 2 || got[0] != "Ola" || got[1] != "World" {
				t.Fatalf("textos em mods = %v, quer [Ola World]", got)
			}
		})
	}
}

// TestApplyTextCollectionV4UsesGTK1Raw confere que o apply direto (sem import
// de arquivo) também recupera o ID do ZTR do raw quando a row é gtk1.
func TestApplyTextCollectionV4UsesGTK1Raw(t *testing.T) {
	root := setupTextImportRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))

	opts := TextArtifactOptions(config.LoadEnv())
	key, err := opts.RowKey(
		dto.FileEntry{Metadata: dto.Metadata{Key: "part1_u/" + unitID, ID: unitID}},
		dto.TextRow{Index: 1, Name: "id2", Source: "World", Target: "Mundo"}, "us")
	if err != nil {
		t.Fatalf("RowKey: %v", err)
	}
	c := dto.Collection{
		unitID: {
			Metadata: dto.Metadata{Key: "part1_u/" + unitID, ID: unitID},
			Rows:     []dto.TextRow{{Index: 1, Key: key, Target: "Mundo"}},
		},
	}
	if err := (&TextService{}).ApplyTextCollection("part1", c); err != nil {
		t.Fatalf("ApplyTextCollection: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "mods", "steam", "part1_u", unitID+"_us.ztr"))
	if err != nil {
		t.Fatalf("mods não gravado: %v", err)
	}
	if got := decodeUnitText(t, raw); len(got) != 2 || got[0] != "Hello" || got[1] != "Mundo" {
		t.Fatalf("textos em mods = %v, quer [Hello Mundo]", got)
	}
}

// TestGetTextEntryRowsCarryGTK1 trava a identidade de EXIBIÇÃO da entry-view:
// as rows saem com a chave gtk1 da escrita v4 (é o valor do badge da tabela),
// mantendo Name/raw = ID bruto do ZTR. O escopo vem da UNIDADE (part e
// variante de áudio do filelist), o locale é o exibido, o order é o índice no
// ZTR e o xxh64 é o do conteúdo original.
func TestGetTextEntryRowsCarryGTK1(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	unitID := "txtres/resident/book/txtres"
	ids := []string{"id1", "id2"}
	texts := []string{"Hello", "World"}
	installTextUnitInTextAsset(t, gameRoot, "part1", unitID+"_us.ztr", testZtrBlob(t, ids, texts))
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")

	var svc TextService
	entry, err := svc.GetTextEntry("part1", unitID, "", filelistPath, unitID+"_us.ztr")
	if err != nil {
		t.Fatalf("GetTextEntry: %v", err)
	}
	if entry.Metadata.Key != "part1/"+unitID || entry.Metadata.ID != unitID {
		t.Errorf("metadata = %q/%q, quer a unidade intacta", entry.Metadata.Key, entry.Metadata.ID)
	}
	if len(entry.Rows) != len(ids) {
		t.Fatalf("rows = %d, quer %d", len(entry.Rows), len(ids))
	}
	for i, row := range entry.Rows {
		if row.Name != ids[i] {
			t.Errorf("row[%d].Name = %q, quer o ID bruto %q", i, row.Name, ids[i])
		}
		if row.Index != i {
			t.Errorf("row[%d].Index = %d, quer o order intrínseco %d", i, row.Index, i)
		}
		k, err := textkey.Parse(row.Key)
		if err != nil {
			t.Fatalf("row[%d].Key = %q não é gtk1: %v", i, row.Key, err)
		}
		if k.Title != TextKeyTitle || k.Version != TextKeyVersion || k.Platform != common.ArtifactPlatform(common.PlatformWin32) {
			t.Errorf("row[%d] title/version/platform = %q/%q/%q", i, k.Title, k.Version, k.Platform)
		}
		if k.Part != "part1" || k.Path != unitID || k.Variant != "u" {
			t.Errorf("row[%d] part/path/variant = %q/%q/%q, quer part1/%s/u", i, k.Part, k.Path, k.Variant, unitID)
		}
		if k.Locale != "us" || k.Order != uint64(i) || k.Raw != ids[i] {
			t.Errorf("row[%d] locale/order/raw = %q/%d/%q", i, k.Locale, k.Order, k.Raw)
		}
		if k.XXH64 != textkey.ContentHash(texts[i]) {
			t.Errorf("row[%d].xxh64 = %q, quer %q", i, k.XXH64, textkey.ContentHash(texts[i]))
		}
		if !k.HasPair() || *k.Src != "us" || *k.Dst != "br" {
			t.Errorf("row[%d] par = %v/%v, quer us/br", i, k.Src, k.Dst)
		}
	}
}

// TestGetTextEntryKeyUsesDisplayedLocale confirma que abrir a folha de um
// idioma de REFERÊNCIA não muda o locale da chave: a row exibida/editável é o
// slot primário (us) e a referência entra só em Text.
func TestGetTextEntryKeyUsesDisplayedLocale(t *testing.T) {
	root := setupTextImportRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_fr.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Bonjour"}))

	var svc TextService
	entry, err := svc.GetTextEntry("part1", unitID, "fr", "", "")
	if err != nil {
		t.Fatalf("GetTextEntry: %v", err)
	}
	if got := entry.Rows[0].Text["fr"]; got != "Bonjour" {
		t.Errorf("text[fr] = %q, quer a referência Bonjour", got)
	}
	k, err := textkey.Parse(entry.Rows[0].Key)
	if err != nil {
		t.Fatalf("row.Key = %q não é gtk1: %v", entry.Rows[0].Key, err)
	}
	if k.Locale != "us" || k.Raw != "id1" {
		t.Errorf("locale/raw = %q/%q, quer o slot exibido us e o ID id1", k.Locale, k.Raw)
	}
}

// TestGetTextEntryRowsApplyRoundTrip confirma que a row de EXIBIÇÃO (Key gtk1,
// Name/raw = ID do ZTR) volta pelo apply: a edição de Text do locale primário
// regrava o ID certo em mods/ e as demais linhas ficam intactas.
func TestGetTextEntryRowsApplyRoundTrip(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	unitID := "txtres/resident/book/txtres"
	installTextUnitInTextAsset(t, gameRoot, "part1", unitID+"_us.ztr",
		testZtrBlob(t, []string{"id1", "id2"}, []string{"Hello", "World"}))
	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")

	var svc TextService
	entry, err := svc.GetTextEntry("part1", unitID, "", filelistPath, unitID+"_us.ztr")
	if err != nil {
		t.Fatalf("GetTextEntry: %v", err)
	}
	entry.Rows[0].Text["us"] = "Ola"
	if err := svc.ApplyTextCollection("part1", dto.Collection{unitID: entry}); err != nil {
		t.Fatalf("ApplyTextCollection: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(os.Getenv("FF_RESOURCES_MODS"), "steam", "part1_u", unitID+"_us.ztr"))
	if err != nil {
		t.Fatalf("mods não gravado: %v", err)
	}
	if got := decodeUnitText(t, raw); len(got) != 2 || got[0] != "Ola" || got[1] != "World" {
		t.Fatalf("textos em mods = %v, quer [Ola World]", got)
	}
}
