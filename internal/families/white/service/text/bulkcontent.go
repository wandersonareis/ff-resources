package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dataoverlay"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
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
func validateBulkBinary(env *common.Env, part string, f bulkBinaryFile, mode core.BaselineMode) bulkBinaryValidation {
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
		tableRel, tableRaw, terr := resolveBaselineTableForPayload(env, part, f.Rel, mode)
		if terr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, fmt.Sprintf("binário %s: %v", f.Rel, terr))
			return out
		}
		_, targetPayload, berr := filelist.ResolveBaseline(env, part, f.Rel, mode)
		if berr != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf(
				"binário %s: payload alvo não encontrado — layout validado pela tabela", f.Rel))
		}
		report, verr := core.ValidateImagePayload(part, tableRel, tableRaw, targetPayload, candidate)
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

	source, baseline, berr := filelist.ResolveBaseline(env, part, f.Rel, mode)
	if berr != nil {
		out.Compatible = false
		out.Errors = append(out.Errors, fmt.Sprintf("binário %s: %v", f.Rel, berr))
		return out
	}

	switch {
	case f.Kind == "text" && ext == ".ztr":
		report, verr := core.ValidateZTRText(baseline, candidate)
		if verr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, verr.Error())
			return out
		}
		out.Warnings, out.Errors = core.TextReportIssues(report, f.Rel, source)
	case f.Kind == "text" && (ext == ".bin" || ext == ".wpd"):
		report, verr := core.ValidateWPDText(baseline, candidate)
		if verr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, verr.Error())
			return out
		}
		out.Warnings, out.Errors = core.TextReportIssues(report, f.Rel, source)
	default:
		report, verr := core.ValidateImageContainer(part, f.Rel, baseline, candidate)
		if verr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, verr.Error())
			return out
		}
		out.Warnings, out.Errors = core.ImageSetIssues(report)
	}
	if len(out.Errors) > 0 {
		out.Compatible = false
	}
	return out
}

func validateBulkBinaries(env *common.Env, part string, files []bulkBinaryFile, mode core.BaselineMode) []bulkBinaryValidation {
	out := make([]bulkBinaryValidation, len(files))
	core.RunFileWorkers(len(files), func(i int) {
		out[i] = validateBulkBinary(env, part, files[i], mode)
	})
	return out
}

// resolveBaselineTableForPayload finds the container paired with a .imgb in the
// same source used for the baseline (data directory or filelist index).
func resolveBaselineTableForPayload(env *common.Env, part, payloadRel string, mode core.BaselineMode) (string, []byte, error) {
	part = common.NormalizePartID(part)
	payloadKey := core.NormalizeImageRel(payloadRel)
	if payloadKey == "" {
		return "", nil, fmt.Errorf("caminho do .imgb vazio")
	}
	if mode == core.BaselineInsertOnly && !filelist.InsertAvailable(part) {
		return "", nil, fmt.Errorf("filelist: instalação do jogo não configurada/válida para %s", part)
	}

	if filelist.GameFolderValid(env, part) {
		if rel, raw, err := filelist.BaselineContainerForPayload(env, part, payloadRel); err == nil {
			return rel, raw, nil
		}
	}

	targetRel := func(rel string) bool {
		return core.IsContainerExt(rel) && core.NormalizeImageRel(core.ImagePairPath(rel)) == payloadKey
	}
	dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(payloadRel)))
	roots := env.DataReadRoots(part)
	if len(roots) == 0 {
		return "", nil, fmt.Errorf("raiz de dados vazia para %s", part)
	}
	entries, rerr := dataoverlay.New(roots...).ReadDir(dir)
	if rerr != nil {
		return "", nil, fmt.Errorf("tabela do .imgb não encontrada: %s", payloadRel)
	}
	candidates := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir || !core.IsContainerExt(e.Name) {
			continue
		}
		rel := filepath.ToSlash(filepath.Join(dir, e.Name))
		if targetRel(rel) {
			candidates = append(candidates, rel)
		}
	}
	if len(candidates) == 0 {
		return "", nil, fmt.Errorf("tabela do .imgb não encontrada: %s", payloadRel)
	}
	sort.Strings(candidates)
	tableRel := candidates[0]
	raw, err := core.ReadDataOnlyFile(env, part, tableRel)
	if err != nil {
		return "", nil, fmt.Errorf("tabela %s não encontrada", tableRel)
	}
	if _, ierr := core.ImageRecordsFromRaw(part, tableRel, raw); ierr != nil {
		return "", nil, fmt.Errorf("tabela %s inválida: %v", tableRel, ierr)
	}
	return tableRel, raw, nil
}
