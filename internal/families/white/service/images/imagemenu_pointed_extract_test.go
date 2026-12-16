package images

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
)

// TestListPointedImagesPairMissing: container apontado SEM o .imgb irmão é
// erro explícito nomeando o payload esperado — sem par, nenhum registro
// decodifica, e nada de fallback canônico.
func TestListPointedImagesPairMissing(t *testing.T) {
	work := servicetest.TempDir(t)
	container := filepath.Join(work, "veffs.us.win32.xfv")
	servicetest.WriteFile(t, container, []byte("WPD\x00dummy"))

	_, err := (ImageService{}).ListPointedImages(container)
	if err == nil {
		t.Fatal("esperava erro de par ausente")
	}
	if !strings.Contains(err.Error(), "payload do container não encontrado") ||
		!strings.Contains(err.Error(), "veffs.us.win32.imgb") {
		t.Fatalf("erro não nomeia o payload: %v", err)
	}
}

// TestListPointedImagesImgbRejected: .imgb apontado direto é recusado com
// erro explícito — payload de container não é imagem autônoma.
func TestListPointedImagesImgbRejected(t *testing.T) {
	work := servicetest.TempDir(t)
	payload := filepath.Join(work, "veffs.us.win32.imgb")
	servicetest.WriteFile(t, payload, []byte("dummy-payload"))

	_, err := (ImageService{}).ListPointedImages(payload)
	if err == nil {
		t.Fatal("esperava recusa de .imgb direto")
	}
	if !strings.Contains(err.Error(), "payload de container") {
		t.Fatalf("erro inesperado: %v", err)
	}
}

// TestPointedDirectDDS: imagem direta aponta, lista um item e extrai ao
// lado do arquivo, sem nenhuma raiz canônica configurada.
func TestPointedDirectDDS(t *testing.T) {
	t.Setenv("FF_RESOURCES_DATA", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_MODS", servicetest.TempDir(t))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	work := servicetest.TempDir(t)
	src := filepath.Join(work, "tex.dds")
	raw := []byte("DDS fake bytes (o caminho direto copia os bytes crus)")
	servicetest.WriteFile(t, src, raw)

	svc := &ImageService{}
	listing, err := svc.ListPointedImages(src)
	if err != nil {
		t.Fatalf("ListPointedImages: %v", err)
	}
	if !listing.Direct || len(listing.Items) != 1 {
		t.Fatalf("listing direto = %+v", listing)
	}
	wantDest := filepath.Join(work, "tex")
	if listing.Items[0].DestBase != wantDest {
		t.Fatalf("destBase = %q, esperado %q", listing.Items[0].DestBase, wantDest)
	}

	// Mesmo formato sobre imagem direta é identidade (o destino É a fonte):
	// recusa explícita e a fonte fica intacta.
	res, err := svc.ExtractPointedImages([]string{listing.Items[0].ID}, "dds", false)
	if err != nil {
		t.Fatalf("ExtractPointedImages: %v", err)
	}
	if len(res.Done) != 0 || len(res.Failed) != 1 || !strings.Contains(res.Failed[0], "próprio arquivo apontado") {
		t.Fatalf("extração identidade deveria ser recusada: %+v", res)
	}
	got, rerr := os.ReadFile(src)
	if rerr != nil {
		t.Fatalf("fonte ilegível depois da recusa: %v", rerr)
	}
	if string(got) != string(raw) {
		t.Fatal("fonte foi alterada pela extração recusada")
	}

	// Formato cruzado com bytes que não são DDS válido falha por item (não
	// é sucesso silencioso nem crash).
	res2, err := svc.ExtractPointedImages([]string{listing.Items[0].ID}, "png", false)
	if err != nil {
		t.Fatalf("extração png: %v", err)
	}
	if len(res2.Done) != 0 || len(res2.Failed) != 1 {
		t.Fatalf("png de fonte inválida deveria falhar por item: %+v", res2)
	}
}

// TestPointedContainerResidentReal: o container real do exemplo
// (vfx/menu/resident/resident/veffs.us.win32.xfv do part1) apontado numa
// pasta plana qualquer — sem partN no caminho e sem raízes canônicas —
// lista só imagens, extrai .dds+.png na pasta do container ao lado do
// binário e recusa a segunda extração sem confirmação. Skip sem fixture.
func TestPointedContainerResidentReal(t *testing.T) {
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
	if listing.TotalRecords == 0 {
		t.Fatal("totalRecords = 0")
	}
	wantDir := filepath.Join(work, "veffs.us.win32")
	if listing.DestDir != wantDir {
		t.Fatalf("destDir = %q, esperado %q", listing.DestDir, wantDir)
	}
	// Só imagens: todo item tem destBase dentro da pasta do container.
	for _, item := range listing.Items {
		if !strings.HasPrefix(item.DestBase, wantDir) {
			t.Fatalf("destBase fora da pasta do container: %s", item.DestBase)
		}
	}

	ids := make([]string, 0, len(listing.Items))
	for _, item := range listing.Items {
		ids = append(ids, item.ID)
	}
	res, err := svc.ExtractPointedImages(ids, "dds+png", false)
	if err != nil {
		t.Fatalf("ExtractPointedImages: %v", err)
	}
	if len(res.Failed) != 0 {
		t.Fatalf("extração falhou: %v", res.Failed[:min(3, len(res.Failed))])
	}
	if len(res.Done) != 2*len(ids) || res.Total != 2*len(ids) {
		t.Fatalf("done/total = %d/%d, esperado %d", len(res.Done), res.Total, 2*len(ids))
	}
	for _, done := range res.Done {
		raw, rerr := os.ReadFile(done)
		if rerr != nil {
			t.Fatalf("destino ilegível: %s: %v", done, rerr)
		}
		switch filepath.Ext(done) {
		case ".png":
			if len(raw) < 8 || string(raw[:8]) != "\x89PNG\r\n\x1a\n" {
				t.Fatalf("PNG inválido: %s", done)
			}
		case ".dds":
			if len(raw) < 4 || string(raw[:4]) != "DDS " {
				t.Fatalf("DDS inválido: %s", done)
			}
		default:
			t.Fatalf("extensão inesperada: %s", done)
		}
	}

	// Tudo-ou-nada: sem overwrite, nada é regravado.
	res2, err := svc.ExtractPointedImages(ids, "dds+png", false)
	if err != nil {
		t.Fatalf("segunda extração: %v", err)
	}
	if len(res2.Done) != 0 || len(res2.Failed) != res2.Total {
		t.Fatalf("segunda extração deveria colidir tudo: done=%d failed=%d total=%d",
			len(res2.Done), len(res2.Failed), res2.Total)
	}
}
