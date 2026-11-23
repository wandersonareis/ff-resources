package service

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/shared/dto"
)

// bulkBinaryValidation is the per-file result of the binary content checks.
type bulkBinaryValidation struct {
	Rel        string
	Kind       string
	Compatible bool
	Warnings   []string
	Errors     []string
}

// validateBulkBinary reads the candidate binary from mods/ and the target from
// the destination baseline, then dispatches to the codec-specific validator.
func validateBulkBinary(part string, f bulkBinaryFile, mode baselineMode) bulkBinaryValidation {
	out := bulkBinaryValidation{Rel: f.Rel, Kind: f.Kind, Compatible: true}
	candidate, err := os.ReadFile(f.Path)
	if err != nil {
		out.Compatible = false
		out.Errors = append(out.Errors, err.Error())
		return out
	}
	ext := strings.ToLower(filepath.Ext(f.Rel))

	// .imgb é payload puro: a autoridade é a tabela pareada. O payload alvo
	// pode não existir (aviso); o candidato é validado pelo layout da tabela.
	if ext == ".imgb" {
		tableRel, tableRaw, terr := resolveBaselineTableForPayload(part, f.Rel, mode)
		if terr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, fmt.Sprintf("binário %s: %v", f.Rel, terr))
			return out
		}
		source, targetPayload, berr := resolveBaseline(part, f.Rel, mode)
		if berr != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf(
				"binário %s: payload alvo não encontrado em %s — layout validado pela tabela", f.Rel, source))
		}
		report, verr := validateImagePayload(part, tableRel, tableRaw, targetPayload, candidate)
		if verr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, verr.Error())
			return out
		}
		if !report.Compatible {
			out.Errors = append(out.Errors, fmt.Sprintf(
				"binário %s: payload incompatível (esperado %d bytes, importado %d)",
				f.Rel, report.Expected, report.Actual))
		}
		if len(out.Errors) > 0 {
			out.Compatible = false
		}
		return out
	}

	source, baseline, berr := resolveBaseline(part, f.Rel, mode)
	if berr != nil {
		if f.Kind == "text" && source == dto.ValidationSourceData && mode != baselineInsertOnly {
			out.Warnings = append(out.Warnings, fmt.Sprintf(
				"binário %s: não encontrado em data/partN — conteúdo não validado", f.Rel))
			return out
		}
		out.Compatible = false
		out.Errors = append(out.Errors, fmt.Sprintf("binário %s: %v", f.Rel, berr))
		return out
	}

	switch {
	case f.Kind == "text" && ext == ".ztr":
		report, verr := validateZTRText(baseline, candidate)
		if verr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, verr.Error())
			return out
		}
		out.Warnings, out.Errors = textReportIssues(report, f.Rel, source)
	case f.Kind == "text" && (ext == ".bin" || ext == ".wpd"):
		report, verr := validateWPDText(baseline, candidate)
		if verr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, verr.Error())
			return out
		}
		out.Warnings, out.Errors = textReportIssues(report, f.Rel, source)
	default:
		report, verr := validateImageContainer(part, f.Rel, baseline, candidate)
		if verr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, verr.Error())
			return out
		}
		out.Warnings, out.Errors = imageSetIssues(report)
	}
	if len(out.Errors) > 0 {
		out.Compatible = false
	}
	return out
}

func validateBulkBinaries(part string, files []bulkBinaryFile, mode baselineMode) []bulkBinaryValidation {
	out := make([]bulkBinaryValidation, len(files))
	runFileWorkers(len(files), func(i int) {
		out[i] = validateBulkBinary(part, files[i], mode)
	})
	return out
}

// resolveBaselineTableForPayload finds the container paired with a .imgb in the
// same source used for the baseline (data directory or filelist index).
func resolveBaselineTableForPayload(part, payloadRel string, mode baselineMode) (string, []byte, error) {
	part = config.NormalizePart(part)
	payloadKey := normalizeImageRel(payloadRel)
	if payloadKey == "" {
		return "", nil, fmt.Errorf("caminho do .imgb vazio")
	}
	if mode == baselineInsertOnly && !insertAvailable(part) {
		return "", nil, fmt.Errorf("filelist: instalação do jogo não configurada/válida para %s", part)
	}

	targetRel := func(rel string) bool {
		return IsContainerExt(rel) && normalizeImageRel(ImagePairPath(rel)) == payloadKey
	}

	var filelistCandidates []string
	if mode == baselineInsertOnly || gameFolderValid(part) {
		for rel := range ImageFileIndexFor(parts.Get(part)) {
			if targetRel(rel) {
				filelistCandidates = append(filelistCandidates, rel)
			}
		}
	}
	if mode == baselineInsertOnly {
		if len(filelistCandidates) == 0 {
			return "", nil, fmt.Errorf("tabela do .imgb não encontrada no filelist: %s", payloadRel)
		}
		sort.Strings(filelistCandidates)
		tableRel := filelistCandidates[0]
		raw, err := readFilelistBytes(part, tableRel)
		if err != nil {
			return "", nil, err
		}
		if _, ierr := imageRecordsFromRaw(part, tableRel, raw); ierr != nil {
			return "", nil, fmt.Errorf("tabela %s inválida: %v", tableRel, ierr)
		}
		return tableRel, raw, nil
	}

	if len(filelistCandidates) > 0 {
		sort.Strings(filelistCandidates)
		tableRel := filelistCandidates[0]
		if raw, err := readFilelistBytes(part, tableRel); err == nil {
			if _, ierr := imageRecordsFromRaw(part, tableRel, raw); ierr == nil {
				return tableRel, raw, nil
			}
		}
	}

	dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(payloadRel)))
	root, err := config.PartRoot("data", part)
	if err != nil {
		return "", nil, err
	}
	entries, rerr := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	if rerr != nil {
		return "", nil, fmt.Errorf("tabela do .imgb não encontrada: %s", payloadRel)
	}
	candidates := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !IsContainerExt(e.Name()) {
			continue
		}
		rel := filepath.ToSlash(filepath.Join(dir, e.Name()))
		if targetRel(rel) {
			candidates = append(candidates, rel)
		}
	}
	if len(candidates) == 0 {
		return "", nil, fmt.Errorf("tabela do .imgb não encontrada: %s", payloadRel)
	}
	sort.Strings(candidates)
	tableRel := candidates[0]
	raw, err := readDataOnlyFile(part, tableRel)
	if err != nil {
		return "", nil, fmt.Errorf("tabela %s não encontrada", tableRel)
	}
	if _, ierr := imageRecordsFromRaw(part, tableRel, raw); ierr != nil {
		return "", nil, fmt.Errorf("tabela %s inválida: %v", tableRel, ierr)
	}
	return tableRel, raw, nil
}
