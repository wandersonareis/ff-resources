package text

import (
	"fmt"
	"strconv"
	"strings"

	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	loggingService "ffresources/internal/shared/logging"
	"ffresources/internal/shared/textlint"
)

// FF13LintOptions monta o lint da unidade: catálogo de pares do codec do
// idioma primário e o reset de cor = par "White" da tabela. Sem codec, valida
// só estrutura/nome.
func FF13LintOptions(part, kind string, unit *core.TextUnit) textlint.Options {
	opts := textlint.Options{
		Family: textlint.FamilyFF13,
		// O limite de legendas é o TODO do textlint; o kind fica provisório.
		Dialogue: kind == parts.KindEvent || kind == parts.KindScenario,
	}
	// Descomente para desabilitar a validação de tags no FF13.
	// opts.Disabled = true
	if unit == nil {
		return opts
	}
	tc, err := preparedTextCodec(part, unit.PrimaryLang)
	if err != nil {
		return opts
	}
	opts.FixedValue = tc.HasTag

	var whiteB1, whiteB2 byte
	foundWhite := false
	for _, color := range tc.Colors {
		if strings.EqualFold(color.Name, "White") {
			whiteB1, whiteB2, foundWhite = color.B1, color.B2, true
			break
		}
	}
	opts.ColorReset = func(inner string) bool {
		if b1, b2, ok := ff13TagPair(inner); ok && foundWhite {
			return b1 == whiteB1 && b2 == whiteB2
		}
		return ff13WhiteName(inner)
	}
	return opts
}

// LintTextRowFF13 roda o lint no target e devolve a row bloqueada (se houver).
func LintTextRowFF13(unitID, file string, row dto.TextRow, opts textlint.Options) []dto.ImportRowIssue {
	text := row.Target
	if strings.TrimSpace(text) == "" {
		return nil
	}
	issues := textlint.Lint(text, opts)
	if len(issues) == 0 {
		return nil
	}
	return textLintIssuesToRowIssue(unitID, file, row, text, issues)
}

// textLintIssuesToRowIssue converte os issues em UMA row ignorada e registra o
// log estruturado (motivo, arquivo, linha física, key e índice).
func textLintIssuesToRowIssue(unitID, file string, row dto.TextRow, text string, issues []textlint.Issue) []dto.ImportRowIssue {
	key := core.TextNodeRowName(row)
	if key == "" {
		key = strconv.Itoa(row.Index)
	}
	line := row.ArtifactLine()
	lineLabel := "?"
	if line > 0 {
		lineLabel = strconv.Itoa(line)
	}
	if file == "" {
		file = "?"
	}

	reasons := make([]string, 0, len(issues))
	blocking := false
	for _, issue := range issues {
		reasons = append(reasons, issue.Message)
		if textlint.MandatoryClosure(issue.Code) {
			blocking = true
		}
	}
	joined := strings.Join(reasons, "; ")
	// Chave e valor no mesmo par do .strings ("key = value"): o revisor vê o
	// texto exato que falhou, em qualquer formato de artefato.
	reason := fmt.Sprintf("linha %s: %s = %q: tag inválida: %s", lineLabel, key, truncateImportText(text), joined)

	// O log persistido NÃO leva chave/valor (conteúdo do jogo): o par
	// "key = value" vive no Reason, que o modal exibe. Aqui fica só a
	// coordenada técnica.
	loggingService.DiagWarn("text-lint",
		fmt.Sprintf("tag inválida na linha %s", lineLabel),
		map[string]any{
			"line":     line,
			"index":    row.Index,
			"issues":   len(issues),
			"blocking": blocking,
		})

	return []dto.ImportRowIssue{{
		ID:       unitID,
		Key:      key,
		Index:    row.Index,
		Line:     line,
		File:     file,
		Text:     truncateImportText(text),
		Reason:   reason,
		Blocking: blocking,
	}}
}

// ff13TagPair devolve os dois primeiros bytes hex da tag (CLR:F9:40:White).
func ff13TagPair(inner string) (byte, byte, bool) {
	_, rest, hasColon := strings.Cut(inner, ":")
	if !hasColon {
		return 0, 0, false
	}
	parts := strings.SplitN(strings.TrimSpace(rest), ":", 3)
	if len(parts) < 2 {
		return 0, 0, false
	}
	b1, ok1 := ff13HexByte(parts[0])
	b2, ok2 := ff13HexByte(parts[1])
	return b1, b2, ok1 && ok2
}

// ff13WhiteName é o fallback de reset quando não há codec: nome display White.
func ff13WhiteName(inner string) bool {
	_, rest, _ := strings.Cut(inner, ":")
	parts := strings.SplitN(strings.TrimSpace(rest), ":", 3)
	return len(parts) >= 3 && strings.EqualFold(strings.TrimSpace(parts[2]), "White")
}

func ff13HexByte(s string) (byte, bool) {
	if len(s) == 0 || len(s) > 2 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return 0, false
	}
	return byte(v), true
}
