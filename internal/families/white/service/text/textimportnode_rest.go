package text

// IMPORT POR NÓ DO FILELIST: a extensão decide o caminho.
//   .json/.strings/.csv/.xlsx/.po → artefato de texto (chaves/rows)
//   .ztr/.bin                     → binário/container (só tamanho; TODO conteúdo)
import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/contentvalidation"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/images"
	"ffresources/internal/shared/dto"
)

func nodeImportFormat(path string) string {
	return strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
}

func isTextArtifactFormat(ext string) bool {
	switch ext {
	case "json", "strings", "csv", "xlsx", "po":
		return true
	}
	return false
}

// PreviewImportNode valida UM arquivo contra a unidade alvo.
func prepareNodeOptions(env *common.Env, part, path string, opts *common.TextImportOptions) error {
	if opts == nil {
		return nil
	}
	target, err := core.NodeTargetVariant(part, opts.Variant)
	if err != nil {
		return err
	}
	if err := core.EnsureNodeSource(env, part, target, path); err != nil {
		return err
	}
	opts.Variant = target
	opts.SourceVariant = core.SourceVariantForPath(env, part, path)
	if opts.SourceVariant == "" {
		opts.SourceVariant = core.SourceNeutral
	}
	return nil
}

func (s *TextService) previewImportNode(part, unitID, path string, opts common.TextImportOptions) (dto.ImportSummary, error) {
	env := s.env()
	if err := prepareNodeOptions(env, part, path, &opts); err != nil {
		return dto.ImportSummary{}, err
	}
	ext := nodeImportFormat(path)
	if isTextArtifactFormat(ext) {
		return s.previewImportNodeText(part, unitID, path, ext, opts)
	}
	if ext == "ztr" || ext == "bin" {
		return s.previewImportNodeBinary(part, unitID, path, ext, opts)
	}
	return dto.ImportSummary{}, fmt.Errorf("extensão não suportada: %s", ext)
}

// findArtifactEntry localiza a unidade no artefato. ok=false quando o
// arquivo é de outra unidade (artifactUnit devolve o id real).
func findArtifactEntry(part, unitID string, c dto.Collection) (dto.FileEntry, string, bool) {
	if e, ok := c[unitID]; ok {
		return e, unitID, true
	}
	for id, e := range c {
		key := strings.ToLower(strings.TrimSpace(e.Metadata.Key))
		// v4 tabular: o metadata.key é o path interno da unidade, sem part.
		if strings.TrimSpace(e.Metadata.ID) == unitID ||
			key == strings.ToLower(unitID) ||
			key == strings.ToLower(part+"/"+unitID) ||
			strings.HasSuffix(key, "/"+strings.ToLower(unitID)) {
			return e, id, true
		}
	}
	if len(c) == 1 {
		for id := range c {
			return dto.FileEntry{}, id, false
		}
	}
	return dto.FileEntry{}, "", false
}

// previewImportNodeText valida chaves/rows contra o nó do filelist (sem
// aplicar). O serviço compara por ocorrência de chave: 1+ casada = compatível;
// nenhuma = incompatível.
func (s *TextService) previewImportNodeText(part, unitID, path, ext string, opts common.TextImportOptions) (dto.ImportSummary, error) {
	env := s.env()
	unitID = strings.TrimSpace(unitID)
	summary := dto.ImportSummary{
		Path: path, Format: ext, Version: part, Unit: unitID, Variant: opts.Variant,
		Languages: []string{}, Entries: []dto.ImportEntryInfo{},
		Usages: []dto.ImportUsage{}, Warnings: []string{},
		Skipped: []dto.ImportRowIssue{}, Errors: []string{},
		SavesBinary: opts.WriteMods,
	}
	opts = normalizedTextImportOptions(opts)
	source := core.ValidationSourceFor(opts.WriteMods, opts.InsertFilelist)
	v, err := s.ValidateText(part, source, dto.TextValidateItem{
		UnitID: unitID, Path: path, Variant: opts.Variant, SkipIdentical: opts.SkipIdentical, OverlayMods: true,
	})
	if err != nil {
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	// Versão do FORMATO do artefato para o aviso de identidade na UI
	// (gtk1 na v4 × SourceKey no legado). O binário pronto (ztr/bin) não tem
	// gramática de artefato: fica 0 e o aviso não aparece.
	summary.FormatVersion = artifactFormatVersion(env, path)
	summary.Kind = v.Kind
	summary.Rows = v.Rows
	summary.UnitKeys = v.UnitKeys
	summary.KeysPresent = v.KeysPresent
	summary.KeysMissing = v.KeysMissing
	summary.KeysExtra = v.KeysExtra
	summary.ChangedTexts = v.Changed
	summary.MissingKeys = v.MissingKeys
	summary.Compatible = v.Compatible
	summary.Conflict = v.Conflict
	summary.Warnings = append(summary.Warnings, v.Warnings...)
	summary.Errors = append(summary.Errors, v.Errors...)
	summary.Entries = []dto.ImportEntryInfo{{
		ID: unitID, Key: part + "/" + unitID,
		IndexCount: v.Rows, StoreIndexCount: v.UnitKeys,
		ChangedTexts: v.Changed,
		KeysPresent:  v.KeysPresent, KeysMissing: v.KeysMissing, KeysExtra: v.KeysExtra,
	}}
	return summary, nil
}

// unitBaseBytes lê o ORIGINAL que serve de baseline: o arquivo cru da unidade
// (ZTR ou container WPD) na fonte já resolvida (data ou filelist).
func unitBaseBytes(unit *core.TextUnit) ([]byte, error) {
	src, ok := unit.Sources[unit.PrimaryLang]
	if !ok {
		return nil, fmt.Errorf("arquivo primário ausente na unidade %s", unit.ID)
	}
	return core.ReadSource(src.Source)
}

// wpdZtrRecord devolve os bytes do registro .ztr de um container WPD.
func wpdZtrRecord(base []byte) ([]byte, error) {
	f, err := wpd.Read(base)
	if err != nil {
		return nil, err
	}
	for _, r := range f.Header.Records {
		if strings.EqualFold(r.Extension, "ztr") {
			if data, ok := f.ExtractRecord(r.Name, r.Extension); ok {
				return data, nil
			}
			break
		}
	}
	return nil, fmt.Errorf("container WPD sem registro .ztr")
}

// wpdReplaceZtr devolve o container com o registro .ztr trocado.
func wpdReplaceZtr(base, ztr []byte) ([]byte, error) {
	f, err := wpd.Read(base)
	if err != nil {
		return nil, err
	}
	parts := make([]wpd.Part, 0, len(f.Header.Records))
	for _, r := range f.Header.Records {
		data, ok := f.ExtractRecord(r.Name, r.Extension)
		if !ok {
			return nil, fmt.Errorf("registro %s.%s não encontrado", r.Name, r.Extension)
		}
		if strings.EqualFold(r.Extension, "ztr") {
			data = ztr
		}
		parts = append(parts, wpd.Part{Name: r.Name, Extension: r.Extension, Data: data})
	}
	return wpd.WriteFromParts(parts)
}

// previewImportNodeBinary valida o conteúdo (chaves ZTR) além do tamanho.
func (s *TextService) previewImportNodeBinary(part, unitID, path, ext string, opts common.TextImportOptions) (dto.ImportSummary, error) {
	env := s.env()
	opts = normalizedTextImportOptions(opts)
	summary := dto.ImportSummary{
		Path: path, Format: ext, Version: part, Unit: unitID, Variant: opts.Variant,
		Languages: []string{}, Entries: []dto.ImportEntryInfo{},
		Usages: []dto.ImportUsage{}, Warnings: []string{},
		Skipped: []dto.ImportRowIssue{}, Errors: []string{},
		SavesBinary: opts.WriteMods, Binary: true, Compatible: true,
	}
	mode := core.BaselineModeFor(opts.WriteMods, opts.InsertFilelist)
	effective, unit, err := resolveBaselineTextUnit(env, part, unitID, mode, opts.Variant)
	if err != nil {
		if effective == dto.ValidationSourceData {
			summary.Warnings = append(summary.Warnings, missingInDataMessage(env, unitID, part))
			return summary, nil
		}
		summary.Compatible = false
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	summary.Kind = unit.Kind
	if c := filelist.ConflictForUnitVariant(env, part, unit, opts.Variant); c.Changed {
		summary.Conflict = &c
	}
	imp, err := os.ReadFile(path)
	if err != nil {
		summary.Compatible = false
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	base, err := unitBaseBytes(unit)
	if err != nil {
		summary.Compatible = false
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	var original []byte
	var contentErr error
	switch {
	case ext == "bin":
		if unit.Container != "wpd" {
			summary.Compatible = false
			summary.Errors = append(summary.Errors, ".bin só é aceito em container WPD")
			return summary, nil
		}
		original = base
		report, verr := core.ValidateWPDText(base, imp)
		contentErr = verr
		if verr == nil {
			applyTextReportToSummary(&summary, report, unitID, effective)
		}
	case unit.Container == "wpd":
		original, err = wpdZtrRecord(base)
		if err == nil {
			report, verr := core.ValidateZTRText(original, imp)
			contentErr = verr
			if verr == nil {
				applyTextReportToSummary(&summary, report, unitID, effective)
			}
		}
	default:
		original = base
		report, verr := core.ValidateZTRText(base, imp)
		contentErr = verr
		if verr == nil {
			applyTextReportToSummary(&summary, report, unitID, effective)
		}
	}
	if err != nil {
		summary.Compatible = false
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	if contentErr != nil {
		summary.Compatible = false
		summary.Errors = append(summary.Errors, contentErr.Error())
		return summary, nil
	}
	origLen := int64(len(original))
	newLen := int64(len(imp))
	summary.SizeOriginal = origLen
	summary.SizeImported = newLen
	summary.SizeDelta = newLen - origLen
	if origLen > 0 {
		summary.SizePercent = float64(newLen-origLen) * 100 / float64(origLen)
		summary.SizeWarning = newLen < origLen*7/10 || newLen > origLen*13/10
	} else {
		summary.SizeWarning = newLen != 0
	}
	if summary.SizeWarning {
		summary.Warnings = append(summary.Warnings, fmt.Sprintf(
			"tamanho fora de 30%% do original: original %d bytes, importado %d bytes (Δ %+d, %+.1f%%)",
			origLen, newLen, summary.SizeDelta, summary.SizePercent))
	}
	return summary, nil
}

func applyTextReportToSummary(summary *dto.ImportSummary, report contentvalidation.TextReport, unitID, source string) {
	summary.KeysPresent = report.Present
	summary.KeysMissing = report.Missing
	summary.KeysExtra = report.Extra
	summary.MissingKeys = report.MissingKeys
	summary.Rows = report.Present + report.Extra
	summary.UnitKeys = report.Present + report.Missing
	summary.Compatible = report.Compatible
	warnings, errors := core.TextReportIssues(report, unitID, source)
	summary.Warnings = append(summary.Warnings, warnings...)
	summary.Errors = append(summary.Errors, errors...)
}

func (s *TextService) applyImportNodeBinary(part, unitID, path, ext string, opts common.TextImportOptions) error {
	env := s.env()
	mode := core.BaselineModeFor(opts.WriteMods, opts.InsertFilelist)
	_, unit, err := resolveBaselineTextUnit(env, part, unitID, mode, opts.Variant)
	if err != nil {
		return err
	}
	imp, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var blob []byte
	switch {
	case ext == "bin":
		if unit.Container != "wpd" {
			return fmt.Errorf(".bin só é aceito em container WPD")
		}
		blob = imp
	case unit.Container == "wpd":
		base, berr := unitBaseBytes(unit)
		if berr != nil {
			return berr
		}
		blob, err = wpdReplaceZtr(base, imp)
		if err != nil {
			return err
		}
	default:
		blob = imp
	}
	if opts.WriteMods {
		if err := images.WriteModsFileVariant(env, part, opts.Variant, unit.Primary, blob); err != nil {
			return err
		}
	}
	if opts.InsertFilelist {
		out, ierr := (&filelist.FilelistService{}).InsertBlobs(part, []filelist.InsertItem{{RelPath: unit.Primary, Data: blob, Variant: opts.Variant}}, opts.FilelistConflictResolution)
		if ierr != nil {
			return ierr
		}
		if len(out) == 0 || !out[0].Inserted {
			return fmt.Errorf("não indexado no filelist: %s", unit.Primary)
		}
	}
	invalidateCollection(env, part)
	return nil
}

func (s *TextService) applyImportNodeText(part, unitID, path string, summary dto.ImportSummary, source string, opts common.TextImportOptions) (dto.ImportSummary, error) {
	env := s.env()
	c, _, _, err := parseTextArtifact(env, path)
	if err != nil {
		return summary, err
	}
	entry, _, ok := findArtifactEntry(part, unitID, c)
	if !ok {
		return summary, fmt.Errorf("unidade não encontrada no arquivo")
	}
	unit, effective, err := resolveValidationTextUnit(env, part, unitID, source, opts.Variant)
	if err != nil {
		return summary, err
	}
	content, err := loadTextContentVariant(env, part, unit, true, opts.Variant)
	if err != nil {
		return summary, err
	}
	lintOpts := FF13LintOptions(env, part, unit.Kind, unit)
	lintRow := func(row dto.TextRow) []dto.ImportRowIssue {
		return LintTextRowFF13(env, part, unit, unitID, path, row, lintOpts)
	}
	m := matchTextRows(unitID, entry.Rows, content, opts.SkipIdentical, lintRow)
	// Só a Issue bloqueante é row ignorada; aviso não bloqueante foi
	// aplicado e entra como aviso.
	var lintWarnings []dto.ImportRowIssue
	for _, issue := range m.lint {
		if issue.Blocking {
			summary.Skipped = append(summary.Skipped, issue)
			continue
		}
		lintWarnings = append(lintWarnings, issue)
	}
	if len(lintWarnings) > 0 {
		summary.Warnings = append(summary.Warnings, lintIssueMessages(unitID, lintWarnings)...)
	}
	summary.ChangedTexts = m.changed
	if len(summary.Entries) > 0 {
		summary.Entries[0].ChangedTexts = m.changed
	}
	if m.changed == 0 {
		// Nada aplicável: o preview já carrega o aviso (idêntico/100% ou nada a
		// importar) e o binário atual NÃO é tocado.
		return summary, nil
	}
	// O escritor precisa do mapa COMPLETO: linhas puladas/iguais continuam com
	// o texto atual; só as mudanças reais sobrescrevem.
	byKey := make(map[string]string, len(content.Cur))
	maps.Copy(byKey, content.Cur)
	maps.Copy(byKey, m.byKey)
	plan := &textImportPlan{
		batch:   dto.ImportBatch{Kinds: []string{}, Files: []string{}, Errors: []string{}, Warnings: []string{}, Variant: opts.Variant},
		summary: summary,
		format:  summary.Format,
		source:  effective,
		variant: opts.Variant,
		units: []*textImportUnitPlan{{
			unitID: unitID, kind: unit.Kind, unit: unit,
			byKey: byKey, rows: len(entry.Rows), changed: m.changed,
		}},
	}
	if err := s.applyTextImportPlan(part, plan, opts); err != nil {
		return plan.summary, err
	}
	return plan.summary, nil
}
