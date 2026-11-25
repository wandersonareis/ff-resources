package services

import (
	"fmt"
	"strconv"
	"strings"

	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	loggingService "ffresources/internal/shared/logging"
	"ffresources/internal/shared/textlint"
)

// ffxLintOptions monta o lint das tags fixas do FFX. MCR/MACRO/UNK*/HEX/PUA
// são dinâmicas: o textlint valida só estrutura/nome.
func ffxLintOptions(version common.GameVersion) textlint.Options {
	return textlint.Options{
		Family:     textlint.FamilyFFX,
		FixedValue: ffxFixedValue(version),
		ColorReset: ffxColorReset,
	}
}

func ffxFixedValue(version common.GameVersion) func(string) bool {
	players := ffxencoding.PlayerCharTable(version)
	buttons := ffxencoding.ButtonTable()
	icons := ffxencoding.IconTable()
	return func(inner string) bool {
		name, rest, hasColon := strings.Cut(inner, ":")
		if !hasColon {
			return true
		}
		switch name {
		case "PC", "BUTTON", "ICON":
			parts := strings.SplitN(rest, ":", 2)
			if len(parts) != 2 {
				return false
			}
			idx, ok := ffxHexByte(parts[0])
			if !ok {
				return false
			}
			switch name {
			case "PC":
				_, ok = players[idx]
			case "BUTTON":
				_, ok = buttons[idx]
			case "ICON":
				_, ok = icons[idx]
			}
			return ok
		case "CLR", "COLOR":
			return ffxencoding.ColorExists(rest)
		}
		return true
	}
}

func ffxColorReset(inner string) bool {
	name, rest, hasColon := strings.Cut(inner, ":")
	if !hasColon || (name != "CLR" && name != "COLOR") {
		return false
	}
	return ffxencoding.ColorToByte(rest) == 0x41
}

func ffxHexByte(s string) (byte, bool) {
	if len(s) == 0 || len(s) > 2 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return 0, false
	}
	return byte(v), true
}

// lintImportRowFFX roda o lint no texto final (us reconciliado) e devolve a
// row bloqueada, com log estruturado.
func lintImportRowFFX(path, id string, row dto.TextRow, opts textlint.Options) []dto.ImportRowIssue {
	text := usText(row)
	if strings.TrimSpace(text) == "" {
		return nil
	}
	issues := textlint.Lint(text, opts)
	if len(issues) == 0 {
		return nil
	}

	key := dto.RowKey(row)
	line := row.ArtifactLine()
	lineLabel := "?"
	if line > 0 {
		lineLabel = strconv.Itoa(line)
	}
	if path == "" {
		path = "?"
	}

	reasons := make([]string, 0, len(issues))
	for _, issue := range issues {
		reasons = append(reasons, issue.Message)
	}
	joined := strings.Join(reasons, "; ")
	reason := fmt.Sprintf("linha %s key %s: tag inválida: %s", lineLabel, key, joined)

	loggingService.DiagWarn("text-lint",
		fmt.Sprintf("%s:%s key=%s: %s", path, lineLabel, key, joined),
		map[string]any{
			"file":    path,
			"line":    line,
			"key":     key,
			"index":   row.Index,
			"entry":   id,
			"reasons": reasons,
			"text":    truncateRowIssue(text),
		})

	return []dto.ImportRowIssue{{
		ID:     id,
		Key:    key,
		Index:  row.Index,
		Line:   line,
		File:   path,
		Text:   truncateRowIssue(text),
		Reason: reason,
	}}
}
