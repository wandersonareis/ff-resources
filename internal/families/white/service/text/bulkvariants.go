package text

import (
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
)

func mergeBulkPreview(dst *common.BulkImportPreview, src common.BulkImportPreview) {
	if dst == nil {
		return
	}
	if dst.Mode == "" {
		dst.Mode = src.Mode
	}
	if dst.Format == "" {
		dst.Format = src.Format
	}
	if dst.Root == "" {
		dst.Root = src.Root
	}
	dst.AvailableFormats = mergeBulkFormats(dst.AvailableFormats, src.AvailableFormats)
	dst.Binaries += src.Binaries
	dst.Texts += src.Texts
	dst.Images += src.Images
	dst.SelectedBinaries += src.SelectedBinaries
	dst.SelectedTexts += src.SelectedTexts
	dst.SelectedImages += src.SelectedImages
	dst.IgnoredTexts += src.IgnoredTexts
	dst.IgnoredImages += src.IgnoredImages
	dst.UnchangedTexts += src.UnchangedTexts
	dst.IgnoredLanguageArtifacts += src.IgnoredLanguageArtifacts
	dst.ChangedTexts += src.ChangedTexts
	dst.Artifacts = append(dst.Artifacts, src.Artifacts...)
	dst.Issues = append(dst.Issues, src.Issues...)
	dst.Warnings = append(dst.Warnings, src.Warnings...)
	dst.Errors = append(dst.Errors, src.Errors...)
	if src.Conflict != nil && src.Conflict.Changed {
		if dst.Conflict == nil {
			dst.Conflict = &dto.FilelistConflict{}
		}
		filelist.MergeFilelistConflict(dst.Conflict, *src.Conflict)
	}
}

func mergeBulkResult(dst *common.BulkImportResult, src common.BulkImportResult) {
	if dst == nil {
		return
	}
	if dst.Mode == "" {
		dst.Mode = src.Mode
	}
	dst.Applied += src.Applied
	dst.BinariesApplied += src.BinariesApplied
	dst.TextsApplied += src.TextsApplied
	dst.ChangedTexts += src.ChangedTexts
	dst.ImagesApplied += src.ImagesApplied
	dst.TextErrors += src.TextErrors
	dst.ImageErrors += src.ImageErrors
	dst.BinaryErrors += src.BinaryErrors
	dst.Issues = append(dst.Issues, src.Issues...)
	dst.Warnings = append(dst.Warnings, src.Warnings...)
}

func mergeBulkFormats(dst, src []dto.BulkTextFormat) []dto.BulkTextFormat {
	index := map[string]int{}
	for i, f := range dst {
		index[strings.ToLower(f.Format)] = i
	}
	for _, f := range src {
		key := strings.ToLower(f.Format)
		if i, ok := index[key]; ok {
			dst[i].Files += f.Files
			if f.Newest > dst[i].Newest {
				dst[i].Newest = f.Newest
			}
			continue
		}
		index[key] = len(dst)
		dst = append(dst, f)
	}
	return dst
}
