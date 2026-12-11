package services

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
)

// writeProbeVBF cria um .vbf com cabeçalho suficiente para ProbeFile.
// Não precisa de índice completo: a validação só lê o header.
func writeProbeVBF(t *testing.T, path string, files uint64) {
	t.Helper()
	const headerLen = 64
	data := make([]byte, headerLen+16)
	binary.LittleEndian.PutUint32(data[0:4], vbf.Magic)
	binary.LittleEndian.PutUint32(data[4:8], headerLen)
	binary.LittleEndian.PutUint64(data[8:16], files)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func writeFFXInstall(t *testing.T, withFFX2 bool) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "FFX.exe"), []byte("exe"), 0o644); err != nil {
		t.Fatalf("FFX.exe: %v", err)
	}
	writeProbeVBF(t, filepath.Join(root, "data", "FFX_Data.vbf"), 1)
	if withFFX2 {
		writeProbeVBF(t, filepath.Join(root, "data", "FFX2_Data.vbf"), 1)
	}
	return root
}

func TestValidateGameInstallEmptyIsOK(t *testing.T) {
	got := ValidateGameInstallAt("")
	if got.Configured {
		t.Fatalf("vazio marcado como configurado: %+v", got)
	}
	if !got.OK || len(got.Errors) != 0 {
		t.Fatalf("vazio deveria ser ok: %+v", got)
	}
}

func TestValidateGameInstallAcceptsRootAndExe(t *testing.T) {
	root := writeFFXInstall(t, false)

	for _, path := range []string{root, filepath.Join(root, "FFX.exe")} {
		got := ValidateGameInstallAt(path)
		if !got.Configured || !got.OK {
			t.Fatalf("instalação válida recusada para %q: %+v", path, got)
		}
		if len(got.Containers) != 1 || !got.Containers[0].OK {
			t.Fatalf("containers inesperados: %+v", got.Containers)
		}
	}
}

func TestValidateGameInstallRejectsWrongExe(t *testing.T) {
	root := writeFFXInstall(t, false)
	wrong := filepath.Join(root, "outro.exe")
	if err := os.WriteFile(wrong, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got := ValidateGameInstallAt(wrong)
	if got.OK {
		t.Fatalf("exe errado aceito: %+v", got)
	}
}

func TestValidateGameInstallRequiresExe(t *testing.T) {
	root := t.TempDir()
	writeProbeVBF(t, filepath.Join(root, "data", "FFX_Data.vbf"), 1)

	got := ValidateGameInstallAt(root)
	if got.OK {
		t.Fatalf("pasta sem exe aceita: %+v", got)
	}
}

func TestValidateGameInstallRejectsCorruptContainer(t *testing.T) {
	root := writeFFXInstall(t, false)
	path := filepath.Join(root, "data", "FFX_Data.vbf")
	if err := os.WriteFile(path, make([]byte, 64), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got := ValidateGameInstallAt(root)
	if got.OK {
		t.Fatalf("container corrompido aceito: %+v", got)
	}
	if len(got.Errors) == 0 {
		t.Fatal("sem erro para container corrompido")
	}
}

func TestValidateGameInstallWarnsMissingActiveVersionContainer(t *testing.T) {
	prev := common.CurrentGameVersion()
	t.Cleanup(func() { common.SetCurrentGameVersion(prev) })
	common.SetCurrentGameVersion(common.GameVersionFFX2)

	root := writeFFXInstall(t, false) // só FFX_Data.vbf
	got := ValidateGameInstallAt(root)
	if !got.OK {
		t.Fatalf("instalação com um container deveria ser ok: %+v", got)
	}
	if len(got.Warnings) == 0 {
		t.Fatal("esperava aviso do container da versão ativa")
	}
}

func TestValidateGameInstallWithoutContainersFails(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "FFX.exe"), []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got := ValidateGameInstallAt(root)
	if got.OK {
		t.Fatalf("instalação sem containers aceita: %+v", got)
	}
}

// ---- PS4 -------------------------------------------------------------------

// writePS4Part grava um PSARC com header válido (ProbeFile não lê o índice).
func writePS4Part(t *testing.T, path string, files uint32) {
	t.Helper()
	data := make([]byte, 32)
	copy(data[0:4], "PSAR")
	binary.BigEndian.PutUint16(data[4:6], 1)
	binary.BigEndian.PutUint16(data[6:8], 4)
	copy(data[8:12], "zlib")
	binary.BigEndian.PutUint32(data[12:16], 32+files*30)
	binary.BigEndian.PutUint32(data[16:20], 30)
	binary.BigEndian.PutUint32(data[20:24], files)
	binary.BigEndian.PutUint32(data[24:28], 65536)
	binary.BigEndian.PutUint32(data[28:32], 2)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func writePS4Install(t *testing.T, parts ...string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "eboot.bin"), []byte("x"), 0o644); err != nil {
		t.Fatalf("eboot.bin: %v", err)
	}
	for _, part := range parts {
		writePS4Part(t, filepath.Join(root, part), 10)
	}
	return root
}

func TestValidateGameInstallPS4DirectoryListsParts(t *testing.T) {
	prev := common.CurrentGameVersion()
	t.Cleanup(func() { common.SetCurrentGameVersion(prev) })
	common.SetCurrentGameVersion(common.GameVersionFFX)

	root := writePS4Install(t, "FFX_Data_P1.psarc", "FFX_Data_P2.psarc", "FFX_Data_P3.psarc")
	got := ValidateGameInstallAt(root)
	if !got.Configured || !got.OK {
		t.Fatalf("instalação PS4 recusada: %+v", got)
	}
	if got.Platform != "ps4" {
		t.Fatalf("Platform = %q", got.Platform)
	}
	if len(got.Containers) != 3 {
		t.Fatalf("Containers = %d (%+v)", len(got.Containers), got.Containers)
	}
	for _, c := range got.Containers {
		if !c.OK || c.Entries == 0 || c.Size == 0 {
			t.Fatalf("container inválido: %+v", c)
		}
	}
}

func TestValidateGameInstallPS4PartFileAcceptsSiblings(t *testing.T) {
	prev := common.CurrentGameVersion()
	t.Cleanup(func() { common.SetCurrentGameVersion(prev) })
	common.SetCurrentGameVersion(common.GameVersionFFX)

	root := writePS4Install(t, "FFX_Data_P1.psarc", "FFX_Data_P2.psarc")
	got := ValidateGameInstallAt(filepath.Join(root, "FFX_Data_P1.psarc"))
	if !got.OK || got.Platform != "ps4" || len(got.Containers) != 2 {
		t.Fatalf("parte avulsa: %+v", got)
	}
}

func TestValidateGameInstallPS4ValidatesActiveVersion(t *testing.T) {
	prev := common.CurrentGameVersion()
	t.Cleanup(func() { common.SetCurrentGameVersion(prev) })
	common.SetCurrentGameVersion(common.GameVersionFFX)

	root := writePS4Install(t,
		"FFX_Data_P1.psarc", "FFX_Data_P3.psarc", "FFX-2_Data_P1.psarc")
	got := ValidateGameInstallAt(root)
	if !got.OK {
		t.Fatalf("instalação com lacuna deveria continuar ok: %+v", got)
	}
	// Só as partes da versão ATIVA entram na validação (FFX, não FFX-2).
	if len(got.Containers) != 2 {
		t.Fatalf("Containers = %d (%+v)", len(got.Containers), got.Containers)
	}
	joined := strings.Join(got.Warnings, "\n")
	if !strings.Contains(joined, "FFX_Data_P2.psarc") {
		t.Fatalf("aviso de lacuna ausente: %v", got.Warnings)
	}
	if strings.Contains(joined, "FFX-2_Data") {
		t.Fatalf("outra versão entrou na validação: %v", got.Warnings)
	}

	// Trocar a versão ativa troca SÓ as partes validadas.
	common.SetCurrentGameVersion(common.GameVersionFFX2)
	got = ValidateGameInstallAt(root)
	if !got.OK || len(got.Containers) != 1 {
		t.Fatalf("validação FFX-2: %+v", got)
	}
	if got.Containers[0].Name != "FFX-2_Data_P1.psarc" {
		t.Fatalf("container = %+v", got.Containers[0])
	}
	if strings.Contains(strings.Join(got.Warnings, "\n"), "FFX_Data") {
		t.Fatalf("partes do FFX entraram na validação do FFX-2: %v", got.Warnings)
	}
}

func TestValidateGameInstallPS4MissingActiveVersionFails(t *testing.T) {
	prev := common.CurrentGameVersion()
	t.Cleanup(func() { common.SetCurrentGameVersion(prev) })
	common.SetCurrentGameVersion(common.GameVersionFFX2)

	root := writePS4Install(t, "FFX_Data_P1.psarc")
	got := ValidateGameInstallAt(root)
	if got.OK {
		t.Fatalf("instalação sem as partes da versão ativa aceita: %+v", got)
	}
	joined := strings.Join(got.Errors, "\n")
	if !strings.Contains(joined, "FFX-2_Data_P") {
		t.Fatalf("erro sem o arquivo necessário: %v", got.Errors)
	}
}
