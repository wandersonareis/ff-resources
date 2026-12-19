package images

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/shared/dto"
)

// TestImageImportPairRealData cobre o fluxo do menu sem frontend: aponta o
// container e o DDS, identifica o registro pelo nome do DDS e valida o par
// tabela + .imgb. Skips em CI sem os dados do jogo.
func TestImageImportPairRealData(t *testing.T) {
	dataRoot, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data", "steam"))
	if err != nil {
		t.Fatal(err)
	}
	const (
		part         = "part1"
		containerRel = "vfx/menu/resident/resident/veffs.us.win32.xfv"
		recordName   = "v85d9e8d2cd9c47.vtex"
	)
	containerPath := filepath.Join(dataRoot, part, filepath.FromSlash(containerRel))
	if _, err := os.Stat(containerPath); err != nil {
		t.Skipf("dados do FF13 ausentes: %v", err)
	}
	t.Setenv("FF_RESOURCES_DATA", dataRoot)
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	mods := servicetest.TempDir(t)
	t.Setenv("FF_RESOURCES_MODS", mods)

	svc := &ImageService{}
	containerRef := core.EncodeImageRef(core.ImageRef{
		Source:   "data",
		Path:     containerRel,
		Platform: core.ImagePlatformOf(containerRel),
	})
	nodes, err := svc.ListImageContainer(part, containerRef)
	if err != nil {
		t.Fatalf("ListImageContainer: %v", err)
	}
	var imageRef string
	for _, node := range nodes {
		if strings.EqualFold(node.Name, recordName) {
			imageRef = node.ImageRef
			break
		}
	}
	if imageRef == "" {
		t.Skipf("registro %s ausente no container", recordName)
	}

	ddsPath := filepath.Join(servicetest.TempDir(t), recordName+".dds")
	if err := svc.SaveImage(part, imageRef, "dds", ddsPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	dds, err := os.ReadFile(ddsPath)
	if err != nil {
		t.Fatal(err)
	}
	dds[200] ^= 0xFF
	if err := os.WriteFile(ddsPath, dds, 0o644); err != nil {
		t.Fatal(err)
	}

	opts := dto.ImageImportOptions{WriteMods: true, Variant: "u"}
	summary, err := svc.PreviewImportImagePair(part, containerPath, ddsPath, opts)
	if err != nil {
		t.Fatalf("PreviewImportImagePair: %v", err)
	}
	if !summary.Compatible {
		t.Fatalf("imagem incompatível: %+v", summary)
	}

	if _, err := svc.ImportImagePair(part, containerPath, ddsPath, opts); err != nil {
		t.Fatalf("ImportImagePair: %v", err)
	}
	payload := filepath.Join(mods, "steam", part+"_u", filepath.FromSlash(core.ImagePairPath(containerRel)))
	if _, err := os.Stat(payload); err != nil {
		t.Fatalf("payload não gravado em %s: %v", payload, err)
	}

	wrong := filepath.Join(servicetest.TempDir(t), "registro-errado.dds")
	if err := os.WriteFile(wrong, dds, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PreviewImportImagePair(part, containerPath, wrong, opts); err == nil {
		t.Fatal("esperava erro para DDS com nome de registro inexistente")
	} else if !strings.Contains(err.Error(), "registros:") {
		t.Fatalf("erro deveria listar registros disponíveis: %v", err)
	}
}
