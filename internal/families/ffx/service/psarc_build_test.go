package services

// Testes do repack do PSARC na camada de serviço. Os caminhos de guarda não
// precisam de um archive real (o overlay ausente é o próprio cenário); o
// fluxo completo, que lê e grava GBs, fica no psarc_build_real_test.go,
// opt-in por FFX_PS4_ROOT.

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

// withEmptyInstall isola o estado global (raiz do jogo, plataforma, mods e
// overlay) num diretório vazio e restaura tudo no fim.
func withEmptyInstall(t *testing.T, platform common.Platform) string {
	t.Helper()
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

	root := t.TempDir()
	common.ClosePsarcArchive()
	common.SetCurrentPlatform(platform)
	common.SetCurrentGameVersion(common.GameVersionFFX)
	common.SetGameFilesRoot(root)
	common.SetModsRoot(filepath.Join(t.TempDir(), "mods"))
	common.SetModsEnabled(false)
	return root
}

func TestPreviewPsarcBuildWithoutOverlay(t *testing.T) {
	withEmptyInstall(t, common.PlatformPS4)
	svc := NewMetadataService(nil)

	preview, err := svc.PreviewPsarcBuild(common.GameVersionFFX)
	if err != nil {
		t.Fatalf("PreviewPsarcBuild: %v", err)
	}
	if preview.Active {
		t.Fatal("preview ativo sem nenhum PSARC aberto")
	}
	if len(preview.Errors) == 0 {
		t.Fatal("preview sem overlay deveria explicar o erro")
	}
	if preview.Platform != "ps4" {
		t.Fatalf("plataforma = %q, esperado ps4", preview.Platform)
	}
}

func TestBuildPsarcWithoutOverlayFails(t *testing.T) {
	withEmptyInstall(t, common.PlatformPS3)
	svc := NewMetadataService(nil)

	if _, err := svc.BuildPsarc(common.GameVersionFFX, "", false, false); err == nil {
		t.Fatal("BuildPsarc sem overlay deveria falhar")
	}
}

func TestPsarcBuildIgnoredFilesWithoutOverlayFails(t *testing.T) {
	withEmptyInstall(t, common.PlatformPS3)
	svc := NewMetadataService(nil)

	if _, err := svc.PsarcBuildIgnoredFiles(); err == nil {
		t.Fatal("PsarcBuildIgnoredFiles sem overlay deveria falhar")
	}
}

// TestBuildPsarcRejectsSteam confirma que o repack não existe fora dos
// consoles (o Steam usa .vbf, a árvore em disco é a fonte da verdade).
func TestBuildPsarcRejectsSteam(t *testing.T) {
	withEmptyInstall(t, common.PlatformSteam)
	if PsarcBuildAvailable() {
		t.Fatal("repack disponível na plataforma Steam")
	}
}

func TestInsideDir(t *testing.T) {
	root := filepath.Join(t.TempDir(), "game")
	out := filepath.Join(t.TempDir(), "repack")
	cases := []struct {
		name   string
		dir    string
		target string
		want   bool
	}{
		{"mesma pasta", root, root, true},
		{"subpasta", root, filepath.Join(root, "mods", "repack"), true},
		{"pasta irma", root, out, false},
		{"pai", root, filepath.Dir(root), false},
		{"prefixo parecido", root, root + "-outro", false},
		{"sem raiz", "", out, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := insideDir(tc.dir, tc.target); got != tc.want {
				t.Fatalf("insideDir(%q, %q) = %v, esperado %v", tc.dir, tc.target, got, tc.want)
			}
		})
	}
}

func TestModsContentPath(t *testing.T) {
	cases := []struct {
		rel  string
		want bool
	}{
		{"ffx_ps2/ffx/master/new_uspc/azit0300.bin", true},
		{"ffx_data/battle/bika00_10.dds.phyre", true},
		{"ffx-2_data/menu/tutorial.msb", true},
		{"FFX_PS2/FFX/MASTER/NEW_USPC/AZIT0300.BIN", true},
		{"exports/ffx/events.json", false},
		{"images/font/font_0_0.dds", false},
		{"translated/us/help.po", false},
	}
	for _, tc := range cases {
		if got := modsContentPath(tc.rel); got != tc.want {
			t.Fatalf("modsContentPath(%q) = %v, esperado %v", tc.rel, got, tc.want)
		}
	}
}

// TestPsarcBuildFilesSkipsArtifacts confirma que só a árvore do jogo entra no
// repack: exports/, translated/ e images/ são artefatos do app.
func TestPsarcBuildFilesSkipsArtifacts(t *testing.T) {
	withEmptyInstall(t, common.PlatformPS3)
	dir := common.ModsDirFor()
	if dir == "" {
		t.Fatal("ModsDirFor vazio")
	}
	game := filepath.Join(dir, "ffx_ps2", "ffx", "master")
	if err := os.MkdirAll(game, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(game, "azit0300.bin"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "exports"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "exports", "events.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	files, err := psarcBuildFiles()
	if err != nil {
		t.Fatalf("psarcBuildFiles: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("arquivos = %d, esperado 1 (%+v)", len(files), files)
	}
	if files[0].Rel != "ffx_ps2/ffx/master/azit0300.bin" {
		t.Fatalf("caminho relativo = %q", files[0].Rel)
	}
}
