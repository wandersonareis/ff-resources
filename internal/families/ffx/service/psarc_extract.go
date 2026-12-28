package services

// EXTRAÇÃO DA ÁRVORE DO PSARC (PS3).
//
// Mesma semântica da extração do .vbf: a seleção da UI é uma lista de caminhos
// internos (arquivos e/ou prefixos de diretório, com "!" para exceção) e a
// expansão contra o índice acontece aqui. A diferença é a fonte: as entradas
// saem do FFX_Data.psarc ativo (comprimidas em blocos) e não de um .vbf.
//
// O PSARC é SEMPRE somente leitura. "Extrair" grava os bytes descomprimidos em
// <destRoot>/<caminho interno> (destRoot vazio = raiz do jogo no PS3 / data/ no
// Steam), fora de mods/ — igual ao fluxo do .vbf.
//
// TODO(ps3): repack ("Build PSARC"/aplicar mods no archive) continua fora de
// escopo: o app grava edições em mods/ e o overlay as lê por cima.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/codecs/ddsphyre"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
	"ffresources/internal/platform/uilog"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/logging"
)

// psarcEntry é um arquivo concreto do archive resolvido a partir da seleção.
type psarcEntry struct {
	// Path é o caminho interno com a caixa ORIGINAL do archive (sem "/").
	Path string
	Size uint64
	// Index é a posição da entrada no índice do PSARC (leitura direta).
	Index int
}

// expandPsarcSelection resolve a seleção (arquivos + prefixos de diretório)
// nas entradas concretas do archive, sem duplicar. Espelha
// expandVbfSelection, inclusive a regra "mais específica vence" para "!".
func expandPsarcSelection(a *psarc.Set, paths []string) ([]psarcEntry, error) {
	candidates := make(map[string]psarcEntry, len(paths))
	rules := make(map[string]bool, len(paths))

	addFile := func(rel string) bool {
		clean := cleanVbfPath(rel)
		idx, ok := a.Lookup(clean)
		if !ok {
			return false
		}
		e := a.EntryAt(idx)
		p := strings.TrimPrefix(strings.ReplaceAll(e.Name, "\\", "/"), "/")
		candidates[clean] = psarcEntry{Path: p, Size: e.Size, Index: idx}
		return true
	}

	for _, p := range paths {
		excluded := strings.HasPrefix(p, "!")
		if excluded {
			p = strings.TrimPrefix(p, "!")
		}
		clean, err := vbfSelectionPath(p)
		if err != nil {
			return nil, err
		}
		if excluded && clean == "" {
			return nil, fmt.Errorf("exceção vazia inválida na seleção do PSARC")
		}
		rules[clean] = !excluded
		if excluded {
			continue
		}
		if clean == "" {
			for _, name := range a.FilesUnder("") {
				addFile(name)
			}
			continue
		}
		// Caminho pode ser arquivo E prefixo de diretório: o nó de diretório
		// vence (mesma regra do List).
		if _, isDir, ok := a.Stat(clean); ok && isDir {
			for _, name := range a.FilesUnder(clean) {
				addFile(name)
			}
			continue
		}
		addFile(clean)
	}

	includes := func(filePath string) bool {
		key := cleanVbfPath(filePath)
		for {
			if include, ok := rules[key]; ok {
				return include
			}
			i := strings.LastIndexByte(key, '/')
			if i < 0 {
				if include, ok := rules[""]; ok {
					return include
				}
				return false
			}
			key = key[:i]
		}
	}
	out := make([]psarcEntry, 0, len(candidates))
	for path, e := range candidates {
		if includes(path) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// previewPsarcExtraction é o resumo antes de extrair do PSARC.
func previewPsarcExtraction(env *common.Env, paths []string, destRoot string) (common.VbfExtractPreview, error) {
	a := env.ActivePsarc()
	if a == nil {
		return common.VbfExtractPreview{}, fmt.Errorf("PSARC não está aberto")
	}
	if strings.TrimSpace(destRoot) == "" {
		destRoot = vbfDefaultExtractRoot(env)
	}
	entries, err := expandPsarcSelection(a, paths)
	if err != nil {
		return common.VbfExtractPreview{}, err
	}
	out := common.VbfExtractPreview{Files: len(entries), DestRoot: destRoot}
	for _, e := range entries {
		out.Bytes += e.Size
		target, terr := vbfExtractTarget(env, destRoot, e.Path, false)
		if terr != nil {
			return common.VbfExtractPreview{}, terr
		}
		if _, serr := os.Lstat(target); serr == nil {
			out.Existing++
		} else if !os.IsNotExist(serr) {
			return common.VbfExtractPreview{}, fmt.Errorf("verificando destino %s: %w", target, serr)
		}
	}
	return out, nil
}

// extractPsarcSelection extrai a seleção para destRoot preservando a
// estrutura interna de caminhos (ffx_data/…, ffx_ps2/…).
func (s *MetadataService) extractPsarcSelection(paths []string, destRoot string) (result dto.BatchResult, retErr error) {
	env := s.env()
	op := loggingService.StartLongOperation("psarc.extract", loggingService.Fields{"kind": "binary", "format": "psarc"})
	defer func() { op.Finish(retErr, countsFromBatchResult(result)) }()
	a := env.ActivePsarc()
	if a == nil {
		return dto.BatchResult{}, fmt.Errorf("PSARC não está aberto")
	}
	if strings.TrimSpace(destRoot) == "" {
		destRoot = vbfDefaultExtractRoot(env)
	}
	entries, err := expandPsarcSelection(a, paths)
	if err != nil {
		return dto.BatchResult{}, err
	}
	if len(entries) == 0 {
		return dto.BatchResult{}, fmt.Errorf("seleção vazia ou nenhum arquivo no PSARC")
	}
	if err := common.EnsurePathExists(destRoot); err != nil {
		return dto.BatchResult{}, fmt.Errorf("criando destino %s: %w", destRoot, err)
	}

	out := dto.BatchResult{Total: len(entries)}
	prog, step := s.progressStep(fmt.Sprintf("Extraindo %s", filepath.Base(a.Path())), len(entries))
	defer prog.End()

	for _, e := range entries {
		target, err := vbfExtractTarget(env, destRoot, e.Path, true)
		var data []byte
		if err == nil {
			data, err = a.ReadEntry(e.Index)
		}
		if err == nil {
			err = os.WriteFile(target, data, 0o644)
		}
		if err != nil {
			out.Failed = append(out.Failed, fmt.Sprintf("%s: %v", e.Path, err))
			step.Issue(e.Path, err.Error())
			continue
		}
		out.Done = append(out.Done, e.Path)
		step.Step(e.Path)
	}
	loggingService.Info("psarc: extraídos %d/%d arquivos", len(out.Done), out.Total)
	return out, nil
}

// extractPsarcImagesSelection decodifica somente as texturas da seleção do
// PSARC e grava DDS/PNG em destRoot/<caminho interno>.
func (s *MetadataService) extractPsarcImagesSelection(paths []string, destRoot string) (result dto.BatchResult, retErr error) {
	env := s.env()
	op := loggingService.StartLongOperation("psarc.extract", loggingService.Fields{"kind": "images", "format": "dds+png"})
	defer func() { op.Finish(retErr, countsFromBatchResult(result)) }()
	a := env.ActivePsarc()
	if a == nil {
		return dto.BatchResult{}, fmt.Errorf("PSARC não está aberto")
	}
	entries, err := expandPsarcSelection(a, paths)
	if err != nil {
		return dto.BatchResult{}, err
	}
	base := filepath.Base(a.Path())
	images := make([]psarcEntry, 0, len(entries))
	for _, entry := range entries {
		if target, ok := matchVbfPath(base, entry.Path); ok && target.Kind == KindImages {
			images = append(images, entry)
		}
	}
	out := dto.BatchResult{Done: []string{}, Failed: []string{}, Total: len(images)}
	if len(images) == 0 {
		return out, nil
	}
	if strings.TrimSpace(destRoot) == "" {
		destRoot = env.ModsImagesRoot()
	}
	if err := common.EnsurePathExists(destRoot); err != nil {
		return dto.BatchResult{}, fmt.Errorf("criando destino %s: %w", destRoot, err)
	}

	uilog.Info("Export", "Iniciando extração de %d imagem(ns) de %s", len(images), base)
	prog, step := s.progressStep(fmt.Sprintf("Extraindo %d imagem(ns) de %s", len(images), base), len(images))
	defer prog.End()
	for _, entry := range images {
		raw, err := a.ReadEntry(entry.Index)
		var dds, png []byte
		if err == nil {
			if texture, perr := ddsphyre.Parse(raw); perr != nil {
				err = perr
			} else {
				dds, err = texture.ExtractToDDS()
				if err == nil {
					png, err = ddsphyre.DDSToPNG(dds)
				}
			}
		}
		if err == nil && !strings.HasSuffix(strings.ToLower(entry.Path), strings.ToLower(ddsphyre.Suffix)) {
			err = fmt.Errorf("caminho de imagem inválido no PSARC: %s", entry.Path)
		}
		if err == nil {
			stem := entry.Path[:len(entry.Path)-len(ddsphyre.Suffix)]
			var ddsPath, pngPath string
			ddsPath, err = writeVbfImageArtifact(env, destRoot, stem+".dds", dds)
			if err == nil {
				pngPath, err = writeVbfImageArtifact(env, destRoot, stem+".png", png)
				if err == nil {
					uilog.File("Export", ddsPath, uilog.StatusOk, "extraído como dds")
					uilog.File("Export", pngPath, uilog.StatusOk, "extraído como png")
				}
			}
		}
		if err != nil {
			out.Failed = append(out.Failed, entry.Path+": "+err.Error())
			step.Issue(entry.Path, err.Error())
			continue
		}
		out.Done = append(out.Done, entry.Path)
		step.Step(entry.Path)
	}
	return out, nil
}

// exportPsarcSelection exporta os kinds de TEXTO da seleção do PSARC pelo
// fluxo normal de export (mods/exports) — o overlay do archive é a fonte de
// leitura do GetEntry, então nada precisa ser decodificado do container aqui.
// Texturas e arquivos fora do escopo são ignorados, como no .vbf.
func (s *MetadataService) exportPsarcSelection(vbfPath, format string, paths []string, langs []string) ([]string, error) {
	env := s.env()
	a := env.ActivePsarc()
	if a == nil {
		return nil, fmt.Errorf("PSARC não está aberto")
	}
	base := filepath.Base(vbfPath)
	version := vbfVersionOf(base, "")
	entries, err := expandPsarcSelection(a, paths)
	if err != nil {
		return nil, err
	}
	byKind := make(map[string][]string)
	seen := make(map[string]map[string]bool)
	for _, e := range entries {
		t, ok := matchVbfPath(base, e.Path)
		if !ok || t.Kind == KindImages || t.Kind == KindMacro {
			continue
		}
		if seen[t.Kind] == nil {
			seen[t.Kind] = make(map[string]bool)
		}
		if seen[t.Kind][t.ID] {
			continue
		}
		seen[t.Kind][t.ID] = true
		byKind[t.Kind] = append(byKind[t.Kind], t.ID)
	}
	if len(byKind) == 0 {
		return []string{}, nil
	}
	order := []string{
		KindEvents, KindBattleText, KindCloud, KindTutorial, KindMenuMain,
		KindHelp, KindObjects, KindLockit,
	}
	items := make([]ExportPlanItem, 0, len(byKind))
	for _, kind := range order {
		ids, ok := byKind[kind]
		if !ok {
			continue
		}
		sort.Strings(ids)
		items = append(items, ExportPlanItem{Kind: kind, IDs: ids})
	}
	return s.ExportArtifactBatch(items, version, langs, format)
}
