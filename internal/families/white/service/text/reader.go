package text

import (
	"fmt"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

// PreviewImportTranslated varre <mods>/translated/text/<part> e devolve o
// resumo do lote SEM aplicar.
func (s *TextService) PreviewImportTranslated(part string, kinds []string) (dto.ImportBatch, error) {
	return s.PreviewImportTranslatedWithOptions(part, kinds, common.TextImportOptions{WriteMods: true})
}

// PreviewImportTranslatedWithOptions é o preview do lote com o destino
// explícito; a fonte do baseline segue o destino (Comprimir/Inserir).
func (s *TextService) PreviewImportTranslatedWithOptions(part string, kinds []string, opts common.TextImportOptions) (batch dto.ImportBatch, retErr error) {
	env := s.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("text.import.batch.preview", core.TextOperationFields(part, "batch", "translated", "preview", nil))
	defer func() { op.Finish(retErr, core.CountsFromImportBatch(batch)) }()
	opts = normalizedTextImportOptions(opts)
	wants := textKindSet(kinds)
	if len(wants) == 0 {
		return dto.ImportBatch{}, fmt.Errorf("nenhum tipo de texto selecionado")
	}
	if opts.Sources == nil {
		// Chamada antiga: o neutro é LEGADO de leitura; o preview roda uma vez
		// por sigla alvo, nunca no neutro.
		root, files, err := translatedTextBatchFiles(env, part)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		source := core.ValidationSourceFor(opts.WriteMods, opts.InsertFilelist)
		var out dto.ImportBatch
		first := true
		for _, target := range parts.Get(part).Siglas(env.Platform()) {
			o := opts
			o.Variant = target
			o.SourceVariant = core.SourceNeutral
			plan, err := buildTextImportPlan(env, part, root, files, wants, false, nil, source, o)
			if err != nil {
				return dto.ImportBatch{}, err
			}
			if first {
				out = plan.batch
				first = false
			} else {
				mergeImportBatch(&out, plan.batch)
			}
		}
		return out, nil
	}
	targets, err := core.ResolveTargetSources(env, part, opts.Sources)
	if err != nil {
		return dto.ImportBatch{}, err
	}
	source := core.ValidationSourceFor(opts.WriteMods, opts.InsertFilelist)
	var out dto.ImportBatch
	first := true
	for _, target := range parts.Get(part).Siglas(env.Platform()) {
		srcVariant, ok := targets[target]
		if !ok {
			continue
		}
		root, files, err := translatedTextBatchFilesVariant(env, part, srcVariant)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		if len(files) == 0 {
			continue
		}
		o := opts
		o.Variant = target
		o.SourceVariant = srcVariant
		if o.SourceVariant == "" {
			o.SourceVariant = core.SourceNeutral
		}
		plan, err := buildTextImportPlan(env, part, root, files, wants, false, nil, source, o)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		if first {
			out = plan.batch
			first = false
		} else {
			mergeImportBatch(&out, plan.batch)
		}
	}
	return out, nil
}

// PreviewImport lê UM arquivo e devolve o resumo do modal "Importar de…".
func (s *TextService) PreviewImport(part, path string, opts common.TextImportOptions) (summary dto.ImportSummary, retErr error) {
	env := s.env()
	part = common.NormalizePartID(part)
	opts = normalizedTextImportOptions(opts)
	op := logging.StartLongOperation("text.import.preview", core.TextOperationFields(part, "artifact", nodeImportFormat(path), "single", nil))
	defer func() { op.Finish(retErr, core.CountsFromImportSummary(summary)) }()
	source := core.ValidationSourceFor(opts.WriteMods, opts.InsertFilelist)
	wants := textKindSet(opts.Kinds)
	var out dto.ImportSummary
	sourceVariant := core.SourceVariantForPath(env, part, path)
	for i, target := range core.TargetRunVariants(env, part, path) {
		o := opts
		o.Variant = target
		o.SourceVariant = sourceVariant
		plan, err := buildTextImportPlan(env, part, "", []string{path}, wants, true, nil, source, o)
		if err != nil {
			return dto.ImportSummary{}, err
		}
		if i == 0 {
			out = plan.summary
			continue
		}
		mergeImportSummary(&out, plan.summary)
	}
	op.SetFields(core.TextOperationFields(part, out.Kind, out.Format, "single", out.Languages))
	return out, nil
}

func (s *TextService) PreviewImportNode(part, unitID, path string, opts common.TextImportOptions) (summary dto.ImportSummary, retErr error) {
	op := logging.StartLongOperation("text.import.node.preview", core.TextOperationFields(part, "node", nodeImportFormat(path), "preview", nil))
	defer func() { op.Finish(retErr, core.CountsFromImportSummary(summary)) }()
	return s.previewImportNode(part, unitID, path, opts)
}

// PreviewBulkImport monta o sumário SEM aplicar com o destino padrão
// (Comprimir). Mantido para compatibilidade; a UI usa a variante com options.
func (s *TextService) PreviewBulkImport(part, mode, textFormat string) (common.BulkImportPreview, error) {
	return s.PreviewBulkImportWithOptions(part, mode, textFormat, common.TextImportOptions{WriteMods: true})
}

// PreviewBulkImportWithOptions é o wrapper por áudio. Sources nil mantém o
// comportamento legado (um plano neutro); Sources não-nil resolve uma fonte por
// alvo e chama o motor uma vez por filelist.
func (s *TextService) PreviewBulkImportWithOptions(part, mode, textFormat string, opts common.TextImportOptions) (common.BulkImportPreview, error) {
	env := s.env()
	part = common.NormalizePartID(part)
	opts = normalizedTextImportOptions(opts)
	detected, derr := s.ListImportSources(part, mode, textFormat, opts.IncludeExports)
	if derr != nil {
		return common.BulkImportPreview{}, derr
	}
	if opts.Sources == nil {
		// Chamada antiga: fonte neutra é LEGADO de leitura; o preview roda por
		// sigla alvo para refletir a gravação (nunca no neutro).
		var out common.BulkImportPreview
		first := true
		for _, target := range parts.Get(part).Siglas(env.Platform()) {
			o := opts
			o.SourceVariant = core.SourceNeutral
			o.Variant = target
			one, err := s.previewBulkImportOne(part, mode, textFormat, o)
			if err != nil {
				return one, err
			}
			if first {
				out = one
				first = false
			} else {
				mergeBulkPreview(&out, one)
			}
		}
		out.DetectedSources = detected
		return out, nil
	}
	targets, err := core.ResolveTargetSources(env, part, opts.Sources)
	if err != nil {
		return common.BulkImportPreview{}, err
	}
	var out common.BulkImportPreview
	first := true
	for _, target := range parts.Get(part).Siglas(env.Platform()) {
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
