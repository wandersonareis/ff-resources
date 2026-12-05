package services

import (
	"encoding/binary"
	"os"
	"path/filepath"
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
