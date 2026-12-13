// Dialogs nativos do menu: seletores, mensagens e perguntas. A implementação
// neutra vive em internal/platform/nativedialog; este arquivo só mantém a
// superfície do Controller do FFX e os helpers específicos do jogo.
package menu

import (
	"errors"
	"fmt"
	"strings"

	"ffresources/internal/families/ffx/appcore"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/nativedialog"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// app devolve a instância viva do Wails (nil fora do ciclo de vida).
func app() *application.App {
	return nativedialog.App()
}

// info é o dialog de sucesso (verde, botão OK).
func (c *Controller) info(title, message string) { nativedialog.Info(title, message) }

// warn é o dialog de aviso (arquivo incompatível, operação pulada).
func (c *Controller) warn(title, message string) { nativedialog.Warn(title, message) }

// errBox é o dialog de erro técnico (falha de acesso, gravação, rede).
func (c *Controller) errBox(title, message string) { nativedialog.Error(title, message) }

// failure classifica o erro e abre o dialog correspondente: incompatível
// (appcore.IncompatibleError) vira aviso; o resto vira erro técnico com a
// causa legível (permissão, rede, ...).
func (c *Controller) failure(op string, err error) {
	var inc *appcore.IncompatibleError
	if errors.As(err, &inc) {
		c.warn(op+" — arquivo incompatível", inc.Error())
		return
	}
	c.errBox(op+" — erro", classifyError(err))
}

// askVersion pergunta a versão do jogo quando a detecção não resolve
// (Question com botões FFX / FFX-2; ok=false = cancelado).
func (c *Controller) askVersion(what string) (common.GameVersion, bool) {
	a := app()
	if a == nil {
		return common.GameVersion{}, false
	}
	chosen := common.GameVersion{}
	cancelled := false

	dlg := a.Dialog.Question().
		SetTitle("Versão do jogo").
		SetMessage("Não foi possível adivinhar a versão de:\n" + what + "\n\nQual árvore de jogo usar?")
	ffx := dlg.AddButton("FINAL FANTASY X")
	ffx2 := dlg.AddButton("FINAL FANTASY X-2")
	cancel := dlg.AddButton("Cancelar")
	dlg.SetDefaultButton(ffx)
	dlg.SetCancelButton(cancel)

	ffx.OnClick(func() { chosen = common.GameVersionFFX })
	ffx2.OnClick(func() { chosen = common.GameVersionFFX2 })
	cancel.OnClick(func() { cancelled = true })

	dlg.Show()
	if cancelled || chosen.String() == "" {
		return common.GameVersion{}, false
	}
	return chosen, true
}

// askMacrodic pergunta e coleta o macrodic.dcp quando o runtime de texto
// não o achou na pasta padrão (o TODO do appcore aponta exatamente aqui:
// apontar sob demanda no menu; detectar/flag no CLI).
func (c *Controller) askMacrodic() string {
	a := app()
	if a == nil {
		return ""
	}
	proceed := false
	dlg := a.Dialog.Question().
		SetTitle("Dicionário de macros").
		SetMessage("Os binários de texto precisam do macrodic.dcp para resolver tags MCR,\n" +
			"e ele não foi encontrado na pasta padrão (árvore do jogo).\n\n" +
			"Apontar o arquivo agora?")
	yes := dlg.AddButton("Apontar macrodic.dcp")
	cancel := dlg.AddButton("Cancelar")
	dlg.SetDefaultButton(yes)
	dlg.SetCancelButton(cancel)
	yes.OnClick(func() { proceed = true })
	dlg.Show()

	if !proceed {
		return ""
	}
	path, ok := c.pickOpenSingle("Selecionar macrodic.dcp", []application.FileFilter{
		{DisplayName: "Dicionário de macros (*.dcp)", Pattern: "*.dcp"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	})
	if !ok {
		return ""
	}
	return path
}

// confirmPopulate é a confirmação do "Popular dados": mostra o preview da
// lista embutida (plataforma ativa, todos os idiomas/versões) e o alerta de
// fonte não-pristine ANTES de gravar qualquer coisa. Cancelar é o default.
func (c *Controller) confirmPopulate(preview appcore.PopulateResult) bool {
	a := app()
	if a == nil {
		return false
	}
	msg := fmt.Sprintf(
		"Popular a árvore pristine da plataforma ativa (%s — FFX e FFX-2, todos os idiomas da lista) em:\n%s\n\n"+
			"Da lista: %d arquivos encontrados no container, %d já existem, %d serão gravados (≈%s).\n"+
			"Não encontrados no container: %d.\n\n"+
			"ATENÇÃO: a fonte precisa ser o container ORIGINAL. PSARC recriado com a tradução aplicada, ou .vbf appendado por ferramenta externa, entregam arquivos já traduzidos — divergências de hash serão recusadas e não escritas.\n\nContinuar?",
		preview.Platform, preview.Dest,
		preview.Total-preview.Missing, preview.Skipped, preview.ToWrite, formatBytes(preview.Bytes),
		preview.Missing)
	chosen := false
	cancelled := false
	dlg := a.Dialog.Question().
		SetTitle("Popular dados — " + preview.Platform).
		SetMessage(msg)
	popular := dlg.AddButton("Popular dados")
	cancelar := dlg.AddButton("Cancelar")
	dlg.SetDefaultButton(cancelar)
	dlg.SetCancelButton(cancelar)
	popular.OnClick(func() { chosen = true })
	cancelar.OnClick(func() { cancelled = true })
	dlg.Show()
	return chosen && !cancelled
}

// formatBytes formata bytes para os dialogs do menu (KB/MB com 1 casa).
func formatBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// confirmOverwrite é a pergunta de certeza antes de sobrescrever
// (dedupe/dupe). ok=false = cancelado (nada é feito).
func (c *Controller) confirmOverwrite(target string) bool {
	return nativedialog.ConfirmOverwrite(target)
}

// pickOpenSingle abre o seletor nativo de arquivo (um). ok=false = cancelado.
func (c *Controller) pickOpenSingle(title string, filters []application.FileFilter) (string, bool) {
	return nativedialog.PickOpenSingle(title, filters)
}

// pickOpenMulti abre o seletor nativo MULTI-arquivo. ok=false = cancelado
// (ou seleção vazia).
func (c *Controller) pickOpenMulti(title string, filters []application.FileFilter) ([]string, bool) {
	return nativedialog.PickOpenMulti(title, filters)
}

// textBinaryFilters são os filtros de seleção de binários de texto
// (extensões conhecidas do app).
func textBinaryFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Binários de texto do jogo (*.bin; *.dcp; *.sps2; *.msb)", Pattern: "*.bin;*.dcp;*.sps2;*.msb"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}

// artifactFilters filtra artefatos pelo formato (json/strings/csv/xlsx/po).
func artifactFilters(format appcore.ArtifactFormat, both bool) []application.FileFilter {
	if both {
		return []application.FileFilter{
			{DisplayName: "Artefatos de texto (*.json; *.strings; *.csv; *.xlsx; *.po)", Pattern: "*.json;*.strings;*.csv;*.xlsx;*.po"},
			{DisplayName: "JSON (*.json)", Pattern: "*.json"},
			{DisplayName: "Strings (*.strings)", Pattern: "*.strings"},
			{DisplayName: "CSV (*.csv)", Pattern: "*.csv"},
			{DisplayName: "XLSX (*.xlsx)", Pattern: "*.xlsx"},
			{DisplayName: "PO (*.po)", Pattern: "*.po"},
			{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
		}
	}
	ext := format.String()
	return []application.FileFilter{
		{DisplayName: fmt.Sprintf("Artefato %s (*.%s)", strings.ToUpper(ext), ext), Pattern: "*." + ext},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}

// classifyError traduz erros de filesystem para mensagens legíveis.
func classifyError(err error) string {
	return nativedialog.ClassifyError(err)
}
