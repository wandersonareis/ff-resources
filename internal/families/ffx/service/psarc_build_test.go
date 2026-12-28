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

// withEmptyInstall cria um Env com raiz, mods e overlay vazios.
func withEmptyInstall(t *testing.T, platform common.Platform) (*common.Env, string) {
	t.Helper()
	root := t.TempDir()
	env := common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    platform,
		Version:     common.GameVersionFFX,
		ModsEnabled: false,
		ModsRoot:    filepath.Join(t.TempDir(), "mods"),
	})
	return env, root
}

func TestPreviewPsarcBuildWithoutOverlay(t *testing.T) {
	env, _ := withEmptyInstall(t, common.PlatformPS4)
	svc := NewMetadataServiceForEnv(env, nil)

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
	env, _ := withEmptyInstall(t, common.PlatformPS3)
	svc := NewMetadataServiceForEnv(env, nil)

	if _, err := svc.BuildPsarc(common.GameVersionFFX, "", false, false); err == nil {
		t.Fatal("BuildPsarc sem overlay deveria falhar")
	}
}

func TestPsarcBuildIgnoredFilesWithoutOverlayFails(t *testing.T) {
	env, _ := withEmptyInstall(t, common.PlatformPS3)
	svc := NewMetadataServiceForEnv(env, nil)

	if _, err := svc.PsarcBuildIgnoredFiles(); err == nil {
		t.Fatal("PsarcBuildIgnoredFiles sem overlay deveria falhar")
	}
}

// TestBuildPsarcRejectsSteam confirma que o repack não existe fora dos
// consoles (o Steam usa .vbf, a árvore em disco é a fonte da verdade).
func TestBuildPsarcRejectsSteam(t *testing.T) {
	env, _ := withEmptyInstall(t, common.PlatformSteam)
	if PsarcBuildAvailable(env) {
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
	env, _ := withEmptyInstall(t, common.PlatformPS3)
	dir := env.ModsDirFor()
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

	files, err := psarcBuildFiles(env)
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
