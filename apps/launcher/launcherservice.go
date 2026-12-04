package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"ffresources/internal/shared/launcher"
)

// LauncherService expõe ao frontend do launcher a leitura do manifest.json e a
// abertura dos apps empacotados ao lado do executável.
type LauncherService struct{}

// Load lê o manifest.json. Caminhos relativos são resolvidos ao lado do
// executável, que é onde stage:launcher deixa o manifesto; se o arquivo não
// estiver lá, mantém o caminho original (útil rodando a partir da raiz).
func (LauncherService) Load(path string) (*launcher.Manifest, error) {
	return launcher.LoadManifest(resolvePath(path))
}

// Mode informa em que modo o launcher foi compilado: production, dev ou server.
func (LauncherService) Mode() string {
	return launchMode
}

// Installed informa se o executável do app existe ao lado do launcher.
func (LauncherService) Installed(appID string) bool {
	entry, err := findApp(appID)
	if err != nil {
		return false
	}
	_, err = appExePath(entry)
	return err == nil
}

// Launch abre o app escolhido. Só funciona no build de produção: em dev e
// server os processos do Wails disputam porta e não podem rodar juntos.
func (LauncherService) Launch(appID string) error {
	if launchMode != "production" {
		return fmt.Errorf("abertura indisponível no modo %s (conflito de porta do Wails); use o build de produção", launchMode)
	}

	entry, err := findApp(appID)
	if err != nil {
		return err
	}
	exePath, err := appExePath(entry)
	if err != nil {
		return err
	}

	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("não foi possível abrir %s: %w", entry.Title, err)
	}
	return cmd.Process.Release()
}

// exeDir devolve a pasta do executável atual.
func exeDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}

// resolvePath prefere o caminho relativo à pasta do executável.
func resolvePath(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	dir, err := exeDir()
	if err != nil {
		return path
	}
	candidate := filepath.Join(dir, path)
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	return path
}

// findApp carrega o manifesto ao lado do executável e devolve a entrada pedida.
func findApp(appID string) (*launcher.AppEntry, error) {
	manifest, err := launcher.LoadManifest(resolvePath("manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("manifest.json não encontrado ao lado do launcher: %w", err)
	}
	for i := range manifest.Apps {
		if manifest.Apps[i].ID == appID {
			return &manifest.Apps[i], nil
		}
	}
	return nil, fmt.Errorf("app %q não está no manifest.json", appID)
}

// appExePath resolve o executável do app e valida que ele existe.
func appExePath(entry *launcher.AppEntry) (string, error) {
	dir, err := exeDir()
	if err != nil {
		return "", fmt.Errorf("não foi possível localizar o launcher: %w", err)
	}
	path := filepath.Join(dir, filepath.FromSlash(entry.Exe))
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("%s não está instalado (%s)", entry.Title, entry.Exe)
	}
	return path, nil
}
