package service

import (
	"context"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	ffxservices "ffresources/internal/families/ffx/service"
	"ffresources/internal/platform/steam"
)

// ffxSteamAppID é o app da Steam do FFX/X-2 HD Remaster.
const ffxSteamAppID uint32 = 359870

// gameExeStore é o mínimo do ConfigService que a resolução precisa.
type gameExeStore interface {
	GetGameExeLocation() string
	SetGameExeLocation(path string)
}

// DetectionResult é o retorno do botão de detecção: o app nunca transforma
// "não encontrado" em erro.
type DetectionResult struct {
	Found     bool                         `json:"found"`
	Candidate common.DetectedGameInstall   `json:"candidate"`
	Current   common.GameInstallValidation `json:"current"`
}

// GameInstallService é o serviço do app que chama o detector compartilhado e
// aplica a validação da família FFX. A detecção automática é silenciosa.
type GameInstallService struct {
	store     gameExeStore
	locateAll func(uint32) []string
	validate  func(string) common.GameInstallValidation

	once sync.Once
	done chan struct{}
}

// NewGameInstallService monta o serviço ligado ao config do app.
func NewGameInstallService(store gameExeStore) *GameInstallService {
	locator := steam.Locator{}
	return &GameInstallService{
		store:     store,
		locateAll: locator.LocateAll,
		validate:  ffxservices.ValidateGameInstallAt,
		done:      make(chan struct{}),
	}
}

// ServiceStartup resolve o caminho antes da UI carregar a árvore .vbf.
func (s *GameInstallService) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	s.EnsureGameInstallResolved()
	return nil
}

// EnsureGameInstallResolved resolve uma única vez e espera o término.
func (s *GameInstallService) EnsureGameInstallResolved() {
	s.once.Do(func() {
		s.resolve()
		close(s.done)
	})
	<-s.done
}

// ValidateGameInstall valida o caminho configurado agora. Steam usa o
// executável; PS3/PS4 validam a pasta de dados (não há FFX.exe no console) e
// o NSW valida o romfs guardado no campo do executável.
func (s *GameInstallService) ValidateGameInstall() common.GameInstallValidation {
	if common.CurrentPlatform() != common.PlatformSteam {
		if svc := interactions.NewInteractionService(); svc != nil {
			if cfg := svc.FFXAppConfig(); cfg != nil {
				if common.CurrentPlatform() == common.PlatformNSW {
					return s.validate(cfg.GetGameExeLocation())
				}
				return s.validate(cfg.GetLocation("GameFilesLocation"))
			}
		}
	}
	return s.validate(s.store.GetGameExeLocation())
}

// DetectGameInstall devolve os candidatos encontrados na Steam, já validados.
// Nenhum erro é emitido; lista vazia significa "não encontrado". A detecção
// automática é só da Steam: PS3/PS4 são configurados por pasta.
func (s *GameInstallService) DetectGameInstall() []common.DetectedGameInstall {
	if common.CurrentPlatform() != common.PlatformSteam {
		return []common.DetectedGameInstall{}
	}
	roots := s.locateAll(ffxSteamAppID)
	out := make([]common.DetectedGameInstall, 0, len(roots))
	seen := map[string]bool{}
	for _, root := range roots {
		key := strings.ToLower(strings.TrimSpace(root))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		exe, ok := findFFXExe(root)
		if !ok {
			continue
		}
		out = append(out, common.DetectedGameInstall{
			Root:       root,
			Exe:        exe,
			Validation: s.validate(root),
		})
	}
	return out
}

// DetectAndApplyGameInstall tenta aplicar o primeiro candidato válido.
// Caminho atual válido é mantido; sem candidato, devolve Found=false.
func (s *GameInstallService) DetectAndApplyGameInstall() DetectionResult {
	current := s.ValidateGameInstall()
	if current.Configured && current.OK {
		return DetectionResult{Found: true, Current: current}
	}
	if common.CurrentPlatform() != common.PlatformSteam {
		return DetectionResult{Found: false, Current: current}
	}
	for _, candidate := range s.DetectGameInstall() {
		if candidate.Validation.Configured && candidate.Validation.OK {
			s.store.SetGameExeLocation(candidate.Exe)
			return DetectionResult{Found: true, Candidate: candidate, Current: candidate.Validation}
		}
	}
	return DetectionResult{Found: false, Current: current}
}

func (s *GameInstallService) resolve() {
	if common.CurrentPlatform() != common.PlatformSteam {
		return // PS3/PS4 não têm executável Steam; a pasta é configurada à mão.
	}
	current := s.store.GetGameExeLocation()
	if current != "" {
		validation := s.validate(current)
		if validation.Configured && validation.OK {
			return
		}
	}
	for _, candidate := range s.DetectGameInstall() {
		if candidate.Validation.Configured && candidate.Validation.OK {
			s.store.SetGameExeLocation(candidate.Exe)
			return
		}
	}
	// Nenhum candidato válido: mantém o caminho atual (vazio ou inválido).
}

func findFFXExe(root string) (string, bool) {
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		switch strings.ToLower(filepath.Base(root)) {
		case "ffx.exe", "ffx-2.exe":
			return root, true
		default:
			return "", false
		}
	}
	for _, name := range []string{"FFX.exe", "FFX-2.exe"} {
		path := filepath.Join(root, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, true
		}
	}
	return "", false
}
