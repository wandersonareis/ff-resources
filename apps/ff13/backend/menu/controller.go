// Package menu é o menu nativo do app FF13. Monta a árvore Wails v3 e
// coreografa as operações do núcleo White (texto, imagens e artefatos) com
// diálogos nativos, sem depender da UI para as operações.
package menu

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	whiteservice "ffresources/internal/families/white/service"
	"ffresources/internal/platform/appwindows"
)

// Controller liga o menu ao núcleo White. Os handlers rodam em goroutine (o
// Wails despacha OnClick fora da thread de UI), então dialogs e I/O são
// seguros.
type Controller struct {
	svc *whiteservice.Service
}

// NewController cria o controller do menu.
func NewController(svc *whiteservice.Service) *Controller {
	return &Controller{svc: svc}
}

// onConvert é Arquivo ▸ Conversor de artefatos…: só abre a janela filha
// compartilhada (/w/#convert) — nenhuma coleta de argumento aqui.
func (c *Controller) onConvert() {
	if err := appwindows.Open("convert"); err != nil {
		fail("Conversor de artefatos", err)
	}
}

// onSeparate é Texto ▸ Separar artefato…: janela filha compartilhada já
// no modo separar (/w/#separate).
func (c *Controller) onSeparate() {
	if err := appwindows.Open("separate"); err != nil {
		fail("Separar artefato", err)
	}
}

// onJoin é Texto ▸ Unir artefatos…: janela filha compartilhada já no
// modo unir (/w/#join).
func (c *Controller) onJoin() {
	if err := appwindows.Open("join"); err != nil {
		fail("Unir artefatos", err)
	}
}

// onExportMulti é Texto ▸ Exportar multi-escopo…: janela filha compartilhada
// (/w/#multi-export) com a seleção de versões × plataformas × variantes.
func (c *Controller) onExportMulti() {
	if err := appwindows.Open("multi-export"); err != nil {
		fail("Exportar multi-escopo", err)
	}
}

// onPopulateData é Arquivo ▸ Popular dados…: só abre a janela filha
// compartilhada (/w/#populate) — a part é escolhida dentro da tela.
func (c *Controller) onPopulateData() {
	if err := appwindows.Open("populate"); err != nil {
		fail("Popular dados", err)
	}
}

// onQuit pede ao frontend que salve os rascunhos e feche; sem a janela
// principal, encerra direto.
func (c *Controller) onQuit(a *application.App) {
	if a == nil {
		return
	}
	if _, ok := a.Window.GetByName("main"); ok {
		a.Event.Emit("QuitRequested")
		return
	}
	a.Quit()
}
