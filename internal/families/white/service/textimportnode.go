package service

// IMPORT POR NÓ DO FILELIST: a extensão decide o caminho.
//   .json/.strings/.csv/.xlsx/.po → artefato de texto (chaves/rows)
//   .ztr/.bin                     → binário/container (só tamanho; TODO conteúdo)
import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/profile/config"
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
func (s *Service) PreviewImportNode(part, unitID, path string, opts dto.TextImportOptions) (dto.ImportSummary, error) {
	ext := nodeImportFormat(path)
	if isTextArtifactFormat(ext) {
		return s.previewImportNodeText(part, unitID, path, ext, opts)
	}
	if ext == "ztr" || ext == "bin" {
		return s.previewImportNodeBinary(part, unitID, path, ext, opts)
	}
	return dto.ImportSummary{}, fmt.Errorf("extensão não suportada: %s", ext)
}

// ImportNode revalida e aplica o arquivo na unidade.
func (s *Service) ImportNode(part, unitID, path string, opts dto.TextImportOptions) (dto.ImportSummary, error) {
	summary, err := s.PreviewImportNode(part, unitID, path, opts)
	if err != nil {
		return summary, err
	}
	if !summary.Compatible {
		return summary, fmt.Errorf("importação incompatível: %s", strings.Join(summary.Errors, "; "))
	}
	if summary.Binary {
		return summary, s.applyImportNodeBinary(part, unitID, path, summary.Format, opts)
	}
	return s.applyImportNodeText(part, unitID, path, summary, opts)
}

// findArtifactEntry localiza a unidade no artefato. ok=false quando o
// arquivo é de outra unidade (artifactUnit devolve o id real).
func findArtifactEntry(part, unitID string, c dto.Collection) (dto.FileEntry, string, bool) {
	if e, ok := c[unitID]; ok {
		return e, unitID, true
	}
	for id, e := range c {
		key := strings.ToLower(strings.TrimSpace(e.Metadata.Key))
		if strings.TrimSpace(e.Metadata.ID) == unitID ||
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
func (s *Service) previewImportNodeText(part, unitID, path, ext string, opts dto.TextImportOptions) (dto.ImportSummary, error) {
	unitID = strings.TrimSpace(unitID)
	summary := dto.ImportSummary{
		Path: path, Format: ext, Version: part, Unit: unitID,
		Languages: []string{}, Entries: []dto.ImportEntryInfo{},
		Usages: []dto.ImportUsage{}, Warnings: []string{},
		Skipped: []dto.ImportRowIssue{}, Errors: []string{},
		SavesBinary: opts.WriteMods,
	}
	v, err := s.ValidateText(part, dto.ValidationSourceFilelist, dto.TextValidateItem{
		UnitID: unitID, Path: path,
	})
	if err != nil {
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	summary.Kind = v.Kind
	summary.Rows = v.Rows
	summary.UnitKeys = v.UnitKeys
	summary.KeysPresent = v.KeysPresent
	summary.KeysMissing = v.KeysMissing
	summary.KeysExtra = v.KeysExtra
	summary.ChangedTexts = v.Changed
	summary.MissingKeys = v.MissingKeys
	summary.Compatible = v.Compatible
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

// unitBaseBytes lê o ORIGINAL que serve de baseline: no nó do filelist é a
// própria unidade; no bulk é data/partN (nunca mods/, que é o arquivo sendo
// importado).
func unitBaseBytes(part string, unit *TextUnit, source string) ([]byte, error) {
	if source == dto.ValidationSourceData {
		dir, err := config.PartRoot("data", part)
		if err != nil {
			return nil, err
		}
		return os.ReadFile(filepath.Join(dir, filepath.FromSlash(unit.Primary)))
	}
	return ReadUnitFile(unit, unit.PrimaryLang)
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

func textNodeRowName(row dto.TextRow) string {
	if n := strings.TrimSpace(row.Name); n != "" {
		return n
	}
	return strings.TrimSpace(row.Key)
}

// previewImportNodeBinary valida só o TAMANHO (30% abaixo/acima).
// TODO(conteudo): abrir o ZTR/WPD e validar chaves/registros quando o
// validador de conteúdo existir.
func (s *Service) previewImportNodeBinary(part, unitID, path, ext string, opts dto.TextImportOptions) (dto.ImportSummary, error) {
	summary := dto.ImportSummary{
		Path: path, Format: ext, Version: part, Unit: unitID,
		Languages: []string{}, Entries: []dto.ImportEntryInfo{},
		Usages: []dto.ImportUsage{}, Warnings: []string{},
		Skipped: []dto.ImportRowIssue{}, Errors: []string{},
		SavesBinary: opts.WriteMods, Binary: true, Compatible: true,
	}
	unit, err := resolveValidatedTextUnit(part, unitID)
	if err != nil {
		summary.Compatible = false
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	summary.Kind = unit.Kind
	imp, err := os.ReadFile(path)
	if err != nil {
		summary.Compatible = false
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	base, err := unitBaseBytes(part, unit, dto.ValidationSourceFilelist)
	if err != nil {
		summary.Compatible = false
		summary.Errors = append(summary.Errors, err.Error())
		return summary, nil
	}
	var original []byte
	switch {
	case ext == "bin":
		if unit.Container != "wpd" {
			summary.Compatible = false
			summary.Errors = append(summary.Errors, ".bin só é aceito em container WPD")
			return summary, nil
		}
		original = base
	case unit.Container == "wpd":
		original, err = wpdZtrRecord(base)
	default:
		original = base
	}
	if err != nil {
		summary.Compatible = false
		summary.Errors = append(summary.Errors, err.Error())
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

func (s *Service) applyImportNodeBinary(part, unitID, path, ext string, opts dto.TextImportOptions) error {
	unit, err := resolveValidatedTextUnit(part, unitID)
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
		base, berr := unitBaseBytes(part, unit, dto.ValidationSourceFilelist)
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
	// TODO(conteudo): validar ZTR/registros antes de gravar.
	if opts.WriteMods {
		if err := writeModsFile(part, unit.Primary, blob); err != nil {
			return err
		}
	}
	if opts.InsertFilelist {
		out, ierr := s.InsertBlobs(part, []InsertItem{{RelPath: unit.Primary, Data: blob}})
		if ierr != nil {
			return ierr
		}
		if len(out) == 0 || !out[0].Inserted {
			return fmt.Errorf("não indexado no filelist: %s", unit.Primary)
		}
	}
	invalidateCollection(part)
	return nil
}

func textNodeMatch(content *UnitContent, rows []dto.TextRow) (byKey map[string]string, changed, present, missing, extra int) {
	byKey = make(map[string]string, len(content.Cur))
	for k, v := range content.Cur {
		byKey[k] = v
	}
	targets := map[string]string{}
	seen := map[string]bool{}
	for _, r := range rows {
		name := textNodeRowName(r)
		if name == "" {
			extra++
			continue
		}
		seen[name] = true
		targets[name] = r.Target
	}
	for name := range seen {
		if cur, ok := content.Cur[name]; ok {
			present++
			if t := targets[name]; t != "" && t != cur {
				changed++
				byKey[name] = t
			}
		} else {
			extra++
		}
	}
	for k := range content.Cur {
		if !seen[k] {
			missing++
		}
	}
	return byKey, changed, present, missing, extra
}

func (s *Service) applyImportNodeText(part, unitID, path string, summary dto.ImportSummary, opts dto.TextImportOptions) (dto.ImportSummary, error) {
	c, _, err := parseTextArtifact(path)
	if err != nil {
		return summary, err
	}
	entry, _, ok := findArtifactEntry(part, unitID, c)
	if !ok {
		return summary, fmt.Errorf("unidade não encontrada no arquivo")
	}
	unit, err := resolveValidatedTextUnit(part, unitID)
	if err != nil {
		return summary, err
	}
	content, err := ReadUnitPrimaryContent(part, unit)
	if err != nil {
		return summary, err
	}
	byKey, changed, _, _, _ := textNodeMatch(content, entry.Rows)
	plan := &textImportPlan{
		batch:   dto.ImportBatch{Kinds: []string{}, Files: []string{}, Errors: []string{}, Warnings: []string{}},
		summary: summary,
		format:  summary.Format,
		units: []*textImportUnitPlan{{
			unitID: unitID, kind: unit.Kind, unit: unit,
			byKey: byKey, rows: len(entry.Rows), changed: changed,
		}},
	}
	if err := s.applyTextImportPlan(part, plan, opts); err != nil {
		return plan.summary, err
	}
	return plan.summary, nil
}

func textMissingKeys(content *UnitContent, rows []dto.TextRow) []string {
	seen := map[string]bool{}
	for _, r := range rows {
		if n := textNodeRowName(r); n != "" {
			seen[n] = true
		}
	}
	out := make([]string, 0)
	for _, k := range content.IDs {
		if seen[k] {
			continue
		}
		out = append(out, k)
		if len(out) >= 20 {
			break
		}
	}
	return out
}
