package appcore

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/ddsphyre"
	"ffresources/testdata/ffx/tempdir"
)

// TestPointedPhyreImportImportedFolder: o fluxo apontado de import da tela
// "Importar imagens" do appmenu — o .dds extraído do phyre (round-trip:
// mesmo formato/dimensões/mips) passa na validação (ValidateDDSForPhyre), é
// empacotado sobre o container APONTADO (PackDDS) e sai em
// imported/<basename> ao lado dele; reimportar sobrescreve (a pasta é
// reaproveitável por design) e dimensões divergentes são recusada SEM gravação.
// Skip sem fixture.
func TestPointedPhyreImportImportedFolder(t *testing.T) {
	src := samplePhyreApontado(t)
	work := tempdir.TempDir(t)
	pointed := filepath.Join(work, filepath.Base(src))
	if err := copyFile(src, pointed); err != nil {
		t.Fatal(err)
	}

	texture, err := ddsphyre.ParseFile(pointed)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	ddsRaw, err := texture.ExtractToDDS()
	if err != nil {
		t.Fatalf("ExtractToDDS: %v", err)
	}
	dds := filepath.Join(work, "editado.dds")
	if err := os.WriteFile(dds, ddsRaw, 0o644); err != nil {
		t.Fatal(err)
	}

	// A validação (formato/dimensões/mips) passa para o par round-trip.
	if err := ValidateDDSForPhyre(pointed, ddsRaw); err != nil {
		t.Fatalf("ValidateDDSForPhyre (round-trip): %v", err)
	}

	// A prévia do .dds escolhido (box direito) sai como data URL com o
	// retrato do header.
	pngData, info, err := PreviewDDSFile(dds)
	if err != nil {
		t.Fatalf("PreviewDDSFile: %v", err)
	}
	if !strings.HasPrefix(pngData, "data:image/png;base64,") {
		t.Fatal("prévia do DDS não é data URL PNG")
	}
	if info.Format != texture.Format || info.Width != texture.Width || info.Height != texture.Height {
		t.Fatalf("retrato do DDS = %+v, phyre = %+v", info, texture)
	}

	res, err := ImportImageFile(context.Background(), ImportImageRequest{
		DDS:       dds,
		Phyres:    []string{pointed},
		Collision: CollisionOverwrite,
	})
	if err != nil {
		t.Fatalf("ImportImageFile: %v", err)
	}
	if len(res.Outcomes) != 1 {
		t.Fatalf("outcomes = %d, esperado 1", len(res.Outcomes))
	}
	oc := res.Outcomes[0]
	if oc.Status != StatusWritten {
		t.Fatalf("status = %v (%s)", oc.Status, oc.Reason)
	}
	wantDest := filepath.Join(work, "imported", filepath.Base(pointed))
	if oc.Output != wantDest {
		t.Fatalf("destino = %q, esperado %q", oc.Output, wantDest)
	}
	if _, err := os.Stat(wantDest); err != nil {
		t.Fatalf("destino não gravado: %v", err)
	}

	// Reimportar sobrescreve — imported/ é reaproveitado para a mesma origem.
	res2, err := ImportImageFile(context.Background(), ImportImageRequest{
		DDS:       dds,
		Phyres:    []string{pointed},
		Collision: CollisionOverwrite,
	})
	if err != nil {
		t.Fatalf("ImportImageFile (reimportação): %v", err)
	}
	if len(res2.Outcomes) != 1 || res2.Outcomes[0].Status != StatusOverwritten {
		t.Fatalf("reimportação deveria sobrescrever: %+v", res2.Outcomes)
	}

	// Dimensões divergentes: recusa nomeando as dimensões, nada é gravado.
	bad := append([]byte(nil), ddsRaw...)
	binary.LittleEndian.PutUint32(bad[16:], texture.Width+1)
	verr := ValidateDDSForPhyre(pointed, bad)
	if verr == nil || !strings.Contains(verr.Error(), "dimensões") {
		t.Fatalf("divergência de dimensões deveria ser recusada: %v", verr)
	}

	// DDS vazio: erro explícito (nada é empacotado).
	if _, err := ImportImageFile(context.Background(), ImportImageRequest{
		DDS:    "",
		Phyres: []string{pointed},
	}); err == nil {
		t.Fatal("DDS vazio deveria ser erro")
	}

	// A fonte fica intacta (o import aponta para imported/, nunca por cima).
	if _, err := os.Stat(pointed); err != nil {
		t.Fatalf("fonte alterada: %v", err)
	}
}

// TestPhyreDDSIdentical: o comparador de conteúdo idêntico (a régua do
// índice de cópias do app — PayloadHash) casa o .dds extraído do próprio
// phyre (round-trip) e recusa um payload adulterado; incompatível volta
// false sem erro (aviso advisory, não erro). Skip sem fixture.
func TestPhyreDDSIdentical(t *testing.T) {
	src := samplePhyreApontado(t)
	work := tempdir.TempDir(t)
	pointed := filepath.Join(work, filepath.Base(src))
	if err := copyFile(src, pointed); err != nil {
		t.Fatal(err)
	}

	texture, err := ddsphyre.ParseFile(pointed)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	ddsRaw, err := texture.ExtractToDDS()
	if err != nil {
		t.Fatalf("ExtractToDDS: %v", err)
	}

	identical, err := PhyreDDSIdentical(pointed, ddsRaw)
	if err != nil {
		t.Fatalf("PhyreDDSIdentical (round-trip): %v", err)
	}
	if !identical {
		t.Fatal("o .dds extraído do próprio phyre deveria ser idêntico")
	}

	// Payload adulterado (um byte trocado): não é idêntico.
	bad := append([]byte(nil), ddsRaw...)
	bad[len(bad)-1] ^= 0xFF
	identicalBad, err := PhyreDDSIdentical(pointed, bad)
	if err != nil {
		t.Fatalf("PhyreDDSIdentical (adulterado): %v", err)
	}
	if identicalBad {
		t.Fatal("payload adulterado não deveria ser idêntico")
	}

	// Incompatível (dimensões trocadas no header): false sem erro.
	dims := append([]byte(nil), ddsRaw...)
	binary.LittleEndian.PutUint32(dims[16:], texture.Width+1)
	identicalDims, err := PhyreDDSIdentical(pointed, dims)
	if err != nil {
		t.Fatalf("PhyreDDSIdentical (incompatível) não deveria dar erro: %v", err)
	}
	if identicalDims {
		t.Fatal("incompatível não deveria contar como idêntico")
	}
}
