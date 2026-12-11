package service

import (
	"sync"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	whiteservice "ffresources/internal/families/white/service"
	"ffresources/internal/platform/steam"
)

// partSteamAppIDs mapeia a part da trilogia para o app da Steam.
var partSteamAppIDs = map[string]uint32{
	"part1": 292120,
	"part2": 292140,
	"part3": 345350,
}

var ff13Parts = []string{"part1", "part2", "part3"}

// PartRootStatus é o estado de resolução de uma part.
type PartRootStatus struct {
	Part       string `json:"part"`
	Root       string `json:"root"`
	Configured bool   `json:"configured"`
	OK         bool   `json:"ok"`
	Resolved   bool   `json:"resolved"`
}

// partResolution guarda a resolução única de uma part.
type partResolution struct {
	once sync.Once
	done chan struct{}

	root       string
	configured bool
	ok         bool
	resolved   bool
}

// GameInstallService resolve a instalação de cada uma das três parts.
//
// A aba ativa chama EnsureGameRootResolved primeiro: ela roda síncrona e,
// só depois, as outras parts são resolvidas em background. A carga dos
// filelists espera a resolução da sua part para não exibir um estado
// transitório de "sem instalação" que sumiria logo em seguida.
type GameInstallService struct {
	locateAll func(uint32) []string
	validate  func(part, root string) whiteservice.GameRootValidation

	mu     sync.Mutex
	parts  map[string]*partResolution
	others sync.Once
}

// NewGameInstallService monta o serviço com detector e validador padrão.
func NewGameInstallService() *GameInstallService {
	locator := steam.Locator{}
	return &GameInstallService{
		locateAll: locator.LocateAll,
		validate: func(part, root string) whiteservice.GameRootValidation {
			return whiteservice.Service{}.ValidateGameRootAt(part, root)
		},
		parts: map[string]*partResolution{},
	}
}

// EnsureGameRootResolved resolve a part (uma vez) e espera o término.
// A primeira chamada deve ser a da aba ativa; depois dela as demais parts
// entram em background.
func (s *GameInstallService) EnsureGameRootResolved(part string) {
	p := config.NormalizePart(part)
	resolution := s.state(p)
	resolution.once.Do(func() { s.resolve(p, resolution) })
	<-resolution.done
	s.startOthers(p)
}

// GameRootStatus devolve o estado atual da part sem disparar resolução.
func (s *GameInstallService) GameRootStatus(part string) PartRootStatus {
	p := config.NormalizePart(part)
	s.mu.Lock()
	defer s.mu.Unlock()

	if resolution := s.parts[installKey(p)]; resolution != nil {
		return statusOf(p, resolution)
	}
	root := config.GameRoot(p)
	return PartRootStatus{Part: p, Root: root, Configured: root != "", Resolved: false}
}

// DetectAndApplyGameRoot tenta aplicar um caminho válido para a part.
// A detecção automática nunca emite erro: sem candidato, a raiz atual fica.
func (s *GameInstallService) DetectAndApplyGameRoot(part string) PartRootStatus {
	p := config.NormalizePart(part)
	s.EnsureGameRootResolved(p)

	s.mu.Lock()
	defer s.mu.Unlock()

	resolution := s.parts[installKey(p)]
	if resolution == nil {
		resolution = &partResolution{done: make(chan struct{})}
		s.parts[installKey(p)] = resolution
	}

	current := config.GameRoot(p)
	if current != "" {
		if validation := s.validate(p, current); validation.Configured && validation.OK {
			updateResolution(resolution, current, true, true)
			return statusOf(p, resolution)
		}
	}

	for _, root := range s.locateAll(partSteamAppIDs[p]) {
		if config.Platform() != common.PlatformWin32 {
			break
		}
		if validation := s.validate(p, root); validation.Configured && validation.OK {
			whiteservice.Service{}.SetGameRoot(p, root)
			updateResolution(resolution, root, true, true)
			return statusOf(p, resolution)
		}
	}

	updateResolution(resolution, current, current != "", false)
	return statusOf(p, resolution)
}

func (s *GameInstallService) state(part string) *partResolution {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := installKey(part)
	resolution := s.parts[key]
	if resolution == nil {
		resolution = &partResolution{done: make(chan struct{})}
		s.parts[key] = resolution
	}
	return resolution
}

// installKey separa a resolução por plataforma: trocar PS3 ↔ Steam não pode
// reutilizar o once/raiz da outra.
func installKey(part string) string {
	return config.NormalizePart(part) + "|" + config.Platform().String()
}

func (s *GameInstallService) resolve(part string, resolution *partResolution) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current := config.GameRoot(part)
	if current != "" {
		if validation := s.validate(part, current); validation.Configured && validation.OK {
			updateResolution(resolution, current, true, true)
			close(resolution.done)
			return
		}
	}

	for _, root := range s.locateAll(partSteamAppIDs[part]) {
		// A detecção da Steam só vale para o jogo no PC; em console a raiz é
		// escolhida à mão e não existe instalação para localizar.
		if config.Platform() != common.PlatformWin32 {
			break
		}
		if validation := s.validate(part, root); validation.Configured && validation.OK {
			whiteservice.Service{}.SetGameRoot(part, root)
			updateResolution(resolution, root, true, true)
			close(resolution.done)
			return
		}
	}

	updateResolution(resolution, current, current != "", false)
	close(resolution.done)
}

func (s *GameInstallService) startOthers(active string) {
	s.others.Do(func() {
		go func() {
			for _, part := range ff13Parts {
				if part == active {
					continue
				}
				s.EnsureGameRootResolved(part)
			}
		}()
	})
}

func updateResolution(resolution *partResolution, root string, configured, ok bool) {
	resolution.root = root
	resolution.configured = configured
	resolution.ok = ok
	resolution.resolved = true
}

func statusOf(part string, resolution *partResolution) PartRootStatus {
	return PartRootStatus{
		Part:       part,
		Root:       resolution.root,
		Configured: resolution.configured,
		OK:         resolution.ok,
		Resolved:   resolution.resolved,
	}
}
