package menu

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/platform/nativedialog"
	"ffresources/internal/shared/dto"

	whiteservice "ffresources/internal/families/white/service"
)

// fail mostra o erro classificado (filesystem/permissão/rede) em um diálogo.
func fail(op string, err error) {
	if err == nil {
		return
	}
	nativedialog.Error(op+" — erro", nativedialog.ClassifyError(err))
}

// existingTargets filtra os caminhos que já existem.
func existingTargets(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// confirmOverwriteTargets pergunta uma vez antes de sobrescrever os destinos.
func confirmOverwriteTargets(targets []string) bool {
	if len(targets) == 0 {
		return true
	}
	msg := "Os arquivos abaixo já existem e serão SOBSCRITOS:\n" +
		joinCapped(targets, 8) + "\n\nContinuar?"
	idx, ok := nativedialog.Choose("Arquivo já existe", msg, "Sobrescrever", "Cancelar")
	return ok && idx == 0
}

// askDestination pergunta o destino (Comprimir/Inserir/Ambos) e valida a
// instalação do jogo quando o filelist foi escolhido.
func (c *Controller) askDestination(part, title string) (writeMods, insertFilelist, ok bool) {
	idx, ok := nativedialog.Choose(
		title+" — destino",
		"Onde aplicar o resultado?",
		"Comprimir (mods)",
		"Inserir no filelist",
		"Ambos",
		"Cancelar",
	)
	if !ok {
		return false, false, false
	}
	switch idx {
	case 0:
		return true, false, true
	case 1:
		if !c.insertAvailable(part, title) {
			return false, false, false
		}
		return false, true, true
	case 2:
		if !c.insertAvailable(part, title) {
			return false, false, false
		}
		return true, true, true
	default:
		return false, false, false
	}
}

// insertAvailable valida a raiz do jogo antes de oferecer a inserção.
func (c *Controller) insertAvailable(part, title string) bool {
	v := c.svc.ValidateGameRoot(part)
	if v.Configured && v.OK {
		return true
	}
	var msg string
	if !v.Configured {
		msg = "A instalação do " + partLabel(part) + " não está configurada.\n\n" +
			"Configure a raiz do jogo ou escolha Comprimir (mods)."
	} else {
		msg = "A instalação configurada do " + partLabel(part) + " não foi validada:\n" +
			strings.Join(v.Errors, "\n")
	}
	nativedialog.Warn(title+" — inserir no filelist", msg)
	return false
}

// isFilelistConflict detecta o conflito de alvo alterado fora do app.
func isFilelistConflict(err error) bool {
	var conflict *whiteservice.FilelistConflictError
	return errors.As(err, &conflict)
}

// joinCapped junta linhas limitando a lista (o diálogo não faz scroll
// infinito).
func joinCapped(lines []string, max int) string {
	if len(lines) <= max {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[:max], "\n") + fmt.Sprintf("\n… e mais %d", len(lines)-max)
}

func importSummaryMessage(s dto.ImportSummary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Arquivo: %s\n", filepath.Base(s.Path))
	fmt.Fprintf(&b, "Formato: %s\n", strings.ToUpper(s.Format))
	if s.Kind != "" {
		fmt.Fprintf(&b, "Kind: %s\n", kindLabel(s.Kind))
	}
	fmt.Fprintf(&b, "Unidades: %d\n", s.EntryCount)
	fmt.Fprintf(&b, "Textos que mudam: %d\n", s.ChangedTexts)
	if len(s.Warnings) > 0 {
		fmt.Fprintf(&b, "\nAvisos (%d):\n%s\n", len(s.Warnings), joinCapped(s.Warnings, 6))
	}
	if len(s.Skipped) > 0 {
		fmt.Fprintf(&b, "\nRows fora do import: %d\n", len(s.Skipped))
	}
	if len(s.Errors) > 0 {
		fmt.Fprintf(&b, "\nErros (%d):\n%s\n", len(s.Errors), joinCapped(s.Errors, 6))
	}
	return strings.TrimSpace(b.String())
}

func batchSummaryMessage(b dto.ImportBatch) string {
	var out strings.Builder
	fmt.Fprintf(&out, "Raiz: %s\n", b.Root)
	fmt.Fprintf(&out, "Arquivos: %d\n", len(b.Files))
	fmt.Fprintf(&out, "Unidades: %d\n", b.EntryCount)
	fmt.Fprintf(&out, "Textos que mudam: %d\n", b.ChangedTexts)
	if len(b.Kinds) > 0 {
		fmt.Fprintf(&out, "Kinds: %s\n", strings.Join(b.Kinds, ", "))
	}
	if len(b.Warnings) > 0 {
		fmt.Fprintf(&out, "\nAvisos (%d):\n%s\n", len(b.Warnings), joinCapped(b.Warnings, 6))
	}
	if len(b.Errors) > 0 {
		fmt.Fprintf(&out, "\nErros (%d):\n%s\n", len(b.Errors), joinCapped(b.Errors, 6))
	}
	return strings.TrimSpace(out.String())
}

func imagePairMessage(s dto.ImageImportFileSummary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Arquivo: %s\n", filepath.Base(s.Path))
	fmt.Fprintf(&b, "Formato esperado: %s\n", s.FormatExpected)
	fmt.Fprintf(&b, "Formato do DDS: %s\n", s.FormatActual)
	fmt.Fprintf(&b, "Dimensões: %dx%d (esperado %dx%d)\n", s.WidthActual, s.HeightActual, s.WidthExpected, s.HeightExpected)
	fmt.Fprintf(&b, "Mipmaps: %d (esperado %d)\n", s.MipsActual, s.MipsExpected)
	if len(s.Warnings) > 0 {
		fmt.Fprintf(&b, "\nAvisos:\n%s\n", joinCapped(s.Warnings, 6))
	}
	if len(s.Errors) > 0 {
		fmt.Fprintf(&b, "\nErros:\n%s\n", joinCapped(s.Errors, 6))
	}
	return strings.TrimSpace(b.String())
}

func imagePreviewMessage(p dto.ImageImportPreview) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Raiz: %s\n", p.Root)
	fmt.Fprintf(&b, "Candidatos: %d\n", p.Max)
	fmt.Fprintf(&b, "Novos/diferentes: %d\n", p.NewCount)
	fmt.Fprintf(&b, "Idênticos: %d\n", p.IdenticalCount)
	if len(p.Errors) > 0 {
		fmt.Fprintf(&b, "\nErros (%d):\n%s\n", len(p.Errors), joinCapped(p.Errors, 6))
	}
	return strings.TrimSpace(b.String())
}
