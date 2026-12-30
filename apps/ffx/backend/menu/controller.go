// Package appmenu é a CASCA Wails do acesso externo: monta o menu nativo
// do app (Wails v3, backend puro — zero JS), coleta argumentos com dialogs
// nativos e renderiza os resultados do backend/appcore.
//
// Régua: NENHUMA regra de negócio vive aqui. Se crescer lógica, ela
// pertence ao appcore (que o CLI futuro também usa).
package menu

import (
	"fmt"

	ffxservices "ffresources/internal/families/ffx/service"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// kinds do submenu Texto/Importar, na mesma ordem e com os MESMOS rótulos
// da árvore de data do frontend (display-names.ts — KIND_LABELS).
var textKinds = []struct {
	kind  string
	label string
}{
	{"events", "Eventos"},
	{"objects", "Sistema"},
	{"macro", "Dicionário"},
	{"lockit", "Loc Kit"},
	{"help", "Painel de ajuda"},
	{"battletext", "Textos de batalha"},
	{"cloud", "Cloud"},
	{"tutorial", "Tutorial"},
	{"menumain", "Texto menu principal"},
}

// repositoryURL agora mora em backend/appwindows (fonte única ao lado do
// releasesURL, validado pelo OpenExternal).

// Controller conecta o menu aos dialogs nativos e às operações do appcore.
// Os handlers rodam em goroutine (o Wails v3 despacha OnClick assim), então
// dialogs e I/O são seguros sem bloquear a UI.
type Controller struct {
	// macrodicPath guarda o dicionário APONTADO sob demanda (sessão): a
	// preparação do runtime re-aproveita nas chamadas seguintes sem
	// perguntar de novo. Vazio = ainda usa a pasta padrão.
	macrodicPath string

	// meta consulta a fonte de texto da plataforma ativa para habilitar os
	// itens multi-escopo; os itens ficam guardados para o refresh por evento.
	meta            *ffxservices.MetadataService
	exportMultiItem *application.MenuItem
	importMultiItem *application.MenuItem
}

// NewController cria o controller do menu.
func NewController(meta *ffxservices.MetadataService) *Controller {
	return &Controller{meta: meta}
}

// multiScopeReady consulta a fonte de texto da plataforma ativa.
func (c *Controller) multiScopeReady() (bool, string) {
	if c.meta == nil {
		return false, "serviço indisponível"
	}
	status := c.meta.MultiScopeAvailability()
	return status.Available, status.Reason
}

// RefreshMultiMenu recalcula o enable dos itens Exportar/Importar multi-escopo
// pelo mesmo mecanismo do FF13: sem jogo/dados válidos na plataforma ativa os
// itens ficam desabilitados com o motivo no tooltip.
func (c *Controller) RefreshMultiMenu() {
	enabled, reason := c.multiScopeReady()
	for _, item := range []*application.MenuItem{c.exportMultiItem, c.importMultiItem} {
		if item == nil {
			continue
		}
		item.SetEnabled(enabled)
		item.SetTooltip(reason)
	}
}

// guardMultiScope barra o acesso à janela quando o item ficou habilitado com
// estado antigo (ex.: a pasta foi removida depois do último refresh).
func (c *Controller) guardMultiScope(op string) bool {
	if ok, reason := c.multiScopeReady(); !ok {
		c.errBox(op, fmt.Sprintf("%s", reason))
		return false
	}
	return true
}
