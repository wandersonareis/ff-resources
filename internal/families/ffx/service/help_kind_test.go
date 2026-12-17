package services

import (
	ffxmetadata "ffresources/internal/families/ffx/profile/metadata"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/helpfile"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/testdata/ffx/tempdir"
	"ffresources/testdata/fixtures"
)

// versionForKey deriva a versão do prefixo da key ("ffx2/..." → FFX-2).
func versionForKey(key string) common.GameVersion {
	if strings.HasPrefix(strings.ToLower(key), "ffx2/") {
		return common.GameVersionFFX2
	}
	return common.GameVersionFFX
}

// kindFromKey detecta help pela key (help/…/*.sps2) e mantém os outros kinds.
func TestKindFromKeyHelp(t *testing.T) {
	cases := []struct {
		key  string
		want string
	}{
		{"ffx/help/now_help/now_help.sps2", KindHelp},
		{"ffx/help/now_help/now_help_page.sps2", KindHelp},
		{"ffx/help/mon_boku/mon_boku.sps2", KindHelp},
		{"ffx/help/dvdcopy/dvdcopy_page.sps2", KindHelp},
		{"ffx/event/obj_ps3/az/azit0000/azit0000.bin", KindEvents},
		{"ffx/menu/macrodic.dcp", KindMacro},
		{"ffx/battle/kernel/btl_txt.bin", KindObjects},
		{"ffx/battle/btl/bika00_10/bika00_10.bin", KindBattleText},
		{"ffx2/cloudsave/cloud.bin", KindCloud},
		{"ffx2/menu/tutorial.msb", KindTutorial},
		{"ffx/menu/menumain.bin", KindMenuMain},
	}
	for _, tc := range cases {
		if got := kindFromKey(tc.key, versionForKey(tc.key)); got != tc.want {
			t.Fatalf("kindFromKey(%q) = %q, want %q", tc.key, got, tc.want)
		}
	}
}

// detectImportKind valida versão e kind: artefato help só importa na aba ffx.
func TestDetectImportKindHelpVersionGuard(t *testing.T) {
	imported := dto.Collection{
		"now_help": dto.FileEntry{
			Metadata: ffxmetadata.NewHelpMetadata("now_help", "help/now_help", common.GameVersionFFX),
		},
	}
	kind, err := detectImportKind(common.GameVersionFFX, imported)
	if err != nil {
		t.Fatalf("ffx: %v", err)
	}
	if kind != KindHelp {
		t.Fatalf("kind: %q", kind)
	}
	if _, err := detectImportKind(common.GameVersionFFX2, imported); err == nil {
		t.Fatal("ffx2 deveria rejeitar artefato help de ffx")
	}
}

// seedFFXHelpRoot copia os fixtures FFX (v1) para um root temporário e
// aponta o GameFilesRoot para lá (espelho do seedTempHelpRoot dos builders).
// Os consumidores deste seed (help, objects/w_name, sessão .vbf de
// help/macro/lockit/events/battletext) só leem a árvore do FFX v1: copiam-se
// ffx_ps2/ffx + ffx_data (lockit). ffx_ps2/ffx2 e ffx-2_data (conteúdo FFX-2,
// a maior parte dos arquivos/bytes) ficam de fora — nenhum teste FFX v1 lê.
func seedFFXHelpRoot(t *testing.T) {
	t.Helper()
	fixtureRoot := fixtures.RequireTree(t, "FFX")

	tempRoot := tempdir.TempDir(t)
	for _, sub := range []string{
		filepath.Join("ffx_ps2", "ffx"),
		"ffx_data",
	} {
		src := filepath.Join(fixtureRoot, sub)
		if _, err := os.Stat(src); err != nil {
			continue
		}
		if err := os.CopyFS(filepath.Join(tempRoot, sub), os.DirFS(src)); err != nil {
			t.Fatalf("copiando %s: %v", sub, err)
		}
	}
	prevRoot, prevMods := common.GameFilesRoot, common.DisableMods
	common.GameFilesRoot = tempRoot
	common.DisableMods = true
	t.Cleanup(func() {
		common.GameFilesRoot = prevRoot
		common.DisableMods = prevMods
		helpfile.ClearHelp(common.GameVersionFFX)
	})
}

// helpRowIsRef espelha a regra do backend: ref = "$" + hash PRÓPRIO da row.
func helpRowIsRef(r dto.TextRow) bool {
	bare, ok := hash.Strip(r.Text[common.DefaultLocalization])
	return ok && bare == r.Hash[common.DefaultLocalization]
}

// GetEntry de help entrega o DTO DEDUPLICADO (refs p/ ocultar na tabela);
// GetCollection continua RAW (export/preview/validação de import).
func TestGetEntryHelpDedupsDTO(t *testing.T) {
	seedFFXHelpRoot(t)
	svc := NewMetadataService(nil)

	raw, err := svc.GetCollection(KindHelp, common.GameVersionFFX, []string{"now_help_page"}, nil)
	if err != nil {
		t.Fatalf("collection: %v", err)
	}
	entryRaw, ok := raw["now_help_page"]
	if !ok {
		t.Fatalf("now_help_page ausente: %v", raw.SortedKeys())
	}
	for _, r := range entryRaw.Rows {
		if helpRowIsRef(r) {
			t.Fatalf("collection raw com ref em [%d]", r.Index)
		}
	}

	// now_help_page repete textos com now_help (defs em now_help, que vem
	// antes na ordem de chave) → as cópias viram refs no DTO entregue.
	entry, err := svc.GetEntry(KindHelp, "now_help_page", common.GameVersionFFX)
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	refs := 0
	for _, r := range entry.Rows {
		if helpRowIsRef(r) {
			refs++
		}
	}
	if refs == 0 {
		t.Fatal("GetEntry deveria entregar refs de dedup em now_help_page")
	}

	// Toda ref tem a def literal correspondente em algum dos 6 painéis.
	full, err := svc.GetCollection(KindHelp, common.GameVersionFFX, nil, nil)
	if err != nil {
		t.Fatalf("full: %v", err)
	}
	defs := make(map[string]bool)
	for _, k := range full.SortedKeys() {
		for _, r := range full[k].Rows {
			if h := r.Hash[common.DefaultLocalization]; h != "" && r.Text[common.DefaultLocalization] != "" {
				defs[h] = true
			}
		}
	}
	for _, r := range entry.Rows {
		if !helpRowIsRef(r) {
			continue
		}
		bare, _ := hash.Strip(r.Text[common.DefaultLocalization])
		if !defs[bare] {
			t.Fatalf("ref %s sem def literal na collection completa", bare)
		}
	}
}
