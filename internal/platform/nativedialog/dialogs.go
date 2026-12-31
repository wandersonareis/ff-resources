// Package nativedialog é a base NEUTRA dos diálogos nativos do Wails v3 usada
// pelos menus dos apps (FFX e FF13). Nada aqui conhece jogo, formato ou regra
// de negócio: só abre seletores, mensagens e perguntas e traduz erros de
// filesystem para texto legível.
package nativedialog

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// App devolve a instância viva do Wails (nil fora do ciclo de vida).
func App() *application.App {
	return application.Get()
}

// Info abre o diálogo de sucesso (botão OK).
func Info(title, message string) {
	if a := App(); a != nil {
		a.Dialog.Info().SetTitle(title).SetMessage(message).Show()
	}
}

// Warn abre o diálogo de aviso (operação pulada, arquivo incompatível).
func Warn(title, message string) {
	if a := App(); a != nil {
		a.Dialog.Warning().SetTitle(title).SetMessage(message).Show()
	}
}

// Error abre o diálogo de erro técnico (acesso, gravação, rede).
func Error(title, message string) {
	if a := App(); a != nil {
		a.Dialog.Error().SetTitle(title).SetMessage(message).Show()
	}
}

// Choose abre uma pergunta com botões rotulados e devolve o índice do botão
// escolhido. O primeiro botão é o default e o último é o cancelamento; ok=false
// quando o usuário cancela/fecha ou quando não há app.
func Choose(title, message string, buttons ...string) (int, bool) {
	a := App()
	if a == nil || len(buttons) == 0 {
		return -1, false
	}

	chosen := -1
	cancelled := true

	dlg := a.Dialog.Question().
		SetTitle(title).
		SetMessage(message)

	var cancelBtn *application.Button
	for i, label := range buttons {
		btn := dlg.AddButton(label)
		btn.OnClick(func() {
			chosen = i
			cancelled = false
		})
		if i == 0 {
			dlg.SetDefaultButton(btn)
		}
		if i == len(buttons)-1 {
			cancelBtn = btn
		}
	}
	if cancelBtn != nil {
		dlg.SetCancelButton(cancelBtn)
	}
	dlg.Show()

	if cancelled || chosen < 0 {
		return -1, false
	}
	return chosen, true
}

// ConfirmOverwrite pergunta antes de sobrescrever um destino existente.
// Cancelar é o default (seguro).
func ConfirmOverwrite(target string) bool {
	a := App()
	if a == nil {
		return false
	}

	confirmed := false
	dlg := a.Dialog.Question().
		SetTitle("Sobrescrever arquivo").
		SetMessage("O arquivo abaixo já existe e será SOBSCRITO:\n" + target + "\n\nContinuar?")
	yes := dlg.AddButton("Sobrescrever")
	cancel := dlg.AddButton("Cancelar")
	dlg.SetDefaultButton(cancel)
	dlg.SetCancelButton(cancel)
	yes.OnClick(func() { confirmed = true })
	dlg.Show()
	return confirmed
}

// nativeDialogsEnabled é false no build `server` (sem GUI): os seletores
// nativos retornam vazio na hora em vez de abrir um diálogo que não existe.
var nativeDialogsEnabled = true

// PickOpenSingle abre o seletor nativo de um arquivo. ok=false = cancelado.
func PickOpenSingle(title string, filters []application.FileFilter) (string, bool) {
	a := App()
	if !nativeDialogsEnabled || a == nil {
		return "", false
	}
	path, err := a.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:   title,
		Filters: filters,
	}).PromptForSingleSelection()
	if err != nil || strings.TrimSpace(path) == "" {
		return "", false
	}
	return path, true
}

// PickOpenMulti abre o seletor nativo MULTI-arquivo. ok=false = cancelado ou
// seleção vazia.
func PickOpenMulti(title string, filters []application.FileFilter) ([]string, bool) {
	a := App()
	if !nativeDialogsEnabled || a == nil {
		return nil, false
	}
	paths, err := a.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:   title,
		Filters: filters,
	}).PromptForMultipleSelection()
	if err != nil || len(paths) == 0 {
		return nil, false
	}
	return paths, true
}

// PickDirectory abre o seletor nativo de PASTA. O Wails v3 não tem
// OpenDirectoryDialog: é o OpenFileDialog com diretórios ligados e
// arquivos desligados explicitamente. ok=false = cancelado ou sem app.
func PickDirectory(title, initialDir string) (string, bool) {
	a := App()
	if !nativeDialogsEnabled || a == nil {
		return "", false
	}
	path, err := a.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                title,
		Directory:            existingDirOrParent(initialDir),
		CanChooseFiles:       false,
		CanChooseDirectories: true,
	}).PromptForSingleSelection()
	if err != nil || strings.TrimSpace(path) == "" {
		return "", false
	}
	return path, true
}

// existingDirOrParent devolve a pasta inicial do seletor: ela mesma se
// for uma pasta existente, a pasta do arquivo quando é um arquivo, ou o
// ancestral existente mais próximo. Sem isso o diálogo nem abre (o
// SetFolder do Windows falha para caminho inexistente).
func existingDirOrParent(dir string) string {
	current := filepath.Clean(strings.TrimSpace(dir))
	if current == "" || current == "." {
		return ""
	}
	for {
		if info, err := os.Stat(current); err == nil {
			if info.IsDir() {
				return current
			}
			return filepath.Dir(current)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
		current = parent
	}
}

// ClassifyError traduz erros de filesystem para mensagens legíveis
// (permissão, inexistência, diretório, rede/UNC, em uso). A parte específica
// de plataforma mora em errors_windows.go/errors_other.go.
func ClassifyError(err error) string {
	if err == nil {
		return ""
	}
	if pathErr, ok := errors.AsType[*os.PathError](err); ok {
		err = pathErr.Err
	}
	if linkErr, ok := errors.AsType[*os.LinkError](err); ok {
		err = linkErr.Err
	}
	if sysMsg := classifySystemError(err); sysMsg != "" {
		return sysMsg
	}
	switch {
	case errors.Is(err, fs.ErrPermission):
		return "Sem permissão para ler/gravar neste caminho (execute como administrador ou verifique as permissões da pasta)."
	case errors.Is(err, fs.ErrNotExist):
		return "Arquivo ou pasta não encontrada (o caminho mudou ou foi removido)."
	case errors.Is(err, fs.ErrExist):
		return "O arquivo de destino já existe."
	}
	return fmt.Sprint(err)
}
