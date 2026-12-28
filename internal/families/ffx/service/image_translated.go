package services

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"

	"ffresources/internal/families/ffx/codecs/ddsphyre"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/uilog"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

// ps3DataPrefix é o trecho do caminho interno a partir do qual o id da
// textura é válido — ddsphyre.ValidID exige exatamente esse prefixo.
const ps3DataPrefix = "gamedata/ps3data/"

// ddsSourceSuffix é a extensão da FONTE em translated/images. O binário
// .dds.phyre fica em mods/ e nunca é lido da pasta traduzida.
const ddsSourceSuffix = ".dds"

// imageCandidate é um .dds da raiz traduzida, já resolvido para o id do jogo
// e conferido contra o container que está em mods/.
type imageCandidate struct {
	id          string
	srcPath     string
	displayPath string
	// groupKey é o representante canônico do grupo de payload original
	// (a primeira entrada do grupo) — é ele que decide QUAL linha exibe as
	// cópias ausentes: a primeira imagem exibida do grupo.
	groupKey string
	// copyTotal é o número de cópias do grupo (o que o "info" sabe):
	// total de texturas de mesmo payload original menos a própria.
	copyTotal int
	// copies são as cópias AUSENTES na pasta traduzida (sem arquivo
	// traduzido) — o conteúdo do collapse.
	copies          []ddsphyre.Copy
	differs         bool
	validationError string
}

// translateImageID converte o caminho RELATIVO à raiz traduzida no id da
// textura (tudo a partir de gamedata/ps3data/, sem o sufixo .dds). Caminho
// fora do padrão é inválido.
func translateImageID(relSlash string) (id string, ok bool) {
	relSlash = strings.ReplaceAll(relSlash, "\\", "/")
	idx := strings.Index(relSlash, ps3DataPrefix)
	if idx < 0 {
		return "", false
	}
	stem := relSlash[idx:]
	if !strings.HasSuffix(strings.ToLower(stem), ddsSourceSuffix) {
		return "", false
	}
	id = stem[:len(stem)-len(ddsSourceSuffix)]
	if id == "" {
		return "", false
	}
	return id, true
}

// translatedImageVersionMatches filtra um caminho que já traga a raiz da
// versão (ffx_data/ ou ffx-2_data/). Sem raiz explícita, o arquivo vale para
// a versão ativa.
func translatedImageVersionMatches(rel string, version common.GameVersion) bool {
	lower := strings.ToLower(filepath.ToSlash(rel))
	before, _, ok := strings.Cut(lower, ps3DataPrefix)
	if !ok {
		return true
	}
	prefix := before
	hasFFX := strings.Contains(prefix, "ffx_data/")
	hasFFX2 := strings.Contains(prefix, "ffx-2_data/")
	if !hasFFX && !hasFFX2 {
		return true
	}
	active := strings.ToLower(ddsphyre.RootForVersion(version)) + "/"
	return strings.Contains(prefix, active)
}

// copyDisplayPath é o caminho de exibição de uma cópia: o id (relativo, sem
// sufixo) com a extensão da FONTE (.dds).
func copyDisplayPath(id string) string {
	return id + ddsSourceSuffix
}

// ddsDiffers empacota o .dds sobre o pristine de data/ e compara com o
// container efetivo em mods/. Sem container em mods/ a textura é nova por
// definição. Erros de leitura/parse/reempacotamento voltam como validação.
func ddsDiffers(env *common.Env, version common.GameVersion, id string, dds []byte) (bool, error) {
	rel := ddsphyre.RelPath(version, id)
	orig, err := env.NewFileAccessorFrom(rel, common.SourceData)
	if err != nil {
		return false, err
	}
	if !orig.Exists {
		return false, fmt.Errorf("textura %s sem original em data/ (só é possível importar sobre o pristine)", id)
	}
	original, err := orig.ReadBytes()
	if err != nil {
		return false, fmt.Errorf("lendo original de %s: %w", id, err)
	}
	packed, err := ddsphyre.PackDDS(original, dds)
	if err != nil {
		return false, err
	}
	current, err := env.NewFileAccessorFrom(rel, common.SourceMods)
	if err != nil || !current.Exists {
		return true, nil
	}
	raw, err := current.ReadBytes()
	if err != nil {
		return true, nil
	}
	return !bytes.Equal(packed, raw), nil
}

// walkTranslatedImages varre a raiz traduzida e devolve:
//   - translated: os ids que TÊM arquivo .dds na pasta (base para saber
//     quais cópias do grupo estão ausentes);
//   - sources: id → caminho absoluto do arquivo .dds;
//   - invalid: caminhos .dds fora do padrão gamedata/ps3data/ (para o
//     preview avisar em vez de sumir em silêncio).
func walkTranslatedImages(root string, version common.GameVersion) (map[string]bool, map[string]string, []string, []string) {
	translated := map[string]bool{}
	sources := map[string]string{}
	invalid := []string{}
	binaries := []string{}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if !translatedImageVersionMatches(relSlash, version) {
			return nil
		}
		lowerName := strings.ToLower(d.Name())
		if strings.HasSuffix(lowerName, ddsphyre.Suffix) {
			binaries = append(binaries, relSlash)
			return nil
		}
		if !strings.HasSuffix(lowerName, ddsSourceSuffix) {
			return nil
		}
		if id, ok := translateImageID(relSlash); ok {
			translated[id] = true
			sources[id] = path
		} else {
			invalid = append(invalid, relSlash)
		}
		return nil
	})
	sort.Strings(invalid)
	sort.Strings(binaries)
	return translated, sources, invalid, binaries
}

// buildImageCandidate processa UM candidato: lê o .dds, reempacota sobre o
// pristine e compara com o container efetivo em mods/. Cada imagem é
// independente (não há ordem nem estado compartilhado), então a função roda
// em paralelo — o que a torna segura para o fan-out.
func buildImageCandidate(env *common.Env, root, srcPath string, version common.GameVersion, translated map[string]bool, ix *ddsphyre.Index) imageCandidate {
	rel, err := filepath.Rel(root, srcPath)
	if err != nil {
		return imageCandidate{srcPath: srcPath, validationError: fmt.Sprintf("caminho inválido: %v", err)}
	}
	relSlash := filepath.ToSlash(rel)
	id, _ := translateImageID(relSlash)
	c := imageCandidate{
		id:      id,
		srcPath: srcPath,
		// Exibição: caminho relativo à raiz traduzida, COM a extensão .dds.
		displayPath: relSlash,
	}

	dds, rerr := os.ReadFile(srcPath)
	if rerr != nil {
		c.validationError = fmt.Sprintf("erro de leitura (IO): %v", rerr)
		c.differs = true
		return c
	}
	differs, derr := ddsDiffers(env, version, id, dds)
	if derr != nil {
		c.validationError = derr.Error()
		c.differs = true
	} else {
		c.differs = differs
	}

	if ix != nil {
		group := ix.OriginalGroup(id)
		if len(group) > 0 {
			c.groupKey = group[0]
			copies, _ := ix.Copies(id)
			c.copyTotal = len(copies)
			for _, cp := range copies {
				if translated[cp.ID] {
					continue // tem arquivo traduzido: não é "cópia ausente"
				}
				c.copies = append(c.copies, cp)
			}
		}
	}
	return c
}

// scanTranslatedImages varre a raiz traduzida e devolve os candidatos já
// conferidos contra mods/, VALIDADOS e com as cópias ausentes do grupo.
// Os caminhos .dds fora do padrão voltam em invalid.
func scanTranslatedImages(env *common.Env, root string, version common.GameVersion) ([]imageCandidate, []string, []string, error) {
	translated, sources, invalid, binaries := walkTranslatedImages(root, version)

	// Índice de duplicatas UMA vez: a construção varre a árvore inteira
	// (~1-2 s) e depois disso só consultas de leitura, seguras em paralelo.
	ix, ixErr := ddsphyre.IndexFor(env, version)
	if ixErr != nil {
		common.LogWarning("images %s: índice de duplicatas indisponível (%v) — sem info de cópias", version, ixErr)
	}

	paths := make([]string, 0, len(sources))
	for _, p := range sources {
		paths = append(paths, p)
	}

	results := make([]imageCandidate, len(paths))
	workers := max(runtime.NumCPU()*4, 1)
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, path := range paths {
		wg.Add(1)
		go func(i int, path string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = buildImageCandidate(env, root, path, version, translated, ix)
		}(i, path)
	}
	wg.Wait()

	sort.Slice(results, func(a, b int) bool { return results[a].id < results[b].id })
	return results, invalid, binaries, nil
}

// PreviewImportImages varre <TranslateLocation>/images e devolve o resumo
// do import: uma entrada por .dds encontrado, com o estado de cada uma
// (nova / igual ao binário / inválida) e as cópias AUSENTES do grupo —
// anexadas só à PRIMEIRA entrada exibida de cada grupo. Nascem marcadas
// apenas as novas e válidas; as iguais ao binário nascem desmarcadas.
func (s *MetadataService) PreviewImportImages(version common.GameVersion) (dto.ImageImportPreview, error) {
	env := s.env()
	s = s.forEnv(env)
	root := env.TranslatedImagesRoot()
	preview := dto.ImageImportPreview{Root: root, Errors: []string{}}

	cands, invalid, binaries, err := scanTranslatedImages(env, root, version)
	if err != nil {
		return preview, err
	}
	for _, rel := range invalid {
		preview.Errors = append(preview.Errors,
			fmt.Sprintf("%s: caminho fora do padrão gamedata/ps3data/*.dds", rel))
	}
	for _, rel := range binaries {
		preview.Errors = append(preview.Errors,
			fmt.Sprintf("%s: binário .dds.phyre não é fonte; ele fica em mods/", rel))
	}
	preview.Max = len(cands)

	entries := make([]dto.ImageImportPreviewEntry, 0, len(cands))
	claimed := map[string]bool{}
	for _, c := range cands {
		if c.id == "" {
			continue
		}
		if c.differs {
			preview.NewCount++
		} else {
			preview.IdenticalCount++
		}
		if c.validationError != "" {
			preview.Errors = append(preview.Errors, fmt.Sprintf("%s: %s", c.displayPath, c.validationError))
		}
		selected := c.differs && c.validationError == ""
		entry := dto.ImageImportPreviewEntry{
			ID:               c.id,
			DisplayPath:      c.displayPath,
			Differs:          c.differs,
			CopyCount:        c.copyTotal,
			CopyMissingCount: len(c.copies),
			ValidationError:  c.validationError,
			Selected:         selected,
		}
		// Cópias ausentes só na primeira entrada exibida do grupo: as
		// demais linhas do grupo ficam sem collapse (a mesma cópia não
		// pode aparecer em vários lugares).
		if c.groupKey != "" && len(c.copies) > 0 && !claimed[c.groupKey] {
			claimed[c.groupKey] = true
			entry.Copies = make([]dto.ImageImportPreviewCopy, 0, len(c.copies))
			for _, cp := range c.copies {
				entry.Copies = append(entry.Copies, dto.ImageImportPreviewCopy{
					ID:          cp.ID,
					DisplayPath: copyDisplayPath(cp.ID),
					InMods:      cp.InMods,
					Identical:   cp.Identical,
					// Default acompanha a imagem: marcado quando ela é nova.
					Selected: selected,
				})
			}
		}
		entries = append(entries, entry)
	}
	preview.Entries = entries
	return preview, nil
}

// ImportImages aplica a SELEÇÃO do modal: grava em mods/ apenas as imagens
// marcadas e as cópias marcadas de cada uma — nunca a pasta traduzida
// inteira. Cada .dds é reempacotado sobre o pristine e gera o .dds.phyre em
// mods/. A imagem entra quando o modal pede (Image), inclusive a regravação
// de uma idêntica ao binário (o modal a marca para manter o grupo coerente
// quando só as cópias são marcadas).
func (s *MetadataService) ImportImages(version common.GameVersion, selection dto.ImageImportSelection) (result dto.ImageImportResult, retErr error) {
	env := s.env()
	s = s.forEnv(env)
	op := logging.StartLongOperation("image.import", imageOperationFields(version, "images", "dds", "translated"))
	defer func() { op.Finish(retErr, countsFromImageImportResult(result)) }()
	root := env.TranslatedImagesRoot()
	result = dto.ImageImportResult{Updated: []string{}, Failed: []string{}, Total: 0}

	for _, e := range selection.Entries {
		if e.ID == "" {
			continue
		}
		if e.Image {
			result.Total++
		}
		result.Total += len(e.Copies)
	}
	if result.Total == 0 {
		return result, nil
	}

	// id → caminho do .dds na pasta traduzida (varredura de paths).
	_, sources, _, _ := walkTranslatedImages(root, version)
	// Índice só para validar que a cópia é do grupo da imagem.
	ix, _ := ddsphyre.IndexFor(env, version)

	uilog.Info(importAction, "Iniciando import de %d imagem(ns) de %s", result.Total, root)

	prog, step := s.progressStep(
		fmt.Sprintf("Importando imagens: %d de %d", result.Total, result.Total),
		result.Total)
	defer prog.End()

	for _, e := range selection.Entries {
		if e.ID == "" || (!e.Image && len(e.Copies) == 0) {
			continue
		}
		src, ok := sources[e.ID]
		if !ok {
			result.Failed = append(result.Failed,
				fmt.Sprintf("%s: não encontrada na pasta traduzida", e.ID))
			continue
		}

		if e.Image {
			step.Step(e.ID)
			modsPath := imageModsPath(env, version, e.ID)
			if ierr := ddsphyre.Import(env, version, e.ID, src); ierr != nil {
				uilog.File(importAction, modsPath, uilog.StatusFailed, ierr.Error())
				result.Failed = append(result.Failed, fmt.Sprintf("%s: %s", e.ID, ierr.Error()))
				continue
			}
			// Sem re-extrair, os artefatos de trabalho em mods/images
			// ficariam defasados (Resolve serviria a textura antiga).
			if _, eerr := ddsphyre.ExtractEffective(env, version, e.ID); eerr != nil {
				common.LogWarning("images %s/%s: container gravado, mas não atualizei os .dds/.png extraídos: %v", version, e.ID, eerr)
			}
			uilog.File(importAction, modsPath, uilog.StatusOk, "importado de "+src)
			result.Updated = append(result.Updated, e.ID)
		}

		for _, copyID := range e.Copies {
			if copyID == "" || copyID == e.ID {
				continue
			}
			if ix != nil {
				if !containsString(ix.OriginalGroup(e.ID), copyID) {
					result.Failed = append(result.Failed,
						fmt.Sprintf("%s: cópia fora do grupo de %s", copyID, e.ID))
					continue
				}
			}
			step.Step(copyID)
			modsPath := imageModsPath(env, version, copyID)
			if ierr := ddsphyre.Import(env, version, copyID, src); ierr != nil {
				uilog.File(importAction, modsPath, uilog.StatusFailed, ierr.Error())
				result.Failed = append(result.Failed, fmt.Sprintf("%s: %s", copyID, ierr.Error()))
				continue
			}
			if _, eerr := ddsphyre.ExtractEffective(env, version, copyID); eerr != nil {
				common.LogWarning("images %s/%s: container gravado, mas não atualizei os .dds/.png extraídos: %v", version, copyID, eerr)
			}
			uilog.File(importAction, modsPath, uilog.StatusOk, "importado de "+src)
			result.Updated = append(result.Updated, copyID)
		}
	}

	// Vários containers mudaram numa leva só: o índice em cache não serve.
	ddsphyre.InvalidateIndex(env, version)
	return result, nil
}

// containsString diz se a lista tem o valor.
func containsString(list []string, want string) bool {
	return slices.Contains(list, want)
}
