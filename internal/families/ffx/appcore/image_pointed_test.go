package appcore

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/testdata/ffx/tempdir"
)

// samplePhyreApontado varre a árvore de fixtures do FFX atrás de um
// .dds.phyre real qualquer; sem nenhum, o teste aborta (skip).
func samplePhyreApontado(t *testing.T) string {
	t.Helper()
	root := useFFXRoot(t)
	found := ""
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".dds.phyre") {
			found = path
			return filepath.SkipAll
		}
		return nil
	})
	if found == "" {
		t.Skip("nenhum .dds.phyre nos fixtures do FFX")
	}
	return found
}

// TestPointedPhyreProbePreviewExtract: o fluxo apontado da tela do appmenu
// — probe só com bytes do phyre (plataforma do codec/formato/dimensões, sem
// versão do jogo), prévia PNG sob demanda e extração .dds+.png ao lado do
// container com colisão tudo-ou-nada por política.
func TestPointedPhyreProbePreviewExtract(t *testing.T) {
	src := samplePhyreApontado(t)
	work := tempdir.TempDir(t)
	copy := filepath.Join(work, filepath.Base(src))
	if err := copyFile(src, copy); err != nil {
		t.Fatal(err)
	}

	info, err := ProbePhyre(copy)
	if err != nil {
		t.Fatalf("ProbePhyre: %v", err)
	}
	if info.Platform == "" || info.Format == "" || info.Width == 0 || info.Height == 0 {
		t.Fatalf("probe sem retrato dos bytes: %+v", info)
	}
	if got := PointedPhyreDestBase(copy); !strings.HasPrefix(got, work) {
		t.Fatalf("destBase fora da pasta do phyre: %q", got)
	}

	pngData, _, err := PhyrePreviewPNG(copy)
	if err != nil {
		t.Fatalf("PhyrePreviewPNG: %v", err)
	}
	if !strings.HasPrefix(pngData, "data:image/png;base64,") {
		t.Fatal("prévia não é data URL PNG")
	}

	res, err := ExtractImages(context.Background(), ExtractImagesRequest{
		Phyres:    []string{copy},
		Formats:   []ImageArtifact{ImageDDS, ImagePNG},
		Collision: CollisionFail,
	})
	if err != nil {
		t.Fatalf("ExtractImages: %v", err)
	}
	if len(res.Outcomes) != 2 {
		t.Fatalf("outcomes = %d, esperado 2 (dds+png)", len(res.Outcomes))
	}
	for _, oc := range res.Outcomes {
		if oc.Status != StatusWritten {
			t.Fatalf("status = %v (%s)", oc.Status, oc.Reason)
		}
		if _, serr := os.Stat(oc.Output); serr != nil {
			t.Fatalf("destino não gravado ao lado do phyre: %s: %v", oc.Output, serr)
		}
		if filepath.Dir(oc.Output) != work {
			t.Fatalf("destino fora da pasta do phyre: %s", oc.Output)
		}
	}

	// Sem confirmação: tudo colide e nada é regravado.
	res2, err := ExtractImages(context.Background(), ExtractImagesRequest{
		Phyres:    []string{copy},
		Formats:   []ImageArtifact{ImageDDS, ImagePNG},
		Collision: CollisionFail,
	})
	if err != nil {
		t.Fatalf("segunda extração: %v", err)
	}
	for _, oc := range res2.Outcomes {
		if oc.Status != StatusCollision {
			t.Fatalf("esperava colisão, veio %v (%s)", oc.Status, oc.Reason)
		}
	}

	res3, err := ExtractImages(context.Background(), ExtractImagesRequest{
		Phyres:    []string{copy},
		Formats:   []ImageArtifact{ImageDDS, ImagePNG},
		Collision: CollisionOverwrite,
	})
	if err != nil {
		t.Fatalf("extração confirmada: %v", err)
	}
	for _, oc := range res3.Outcomes {
		if oc.Status != StatusOverwritten {
			t.Fatalf("esperava sobrescrito, veio %v (%s)", oc.Status, oc.Reason)
		}
	}
}
