package common

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ErrVbfImmutable sinaliza tentativa de gravar DENTRO de um container .vbf.
var ErrVbfImmutable = fmt.Errorf("container .vbf é somente leitura")

// CheckWritablePath valida o destino de uma gravação do app.
//
// Regras do projeto:
//
//  1. O .vbf é a FONTE dos binários reais (arquivos de ~19GB) e é somente
//     leitura: nunca se grava dentro de um *.vbf — a leitura extrai, o
//     resultado vai para o ModsRoot.
//  2. data/ é a árvore extraída desses binários, também original: dentro da
//     árvore do jogo (GameFilesRoot) só o ModsRoot pode ser gravado. Com o
//     ModsRoot FORA da árvore do jogo (config ModsLocation), a árvore inteira
//     fica somente leitura.
//  3. Fora da árvore do jogo o destino é do chamador (cópia de teste, export
//     escolhido pelo usuário) — a regra 1 continua valendo.
//
// É a rede de proteção dos escritores: cada formatador monta o caminho
// correto (ModsPathFor) e esta função garante que nenhum caminho de escrita
// vire a tocar no container ou no original.
func CheckWritablePath(path string) error {
	clean := filepath.Clean(path)
	if strings.EqualFold(filepath.Ext(clean), ".vbf") {
		return fmt.Errorf("%w: %s", ErrVbfImmutable, clean)
	}
	// Lowercase dos dois lados: volume/raiz variam em maiúsculas no Windows e
	// o Rel falharia (ou marcaria "fora") por isso.
	target := strings.ToLower(clean)
	// O ModsRoot é gravável por definição, mesmo quando fica fora da árvore
	// do jogo (config ModsLocation) ou dentro dela (<gamefiles>/mods).
	if withinDir(ModsRoot(), target) {
		return nil
	}
	// Layout antigo do Steam: <gamefiles>/mods continua aceito (é o mesmo
	// overlay, só sem o subtree da plataforma).
	for _, legacy := range legacyModsRoots() {
		if withinDir(legacy, target) {
			return nil
		}
	}
	if GameFilesRoot == "" {
		return nil
	}
	if !withinDir(GameFilesRoot, target) {
		return nil // fora da árvore do jogo
	}
	return fmt.Errorf(
		"gravação fora do mods bloqueada: %s (data/ e o .vbf são somente leitura; destino válido é o ModsRoot)",
		clean)
}

// withinDir informa se target está dentro de dir (ou é o próprio dir).
func withinDir(dir, target string) bool {
	if dir == "" {
		return false
	}
	root := filepath.Clean(strings.ToLower(dir))
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
