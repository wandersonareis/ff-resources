// Package dialog concentra os SELETORES NATIVOS do app FFX (pasta, arquivo e
// "Salvar como"). Os serviços Wails só pedem o caminho; a decisão de abrir o
// diálogo nativo fica neste pacote — inclusive o nil-safe fora do ciclo de
// vida do app (testes/CLI).
package dialog

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// existingDir normaliza a pasta INICIAL do seletor: devolve o próprio caminho
// quando é uma pasta existente, a pasta do arquivo quando é um arquivo, ou o
// ancestral existente mais próximo. Sem isso o diálogo NEM ABRE: o Wails
// aplica a pasta via IFileDialog::SetFolder (SHCreateItemFromParsingName), que
// falha para caminho inexistente — o caso da saída sugerida do repack
// (<mods>/repack/<plataforma>), que só é criada no build. "" = sem sugestão.
func existingDir(dir string) string {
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

// PickDirectory abre o seletor nativo de PASTA com o título e a pasta inicial
// pedidos. Devolve "" fora do ciclo de vida do app e no cancelamento.
//
// O Wails v3 não tem OpenDirectoryDialog: escolher pasta é o OpenFileDialog
// com CanChooseDirectories(true). CanChooseFiles precisa ser false EXPLÍCITO
// porque o SetOptions do v3 liga de volta os dois desligados.
func PickDirectory(title, defaultDirectory string) string {
	app := application.Get()
	if app == nil {
		return ""
	}
	selection, err := app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                title,
		Directory:            existingDir(defaultDirectory),
		CanChooseFiles:       false,
		CanChooseDirectories: true,
	}).PromptForSingleSelection()
	if err != nil {
		return ""
	}
	return selection
}

// PickFile abre o seletor nativo de ARQUIVO com o título, a pasta inicial e
// os filtros pedidos (pares DisplayName/Pattern, como no v2). Devolve "" fora
// do ciclo de vida do app e no cancelamento.
func PickFile(title, defaultDirectory string, filters ...application.FileFilter) string {
	app := application.Get()
	if app == nil {
		return ""
	}
	selection, err := app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:     title,
		Directory: existingDir(defaultDirectory),
		Filters:   filters,
	}).PromptForSingleSelection()
	if err != nil {
		return ""
	}
	return selection
}

// PickSave abre o diálogo "Salvar como". filename é o nome sugerido; devolve
// "" fora do ciclo de vida do app e no cancelamento.
func PickSave(title, defaultDirectory, filename string, filters ...application.FileFilter) string {
	app := application.Get()
	if app == nil {
		return ""
	}
	selection, err := app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     title,
		Directory: existingDir(defaultDirectory),
		Filename:  filename,
		Filters:   filters,
	}).PromptForSingleSelection()
	if err != nil {
		return ""
	}
	return selection
}
