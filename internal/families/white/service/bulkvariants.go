package service

import (
	"ffresources/internal/families/white/profile/common"
	"strings"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/shared/dto"
)

// PreviewBulkImportWithOptions é o wrapper por áudio. Sources nil mantém o
// comportamento legado (um plano neutro); Sources não-nil resolve uma fonte por
// alvo e chama o motor uma vez por filelist.
func (s *Service) PreviewBulkImportWithOptions(part, mode, textFormat string, opts common.TextImportOptions) (common.BulkImportPreview, error) {
	part = config.NormalizePart(part)
	opts = normalizedTextImportOptions(opts)
	detected, derr := s.ListImportSources(part, mode, textFormat, opts.IncludeEdits)
	if derr != nil {
		return common.BulkImportPreview{}, derr
	}
	if opts.Sources == nil {
		o := opts
		o.SourceVariant = sourceNeutral
		o.Variant = ""
		out, err := s.previewBulkImportOne(part, mode, textFormat, o)
		if err != nil {
			return out, err
		}
		out.DetectedSources = detected
		return out, nil
	}
	targets, err := ResolveTargetSources(part, opts.Sources)
	if err != nil {
		return common.BulkImportPreview{}, err
	}
	var out common.BulkImportPreview
	first := true
	for _, target := range parts.Get(part).Siglas() {
		src, ok := targets[target]
		if !ok {
			continue
		}
		o := opts
		o.Variant = target
		o.SourceVariant = src
		one, err := s.previewBulkImportOne(part, mode, textFormat, o)
		if err != nil {
			return common.BulkImportPreview{}, err
		}
		if first {
			out = one
			first = false
		} else {
			mergeBulkPreview(&out, one)
		}
	}
	out.Sources = append([]string(nil), opts.Sources...)
	out.DetectedSources = detected
	return out, nil
}

// ImportBulk é o wrapper por áudio do apply.
func (s *Service) ImportBulk(part, mode, textFormat string, opts common.TextImportOptions) (common.BulkImportResult, error) {
	part = config.NormalizePart(part)
	opts = normalizedTextImportOptions(opts)
	if opts.Sources == nil {
		o := opts
		o.SourceVariant = sourceNeutral
		o.Variant = ""
		return s.importBulkOne(part, mode, textFormat, o)
	}
	targets, err := ResolveTargetSources(part, opts.Sources)
	if err != nil {
		return common.BulkImportResult{}, err
	}
	var out common.BulkImportResult
	first := true
	for _, target := range parts.Get(part).Siglas() {
		src, ok := targets[target]
		if !ok {
			continue
		}
		o := opts
		o.Variant = target
		o.SourceVariant = src
		one, err := s.importBulkOne(part, mode, textFormat, o)
		if err != nil {
			return out, err
		}
		if first {
			out = one
			first = false
		} else {
			mergeBulkResult(&out, one)
		}
	}
	return out, nil
}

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
		MergeFilelistConflict(dst.Conflict, *src.Conflict)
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
