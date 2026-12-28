package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

// ExtractIndexEntriesToData é o miolo testável: recebe o índice já resolvido
// e as entradas selecionadas e grava em data/ no caminho canônico.
func ExtractIndexEntriesToData(dataDir, zone string, idx *core.FilelistIndex, selected []IndexEntry, force bool) core.FilelistExtractResult {
	result := core.FilelistExtractResult{
		Zone:      zone,
		Requested: len(selected),
	}
	for _, e := range selected {
		dataPath := core.FilelistDataPath(zone, e.Path)
		dst := filepath.Join(dataDir, filepath.FromSlash(dataPath))

		if !force {
			if _, serr := os.Stat(dst); serr == nil {
				result.Skipped++
				result.SkippedFiles = append(result.SkippedFiles, dst)
				continue
			}
		}

		raw, xerr := whitebin.ExtractBytes(idx.Container, e.Path, idx.Coll)
		if xerr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", e.Path, xerr))
			continue
		}
		if merr := os.MkdirAll(filepath.Dir(dst), 0o755); merr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", dataPath, merr))
			continue
		}
		if werr := os.WriteFile(dst, raw, 0o644); werr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", dataPath, werr))
			continue
		}
		result.Written++
		result.Done = append(result.Done, dst)
	}
	return result
}

// extractIndexEntriesToDataBaseline é a extração usada pelos fluxos da UI:
// prefere a visão de baseline (backup pristine para caminho limpo; estado
// atual para caminho externo) e só cai no índice vivo quando o caminho não
// está na visão. Assim data/ não recebe a tradução já inserida.
func extractIndexEntriesToDataBaseline(env *common.Env, part, dataDir, zone string, idx *core.FilelistIndex, selected []IndexEntry, force bool) core.FilelistExtractResult {
	result := core.FilelistExtractResult{Zone: zone, Requested: len(selected)}
	man, _, _ := LoadInsertManifest(env, part)
	for _, e := range selected {
		dataPath := core.FilelistDataPath(zone, e.Path)
		dst := filepath.Join(dataDir, filepath.FromSlash(dataPath))
		if !force {
			if _, serr := os.Stat(dst); serr == nil {
				result.Skipped++
				result.SkippedFiles = append(result.SkippedFiles, dst)
				continue
			}
		}
		raw, xerr := ReadBaselineFilelistBytes(env, part, dataPath)
		if xerr == nil && man != nil {
			result.Pristine = true
		}
		if xerr != nil {
			raw, xerr = whitebin.ExtractBytes(idx.Container, e.Path, idx.Coll)
		}
		if xerr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", e.Path, xerr))
			continue
		}
		if merr := os.MkdirAll(filepath.Dir(dst), 0o755); merr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", dataPath, merr))
			continue
		}
		if werr := os.WriteFile(dst, raw, 0o644); werr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", dataPath, werr))
			continue
		}
		result.Written++
		result.Done = append(result.Done, dst)
	}
	if result.Pristine {
		result.Warnings = append(result.Warnings,
			"inserções ativas: extraído da visão de baseline (backup/atual)")
	}
	return result
}

// ExtractFilelistEntries é o "Extrair binário em data/" do filelist: resolve
// o índice da raiz, seleciona os caminhos (arquivo ou diretório) e grava os
// arquivos REAIS (descomprimindo o zlib do white bin) em data/partN, no
// caminho interno. Existente = pulado, salvo force.
func (FilelistService) ExtractFilelistEntries(part, root string, paths []string, force bool) (res dto.BatchResult, retErr error) {
	env := FilelistService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("filelist.extract", core.TextOperationFields(part, "filelist", "binary", "entries", nil))
	defer func() { op.Finish(retErr, core.CountsFromBatchResult(res)) }()
	p := parts.Get(part)
	idx, zone, err := ResolveFilelistIndex(env, p, root)
	if err != nil {
		return dto.BatchResult{Done: []string{}, Failed: []string{}}, err
	}
	selected := SelectExtractEntries(IndexEntries(p, idx, nil), paths)
	if len(selected) == 0 {
		return dto.BatchResult{Done: []string{}, Failed: []string{}}, nil
	}
	dataDir, err := env.PartRoot("data", part)
	if err != nil {
		return dto.BatchResult{Done: []string{}, Failed: []string{}}, err
	}
	extracted := extractIndexEntriesToDataBaseline(env, part, dataDir, zone, idx, selected, force)
	res = dto.BatchResult{
		Done:     extracted.Done,
		Failed:   extracted.Errors,
		Skipped:  extracted.SkippedFiles,
		Warnings: extracted.Warnings,
		Total:    extracted.Requested,
	}
	if res.Done == nil {
		res.Done = []string{}
	}
	if res.Failed == nil {
		res.Failed = []string{}
	}
	return res, nil
}

// ResolveFilelistIndex resolve a raiz do filelist para o índice e a zona.
func ResolveFilelistIndex(env *common.Env, p parts.Part, root string) (*core.FilelistIndex, string, error) {
	if zone, ok := ZoneRootOf(root); ok {
		for _, idx := range DiscoverPart(env, p).Indexes {
			if IsZoneIndexOf(idx, zone) {
				return idx, zone, nil
			}
		}
		return nil, "", fmt.Errorf("filelist: índice da zona %s não encontrado", zone)
	}

	idx, err := EmbeddedRoot(env, p, root)
	if err != nil {
		return nil, "", err
	}
	return idx, core.ZoneOfIndex(idx), nil
}

// SelectExtractEntries aplica a seleção de paths sobre as entradas do índice.
// Um path de diretório inclui todos os filhos (prefixo + "/").
func SelectExtractEntries(entries []IndexEntry, paths []string) []IndexEntry {
	if len(paths) == 0 {
		return entries
	}

	wanted := make([]string, 0, len(paths))
	for _, raw := range paths {
		if p := NormalizeIndexPath(raw); p != "" {
			wanted = append(wanted, p)
		}
	}
	if len(wanted) == 0 {
		return nil
	}

	selected := make([]IndexEntry, 0, len(entries))
	for _, e := range entries {
		entryPath := NormalizeIndexPath(e.Path)
		for _, w := range wanted {
			if entryPath == w || strings.HasPrefix(entryPath, w+"/") {
				selected = append(selected, e)
				break
			}
		}
	}
	return selected
}

// NormalizeIndexPath normaliza um caminho interno para comparação: barras,
// minúsculas e sem barra inicial/final.
func NormalizeIndexPath(p string) string {
	p = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(p), "\\", "/"))
	return strings.Trim(p, "/")
}
