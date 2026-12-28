package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"ffresources/apps/ff13/backend/dialog"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
)

// SelectGameExeForPart abre o seletor nativo da instalação da PART ativa e
// grava a pasta escolhida como raiz daquela part/plataforma.
//
// Steam pede o executável (parts.ExeNameOf): part1/part2 são os launchers e
// part3 é o LRFF13.exe; a pasta do exe é a raiz. Consoles não têm executável
// instalado no dump, então o seletor é de PASTA (PS3_GAME/USRDIR ou a pasta do
// jogo no X360). Devolve o caminho escolhido; "" = cancelado.
//
// A validação do CONTEÚDO da instalação é separada (ValidateGameRoot): uma
// pasta sem os filelists/white bins grava a raiz e a UI mostra o campo em
// vermelho.
func (s *FF13Service) SelectGameExeForPart(part string) (string, error) {
	env := s.Env()
	p := config.NormalizePart(part)
	platform := env.Platform()
	// Abre na instalação atual quando ela ainda existe; pasta some = começa
	// sem diretório inicial (alguns diálogos falham com caminho inválido).
	defaultDir := env.GameRoot(p)
	if info, err := os.Stat(defaultDir); err != nil || !info.IsDir() {
		defaultDir = ""
	}

	if platform != common.PlatformWin32 {
		selection := dialog.PickDirectory(
			fmt.Sprintf("Selecionar a pasta do jogo (%s)", platformLabel(platform)),
			defaultDir,
		)
		if selection == "" {
			return "", nil
		}
		selection = normalizeConsoleRoot(selection)
		if err := s.SetGameRoot(p, selection); err != nil {
			return "", err
		}
		return selection, nil
	}

	exeName := parts.ExeNameOf(p)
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

// normalizeConsoleRoot desce até a pasta que contém os dados quando o usuário
// escolhe a raiz do dump (".../PS3_GAME/USRDIR" ou a própria PS3_GAME).
func normalizeConsoleRoot(root string) string {
	for _, rel := range []string{"PS3_GAME/USRDIR", "USRDIR"} {
		child := filepath.Join(root, filepath.FromSlash(rel))
		if info, err := os.Stat(child); err == nil && info.IsDir() {
			return child
		}
	}
	return root
}

func platformLabel(p common.Platform) string {
	switch p {
	case common.PlatformPS3:
		return "PlayStation 3"
	case common.PlatformX360:
		return "Xbox 360"
	default:
		return "Steam"
	}
}
