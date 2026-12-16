//go:build !windows && !darwin

package explorer

import (
	"context"
	"net/url"
	"os/exec"
	"path/filepath"
	"time"
)

// showItemsTimeout é o teto da chamada D-Bus ao FileManager1: sem barramento
// de sessão ela falha na hora; o timeout só protege contra um serviço travado.
const showItemsTimeout = 5 * time.Second

// revealOnOS abre o gerenciador de arquivos (Linux e demais sistemas).
//
// Arquivo: aponta-se para o PRÓPRIO arquivo via FileManager1.ShowItems
// (org.freedesktop.FileManager1) quando o gerenciador da sessão expõe o
// serviço — abre a pasta pai com o arquivo selecionado, como no Windows
// (SHOpenFolderAndSelectItems) e no macOS (open -R). Sem dbus-send ou sem o
// serviço, cai para xdg-open na pasta pai (sem seleção).
//
// Diretório: xdg-open no próprio diretório (abre a pasta).
//
// Sem Wait no xdg-open: ele pode devolver código de saída não zero depois de
// abrir a janela, e o app não deve ficar preso junto com o gerenciador.
func revealOnOS(abs string, isDir bool) error {
	if !isDir && revealViaFileManager(abs) {
		return nil
	}
	target := abs
	if !isDir {
		target = filepath.Dir(abs)
	}
	return exec.Command("xdg-open", target).Start()
}

// revealViaFileManager pede ao gerenciador de arquivos da sessão para
// revelar (selecionar) o arquivo. Devolve false quando dbus-send não existe
// ou o serviço FileManager1 não responde — o chamador cai no fallback.
func revealViaFileManager(abs string) bool {
	if _, err := exec.LookPath("dbus-send"); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), showItemsTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "dbus-send", "--session", "--print-reply",
		"--dest=org.freedesktop.FileManager1",
		"/org/freedesktop/FileManager1",
		"org.freedesktop.FileManager1.ShowItems",
		"array:string:"+fileURI(abs),
		"string:",
	)
	return cmd.Run() == nil
}

// fileURI monta o URI file:// do caminho absoluto, escapado para a API D-Bus.
func fileURI(abs string) string {
	return (&url.URL{Scheme: "file", Path: abs}).String()
}
