package service

import (
	"ffresources/internal/families/white/profile/common"
	"strings"

	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

func textOperationFields(part, kind, format, mode string, langs []string) logging.Fields {
	return logging.Fields{
		"version":   part,
		"part":      part,
		"kind":      normalizedLogValue(kind),
		"format":    normalizedLogValue(format),
		"mode":      normalizedLogValue(mode),
		"languages": normalizedLanguages(langs),
	}
}

func countsFromImportSummary(summary dto.ImportSummary) logging.Counts {
	total := summary.Rows
	if total == 0 {
		total = summary.EntryCount
	}
	return logging.Counts{
		Total:        total,
		Processed:    total,
		ChangedTexts: summary.ChangedTexts,
		Failed:       len(summary.Errors),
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

func countsFromBulkPreview(preview common.BulkImportPreview) logging.Counts {
	return logging.Counts{
		Total:        preview.SelectedBinaries + preview.SelectedTexts + preview.SelectedImages,
		Processed:    preview.SelectedBinaries + preview.SelectedTexts + preview.SelectedImages,
		Failed:       len(preview.Errors),
		Skipped:      len(preview.Warnings),
		ChangedTexts: preview.ChangedTexts,
	}
}

func countsFromBulkResult(result common.BulkImportResult) logging.Counts {
	failed := result.TextErrors + result.ImageErrors + result.BinaryErrors
	return logging.Counts{
		Total:        result.Applied + failed,
		Processed:    result.Applied + failed,
		Written:      result.Applied,
		Failed:       failed,
		Skipped:      len(result.Warnings),
		ChangedTexts: result.ChangedTexts,
	}
}

func countsFromTextSearch(response common.TextSearchResponse) logging.Counts {
	return logging.Counts{Total: response.TotalRows, Processed: response.TotalRows}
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

func countsFromFilelistExtract(result FilelistExtractResult) logging.Counts {
	return logging.Counts{
		Total:     result.Requested,
		Processed: result.Written + result.Skipped + len(result.Errors),
		Written:   result.Written,
		Failed:    len(result.Errors),
		Skipped:   result.Skipped,
	}
}

func countCollectionRows(collection dto.Collection) int {
	total := 0
	for _, entry := range collection {
		total += len(entry.Rows)
	}
	return total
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
