//go:build darwin

package explorer

import (
	"os/exec"
)

// revealOnOS destaca o arquivo no Finder (`open -R`) ou abre a pasta em si
// (`open`). Sem Wait(): o `open` pode devolver código de saída não zero
// depois de abrir a janela, e o app não deve ficar preso junto com o Finder.
func revealOnOS(abs string, isDir bool) error {
	if isDir {
		return exec.Command("open", abs).Start()
	}
	return exec.Command("open", "-R", abs).Start()
}
