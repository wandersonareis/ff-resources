package images

import (
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/servicetest"
)

func TestImageRelFromPath(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))

	inside := filepath.Join(root, "data", "steam", "part1", "gui", "resident", "title0.win32.xgr")
	rel, err := imageRelFromPath("part1", inside)
	if err != nil {
		t.Fatalf("imageRelFromPath: %v", err)
	}
	if rel != "gui/resident/title0.win32.xgr" {
		t.Fatalf("rel = %q", rel)
	}

	outside := filepath.Join(root, "outra", "title0.win32.xgr")
	if _, err := imageRelFromPath("part1", outside); err == nil {
		t.Fatal("esperava erro para caminho fora de data/steam/partN")
	}
}

func TestImageRecordNames(t *testing.T) {
	nodes := []common.ImageNode{
		{Name: "a.dds", Kind: "image"},
		{Name: "arquivo.bin", Kind: "file"},
		{Name: "b.dds", Kind: "image"},
	}
	got := imageRecordNames(nodes)
	if !strings.Contains(got, "a.dds") || !strings.Contains(got, "b.dds") {
		t.Fatalf("imageRecordNames = %q", got)
	}
	if strings.Contains(got, "arquivo.bin") {
		t.Fatalf("não deveria listar registros não-imagem: %q", got)
	}
}
