// Package explorer abre um caminho no gerenciador de arquivos do sistema.
//
//	arquivo -> Explorador/Finder na pasta pai com o arquivo selecionado
//	diretório -> abre a pasta em si
//
// É a casca portátil compartilhada pelos dois apps: o windows/go usa a API
// de shell (não linha de comando, que o Go escapa de forma incompatível com
// o explorer.exe — golang/go#21739); macOS usa `open -R`/`open`; Linux aponta
// para o arquivo via FileManager1.ShowItems quando o gerenciador da sessão
// expõe o serviço, com `xdg-open` na pasta pai como fallback.
//
// O caminho precisa existir: abrir a pasta padrão da conta silenciosamente
// seria pior que devolver o erro para o chamador mostrar.
package explorer

import (
	"fmt"
	"os"
	"path/filepath"
)

// Reveal abre o caminho no gerenciador de arquivos do sistema operacional.
// Arquivo é revelado selecionado na pasta pai; diretório é aberto em si.
func Reveal(path string) error {
	trimmed := filepath.Clean(path)
	if trimmed == "" || trimmed == "." {
		return fmt.Errorf("caminho vazio")
	}
	abs, err := filepath.Abs(trimmed)
	if err != nil {
		return fmt.Errorf("caminho inválido: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("caminho não encontrado: %s", abs)
		}
		return fmt.Errorf("não foi possível acessar %s: %w", abs, err)
	}
	if err := revealOnOS(abs, info.IsDir()); err != nil {
		return fmt.Errorf("abrir no gerenciador de arquivos (%s): %w", abs, err)
	}
	return nil
}
