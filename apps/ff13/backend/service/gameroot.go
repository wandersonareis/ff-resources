package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"ffresources/apps/ff13/backend/dialog"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
)

// SelectGameExeForPart abre o seletor nativo do executável da PART ativa e
// grava a PASTA do exe escolhido como raiz daquela part.
//
// Cada part pede o SEU executável pelo nome (parts.ExeNameOf): part1/part2
// são os launchers e part3 é o LRFF13.exe. O filtro é literal, mas o diálogo
// do sistema deixa digitar qualquer nome — por isso o nome-base é conferido de
// novo aqui. Devolve o caminho escolhido; "" = cancelado.
//
// A validação do CONTEÚDO da instalação é separada (ValidateGameRoot): um exe
// certo numa pasta sem os filelists/white bins grava a raiz e a UI mostra o
// campo em vermelho.
func (s *FF13Service) SelectGameExeForPart(part string) (string, error) {
	p := config.NormalizePart(part)
	exeName := parts.ExeNameOf(p)
	// Abre na instalação atual quando ela ainda existe; pasta some = começa
	// sem diretório inicial (alguns diálogos falham com caminho inválido).
	defaultDir := config.GameRoot(p)
	if info, err := os.Stat(defaultDir); err != nil || !info.IsDir() {
		defaultDir = ""
	}
	selection := dialog.PickFile(
		fmt.Sprintf("Selecionar %s", exeName),
		defaultDir,
		application.FileFilter{
			DisplayName: exeName,
			Pattern:     exeName,
		},
	)
	if selection == "" {
		return "", nil
	}
	if !strings.EqualFold(filepath.Base(selection), exeName) {
		return "", fmt.Errorf("escolha o executável %s", exeName)
	}
	if err := s.SetGameRoot(p, filepath.Dir(selection)); err != nil {
		return "", err
	}
	return selection, nil
}
