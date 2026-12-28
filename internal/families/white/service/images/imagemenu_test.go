package images

import (
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
)

func TestImageRelFromPath(t *testing.T) {
	root := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))

	inside := filepath.Join(root, "data", "steam", "part1", "gui", "resident", "title0.win32.xgr")
	rel, err := imageRelFromPath(config.LoadEnv(), "part1", inside)
	if err != nil {
		t.Fatalf("imageRelFromPath: %v", err)
	}
	if rel != "gui/resident/title0.win32.xgr" {
		t.Fatalf("rel = %q", rel)
	}

	// Fora das raízes canônicas o menu é "apontar e extrair": sem hierarquia
	// exigida, o rel cai para o nome do arquivo…
	outside := filepath.Join(root, "outra", "title0.win32.xgr")
	rel, err = imageRelFromPath(config.LoadEnv(), "part1", outside)
	if err != nil {
		t.Fatalf("imageRelFromPath(fora): %v", err)
	}
	if rel != "title0.win32.xgr" {
		t.Fatalf("rel fora = %q, quer só o nome do arquivo", rel)
	}

	// …e com o segmento <partN> no caminho (qualquer árvore de trabalho),
	// o rel é o que vem depois dele, com a sigla honrada para a própria part.
	pointed := filepath.Join(root, "mods", "mods", "part3_a", "vfx", "event", "ev_x", "veffs.us.win32.xfv")
	rel, variant, disk, err := imageRelVariantFromPath(config.LoadEnv(), "part3", pointed)
	if err != nil {
		t.Fatalf("imageRelVariantFromPath(apontado): %v", err)
	}
	if rel != "vfx/event/ev_x/veffs.us.win32.xfv" || variant != "a" {
		t.Fatalf("rel/variant = %q/%q, quer vfx/event/ev_x/veffs.us.win32.xfv/a", rel, variant)
	}
	if disk != pointed {
		t.Fatalf("disk = %q, quer o caminho apontado", disk)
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
