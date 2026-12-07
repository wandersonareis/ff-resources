package filelist

import (
	"os"
	"path/filepath"
	"testing"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/service/servicetest"
)

// instalação sintética do part1: filelist V1 (sem criptografia) e white bin
// com tamanho suficiente para a única entrada apontar dentro.
func writePart1Install(t *testing.T, binSize int) string {
	t.Helper()
	root := servicetest.TempDir(t)
	sys := filepath.Join(root, "white_data", "sys")
	if err := os.MkdirAll(sys, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	coll := &fl.Collection{
		GameCode: fl.GameFF131,
		Chunks: []fl.Chunk{{
			ID: 1,
			Entries: []fl.Entry{{
				FileInfo: "0:10:10:txtres/resident/book/txtres_us.ztr",
			}},
		}},
	}
	data, err := coll.Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sys, "filelistu.win32.bin"), data, 0o644); err != nil {
		t.Fatalf("filelist: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sys, "white_imgu.win32.bin"), make([]byte, binSize), 0o644); err != nil {
		t.Fatalf("white bin: %v", err)
	}
	return root
}

// Raiz vazia NÃO é erro: a instalação do jogo é opcional.
func TestValidateGameRootEmptyIsOK(t *testing.T) {
	cfgPath := filepath.Join(servicetest.TempDir(t), "ff13.config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"roots":{}}`), 0o644); err != nil {
		t.Fatalf("config: %v", err)
	}
	t.Setenv(appconfig.EnvPath, cfgPath)
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")

	got := FilelistService{}.ValidateGameRoot("part1")
	if got.Configured {
		t.Fatalf("raiz vazia marcada como configurada: %+v", got)
	}
	if !got.OK || len(got.Errors) != 0 {
		t.Fatalf("raiz vazia deveria ser ok: %+v", got)
	}
}

// A raiz certa com o PAR DE TEXTO válido passa; trocar/truncar o white bin
// falha (as entradas do filelist deixam de caber).
func TestValidateGameRootChecksTextPair(t *testing.T) {
	root := writePart1Install(t, 16)
	t.Setenv("FF_RESOURCES_GAME_ROOT", root)

	var svc FilelistService
	got := svc.ValidateGameRoot("part1")
	if !got.Configured || !got.OK {
		t.Fatalf("instalação válida recusada: %+v", got)
	}

	// white bin menor que a entrada do filelist: par inválido.
	if err := os.WriteFile(filepath.Join(root, "white_data", "sys", "white_imgu.win32.bin"), make([]byte, 5), 0o644); err != nil {
		t.Fatalf("truncando bin: %v", err)
	}
	got = svc.ValidateGameRoot("part1")
	if got.OK {
		t.Fatalf("white bin truncado deveria falhar: %+v", got)
	}
	if len(got.Errors) == 0 {
		t.Fatal("sem mensagem de erro para o white bin truncado")
	}
}

// ValidateGameRootAt usa a raiz recebida, sem consultar a config — é a régua
// usada para aprovar candidatos da detecção antes de gravá-los.
func TestValidateGameRootAtUsesGivenRoot(t *testing.T) {
	root := writePart1Install(t, 16)

	got := FilelistService{}.ValidateGameRootAt("part1", root)
	if !got.Configured || !got.OK {
		t.Fatalf("raiz explícita válida recusada: %+v", got)
	}
	if got.Root != root {
		t.Fatalf("Root = %q, queria %q", got.Root, root)
	}

	got = FilelistService{}.ValidateGameRootAt("part1", filepath.Join(root, "nao-existe"))
	if got.OK {
		t.Fatalf("raiz inexistente aceita: %+v", got)
	}
}

// Pasta configurada mas inexistente falha (caminho preenchido precisa valer).
func TestValidateGameRootMissingDir(t *testing.T) {
	t.Setenv("FF_RESOURCES_GAME_ROOT", filepath.Join(servicetest.TempDir(t), "nao-existe"))

	got := FilelistService{}.ValidateGameRoot("part1")
	if !got.Configured || got.OK {
		t.Fatalf("pasta inexistente aceita: %+v", got)
	}
}
