package services

import (
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

func textOperationFields(version common.GameVersion, kind, format string, langs []string) logging.Fields {
	return logging.Fields{
		"version":   version.String(),
		"kind":      normalizedLogValue(kind),
		"format":    normalizedLogValue(format),
		"languages": normalizedLanguages(langs),
	}
}

func imageOperationFields(version common.GameVersion, kind, format, mode string) logging.Fields {
	return logging.Fields{
		"version": version.String(),
		"kind":    normalizedLogValue(kind),
		"format":  normalizedLogValue(format),
		"mode":    normalizedLogValue(mode),
	}
}

func countsFromImportSummary(summary dto.ImportSummary) logging.Counts {
	total := summary.Rows
	if total == 0 {
		total = summary.EntryCount
	}
	failed := len(summary.Errors)
	return logging.Counts{
		Total:        total,
		Processed:    total,
		ChangedTexts: summary.ChangedTexts,
		Failed:       failed,
		Skipped:      len(summary.Skipped),
	}
}

func countsFromImportBatch(batch dto.ImportBatch) logging.Counts {
	return logging.Counts{
		Total:        batch.EntryCount,
		Processed:    batch.EntryCount,
		ChangedTexts: batch.ChangedTexts,
		Failed:       len(batch.Errors),
		Skipped:      len(batch.Warnings),
	}
}

func countCollectionRows(collection dto.Collection) int {
	total := 0
	for _, entry := range collection {
		total += len(entry.Rows)
	}
	return total
}

func countEntryRows(entry dto.FileEntry) int {
	return len(entry.Rows)
}

func countsFromBatchResult(result dto.BatchResult) logging.Counts {
	return logging.Counts{
		Total:     result.Total,
		Processed: len(result.Done) + len(result.Failed) + len(result.Skipped),
		Written:   len(result.Done),
		Failed:    len(result.Failed),
		Skipped:   len(result.Skipped),
	}
}

func countsFromImageImportResult(result dto.ImageImportResult) logging.Counts {
	return logging.Counts{
		Total:     result.Total,
		Processed: len(result.Updated) + len(result.Failed),
		Written:   len(result.Updated),
		Failed:    len(result.Failed),
		Skipped:   len(result.Warnings),
	}
}

func normalizedLogValue(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "other"
	}
	return value
}

func normalizedLanguages(langs []string) []string {
	if len(langs) == 0 {
		return nil
	}
	out := make([]string, 0, len(langs))
	seen := map[string]bool{}
	for _, lang := range langs {
		lang = strings.ToLower(strings.TrimSpace(lang))
		if lang == "" || seen[lang] {
			continue
		}
		seen[lang] = true
		out = append(out, lang)
		if len(out) == 8 {
			break
		}
	}
	return out
}
