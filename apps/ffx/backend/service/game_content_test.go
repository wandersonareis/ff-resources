package service

import (
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
)

// A fachada é o ÚNICO ponto do navegador que decide o formato: o caller usa
// Capabilities e as operações, sem `if platform`.
func TestGameContentCapabilitiesFollowPlatform(t *testing.T) {
	cfg := interactions.NewAppConfig()
	interactions.NewInteractionServiceWithConfig(cfg)
	t.Cleanup(func() {
		cfg.SetPlatform(common.PlatformSteam)
		interactions.NewInteractionService().Close()
	})

	svc := &GameContentService{
		vbf:   &vbfSource{},
		psarc: &psarcSource{},
	}

	cfg.SetPlatform(common.PlatformSteam)
	steam := svc.Capabilities()
	if steam.Format != "vbf" {
		t.Fatalf("Steam: format = %q, quer vbf", steam.Format)
	}
	if !steam.CanExtract || steam.CanRepack || !steam.CanApply {
		t.Fatalf("Steam: capabilities inesperadas: %+v", steam)
	}

	cfg.SetPlatform(common.PlatformPS3)
	ps3 := svc.Capabilities()
	if ps3.Format != "psarc" {
		t.Fatalf("PS3: format = %q, quer psarc", ps3.Format)
	}
	if ps3.CanExtract || !ps3.CanRepack || !ps3.CanApply {
		t.Fatalf("PS3: capabilities inesperadas: %+v", ps3)
	}
}

// Sem container inicializado a fachada ainda responde (o frontend usa o
// "none" para não quebrar a árvore durante o boot).
func TestGameContentCapabilitiesWithoutSources(t *testing.T) {
	caps := (&GameContentService{}).Capabilities()
	if caps.Format != "none" {
		t.Fatalf("format = %q, quer none", caps.Format)
	}
}
