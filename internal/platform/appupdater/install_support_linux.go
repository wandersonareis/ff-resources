//go:build linux && !server

package appupdater

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// updateTarget devolve o caminho que o updater do Wails vai substituir e se
// o processo está rodando de um AppImage — mesma regra do pkg/updater.
func updateTarget() (target string, appImage bool, err error) {
	exe, err := os.Executable()
	if err != nil {
		return "", false, err
	}
	img, mount := os.Getenv("APPIMAGE"), os.Getenv("APPDIR")
	if img != "" && mount != "" &&
		strings.HasPrefix(exe, filepath.Clean(mount)+string(filepath.Separator)) {
		if info, statErr := os.Stat(img); statErr == nil && info.Mode().IsRegular() {
			return img, true, nil
		}
	}
	return exe, false, nil
}

// installSupportIssue explica por que o auto-update não consegue trocar o
// binário nesta instalação. O updater do Wails baixa e faz o swap ao lado do
// alvo: em .deb/.rpm instalados em /usr/local/bin (root) um usuário comum não
// tem escrita; AppImage e portátil em pasta do usuário funcionam.
func installSupportIssue() error {
	target, _, err := updateTarget()
	if err != nil {
		return fmt.Errorf("%w: não foi possível localizar o executável: %v", ErrInstallUnsupported, err)
	}
	dir := filepath.Dir(target)
	f, err := os.CreateTemp(dir, ".ff-update-write-check-*")
	if err != nil {
		return fmt.Errorf(
			"%w: %s está em %s, sem permissão de escrita; "+
				"instalações .deb/.rpm são atualizadas pelo gerenciador de pacotes "+
				"(use o AppImage ou um binário portátil em pasta do usuário para atualizar pelo app)",
			ErrInstallUnsupported, filepath.Base(target), dir,
		)
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return nil
}
