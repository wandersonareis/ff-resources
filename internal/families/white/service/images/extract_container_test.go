package images

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
)

// TestExtractImageSelectionExpandsContainer cobre o Exportar da árvore sobre
// um container SEM marcação: a ref do container (sem registro) é expandida
// para as folhas antes de extrair — decodificar o container direto falharia
// para qualquer extensão (.xfv WPD e .xgr inclusive). Skips sem os dados.
func TestExtractImageSelectionExpandsContainer(t *testing.T) {
	dataRoot, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data", "steam"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		part    string
		rel     string
		extName string
	}{
		{"part1", "vfx/menu/resident/resident/veffs.us.win32.xfv", "xfv"},
		{"part3", "gui/resident/title0.win32.xgr", "xgr"},
	}
	for _, tc := range cases {
		t.Run(tc.extName, func(t *testing.T) {
			containerPath := filepath.Join(dataRoot, tc.part, filepath.FromSlash(tc.rel))
			if _, err := os.Stat(containerPath); err != nil {
				t.Skipf("dados do FF13 ausentes: %v", err)
			}
			t.Setenv("FF_RESOURCES_DATA", dataRoot)
			t.Setenv("FF_RESOURCES_GAME_ROOT", "")
			t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))

			svc := &ImageService{}
			containerRef := core.EncodeImageRef(core.ImageRef{
				Source:   "data",
				Path:     tc.rel,
				Platform: core.ImagePlatformOf(tc.rel),
			})
			nodes, err := svc.ListImageContainer(tc.part, containerRef)
			if err != nil {
				t.Fatalf("ListImageContainer: %v", err)
			}
			var leafRefs []string
			for _, node := range nodes {
				if node.Kind == "image" && node.ImageRef != "" {
					leafRefs = append(leafRefs, node.ImageRef)
				}
			}
			if len(leafRefs) == 0 {
				t.Skipf("container %s sem registros de imagem", tc.rel)
			}

			dest := servicetest.TempDir(t)
			res, err := svc.ExtractImageSelection(tc.part, []string{containerRef}, dest)
			if err != nil {
				t.Fatalf("ExtractImageSelection(container): %v", err)
			}
			if res.Total != len(leafRefs) || len(res.Done) != len(leafRefs) || len(res.Failed) != 0 {
				t.Fatalf("container %s: total=%d done=%d failed=%v, esperava %d folhas",
					tc.rel, res.Total, len(res.Done), res.Failed, len(leafRefs))
			}
			// A saída da primeira folha existe no layout canônico.
			r, err := core.DecodeImageRef(leafRefs[0])
			if err != nil {
				t.Fatalf("DecodeImageRef(folha): %v", err)
			}
			rel, err := imageExportRelative(config.LoadEnv(), tc.part, r)
			if err != nil {
				t.Fatalf("imageExportRelative: %v", err)
			}
			ddsPath := filepath.Join(dest, filepath.FromSlash(rel)+".dds")
			if _, err := os.Stat(ddsPath); err != nil {
				t.Fatalf("DDS da folha não gravado (%s): %v", ddsPath, err)
			}

			// Container + folha duplicada não extraem em dobro.
			dest2 := servicetest.TempDir(t)
			res2, err := svc.ExtractImageSelection(tc.part, []string{containerRef, leafRefs[0]}, dest2)
			if err != nil {
				t.Fatalf("ExtractImageSelection(container+folha): %v", err)
			}
			if res2.Total != len(leafRefs) || len(res2.Done) != len(leafRefs) {
				t.Fatalf("dedup: total=%d done=%d, esperava %d", res2.Total, len(res2.Done), len(leafRefs))
			}
		})
	}
}
