package services

// Aceite do repack na camada de serviço, contra o dump REAL do PS4: o caminho
// completo (preview → build só das partes alteradas → releitura da saída).
//
//	FFX_PS4_ROOT="D:\...\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE" \
//	  go test ./internal/families/ffx/service -run TestPsarcBuildReal -count=1
//
// Só as partes ALTERADAS são gravadas (OnlyChanged), então o teste escreve o
// tamanho de uma parte pequena do FFX-2, não os 20 GB do conjunto.

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
)

// psarcBuildTestEntry escolhe uma entrada pequena que caiba na árvore do mods
// (ffx_ps2/ffx_data/ffx-2_data) e cujo DONO no conjunto seja a própria parte
// (uma entrada repetida em P1 seria reescrita lá, não na parte escolhida).
// As partes são tentadas da menor para a maior: o teste grava o tamanho de uma
// parte, não o conjunto inteiro.
func psarcBuildTestEntry(t *testing.T, set *psarc.Set) (part *psarc.Archive, name string, size uint64) {
	t.Helper()
	parts := make([]*psarc.Archive, 0, len(set.Archives()))
	sizes := make(map[string]int64, len(parts))
	for _, a := range set.Archives() {
		st, err := os.Stat(a.Path())
		if err != nil || st.Size() == 0 {
			continue
		}
		parts = append(parts, a)
		sizes[a.Path()] = st.Size()
	}
	if len(parts) == 0 {
		t.Skip("nenhuma parte utilizável no conjunto")
	}
	sort.Slice(parts, func(i, j int) bool { return sizes[parts[i].Path()] < sizes[parts[j].Path()] })

	for _, a := range parts {
		for i := 1; i < len(a.Entries); i++ {
			e := a.Entries[i]
			if e.Size < 16 || e.Size > 128<<10 {
				continue
			}
			rel := strings.TrimPrefix(filepath.ToSlash(e.Name), "/")
			if !modsContentPath(rel) {
				continue
			}
			if owner, _, ok := set.Owner(rel); ok && strings.EqualFold(owner.Path(), a.Path()) {
				return a, rel, e.Size
			}
		}
	}
	t.Skip("nenhuma entrada pequena da árvore do jogo é dona da própria parte")
	return nil, "", 0
}

func TestPsarcBuildReal(t *testing.T) {
	root := strings.TrimSpace(os.Getenv("FFX_PS4_ROOT"))
	if root == "" {
		t.Skip("FFX_PS4_ROOT não definido")
	}
	if _, err := os.Stat(root); err != nil {
		t.Skipf("FFX_PS4_ROOT inacessível: %v", err)
	}
	if testing.Short() {
		t.Skip("teste lento (grava uma parte do conjunto)")
	}

	prevRoot := common.GameFilesRoot
	prevMods := common.ModsRoot()
	prevPlatform := common.CurrentPlatform()
	prevVersion := common.CurrentGameVersion()
	prevDisable := common.DisableMods
	t.Cleanup(func() {
		common.ClosePsarcArchive()
		common.SetGameFilesRoot(prevRoot)
		common.SetModsRoot(prevMods)
		common.SetCurrentPlatform(prevPlatform)
		common.SetCurrentGameVersion(prevVersion)
		common.SetModsEnabled(!prevDisable)
	})

	mods := filepath.Join(t.TempDir(), "mods")
	common.ClosePsarcArchive()
	common.SetCurrentPlatform(common.PlatformPS4)
	common.SetCurrentGameVersion(common.GameVersionFFX2)
	common.SetGameFilesRoot(root)
	common.SetModsRoot(mods)
	common.SetModsEnabled(false)
	common.ReopenPsarcForRoot(root, common.GameVersionFFX2)

	set := common.ActivePsarc()
	if set == nil {
		t.Fatalf("nenhum PSARC aberto em %s", root)
	}
	if set.Parts() < 2 {
		t.Fatalf("partes abertas = %d (esperado o conjunto FFX-2)", set.Parts())
	}

	part, rel, size := psarcBuildTestEntry(t, set)
	replacement := bytes.Repeat([]byte("texto traduzido;"), int(size/16)+64)
	dest := filepath.Join(mods, "ps4", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(dest, replacement, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	svc := NewMetadataService(nil)

	preview, err := svc.PreviewPsarcBuild(common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("PreviewPsarcBuild: %v", err)
	}
	if !preview.Active || preview.Files != 1 {
		t.Fatalf("preview: ativo=%v files=%d (esperado 1)", preview.Active, preview.Files)
	}
	if preview.IgnoredCount != 0 {
		t.Fatalf("arquivo do mods sem contraparte: %v", preview.Ignored)
	}
	owner := ""
	for _, p := range preview.Parts {
		if p.Replaced > 0 {
			owner = p.Path
		}
	}
	if !strings.EqualFold(owner, part.Path()) {
		t.Fatalf("parte a reescrever = %q, esperado %q", owner, part.Path())
	}
	if preview.BytesComplete <= preview.BytesChanged {
		t.Fatalf("estimativas incoerentes: completo=%d alteradas=%d",
			preview.BytesComplete, preview.BytesChanged)
	}

	outDir := filepath.Join(t.TempDir(), "repack")
	res, err := svc.BuildPsarcWithOptions(common.GameVersionFFX2, outDir, common.PsarcBuildOptions{
		OnlyChanged: true,
		Verify:      true,
		DeepVerify:  true,
	})
	if err != nil {
		t.Fatalf("BuildPsarcWithOptions: %v", err)
	}
	if res.Replaced != 1 || len(res.Parts) != 1 {
		t.Fatalf("resultado = %+v (esperado 1 entrada em 1 parte)", res)
	}
	if len(res.Copied) != 0 {
		t.Fatalf("copiou partes com só-alteradas: %v", res.Copied)
	}

	out := filepath.Join(outDir, filepath.Base(part.Path()))
	built, err := psarc.Open(out)
	if err != nil {
		t.Fatalf("abrindo a saída %s: %v", out, err)
	}
	defer built.Close()
	got, err := built.Read(rel)
	if err != nil {
		t.Fatalf("lendo %s da saída: %v", rel, err)
	}
	if !bytes.Equal(got, replacement) {
		t.Fatalf("conteúdo da entrada substituída difere (%d bytes)", len(got))
	}
	if rep := psarc.InspectLayout(built); !rep.OK() {
		t.Fatalf("layout da saída divergente: %v", rep.Issues)
	}
}
