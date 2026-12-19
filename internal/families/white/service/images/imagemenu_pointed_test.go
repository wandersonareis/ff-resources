package images

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
)

// TestExportImagesFromPointedPath cobre o "apontar e extrair" do menu nativo:
// o container está numa árvore de trabalho qualquer (aqui com mods duplicado
// e sem as raízes canônicas — FF_RESOURCES_DATA aponta para um diretório
// vazio) e a exportação tem que sair dos bytes do arquivo apontado e do
// .imgb irmão dele, para o layout canônico mods/exports/images/<rel> (sem
// variante de áudio, a raiz é a base).
func TestExportImagesFromPointedPath(t *testing.T) {
	steamRoot, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data", "steam"))
	if err != nil {
		t.Fatal(err)
	}
	const rel = "vfx/event/ev_ptaa_015/veffs.us.win32.xfv"
	srcContainer := filepath.Join(steamRoot, "part3", filepath.FromSlash(rel))
	srcPayload := filepath.Join(steamRoot, "part3", filepath.FromSlash(core.ImagePairPath(rel)))
	containerRaw, err := os.ReadFile(srcContainer)
	if err != nil {
		t.Skipf("container real ausente: %v", err)
	}
	payloadRaw, err := os.ReadFile(srcPayload)
	if err != nil {
		t.Skipf("payload real ausente: %v", err)
	}

	work := servicetest.TempDir(t)
	pointedDir := filepath.Join(work, "mods", "mods", "part3", filepath.FromSlash(filepath.Dir(rel)))
	servicetest.WriteFile(t, filepath.Join(pointedDir, filepath.Base(rel)), containerRaw)
	servicetest.WriteFile(t, filepath.Join(pointedDir, filepath.Base(srcPayload)), payloadRaw)
	pointed := filepath.Join(pointedDir, filepath.Base(rel))

	// Raízes canônicas vazias: nada pode vir de data/steam nem de mods/steam.
	t.Setenv("FF_RESOURCES_DATA", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	svc := &ImageService{}
	refs, err := svc.ListImageRefsFromPath("part3", pointed)
	if err != nil {
		t.Fatalf("ListImageRefsFromPath(apontado): %v", err)
	}
	if len(refs) == 0 {
		t.Fatal("nenhuma imagem listada no container apontado")
	}
	leaf, err := core.DecodeImageRef(refs[0])
	if err != nil {
		t.Fatal(err)
	}
	if leaf.Disk != pointed || leaf.Path != rel {
		t.Fatalf("folha disk/path = %q/%q, quer o apontado e %q", leaf.Disk, leaf.Path, rel)
	}

	res, err := svc.ExportImages("part3", refs, "png", "")
	if err != nil {
		t.Fatalf("ExportImages(apontado): %v", err)
	}
	if len(res.Failed) > 0 {
		t.Fatalf("export falhou: %v", res.Failed)
	}
	if len(res.Done) != len(refs) {
		t.Fatalf("done = %d, quer %d", len(res.Done), len(refs))
	}
	for _, done := range res.Done {
		if !strings.Contains(filepath.ToSlash(done), "/exports/images/"+rel+"/") {
			t.Fatalf("export fora do layout canônico: %s", done)
		}
		png, rerr := os.ReadFile(done)
		if rerr != nil {
			t.Fatal(rerr)
		}
		if len(png) < 8 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
			t.Fatalf("PNG inválido em %s", done)
		}
	}
}
