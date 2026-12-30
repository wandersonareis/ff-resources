// Package menu é o menu nativo do app FF13. Monta a árvore Wails v3 e
// coreografa as operações do núcleo White (texto, imagens e artefatos) com
// diálogos nativos, sem depender da UI para as operações.
package menu

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"

	whiteservice "ffresources/internal/families/white/service"
	"ffresources/internal/platform/appwindows"
)

// Controller liga o menu ao núcleo White. Os handlers rodam em goroutine (o
// Wails despacha OnClick fora da thread de UI), então dialogs e I/O são
// seguros.
type Controller struct {
	svc *whiteservice.Service

	// Itens multi-escopo: ficam guardados para o RefreshMultiMenu desabilitar
	// Exportar/Importar multi quando a plataforma ativa não tem pasta do jogo
	// validada nem data/ utilizável (ex.: app limpo com Steam detectada e
	// console sem raiz configurada).
	exportMultiItem *application.MenuItem
	importMultiItem *application.MenuItem
}

// NewController cria o controller do menu.
func NewController(svc *whiteservice.Service) *Controller {
	return &Controller{svc: svc}
}

// multiScopeReady consulta a fonte de texto da plataforma ativa.
func (c *Controller) multiScopeReady() (bool, string) {
	if c.svc == nil {
		return false, "serviço indisponível"
	}
	status := c.svc.MultiScopeAvailability()
	return status.Available, status.Reason
}

// setMultiMenuState aplica o estado aos dois itens (Exportar/Importar
// multi-escopo) com o motivo no tooltip.
func (c *Controller) setMultiMenuState(enabled bool, reason string) {
	for _, item := range []*application.MenuItem{c.exportMultiItem, c.importMultiItem} {
		if item == nil {
			continue
		}
		item.SetEnabled(enabled)
		item.SetTooltip(reason)
	}
}

// RefreshMultiMenu recalcula o enable dos itens multi-escopo. Chamado no
// Build e sempre que a config/fonte muda (AppConfigChanged/GameRootChanged).
func (c *Controller) RefreshMultiMenu() {
	enabled, reason := c.multiScopeReady()
	c.setMultiMenuState(enabled, reason)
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
	if ok, reason := c.multiScopeReady(); !ok {
		fail("Exportar multi-escopo", fmt.Errorf("%s", reason))
		return
	}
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
