// Package pointedimport centraliza a CONVENÇÃO de destino das importações
// APONTADAS do appmenu (janela filha /w/#image-import): a pasta "imported" ao
// lado do binário.
//
// A pasta é REAPROVEITÁVEL: todos os importados cuja origem está na mesma
// pasta do binário gravam nela (vários binários da mesma pasta despejam no
// mesmo "imported"), sempre com o basename REAL do arquivo de origem —
// reimportar sobrescreve a cópia anterior, sem acumular variantes.
//
// Cada app (FFX, FF13 e futuros) usa estas funções pela sua fachada; a regra
// de nome/diretório mora AQUI, uma vez. A peculiaridade de cada família
// (como validar/empacotar o binário) continua no backend de cada app.
package pointedimport

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DirName é o nome da pasta de destino criada ao lado do binário.
const DirName = "imported"

// DirFor devolve (sem criar) a pasta imported/ ao lado do binário apontado.
func DirFor(binaryPath string) string {
	return filepath.Join(filepath.Dir(binaryPath), DirName)
}

// OutputPath devolve o destino padrão do import de um binário:
// <pasta do binário>/imported/<basename real>.
func OutputPath(binaryPath string) string {
	return filepath.Join(DirFor(binaryPath), filepath.Base(binaryPath))
}

// WriteNamed grava data em <pasta do binário>/imported/<name>, criando a
// pasta quando faltar. O nome inválido (vazio, separador ou traversal) é
// recusado — o destino é sempre DENTRO do imported/ do binário.
func WriteNamed(binaryPath, name string, data []byte) error {
	if strings.TrimSpace(name) == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("nome de import inválido: %q", name)
	}
	target := filepath.Join(DirFor(binaryPath), name)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("criando %s: %w", DirName, err)
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return fmt.Errorf("gravando %s: %w", filepath.Base(target), err)
	}
	return nil
}

// Write grava data no destino padrão do binário (imported/<basename real>).
func Write(binaryPath string, data []byte) error {
	return WriteNamed(binaryPath, filepath.Base(binaryPath), data)
}
