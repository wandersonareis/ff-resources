package appwindows

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// TestTopCenterPosition cobre o ancoramento topo-centro da tela de config
// relativo à principal: centro horizontal da principal, topo dela, com clamp
// na área útil (principal maximizada traz origem negativa no Windows).
func TestTopCenterPosition(t *testing.T) {
	cases := map[string]struct {
		mainX, mainY, mainW, width int
		wa                         application.Rect
		wantX, wantY               int
	}{
		"centralizada no horizontal e colada no topo da principal": {
			mainX: 100, mainY: 50, mainW: 1280, width: 720,
			wa:    fullHD,
			wantX: 380, wantY: 50,
		},
		"principal maximizada (origem negativa) clampa no topo da área útil": {
			mainX: -8, mainY: -8, mainW: 1936, width: 720,
			wa:    fullHD,
			wantX: 600, wantY: 0,
		},
		"principal perto da borda direita clampa o x": {
			mainX: 1500, mainY: 120, mainW: 1280, width: 720,
			wa:    fullHD,
			wantX: 1200, wantY: 120,
		},
		"janela maior que a área útil gruda na esquerda": {
			mainX: 100, mainY: 0, mainW: 1280, width: 2400,
			wa:    fullHD,
			wantX: 0, wantY: 0,
		},
		"segunda tela usa a área útil dela": {
			mainX: 1920, mainY: 20, mainW: 1280, width: 720,
			wa:    application.Rect{X: 1920, Y: 0, Width: 2560, Height: 1440},
			wantX: 2200, wantY: 20,
		},
		"sem telas conhecidas não aplica clamp": {
			mainX: -100, mainY: -50, mainW: 1280, width: 720,
			wa:    application.Rect{},
			wantX: 180, wantY: -50,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			x, y := topCenterPosition(tc.mainX, tc.mainY, tc.mainW, tc.width, tc.wa)
			if x != tc.wantX || y != tc.wantY {
				t.Errorf("topCenterPosition = (%d, %d), queria (%d, %d)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

// TestConfigSpecReuse garante as propriedades da janela de config que
// sustentam o reuso/ancoramento (regressão de spec).
func TestConfigSpecReuse(t *testing.T) {
	cfg, ok := specs["config"]
	if !ok {
		t.Fatal("spec config ausente")
	}
	if !cfg.modal || !cfg.topCenter || !cfg.reuse {
		t.Errorf("config spec = %+v, queria modal, topCenter e reuse", cfg)
	}
}

// TestSetWindowHeight sobrescreve a altura inicial sem tocar no resto da spec.
func TestSetWindowHeight(t *testing.T) {
	old, ok := specs["config"]
	if !ok {
		t.Fatal("spec config ausente")
	}
	defer func() { specs["config"] = old }()

	SetWindowHeight("config", 428)
	if got := specs["config"].height; got != 428 {
		t.Errorf("height = %d, queria 428", got)
	}
	if got := specs["config"].width; got != old.width {
		t.Errorf("width mudou para %d (queria %d)", got, old.width)
	}
	SetWindowHeight("config", 0)
	if got := specs["config"].height; got != 428 {
		t.Errorf("altura inválida (0) não deveria sobrescrever: %d", got)
	}
}
