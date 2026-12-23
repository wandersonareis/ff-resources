package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/servicetest"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/shared/dto"
)

func TestPreviewAndImportFileFilterByKind(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	t.Setenv("FF_RESOURCES_CONFIG", filepath.Join(root, "sem-config.json"))

	resident := "txtres/resident/book/txtres"
	ac := "txtres/ac/ac_bodm_230/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", resident+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", ac+"_us.ztr"),
		testZtrBlob(t, []string{"id1"}, []string{"Hello"}))

	artifact := filepath.Join(root, "mixed.json")
	c := dto.Collection{
		resident: {
			Metadata: dto.Metadata{Key: "part1/" + resident, ID: resident, RowCount: 1},
			Rows:     []dto.TextRow{{Index: 0, Name: "id1", Source: "Hello", Target: "Ola residente"}},
		},
		ac: {
			Metadata: dto.Metadata{Key: "part1/" + ac, ID: ac, RowCount: 1},
			Rows:     []dto.TextRow{{Index: 0, Name: "id1", Source: "Hello", Target: "Ola habilidade"}},
		},
	}
	writeTextArtifact(t, artifact, c)

	svc := &TextService{}
	opts := common.TextImportOptions{Kinds: []string{"resident"}, WriteMods: true}
	summary, err := svc.PreviewImport("part1", artifact, opts)
	if err != nil {
		t.Fatalf("PreviewImport: %v", err)
	}
	if summary.FormatVersion != 4 {
		t.Fatalf("format_version=%d, queria 4 (artefato v4/gtk1)", summary.FormatVersion)
	}
	if summary.EntryCount != 2 || summary.ChangedTexts != 2 {
		t.Fatalf("preview = entry %d / changed %d, esperado 2/2 (uma execução por áudio)", summary.EntryCount, summary.ChangedTexts)
	}

	changed, err := svc.ImportFile("part1", artifact, opts)
	if err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if changed != 2 {
		t.Fatalf("changed = %d, esperado 2", changed)
	}

	modsResident := filepath.Join(root, "mods", "steam", "part1_u", resident+"_us.ztr")
	raw, err := os.ReadFile(modsResident)
	if err != nil {
		t.Fatalf("resident não gravado: %v", err)
	}
	if got := decodeUnitText(t, raw); len(got) != 1 || got[0] != "Ola residente" {
		t.Fatalf("resident = %v", got)
	}
	if _, err := os.Stat(filepath.Join(root, "mods", "steam", "part1_u", ac+"_us.ztr")); !os.IsNotExist(err) {
		t.Fatalf("kind ac não deveria ter sido gravado (err=%v)", err)
	}
}
