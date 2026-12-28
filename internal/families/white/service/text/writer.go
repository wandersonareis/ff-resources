package text

import (
	"fmt"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/fsutil"
	logging "ffresources/internal/shared/logging"
)

// EnsureTranslatedDirs garante as pastas de UMA variante de áudio:
// <mods>/translated/text/<part>_<sigla> e <mods>/translated/images/<part>_<sigla>.
// É chamado SOMENTE pelos cliques de import (bulk e seletores de arquivo), com
// a variante já resolvida: a raiz neutra é leitura de legado e NÃO é criada
// (ErrNeutralReadOnly). Se a pasta já existe, é reaproveitada.
func (TextService) EnsureTranslatedDirs(part, variant string) error {
	env := TextService{}.env()
	part = common.NormalizePartID(part)
	v, err := core.RequireSourceVariant(env, part, variant)
	if err != nil {
		return err
	}
	return fsutil.EnsureDirs(core.TranslatedTextRootVariant(env, part, v), core.TranslatedImagesRootVariant(env, part, v))
}

// ImportTranslated aplica o lote de texto com os destinos escolhidos.
func (s *TextService) ImportTranslated(part string, kinds []string, opts common.TextImportOptions) (batch dto.ImportBatch, retErr error) {
	env := s.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("text.import.batch.apply", core.TextOperationFields(part, "batch", "translated", "apply", nil))
	defer func() { op.Finish(retErr, core.CountsFromImportBatch(batch)) }()
	opts = normalizedTextImportOptions(opts)
	wants := textKindSet(kinds)
	if len(wants) == 0 {
		return dto.ImportBatch{}, fmt.Errorf("nenhum tipo de texto selecionado")
	}
	if opts.Sources == nil {
		// Chamada antiga: o neutro é LEGADO de leitura; a gravação roda uma vez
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
			if err := s.applyTextImportPlan(part, plan, o); err != nil {
				return plan.batch, err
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
		if err := s.applyTextImportPlan(part, plan, o); err != nil {
			return plan.batch, err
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

// ImportFile aplica UM arquivo e devolve quantos textos mudaram.
func (s *TextService) ImportFile(part, path string, opts common.TextImportOptions) (changed int, retErr error) {
	env := s.env()
	part = common.NormalizePartID(part)
	opts = normalizedTextImportOptions(opts)
	op := logging.StartLongOperation("text.import.apply", core.TextOperationFields(part, "artifact", nodeImportFormat(path), "single", nil))
	defer func() {
		failed := 0
		if retErr != nil {
			failed = 1
		}
		op.Finish(retErr, logging.Counts{Total: 1, Processed: 1, Failed: failed, ChangedTexts: changed})
	}()
	source := core.ValidationSourceFor(opts.WriteMods, opts.InsertFilelist)
	wants := textKindSet(opts.Kinds)
	total := 0
	sourceVariant := core.SourceVariantForPath(env, part, path)
	for _, target := range core.TargetRunVariants(env, part, path) {
		o := opts
		o.Variant = target
		o.SourceVariant = sourceVariant
		plan, err := buildTextImportPlan(env, part, "", []string{path}, wants, true, nil, source, o)
		if err != nil {
			return total, err
		}
		op.SetFields(core.TextOperationFields(part, plan.summary.Kind, plan.summary.Format, "single", plan.summary.Languages))
		if err := s.applyTextImportPlan(part, plan, o); err != nil {
			return total, err
		}
		if plan.summary.ChangedTexts == 0 && len(plan.batch.Errors) > 0 {
			return total, fmt.Errorf("%s", plan.batch.Errors[0])
		}
		total += plan.summary.ChangedTexts
	}
	return total, nil
}

// ImportNode revalida e aplica o arquivo na unidade.
func (s *TextService) ImportNode(part, unitID, path string, opts common.TextImportOptions) (summary dto.ImportSummary, retErr error) {
	env := s.env()
	op := logging.StartLongOperation("text.import.node.apply", core.TextOperationFields(part, "node", nodeImportFormat(path), "apply", nil))
	defer func() { op.Finish(retErr, core.CountsFromImportSummary(summary)) }()
	opts = normalizedTextImportOptions(opts)
	if err := prepareNodeOptions(env, part, path, &opts); err != nil {
		return dto.ImportSummary{}, err
	}
	summary, err := s.previewImportNode(part, unitID, path, opts)
	if err != nil {
		return summary, err
	}
	if !summary.Compatible {
		return summary, fmt.Errorf("importação incompatível: %s", strings.Join(summary.Errors, "; "))
	}
	if summary.Binary {
		return summary, s.applyImportNodeBinary(part, unitID, path, summary.Format, opts)
	}
	source := core.ValidationSourceFor(opts.WriteMods, opts.InsertFilelist)
	return s.applyImportNodeText(part, unitID, path, summary, source, opts)
}

// ImportBulk é o wrapper por áudio do apply.
func (s *TextService) ImportBulk(part, mode, textFormat string, opts common.TextImportOptions) (common.BulkImportResult, error) {
	env := s.env()
	part = common.NormalizePartID(part)
	opts = normalizedTextImportOptions(opts)
	if opts.Sources == nil {
		// Chamada antiga: a fonte neutra é LEGADO de leitura; a gravação roda
		// uma vez por sigla alvo, nunca no neutro.
		var out common.BulkImportResult
		first := true
		for _, target := range parts.Get(part).Siglas(env.Platform()) {
			o := opts
			o.SourceVariant = core.SourceNeutral
			o.Variant = target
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
	targets, err := core.ResolveTargetSources(env, part, opts.Sources)
	if err != nil {
		return common.BulkImportResult{}, err
	}
	var out common.BulkImportResult
	first := true
	for _, target := range parts.Get(part).Siglas(env.Platform()) {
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
