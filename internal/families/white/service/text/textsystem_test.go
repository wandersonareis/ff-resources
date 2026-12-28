package text

import (
	"bytes"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/shared/dto"
)

// systemFixture é o .ztr real da unidade resident/system (o alvo do bloqueio
// antigo de "layout system"). Fica em bin/data, que é ignorado no git: o
// teste skippa quando a instalação/extração não está presente.
const systemFixture = "apps/ff13/bin/data/part1/txtres/resident/system/txtres_us.ztr"

func readSystemFixture(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "..", "..", "..", filepath.FromSlash(systemFixture)))
	if err != nil {
		t.Skipf("sem fixture real do resident/system: %v", err)
	}
	return raw
}

// TestSystemZtrRewritePreservesLayout é o gate do desbloqueio: o writer
// padrão precisa preservar IDs e linhas (e a ordem) do system. Se falhar,
// não remova os gates; ver a contingência do plano.
func TestSystemZtrRewritePreservesLayout(t *testing.T) {
	raw := readSystemFixture(t)

	orig, err := ztr.Read(raw)
	if err != nil {
		t.Fatalf("ztr.Read(system): %v", err)
	}
	if len(orig.IDs) == 0 || len(orig.Lines) == 0 {
		t.Fatalf("system vazio: %d IDs, %d linhas", len(orig.IDs), len(orig.Lines))
	}
	if len(orig.IDs) != len(orig.Lines) {
		t.Fatalf("%d IDs vs %d linhas", len(orig.IDs), len(orig.Lines))
	}

	first, err := ztr.WriteFormat(orig, ztr.FormatBigEndianCompressed, ztr.Compressed, ztr.TieMinLast)
	if err != nil {
		t.Fatalf("WriteFormat(system): %v", err)
	}
	rewritten, err := ztr.Read(first)
	if err != nil {
		t.Fatalf("ztr.Read(reescrito): %v", err)
	}
	if len(rewritten.IDs) != len(orig.IDs) {
		t.Fatalf("IDs reescritos: %d, esperado %d", len(rewritten.IDs), len(orig.IDs))
	}
	for i := range orig.IDs {
		if rewritten.IDs[i] != orig.IDs[i] {
			t.Fatalf("ID %d mudou: %q -> %q", i, orig.IDs[i], rewritten.IDs[i])
		}
		if !bytes.Equal(rewritten.Lines[i], orig.Lines[i]) {
			t.Fatalf("linha %d (%s) mudou no round-trip", i, orig.IDs[i])
		}
	}

	// Idempotência: gravar o resultado relido deve produzir o mesmo blob.
	second, err := ztr.WriteFormat(rewritten, ztr.FormatBigEndianCompressed, ztr.Compressed, ztr.TieMinLast)
	if err != nil {
		t.Fatalf("segundo WriteFormat(system): %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("writer não é idempotente no system (%d vs %d bytes)", len(first), len(second))
	}

	// Alterar uma chave não pode reordenar IDs nem tocar nas outras linhas.
	ks, err := core.TextCodec("part1")
	if err != nil {
		t.Fatalf("core.TextCodec: %v", err)
	}
	target := "Teste de sistema"
	lines, err := core.ApplyTexts(ks, orig, map[string]string{orig.IDs[0]: target})
	if err != nil {
		t.Fatalf("core.ApplyTexts(system): %v", err)
	}
	changedBlob, err := core.WriteZtrFile(&ztr.File{IDs: orig.IDs, Lines: lines})
	if err != nil {
		t.Fatalf("core.WriteZtrFile(system): %v", err)
	}
	changed, err := ztr.Read(changedBlob)
	if err != nil {
		t.Fatalf("ztr.Read(alterado): %v", err)
	}
	if len(changed.IDs) != len(orig.IDs) {
		t.Fatalf("IDs alterados: %d, esperado %d", len(changed.IDs), len(orig.IDs))
	}
	for i := range orig.IDs {
		if changed.IDs[i] != orig.IDs[i] {
			t.Fatalf("ID %d mudou após edição: %q -> %q", i, orig.IDs[i], changed.IDs[i])
		}
	}
	texts, err := ks.DecodeLines(changed.Lines)
	if err != nil {
		t.Fatalf("DecodeLines(alterado): %v", err)
	}
	if texts[0] != target {
		t.Fatalf("texto editado = %q, esperado %q", texts[0], target)
	}
	for i := 1; i < len(lines); i++ {
		if !bytes.Equal(changed.Lines[i], lines[i]) {
			t.Fatalf("linha %d (%s) mudou após edição de outra chave", i, orig.IDs[i])
		}
	}
}

// TestTextImportSystemUnitWritesMods garante que o import em lote não pula
// mais a unidade system: o alvo vai para mods/ e nenhum aviso de layout.
func TestTextImportSystemUnitWritesMods(t *testing.T) {
	root := setupTextImportRoot(t)
	unitID := "txtres/resident/system/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", filepath.FromSlash(unitID)+"_us.ztr"),
		testZtrBlob(t, []string{"$_Tt_00_00", "$_Tt_00_01"}, []string{"hogehoge", "hogehoge"}))

	artifact := filepath.Join(TranslatedTextRoot(config.LoadEnv(), "part1"), "resident-system.json")
	writeTextArtifact(t, artifact, textUnitCollection(unitID, "part1",
		dto.TextRow{Index: 0, Name: "$_Tt_00_00", Source: "hogehoge", Target: "Batalha em tempo real"},
		dto.TextRow{Index: 1, Name: "$_Tt_00_01", Source: "hogehoge"},
	))

	svc := &TextService{}
	preview, err := svc.PreviewImport("part1", artifact, common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewImport: %v", err)
	}
	if preview.ChangedTexts != 2 {
		t.Fatalf("preview.ChangedTexts = %d, esperado 2 (uma execução por áudio)", preview.ChangedTexts)
	}
	for _, w := range preview.Warnings {
		if strings.Contains(w, "layout system") {
			t.Fatalf("aviso de layout ainda presente: %q", w)
		}
	}
	found := false
	for _, e := range preview.Entries {
		if e.ID != unitID {
			continue
		}
		found = true
		if e.ChangedTexts != 1 {
			t.Fatalf("entrada %s: ChangedTexts = %d, esperado 1", unitID, e.ChangedTexts)
		}
	}
	if !found {
		t.Fatalf("entrada %s ausente do preview: %+v", unitID, preview.Entries)
	}

	changed, err := svc.ImportFile("part1", artifact, common.TextImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if changed != 2 {
		t.Fatalf("changed = %d, esperado 2", changed)
	}
	dst := filepath.Join(root, "mods", "steam", "part1_u", filepath.FromSlash(unitID)+"_us.ztr")
	raw, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("mods não gravado: %v", err)
	}
	got := decodeUnitText(t, raw)
	if len(got) != 2 || got[0] != "Batalha em tempo real" || got[1] != "hogehoge" {
		t.Fatalf("textos em mods = %v, esperado [Batalha em tempo real hogehoge]", got)
	}
}

// TestApplyTextCollectionSystemUnitWritesMods cobre o mesmo desbloqueio no
// save do editor: system grava em mods/ e não aborta a coleção.
func TestApplyTextCollectionSystemUnitWritesMods(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)

	unitID := "txtres/resident/system/txtres"
	blob := testZtrBlob(t, []string{"$_Tt_00_00", "$_Tt_00_01"}, []string{"hogehoge", "hogehoge"})
	binPath := installTextUnitInTextAsset(t, gameRoot, "part1", filepath.FromSlash(unitID)+"_us.ztr", blob)

	c := dto.Collection{
		unitID: {
			Metadata: dto.Metadata{Key: "part1/" + unitID, ID: unitID},
			Rows: []dto.TextRow{
				{Index: 0, Name: "$_Tt_00_00", Text: map[string]string{"us": "Batalha em tempo real"}, Target: "Batalha em tempo real"},
				{Index: 1, Name: "$_Tt_00_01", Text: map[string]string{"us": "hogehoge"}, Target: "hogehoge"},
			},
		},
	}
	var svc TextService
	if err := svc.ApplyTextCollection("part1", c); err != nil {
		t.Fatalf("ApplyTextCollection(system): %v", err)
	}

	dst := filepath.Join(os.Getenv("FF_RESOURCES_MODS"), "steam", "part1_u", filepath.FromSlash(unitID)+"_us.ztr")
	raw, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("mods não gravado: %v", err)
	}
	got := decodeUnitText(t, raw)
	if len(got) != 2 || got[0] != "Batalha em tempo real" || got[1] != "hogehoge" {
		t.Fatalf("textos em mods = %v, esperado [Batalha em tempo real hogehoge]", got)
	}

	before, err := os.ReadFile(binPath)
	if err != nil {
		t.Fatalf("le original: %v", err)
	}
	origTexts := decodeUnitText(t, before[:len(blob)])
	if len(origTexts) != 2 || origTexts[0] != "hogehoge" {
		t.Fatalf("original alterado: %v", origTexts)
	}
}
