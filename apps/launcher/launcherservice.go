package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"ffresources/apps/launcher/launcher"
	"ffresources/internal/shared/apppresence"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	eventRunning  = "launcher:running"
	presenceGrace = 4 * time.Second
	pollInterval  = time.Second
	manifestToUse = "manifest.json"
)

var launcherService = &LauncherService{
	running: make(map[string]bool),
	pending: make(map[string]time.Time),
}

// LauncherService expõe ao frontend do launcher a leitura do manifest.json, o
// estado dos apps em execução e a abertura dos apps empacotados ao lado do
// executável.
type LauncherService struct {
	mu      sync.Mutex
	running map[string]bool
	pending map[string]time.Time
	started bool
}

// Load lê o manifest.json. Caminhos relativos são resolvidos ao lado do
// executável, que é onde stage:launcher deixa o manifesto; se o arquivo não
// estiver lá, mantém o caminho original (útil rodando a partir da raiz).
//
// Receivers por ponteiro em todos os métodos: o serviço carrega sync.Mutex e
// receiver por valor copiaria o lock (go vet copylocks).
func (s *LauncherService) Load(path string) (*launcher.Manifest, error) {
	return launcher.LoadManifest(resolvePath(path))
}

// Mode informa em que modo o launcher foi compilado: production, dev ou server.
func (s *LauncherService) Mode() string {
	return launchMode
}

// Installed informa se o executável do app existe ao lado do launcher.
func (s *LauncherService) Installed(appID string) bool {
	entry, err := findApp(appID)
	if err != nil {
		return false
	}
	_, err = appExePath(entry)
	return err == nil
}

// Running devolve os IDs dos apps com presença ativa. Também atualiza o estado
// e emite o evento para o frontend.
func (s *LauncherService) Running() []string {
	s.refresh()
	return s.runningIDs()
}

// start inicia o poller de presença. Deve ser chamado depois que a janela e o
// tray existem.
func (s *LauncherService) start() {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.mu.Unlock()

	s.refresh()
	go func() {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		for range ticker.C {
			s.refresh()
		}
	}()
}

// Launch abre o app escolhido. Só funciona no build de produção: em dev e
// server os processos do Wails disputam porta e não podem rodar juntos.
func (s *LauncherService) Launch(appID string) error {
	if launchMode != "production" {
		return fmt.Errorf("abertura indisponível no modo %s (conflito de porta do Wails); use o build de produção", launchMode)
	}

	entry, err := findApp(appID)
	if err != nil {
		return err
	}

	s.refresh()
	s.mu.Lock()
	alreadyRunning := s.running[appID]
	s.mu.Unlock()
	if alreadyRunning {
		return fmt.Errorf("%s já está em execução", entry.Title)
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

	s.mu.Lock()
	s.running[appID] = true
	s.pending[appID] = time.Now()
	s.mu.Unlock()
	s.emit()

	// A janela só some depois que o processo realmente subiu.
	hideLauncher()

	// Reaproveita o exit do processo para reconciliar imediatamente. A presença
	// continua sendo a fonte de verdade para apps abertos fora do launcher.
	go func() {
		_ = cmd.Wait()
		s.refresh()
	}()

	return nil
}

// refresh consulta a presença de todos os apps do manifesto, atualiza o
// conjunto rodando e restaura o launcher quando o último app fecha.
func (s *LauncherService) refresh() {
	manifest, err := launcher.LoadManifest(resolvePath(manifestToUse))
	if err != nil {
		return
	}

	now := time.Now()
	next := make(map[string]bool, len(manifest.Apps))

	s.mu.Lock()
	for i := range manifest.Apps {
		entry := &manifest.Apps[i]
		if apppresence.IsRunning(instanceID(entry)) {
			next[entry.ID] = true
			delete(s.pending, entry.ID)
			continue
		}
		if startedAt, ok := s.pending[entry.ID]; ok && now.Sub(startedAt) < presenceGrace {
			next[entry.ID] = true
			continue
		}
		delete(s.pending, entry.ID)
	}
	changed := !sameRunning(s.running, next)
	s.running = next
	s.mu.Unlock()

	if changed {
		s.emit()
	}
	if len(next) == 0 && isLauncherHidden() {
		showLauncher()
	}
}

func (s *LauncherService) runningIDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.running))
	for id := range s.running {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (s *LauncherService) emit() {
	app := application.Get()
	if app == nil {
		return
	}
	app.Event.Emit(eventRunning, s.runningIDs())
}

func sameRunning(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for id := range a {
		if !b[id] {
			return false
		}
	}
	return true
}

func instanceID(entry *launcher.AppEntry) string {
	if entry.InstanceID != "" {
		return entry.InstanceID
	}
	return entry.ID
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
	manifest, err := launcher.LoadManifest(resolvePath(manifestToUse))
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

// appExePath resolve o executável do app e valida que ele existe. No layout
// portátil/Windows o caminho é relativo à pasta do launcher (ffx/spira.exe);
// no Linux instalado por .deb os apps ficam no PATH (/usr/local/bin/spira).
func appExePath(entry *launcher.AppEntry) (string, error) {
	dir, err := exeDir()
	if err != nil {
		return "", fmt.Errorf("não foi possível localizar o launcher: %w", err)
	}
	path := filepath.Join(dir, filepath.FromSlash(entry.Exe))
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if base := filepath.Base(filepath.FromSlash(entry.Exe)); base != "" && base != "." && base != string(filepath.Separator) {
		// No .deb os apps ficam no mesmo diretório do launcher (/usr/local/bin).
		beside := filepath.Join(dir, base)
		if _, err := os.Stat(beside); err == nil {
			return beside, nil
		}
		if found, err := exec.LookPath(base); err == nil {
			return found, nil
		}
	}
	return "", fmt.Errorf("%s não está instalado (%s)", entry.Title, entry.Exe)
}
