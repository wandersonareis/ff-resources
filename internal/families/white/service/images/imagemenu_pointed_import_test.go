package images

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
)

// fakeDDS monta um header DDS mínimo que o imagery.ParseDDSHeader aceita
// (magia + dimensões + FourCC DXT1 + contagem de mips) — sem payload
// decodificável: a importação DIRETA grava os bytes crus (não decodifica),
// então o header basta para a validação de formato/dimensões/mipmaps.
func fakeDDS(t *testing.T, width, height uint32) []byte {
	t.Helper()
	b := make([]byte, 128)
	copy(b[0:4], "DDS ")
	binary.LittleEndian.PutUint32(b[12:], height)
	binary.LittleEndian.PutUint32(b[16:], width)
	binary.LittleEndian.PutUint32(b[28:], 1)          // dwMipMapCount (a base conta como mip)
	binary.LittleEndian.PutUint32(b[80:], 0x4)        // DDPF_FOURCC
	binary.LittleEndian.PutUint32(b[84:], 0x31545844) // "DXT1"
	return b
}

// TestPointedImportDirectDDS: imagem direta apontada + .dds com o MESMO
// header valida e grava em imported/<basename> ao lado; dimensões divergentes
// são recusa POR PAR (nada é gravado) e a fonte nunca é tocada.
func TestPointedImportDirectDDS(t *testing.T) {
	t.Setenv("FF_RESOURCES_DATA", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	work := servicetest.TempDir(t)
	src := filepath.Join(work, "tex.dds")
	servicetest.WriteFile(t, src, fakeDDS(t, 64, 64))

	svc := &ImageService{}
	listing, err := svc.ListPointedImages(src)
	if err != nil {
		t.Fatalf("ListPointedImages: %v", err)
	}
	if len(listing.Items) != 1 {
		t.Fatalf("listing direto = %+v", listing)
	}

	dds := filepath.Join(work, "editado.dds")
	servicetest.WriteFile(t, dds, fakeDDS(t, 64, 64))

	res, err := svc.ImportPointedImages([]PointedImportPair{{ItemID: listing.Items[0].ID, DDSPath: dds}})
	if err != nil {
		t.Fatalf("ImportPointedImages: %v", err)
	}
	if len(res.Done) != 1 || len(res.Failed) != 0 {
		t.Fatalf("import direto = %+v", res)
	}
	wantDest := filepath.Join(work, "imported", "tex.dds")
	if res.Done[0] != wantDest {
		t.Fatalf("destino = %q, esperado %q", res.Done[0], wantDest)
	}
	got, rerr := os.ReadFile(wantDest)
	if rerr != nil {
		t.Fatalf("destino não gravado: %v", rerr)
	}
	if string(got) != string(fakeDDS(t, 64, 64)) {
		t.Fatal("conteúdo gravado não é o .dds escolhido")
	}
	// A fonte fica intacta (o import aponta para imported/, nunca por cima).
	srcGot, _ := os.ReadFile(src)
	if string(srcGot) != string(fakeDDS(t, 64, 64)) {
		t.Fatal("a fonte foi alterada pela importação")
	}

	// Dimensões divergentes: recusa por par, nada gravado.
	ddsBad := filepath.Join(work, "errado.dds")
	servicetest.WriteFile(t, ddsBad, fakeDDS(t, 128, 128))
	res2, err := svc.ImportPointedImages([]PointedImportPair{{ItemID: listing.Items[0].ID, DDSPath: ddsBad}})
	if err != nil {
		t.Fatalf("ImportPointedImages (divergente): %v", err)
	}
	if len(res2.Done) != 0 || len(res2.Failed) != 1 || !strings.Contains(res2.Failed[0], "dimensões") {
		t.Fatalf("divergência deveria ser recusada nomeando as dimensões: %+v", res2)
	}
}

// TestPointedImportContainerReal: container REAL apontado numa pasta plana
// qualquer — o .dds extraído do próprio container (round-trip: mesmas
// dimensões/formato/mips) é reimportado e o PAR completo sai em imported/:
// a tabela cópia idêntica (GTEX/tabela de mips não mudam) e o .imgb remendado
// (win32: o patch reproduz os bytes originais). Skip sem fixture.
func TestPointedImportContainerReal(t *testing.T) {
	steamRoot, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data", "steam"))
	if err != nil {
		t.Fatal(err)
	}
	const rel = "vfx/menu/resident/resident/veffs.us.win32.xfv"
	srcContainer := filepath.Join(steamRoot, "part1", filepath.FromSlash(rel))
	srcPayload := filepath.Join(steamRoot, "part1", filepath.FromSlash(core.ImagePairPath(rel)))
	containerRaw, err := os.ReadFile(srcContainer)
	if err != nil {
		t.Skipf("container real ausente: %v", err)
	}
	payloadRaw, err := os.ReadFile(srcPayload)
	if err != nil {
		t.Skipf("payload real ausente: %v", err)
	}

	work := servicetest.TempDir(t)
	servicetest.WriteFile(t, filepath.Join(work, filepath.Base(srcContainer)), containerRaw)
	servicetest.WriteFile(t, filepath.Join(work, filepath.Base(srcPayload)), payloadRaw)
	pointed := filepath.Join(work, filepath.Base(srcContainer))

	t.Setenv("FF_RESOURCES_DATA", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	svc := &ImageService{}
	listing, err := svc.ListPointedImages(pointed)
	if err != nil {
		t.Fatalf("ListPointedImages: %v", err)
	}
	if len(listing.Items) == 0 {
		t.Fatal("nenhuma imagem listada no container apontado")
	}

	// Round-trip: o .dds exportado do container é a fonte de import (o header
	// bate com o GTEX por construção do export).
	ext, err := svc.ExtractPointedImages([]string{listing.Items[0].ID}, "dds", false)
	if err != nil {
		t.Fatalf("ExtractPointedImages: %v", err)
	}
	if len(ext.Done) != 1 {
		t.Fatalf("extração do round-trip = %+v", ext)
	}

	res, err := svc.ImportPointedImages([]PointedImportPair{
		{ItemID: listing.Items[0].ID, DDSPath: ext.Done[0]},
	})
	if err != nil {
		t.Fatalf("ImportPointedImages: %v", err)
	}
	if len(res.Failed) != 0 {
		t.Fatalf("import do round-trip falhou: %+v", res)
	}
	// Um par completo por payload tocado: tabela + .imgb em imported/.
	importedTable := filepath.Join(work, "imported", filepath.Base(srcContainer))
	importedPayload := filepath.Join(work, "imported", filepath.Base(srcPayload))
	if len(res.Done) != 2 || res.Done[0] != importedTable || res.Done[1] != importedPayload {
		t.Fatalf("done = %v, esperado o par em imported/", res.Done)
	}

	// A tabela é copiada SEM alteração (só o payload muda).
	tableGot, err := os.ReadFile(importedTable)
	if err != nil {
		t.Fatalf("tabela importada ausente: %v", err)
	}
	if string(tableGot) != string(containerRaw) {
		t.Fatal("tabela importada deveria ser idêntica à apontada")
	}
	// win32: o patch reproduz os bytes originais do payload.
	payloadGot, err := os.ReadFile(importedPayload)
	if err != nil {
		t.Fatalf("payload importado ausente: %v", err)
	}
	if string(payloadGot) != string(payloadRaw) {
		t.Fatal("payload importado difere do original no round-trip win32")
	}
	// A fonte continua intacta.
	if _, err := os.Stat(srcContainer); err != nil {
		t.Fatalf("fonte alterada: %v", err)
	}
}

// TestPointedImageIdenticalRoundTrip: o comparador de conteúdo idêntico casa
// o .dds extraído do próprio container apontado (round-trip — a mesma régua
// do payloadMatches do import do app) e recusa um payload adulterado.
// Skip sem fixture.
func TestPointedImageIdenticalRoundTrip(t *testing.T) {
	steamRoot, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data", "steam"))
	if err != nil {
		t.Fatal(err)
	}
	const rel = "vfx/menu/resident/resident/veffs.us.win32.xfv"
	srcContainer := filepath.Join(steamRoot, "part1", filepath.FromSlash(rel))
	srcPayload := filepath.Join(steamRoot, "part1", filepath.FromSlash(core.ImagePairPath(rel)))
	containerRaw, err := os.ReadFile(srcContainer)
	if err != nil {
		t.Skipf("container real ausente: %v", err)
	}
	payloadRaw, err := os.ReadFile(srcPayload)
	if err != nil {
		t.Skipf("payload real ausente: %v", err)
	}

	work := servicetest.TempDir(t)
	servicetest.WriteFile(t, filepath.Join(work, filepath.Base(srcContainer)), containerRaw)
	servicetest.WriteFile(t, filepath.Join(work, filepath.Base(srcPayload)), payloadRaw)
	pointed := filepath.Join(work, filepath.Base(srcContainer))

	t.Setenv("FF_RESOURCES_DATA", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	svc := &ImageService{}
	listing, err := svc.ListPointedImages(pointed)
	if err != nil {
		t.Fatalf("ListPointedImages: %v", err)
	}
	if len(listing.Items) == 0 {
		t.Fatal("nenhuma imagem listada no container apontado")
	}
	ext, err := svc.ExtractPointedImages([]string{listing.Items[0].ID}, "dds", false)
	if err != nil {
		t.Fatalf("ExtractPointedImages: %v", err)
	}
	if len(ext.Done) != 1 {
		t.Fatalf("extração do round-trip = %+v", ext)
	}

	identical, err := svc.PointedImageIdentical(listing.Items[0].ID, ext.Done[0])
	if err != nil {
		t.Fatalf("PointedImageIdentical (round-trip): %v", err)
	}
	if !identical {
		t.Fatal("o .dds extraído do próprio container deveria ser idêntico")
	}

	// Payload adulterado (um byte trocado): não é idêntico.
	raw, err := os.ReadFile(ext.Done[0])
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xFF
	bad := filepath.Join(work, "adulterado.dds")
	servicetest.WriteFile(t, bad, raw)
	identicalBad, err := svc.PointedImageIdentical(listing.Items[0].ID, bad)
	if err != nil {
		t.Fatalf("PointedImageIdentical (adulterado): %v", err)
	}
	if identicalBad {
		t.Fatal("payload adulterado não deveria ser idêntico")
	}
}

// TestPointedImportContainerBatchSinglePair: dois registros do MESMO
// container remendam o MESMO .imgb — a gravação do par completo acontece UMA
// vez (2 arquivos em imported/), não uma por registro.
func TestPointedImportContainerBatchSinglePair(t *testing.T) {
	steamRoot, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "apps", "ff13", "bin", "data", "steam"))
	if err != nil {
		t.Fatal(err)
	}
	const rel = "vfx/menu/resident/resident/veffs.us.win32.xfv"
	srcContainer := filepath.Join(steamRoot, "part1", filepath.FromSlash(rel))
	srcPayload := filepath.Join(steamRoot, "part1", filepath.FromSlash(core.ImagePairPath(rel)))
	containerRaw, err := os.ReadFile(srcContainer)
	if err != nil {
		t.Skipf("container real ausente: %v", err)
	}
	payloadRaw, err := os.ReadFile(srcPayload)
	if err != nil {
		t.Skipf("payload real ausente: %v", err)
	}

	work := servicetest.TempDir(t)
	servicetest.WriteFile(t, filepath.Join(work, filepath.Base(srcContainer)), containerRaw)
	servicetest.WriteFile(t, filepath.Join(work, filepath.Base(srcPayload)), payloadRaw)
	pointed := filepath.Join(work, filepath.Base(srcContainer))

	t.Setenv("FF_RESOURCES_DATA", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	svc := &ImageService{}
	listing, err := svc.ListPointedImages(pointed)
	if err != nil {
		t.Fatalf("ListPointedImages: %v", err)
	}
	if len(listing.Items) < 2 {
		t.Skipf("fixture com %d registros (esperava >= 2 para o lote)", len(listing.Items))
	}

	ids := []string{listing.Items[0].ID, listing.Items[1].ID}
	ext, err := svc.ExtractPointedImages(ids, "dds", false)
	if err != nil {
		t.Fatalf("ExtractPointedImages: %v", err)
	}
	if len(ext.Done) != 2 {
		t.Fatalf("extração do lote = %+v", ext)
	}

	res, err := svc.ImportPointedImages([]PointedImportPair{
		{ItemID: ids[0], DDSPath: ext.Done[0]},
		{ItemID: ids[1], DDSPath: ext.Done[1]},
	})
	if err != nil {
		t.Fatalf("ImportPointedImages: %v", err)
	}
	if len(res.Failed) != 0 {
		t.Fatalf("lote falhou: %+v", res)
	}
	if len(res.Done) != 2 {
		t.Fatalf("done = %v, esperado UM par (tabela+payload) para o lote", res.Done)
	}
}
