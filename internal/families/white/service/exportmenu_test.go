package service

import (
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/parts"
)

func TestExportArtifactTargets(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv(appconfig.EnvPath, filepath.Join(root, "config.json"))

	svc := &Service{}
	targets, err := svc.ExportArtifactTargets("part1", []ExportPlanItem{
		{Kind: parts.KindAC},
		{Kind: parts.KindResident, IDs: []string{"txtres/resident/book/txtres"}},
	}, "json")
	if err != nil {
		t.Fatalf("ExportArtifactTargets: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("targets = %d", len(targets))
	}
	if base := filepath.Base(targets[0]); !strings.HasPrefix(base, "ac_all_localizations") || !strings.HasSuffix(base, "_part1.json") {
		t.Fatalf("target[0] = %q", base)
	}
	if base := filepath.Base(targets[1]); !strings.HasPrefix(base, "resident_txtres_resident_book_txtres_all_localizations") {
		t.Fatalf("target[1] = %q", base)
	}

	if _, err := svc.ExportArtifactTargets("part1", []ExportPlanItem{{Kind: "nao-existe"}}, "json"); err == nil {
		t.Fatal("esperava erro para kind desconhecido")
	}
	if _, err := svc.ExportArtifactTargets("part1", []ExportPlanItem{{Kind: parts.KindAC}}, "zip"); err == nil {
		t.Fatal("esperava erro para formato desconhecido")
	}
}
