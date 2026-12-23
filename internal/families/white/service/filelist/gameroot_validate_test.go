package filelist

import (
	"os"
	"path/filepath"
	"strings"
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

// writePart1Disc planta uma instalação x360 válida de UM disco do part1.
func writePart1Disc(t *testing.T, root, disc string) {
	t.Helper()
	sys := filepath.Join(root, disc, "white_data", "sys")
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
	if err := os.WriteFile(filepath.Join(sys, "filelistu.x360.bin"), data, 0o644); err != nil {
		t.Fatalf("filelist: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sys, "white_imgu.x360.bin"), make([]byte, 16), 0o644); err != nil {
		t.Fatalf("white bin: %v", err)
	}
}

// Raiz apontando para a pasta que CONTÉM os discos: a validação resolve
// Disc 1/2/3 e aceita o multi-disco; um disco truncado é apontado pelo nome.
func TestValidateGameRootMultiDiscX360(t *testing.T) {
	root := servicetest.TempDir(t)
	discs := []string{"Final Fantasy XIII Disc 1", "Final Fantasy XIII Disc 2", "Final Fantasy XIII Disc 3"}
	for _, d := range discs {
		writePart1Disc(t, root, d)
	}
	cfgPath := filepath.Join(servicetest.TempDir(t), "ff13.config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"platform":"x360"}`), 0o644); err != nil {
		t.Fatalf("config: %v", err)
	}
	t.Setenv(appconfig.EnvPath, cfgPath)

	got := FilelistService{}.ValidateGameRootAt("part1", root)
	if !got.OK || len(got.Errors) != 0 {
		t.Fatalf("multi-disco x360 válido recusado: %+v", got)
	}
	if len(got.Discs) != len(discs) {
		t.Fatalf("Discs = %v, queria %d", got.Discs, len(discs))
	}

	// Trunca o white bin do Disco 2: o erro deve citar o disco.
	if err := os.WriteFile(filepath.Join(root, discs[1], "white_data", "sys", "white_imgu.x360.bin"), make([]byte, 5), 0o644); err != nil {
		t.Fatalf("truncando bin: %v", err)
	}
	got = FilelistService{}.ValidateGameRootAt("part1", root)
	if got.OK {
		t.Fatalf("disco truncado deveria falhar: %+v", got)
	}
	if !strings.Contains(strings.Join(got.Errors, "\n"), "Disc 2") {
		t.Fatalf("erro não aponta o disco: %v", got.Errors)
	}
}
