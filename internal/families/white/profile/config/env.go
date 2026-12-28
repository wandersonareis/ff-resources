package config

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"ffresources/internal/families/white/languages"
	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/shared/modslayout"
)

// LoadEnv monta um snapshot Env a partir do config local e das variáveis de
// ambiente de raiz. Não toca estado global do processo.
func LoadEnv() *common.Env {
	return LoadEnvForPlatformPart("", "")
}

// LoadEnvForPlatformPart materializa um Env para a plataforma/part pedidas
// (vazio = config atual / part1). Usado por operações multi-plataforma e
// populadores, que precisam de contexto próprio.
func LoadEnvForPlatformPart(platform, part string) *common.Env {
	cfg, _, err := appconfig.Load()
	if err != nil {
		cfg = nil
	}

	p := common.PlatformWin32
	if cfg != nil {
		p = common.ParsePlatform(cfg.PlatformName())
	}
	if strings.TrimSpace(platform) != "" {
		p = common.ParsePlatform(platform)
	}
	if strings.TrimSpace(part) == "" {
		part = "part1"
	}
	part = NormalizePart(part)

	dataBase, dataErr := rawRoot("data")
	modsBase, modsErr := rawRoot("mods")
	exportsRoot := ""
	if modsErr == nil && modsBase != "" {
		exportsRoot = filepath.Join(modsBase, modslayout.ExportsDir)
	}

	gameRoots := map[string]string{}
	if cfg != nil {
		for _, pl := range common.ConfigurablePlatforms() {
			for _, id := range []string{"part1", "part2", "part3"} {
				gameRoots[pl.String()+"|"+id] = cfg.RootFor(id, pl.String())
			}
		}
	}

	enableMods := true
	if cfg != nil {
		enableMods = cfg.EnableModsEnabled()
	}
	sourceLang := "us"
	targetLang := "br"
	if cfg != nil {
		if l := cfg.Language(); l != "" && languages.IsSourceLanguage(l) {
			sourceLang = l
		}
		if t := cfg.Target(); t != "" {
			targetLang = t
		}
	}

	return common.NewEnv(common.EnvConfig{
		Platform:         p,
		Part:             part,
		DataBaseRaw:      dataBase,
		ModsBaseRaw:      modsBase,
		ExportsRoot:      exportsRoot,
		DataBaseErr:      dataErr,
		ModsBaseErr:      modsErr,
		GameRootOverride: strings.TrimSpace(os.Getenv("FF_RESOURCES_GAME_ROOT")),
		GameRoots:        gameRoots,
		EnableMods:       enableMods,
		DefaultLanguage:  sourceLang,
		TargetLanguage:   targetLang,
	})
}

// Session é a sessão ativa de uma instância do app/serviço: mantém o Env
// vigente (snapshot) e o reconstrói quando a configuração muda. Operações
// longas continuam com o Env que capturaram no início.
type Session struct {
	mu         sync.RWMutex
	env        *common.Env
	activePart string
}

func NewSession() *Session {
	s := &Session{activePart: "part1"}
	s.Reload()
	return s
}

func (s *Session) Env() *common.Env {
	s.mu.RLock()
	env := s.env
	s.mu.RUnlock()
	if env != nil {
		return env
	}
	return s.Reload()
}

func (s *Session) ActivePart() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.activePart == "" {
		return "part1"
	}
	return s.activePart
}

// Reload reconstrói o snapshot a partir do config persistido (caches novos).
func (s *Session) Reload() *common.Env {
	s.mu.RLock()
	part := s.activePart
	s.mu.RUnlock()
	if part == "" {
		part = "part1"
	}
	env := LoadEnvForPlatformPart("", part)
	s.mu.Lock()
	s.env = env
	s.mu.Unlock()
	return env
}

// SetActivePart troca a part ativa compartilhando os caches do Env atual.
func (s *Session) SetActivePart(part string) {
	part = NormalizePart(part)
	s.mu.Lock()
	s.activePart = part
	if s.env != nil {
		s.env = s.env.WithPart(part)
	}
	s.mu.Unlock()
}
