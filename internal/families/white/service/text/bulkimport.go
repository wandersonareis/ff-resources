package text

// IMPORT EM LOTE (bulk) — FF13.
//
// FONTES DO IMPORT:
//   mods/<part>/...                 binários já comprimidos
//   mods/translated/text/<part>     artefatos de texto (5 formatos)
//   mods/translated/images/<part>   DDS traduzidos
//
// BASELINE DE COMPATIBILIDADE: SOMENTE data/partN. Sem filelist, sem white
// bin, sem mods. Não encontrado = AVISO (pode ser intencional; o usuário
// extrai pelo contexto do filelist e importa de novo). Nenhuma chave em
// comum = incompatível (o item fica de fora).
//
// Precedência no modo Padrão: binário > texto > imagem, por alvo.
// TODO(binarios): importar duplas de binário (tabela + payload) não existe.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/images"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
)

// Modos aceitos pelo sumário do bulk.
const (
	BulkModeDefault   = "default"
	BulkModeBinary    = "binary"
	BulkModeTextImage = "text_image"
)

func normalizeBulkMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case BulkModeBinary, "binario", "binário":
		return BulkModeBinary
	case BulkModeTextImage, "texto_imagem", "texto/imagem":
		return BulkModeTextImage
	default:
		return BulkModeDefault
	}
}

// normalizeBulkTextFormat devolve "" quando o formato global não é um dos 5
// (nesse caso o bulk lê todos os artefatos).
func normalizeBulkTextFormat(format string) string {
	f := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(format)), ".")
	switch f {
	case "json", "strings", "csv", "xlsx", "po":
		return f
	}
	return ""
}

// bulkKey normaliza um caminho relativo para comparar fontes diferentes.
func bulkKey(rel string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"))
}

// bulkBinaryFile é um arquivo conhecido encontrado em mods/<part>.
type bulkBinaryFile struct {
	Key  string // caminho relativo normalizado (minúsculo, "/")
	Rel  string // caminho relativo com o casing original
	Path string // caminho absoluto
	Kind string // text | image
}

// imagens cujo container é reconhecidamente imagem.
var bulkImageExts = map[string]bool{
	".imgb": true,
	".xgr":  true,
	".xfv":  true,
	".trb":  true,
	".wdb":  true,
	".xwb":  true,
	".xwp":  true,
	".grs":  true,
}

// classifyBulkBinary decide se o arquivo é conhecido e de que tipo.
// .bin/.wpd são containers: com registro ZTR são texto; sem ele, imagem.
func classifyBulkBinary(path string) (string, bool) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".ztr":
		return "text", true
	case ".bin", ".wpd":
		b, err := os.ReadFile(path)
		if err != nil {
			return "", false
		}
		f, err := wpd.Read(b)
		if err != nil {
			return "", false
		}
		for _, r := range f.Header.Records {
			if strings.EqualFold(r.Extension, "ztr") {
				return "text", true
			}
		}
		return "image", true
	}
	if bulkImageExts[ext] {
		return "image", true
	}
	return "", false
}

// scanBulkBinaries varre mods/<part> e devolve SÓ os arquivos conhecidos.
func scanBulkBinaries(part string) ([]bulkBinaryFile, error) {
	return scanBulkBinariesVariant(part, "")
}

func scanBulkBinariesVariant(part, variant string) ([]bulkBinaryFile, error) {
	root, err := core.PartRootVariantPath("mods", part, variant)
	if err != nil {
		return nil, err
	}
	var out []bulkBinaryFile
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil || d == nil || d.IsDir() {
			return nil
		}
		kind, ok := classifyBulkBinary(path)
		if !ok {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		out = append(out, bulkBinaryFile{Key: bulkKey(rel), Rel: rel, Path: path, Kind: kind})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, walkErr
}

// bulkTextArtifact é um artefato de texto encontrado no bulk.
type bulkTextArtifact struct {
	Path string // caminho absoluto
	Rel  string // caminho relativo a mods/ (para mensagens)
	Root string // raiz da varredura
}

// exportScanRoots são as raízes dos artefatos avulsos do app varridas pelo
// opt-in do lote: a exports/ nova primeiro e a edits/ legada
// (mods/<plataforma>/edits) como fallback enquanto houver arquivo antigo
// sem a migração de layout.
func exportScanRoots() []string {
	roots := []string{}
	if exports, err := config.ExportsRoot(); err == nil {
		roots = append(roots, exports)
	}
	if mods, err := config.DataRoot("mods"); err == nil {
		roots = append(roots, filepath.Join(mods, "edits"))
	}
	return roots
}

// detectBulkTextFormats conta os formatos de texto presentes nas fontes do
// lote, SEM parsear os artefatos. A varredura é RASA: só os arquivos
// diretamente na raiz (translated/text/<part> e, com includeExports, exports/).
func detectBulkTextFormats(part string, includeExports bool) ([]dto.BulkTextFormat, error) {
	return detectBulkTextFormatsVariant(part, core.SourceNeutral, includeExports)
}

func detectBulkTextFormatsVariant(part, variant string, includeExports bool) ([]dto.BulkTextFormat, error) {
	part = config.NormalizePart(part)
	roots := []string{core.TranslatedTextRootVariant(part, variant)}
	if includeExports {
		roots = append(roots, exportScanRoots()...)
	}
	type acc struct {
		files  int
		newest int64
	}
	by := map[string]*acc{}
	for _, root := range roots {
		if root == "" {
			continue
		}
		formats, err := formatters.DetectTextFormats(root)
		if err != nil {
			return nil, err
		}
		for _, f := range formats {
			a := by[f.Format]
			if a == nil {
				a = &acc{}
				by[f.Format] = a
			}
			a.files += f.Files
			if f.Newest > a.newest {
				a.newest = f.Newest
			}
		}
	}
	out := make([]dto.BulkTextFormat, 0, len(by))
	for _, format := range formatters.TextFormats {
		if a := by[format]; a != nil && a.files > 0 {
			out = append(out, dto.BulkTextFormat{Format: format, Files: a.files, Newest: a.newest})
		}
	}
	return out, nil
}

// bulkTextFiles devolve os artefatos do formato ESCOLHIDO. format vazio =
// nenhum formato selecionado: o lote não lê texto (a UI pede a escolha).
// A varredura é RASA em cada raiz: translated/text/<part> e, só com
// includeExports, a pasta exports/ (com a edits/ legada como fallback).
func bulkTextFiles(part, format string, includeExports bool) (files []bulkTextArtifact, other int, err error) {
	return bulkTextFilesVariant(part, core.SourceNeutral, format, includeExports)
}

func bulkTextFilesVariant(part, variant, format string, includeExports bool) (files []bulkTextArtifact, other int, err error) {
	if format == "" {
		return nil, 0, nil
	}
	part = config.NormalizePart(part)
	roots := []string{core.TranslatedTextRootVariant(part, variant)}
	if includeExports {
		roots = append(roots, exportScanRoots()...)
	}
	mods, _ := config.DataRoot("mods")
	for _, root := range roots {
		if root == "" {
			continue
		}
		artifacts, werr := formatters.ListTextArtifacts(root)
		if werr != nil {
			return nil, 0, werr
		}
		for _, a := range artifacts {
			ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(a.Rel)), ".")
			if ext != format {
				other++
				continue
			}
			display := a.Rel
			if mods != "" {
				if r, rerr := filepath.Rel(mods, a.Path); rerr == nil && !strings.HasPrefix(filepath.ToSlash(r), "..") {
					display = filepath.ToSlash(r)
				}
			}
			files = append(files, bulkTextArtifact{Path: a.Path, Rel: display, Root: root})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, other, nil
}

// bulkTextItems enumera (unidade, artefato) a partir do metadata dos
// artefatos. É a entrada do serviço de validação: um job por unidade.
// O Metadata.Key é a autoridade; uma entrada que declara outra part fica de
// fora mesmo estando na pasta ativa.
func (s *TextService) bulkTextItems(part, format string, opts common.TextImportOptions) (items []dto.TextValidateItem, other, ignoredLanguage int, warnings, errs []string, err error) {
	files, other, err := bulkTextFilesVariant(part, opts.SourceVariant, format, opts.IncludeExports)
	if err != nil {
		return nil, 0, 0, nil, nil, err
	}
	ignoredPairs := map[string]int{}
	for _, artifact := range files {
		path := artifact.Path
		c, _, info, perr := parseTextArtifact(path)
		if perr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", artifact.Rel, perr))
			continue
		}
		if !textArtifactMatchesConfig(info) {
			ignoredPairs[textArtifactPair(info)]++
			continue
		}
		added := 0
		for _, key := range c.SortedKeys() {
			entry := c[key]
			if !textEntryMatchesPart(entry, part) {
				continue
			}
			id := strings.TrimSpace(entry.Metadata.ID)
			if id == "" {
				mk := strings.TrimSpace(entry.Metadata.Key)
				if i := strings.IndexByte(mk, '/'); i > 0 && strings.HasPrefix(strings.ToLower(mk[:i]), "part") {
					id = strings.TrimSpace(mk[i+1:])
				} else {
					id = mk
				}
			}
			if id == "" {
				warnings = append(warnings, fmt.Sprintf("%s: entrada sem unidade no metadata", artifact.Rel))
				continue
			}
			items = append(items, dto.TextValidateItem{
				UnitID: id, Path: path, Variant: opts.Variant,
				// O skip do config precisa valer no PREVIEW e no apply; antes
				// ele só chegava no buildTextImportPlan e o preview contava
				// linhas que o import pularia.
				SkipIdentical: opts.SkipIdentical,
				// O bulk conta os sem mudança em UnchangedTexts; um aviso por
				// unidade só inundaria o modal depois de um Converter.
				SuppressNoopWarnings: true,
			})
			added++
		}
		if added == 0 && len(c) > 0 {
			warnings = append(warnings, fmt.Sprintf(
				"%s: nenhuma unidade da %s (metadata de outra part?)", artifact.Rel, part))
		}
	}
	for _, pair := range sortedTextImportPairs(ignoredPairs) {
		warnings = append(warnings, fmt.Sprintf(
			"%d artefato(s) %s ignorado(s); configure o par ou re-exporte",
			ignoredPairs[pair], pair))
		ignoredLanguage += ignoredPairs[pair]
	}
	return items, other, ignoredLanguage, warnings, errs, nil
}

// bulkImageItems varre a pasta de tradução da variante
// (mods/translated/images/<part>[_<sigla>]). A pasta de exports de imagem
// do app (mods/exports/images/<part>[_<sigla>], com a legada
// mods/<plat>/edits/images como fallback) só entra com includeExports;
// nesse caso translated tem precedência no dedupe.
func (s *TextService) bulkImageItems(part, variant string, includeExports bool) ([]dto.ImageValidateItem, error) {
	part = config.NormalizePart(part)
	v, err := core.NormalizeImageVariant(part, variant)
	if err != nil {
		return nil, err
	}
	roots := []string{core.TranslatedImagesRootVariant(part, v)}
	if includeExports {
		if exports, eerr := core.ImageExportRootVariant(part, v); eerr == nil {
			roots = append(roots, exports)
		}
		if legacy, lerr := core.LegacyImageExportRootVariant(part, v); lerr == nil {
			roots = append(roots, legacy)
		}
	}
	seen := map[string]bool{}
	items := make([]dto.ImageValidateItem, 0)
	for _, root := range roots {
		rels, err := images.WalkTranslatedDDS(root)
		if err != nil {
			return nil, err
		}
		for _, rel := range rels {
			key := bulkKey(rel)
			if seen[key] {
				continue
			}
			seen[key] = true
			items = append(items, dto.ImageValidateItem{Path: rel, Root: root, Variant: v})
		}
	}
	return items, nil
}

// bulkFormatList monta a lista legível dos formatos detectados.
func bulkFormatList(formats []dto.BulkTextFormat) string {
	names := make([]string, 0, len(formats))
	for _, f := range formats {
		names = append(names, strings.ToUpper(f.Format))
	}
	return strings.Join(names, ", ")
}

// previewBulkImportOne monta o sumário SEM aplicar para UMA fonte/alvo. Conta tudo o que
// foi encontrado e calcula o que o modo/destino escolhido realmente aplica.
func (s *TextService) previewBulkImportOne(part, mode, textFormat string, opts common.TextImportOptions) (preview common.BulkImportPreview, retErr error) {
	part = config.NormalizePart(part)
	op := logging.StartLongOperation("bulk.import.preview", core.TextOperationFields(part, "bulk", textFormat, mode, nil))
	defer func() { op.Finish(retErr, core.CountsFromBulkPreview(preview)) }()
	opts = normalizedTextImportOptions(opts)
	if opts.InsertFilelist && !filelist.InsertAvailable(part) {
		return common.BulkImportPreview{}, fmt.Errorf(
			"inserir no filelist exige uma instalação válida do jogo para %s", part)
	}
	mode = normalizeBulkMode(mode)
	format := normalizeBulkTextFormat(textFormat)
	formats, ferr := detectBulkTextFormatsVariant(part, opts.SourceVariant, opts.IncludeExports)
	if ferr != nil {
		return common.BulkImportPreview{}, ferr
	}
	source := core.ValidationSourceFor(opts.WriteMods, opts.InsertFilelist)
	baseMode := core.BaselineModeFor(opts.WriteMods, opts.InsertFilelist)
	root, _ := config.PartRoot("mods", part)
	out := common.BulkImportPreview{
		Mode: mode, Format: format, Root: root,
		AvailableFormats: formats,
		SourceLang:       config.DefaultLanguage(),
		TargetLang:       config.TargetLanguage(),
		Artifacts:        []common.BulkPreviewArtifact{},
		Issues:           []common.BulkImportIssue{},
		Warnings:         []string{},
		Errors:           []string{},
	}

	binaries, err := scanBulkBinariesVariant(part, opts.SourceVariant)
	if err != nil {
		return out, err
	}
	out.Binaries = len(binaries)
	validBinaries := binaries
	var binaryVals []bulkBinaryValidation
	if mode != BulkModeTextImage {
		binaryVals = validateBulkBinaries(part, binaries, baseMode)
		validBinaries = make([]bulkBinaryFile, 0, len(binaries))
		for i, v := range binaryVals {
			out.Warnings = append(out.Warnings, v.Warnings...)
			for _, e := range v.Errors {
				out.Errors = append(out.Errors, e)
				out.Issues = append(out.Issues, common.BulkImportIssue{Kind: "binary", Path: v.Rel, Reason: e})
			}
			if v.Compatible {
				validBinaries = append(validBinaries, binaries[i])
			}
		}
	}
	binaryKeys := make(map[string]bool, len(validBinaries))
	for _, b := range validBinaries {
		binaryKeys[b.Key] = true
	}
	out.Warnings = append(out.Warnings, bulkBinarySizeWarnings(part, validBinaries, baseMode)...)

	// ---- TEXTO: só o formato escolhido; sem escolha, apenas detecta ----
	textUnits := map[string]dto.TextValidation{}
	allTextUnits := map[string]bool{}
	var textVals []dto.TextValidation
	if format != "" {
		textItems, other, ignoredLanguage, textWarn, textErrs, err := s.bulkTextItems(part, format, opts)
		if err != nil {
			return out, err
		}
		out.IgnoredLanguageArtifacts = ignoredLanguage
		if other > 0 && len(textItems) == 0 {
			out.Warnings = append(out.Warnings, fmt.Sprintf(
				"nenhum artefato .%s nas fontes do lote; %d artefato(s) de outro formato ignorado(s)",
				format, other))
		}
		out.Warnings = append(out.Warnings, textWarn...)
		for _, e := range textErrs {
			out.Errors = append(out.Errors, e)
			out.Issues = append(out.Issues, common.BulkImportIssue{Kind: "text", Reason: e})
		}
		textVals, err = s.ValidateTexts(part, source, textItems)
		if err != nil {
			return out, err
		}
		seenText := map[string]bool{}
		for _, it := range textItems {
			allTextUnits[it.UnitID] = true
		}
		for _, v := range textVals {
			out.Warnings = append(out.Warnings, v.Warnings...)
			if v.Conflict != nil && v.Conflict.Changed {
				if out.Conflict == nil {
					out.Conflict = &dto.FilelistConflict{}
				}
				filelist.MergeFilelistConflict(out.Conflict, *v.Conflict)
			}
			for _, e := range v.Errors {
				out.Errors = append(out.Errors, e)
				out.Issues = append(out.Issues, common.BulkImportIssue{Kind: "text", Path: v.Path, Reason: e})
			}
			if v.Found && v.Compatible {
				if !seenText[v.UnitID] {
					seenText[v.UnitID] = true
					textUnits[v.UnitID] = v
				}
			}
		}
	}
	out.Texts = len(allTextUnits)

	// ---- IMAGEM: translated/images; exports/images só com IncludeExports ----
	imageItems, err := s.bulkImageItems(part, opts.SourceVariant, opts.IncludeExports)
	if err != nil {
		return out, err
	}
	imageVals, err := (&images.ImageService{}).ValidateImagesWithSource(part, source, imageItems)
	if err != nil {
		return out, err
	}
	out.Images = len(imageVals)
	imageFound := make([]dto.ImageValidation, 0, len(imageVals))
	for _, v := range imageVals {
		out.Warnings = append(out.Warnings, v.Warnings...)
		if v.Conflict != nil && v.Conflict.Changed {
			if out.Conflict == nil {
				out.Conflict = &dto.FilelistConflict{}
			}
			filelist.MergeFilelistConflict(out.Conflict, *v.Conflict)
		}
		for _, e := range v.Errors {
			out.Errors = append(out.Errors, e)
			out.Issues = append(out.Issues, common.BulkImportIssue{Kind: "image", Path: v.Path, Reason: e})
		}
		if v.Found && v.Compatible {
			imageFound = append(imageFound, v)
		}
	}

	// ---- seleção pelo modo + precedência ----
	selectedUnits := map[string]bool{}
	ignoredUnits := map[string]bool{}
	unchangedUnits := map[string]bool{}
	switch mode {
	case BulkModeBinary:
		out.SelectedBinaries = len(validBinaries)
	case BulkModeTextImage:
		// Texto idêntico ao original não muda nada: contá-lo como "aplicado"
		// faria o modal prometer 23 textos que o import não grava.
		for _, v := range textUnits {
			if v.Changed == 0 {
				unchangedUnits[v.UnitID] = true
				out.UnchangedTexts++
				continue
			}
			selectedUnits[v.UnitID] = true
			out.SelectedTexts++
			out.ChangedTexts += v.Changed
		}
		out.SelectedImages = len(imageFound)
	default:
		out.SelectedBinaries = len(validBinaries)
		for _, v := range textUnits {
			if binaryKeys[bulkKey(v.TargetPath)] {
				ignoredUnits[v.UnitID] = true
				out.IgnoredTexts++
				continue
			}
			if v.Changed == 0 {
				unchangedUnits[v.UnitID] = true
				out.UnchangedTexts++
				continue
			}
			selectedUnits[v.UnitID] = true
			out.SelectedTexts++
			out.ChangedTexts += v.Changed
		}
		textTargets := map[string]bool{}
		for _, v := range textUnits {
			textTargets[bulkKey(v.TargetPath)] = true
		}
		for _, v := range imageFound {
			if binaryKeys[bulkKey(v.Container)] || binaryKeys[bulkKey(v.Payload)] || textTargets[bulkKey(v.Container)] {
				out.IgnoredImages++
				continue
			}
			out.SelectedImages++
		}
	}
	displayRoot := root
	if modsRoot, derr := config.DataRoot("mods"); derr == nil && modsRoot != "" {
		displayRoot = modsRoot
	}
	out.Artifacts = bulkPreviewArtifacts(displayRoot, textVals, textUnits, selectedUnits, ignoredUnits, unchangedUnits)
	return out, nil
}

// bulkArtifactAgg é o acumulador do resumo por artefato.
type bulkArtifactAgg struct {
	units                                    int
	rows                                     int
	changed                                  int
	selected, ignored, unchanged, duplicated int
	errors                                   int
}

// bulkPreviewArtifacts agrupa as validações por arquivo de artefato. Um _all
// vira uma linha; um arquivo por unidade vira uma linha por arquivo. O total
// de linhas do preview é deduplicado por unidade; aqui cada artefato mostra o
// que ELE contém, inclusive unidades que perdem para binário ou duplicadas.
func bulkPreviewArtifacts(root string, vals []dto.TextValidation, winners map[string]dto.TextValidation, selected, ignored, unchanged map[string]bool) []common.BulkPreviewArtifact {
	byPath := map[string]*bulkArtifactAgg{}
	for _, v := range vals {
		path := bulkArtifactDisplayPath(root, v.Path)
		a := byPath[path]
		if a == nil {
			a = &bulkArtifactAgg{}
			byPath[path] = a
		}
		a.units++
		a.rows += v.Rows
		a.changed += v.Changed
		switch {
		case !v.Found || !v.Compatible:
			a.errors++
		case winners[v.UnitID].Path == "" || winners[v.UnitID].Path != v.Path:
			a.duplicated++
		case selected[v.UnitID]:
			a.selected++
		case ignored[v.UnitID]:
			a.ignored++
		case unchanged[v.UnitID]:
			a.unchanged++
		default:
			a.duplicated++
		}
	}
	paths := make([]string, 0, len(byPath))
	for path := range byPath {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	out := make([]common.BulkPreviewArtifact, 0, len(paths))
	for _, path := range paths {
		a := byPath[path]
		out = append(out, common.BulkPreviewArtifact{
			Path:    path,
			Units:   a.units,
			Rows:    a.rows,
			Changed: a.changed,
			State:   bulkArtifactState(a),
		})
	}
	return out
}

func bulkArtifactState(a *bulkArtifactAgg) string {
	mixed := a.ignored+a.unchanged+a.duplicated > 0
	switch {
	case a.errors > 0 && a.selected > 0:
		return "partial"
	case a.errors > 0:
		return "error"
	case a.selected > 0 && mixed:
		return "partial"
	case a.selected > 0:
		return "applied"
	case a.ignored > 0:
		return "ignored_binary"
	case a.unchanged > 0:
		return "unchanged"
	case a.duplicated > 0:
		return "duplicate"
	default:
		return "empty"
	}
}

// bulkArtifactDisplayPath mostra o caminho relativo a mods/ quando possível.
func bulkArtifactDisplayPath(root, path string) string {
	if root != "" {
		if rel, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.Base(path)
}

// bulkBinarySizeWarnings compara o tamanho do binário de mods/ com o original
// da fonte do destino. Fonte ausente = aviso (o conteúdo já foi validado).
func bulkBinarySizeWarnings(part string, files []bulkBinaryFile, mode core.BaselineMode) []string {
	out := make([]string, 0)
	for _, f := range files {
		st, serr := os.Stat(f.Path)
		if serr != nil {
			out = append(out, fmt.Sprintf("binário %s: %v", f.Rel, serr))
			continue
		}
		_, orig, oerr := filelist.ResolveBaseline(part, f.Rel, mode)
		if oerr != nil {
			out = append(out, fmt.Sprintf(
				"binário %s: original não encontrado na fonte do destino — tamanho não verificado",
				f.Rel))
			continue
		}
		origLen := int64(len(orig))
		newLen := st.Size()
		if origLen <= 0 {
			continue
		}
		if newLen < origLen*7/10 || newLen > origLen*13/10 {
			pct := float64(newLen-origLen) * 100 / float64(origLen)
			out = append(out, fmt.Sprintf(
				"binário %s: tamanho fora de 30%% do original (original %d, importado %d, %+.1f%%)",
				f.Rel, origLen, newLen, pct))
		}
	}
	return out
}

// applyBulkBinaries insere no filelist os binários já comprimidos em mods/.
// Caminho fora do filelist vira AVISO (não erro): o binário continua em mods/.
func (s *TextService) applyBulkBinaries(part string, files []bulkBinaryFile, opts common.TextImportOptions, res *common.BulkImportResult) {
	if !opts.InsertFilelist || len(files) == 0 {
		return
	}
	items := make([]filelist.InsertItem, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f.Path)
		if err != nil {
			res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "binary", Path: f.Rel, Reason: err.Error()})
			res.BinaryErrors++
			continue
		}
		items = append(items, filelist.InsertItem{RelPath: f.Rel, Data: b, Variant: opts.Variant})
	}
	if len(items) == 0 {
		return
	}
	outcomes, err := (&filelist.FilelistService{}).InsertBlobs(part, items, opts.FilelistConflictResolution)
	if err != nil {
		res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "binary", Reason: "filelist: " + err.Error()})
		res.BinaryErrors++
	}
	for _, o := range outcomes {
		if o.Inserted {
			res.BinariesApplied++
			continue
		}
		res.Warnings = append(res.Warnings, fmt.Sprintf("binário: %s: %s", o.RelPath, o.Reason))
	}
	invalidateCollection(part)
}

// importBulkOne valida de novo e aplica o lote para UMA fonte/alvo.
func (s *TextService) importBulkOne(part, mode, textFormat string, opts common.TextImportOptions) (res common.BulkImportResult, retErr error) {
	part = config.NormalizePart(part)
	op := logging.StartLongOperation("bulk.import.apply", core.TextOperationFields(part, "bulk", textFormat, mode, nil))
	defer func() { op.Finish(retErr, core.CountsFromBulkResult(res)) }()
	opts = normalizedTextImportOptions(opts)
	if opts.InsertFilelist && !filelist.InsertAvailable(part) {
		return common.BulkImportResult{}, fmt.Errorf(
			"inserir no filelist exige uma instalação válida do jogo para %s", part)
	}
	mode = normalizeBulkMode(mode)
	format := normalizeBulkTextFormat(textFormat)
	source := core.ValidationSourceFor(opts.WriteMods, opts.InsertFilelist)
	baseMode := core.BaselineModeFor(opts.WriteMods, opts.InsertFilelist)
	res = common.BulkImportResult{
		Mode:     mode,
		Issues:   []common.BulkImportIssue{},
		Warnings: []string{},
	}
	// O formato é uma ESCOLHA explícita: sem seleção não há fallback. Se há
	// texto disponível, o lote não adivinha qual formato o usuário quer.
	formats, ferr := detectBulkTextFormatsVariant(part, opts.SourceVariant, opts.IncludeExports)
	if ferr != nil {
		return res, ferr
	}
	if mode != BulkModeBinary && format == "" && len(formats) > 0 {
		return res, fmt.Errorf("selecione o formato do texto (detectado: %s)", bulkFormatList(formats))
	}

	binaries, err := scanBulkBinariesVariant(part, opts.SourceVariant)
	if err != nil {
		return res, err
	}
	validBinaries := binaries
	if mode != BulkModeTextImage {
		binaryVals := validateBulkBinaries(part, binaries, baseMode)
		validBinaries = make([]bulkBinaryFile, 0, len(binaries))
		for i, v := range binaryVals {
			for _, w := range v.Warnings {
				res.Warnings = append(res.Warnings, "binário: "+w)
			}
			for _, e := range v.Errors {
				res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "binary", Path: v.Rel, Reason: e})
				res.BinaryErrors++
			}
			if v.Compatible {
				validBinaries = append(validBinaries, binaries[i])
			}
		}
	}
	binaryKeys := make(map[string]bool, len(validBinaries))
	for _, b := range validBinaries {
		binaryKeys[b.Key] = true
	}

	if mode == BulkModeBinary {
		s.applyBulkBinaries(part, validBinaries, opts, &res)
		res.Applied = res.BinariesApplied
		return res, nil
	}

	textKeys := map[string]bool{}
	if format != "" {
		// ---- TEXTO: só o formato escolhido ----
		textItems, _, _, textWarn, textErrs, err := s.bulkTextItems(part, format, opts)
		if err != nil {
			return res, err
		}
		for _, w := range textWarn {
			res.Warnings = append(res.Warnings, "texto: "+w)
		}
		for _, e := range textErrs {
			res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "text", Reason: e})
			res.TextErrors++
		}
		textVals, err := s.ValidateTexts(part, source, textItems)
		if err != nil {
			return res, err
		}
		compatible := map[string]bool{}
		for _, v := range textVals {
			for _, w := range v.Warnings {
				res.Warnings = append(res.Warnings, "texto: "+w)
			}
			for _, e := range v.Errors {
				res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "text", Path: v.Path, Reason: e})
				res.TextErrors++
			}
			if v.Found && v.Compatible {
				compatible[v.UnitID] = true
			}
		}
		planArtifacts, _, ferr := bulkTextFilesVariant(part, opts.SourceVariant, format, opts.IncludeExports)
		if ferr != nil {
			return res, ferr
		}
		planFiles := make([]string, 0, len(planArtifacts))
		for _, a := range planArtifacts {
			planFiles = append(planFiles, a.Path)
		}
		plan, err := buildTextImportPlan(part, "",
			planFiles, nil, false, nil, source, opts)
		if err != nil {
			return res, err
		}
		// Só entram unidades compatíveis e, no modo Padrão, sem binário no
		// mesmo alvo (precedência binário > texto).
		kept := plan.units[:0]
		changed := 0
		for _, up := range plan.units {
			if !compatible[up.unitID] {
				continue
			}
			if mode == BulkModeDefault && binaryKeys[bulkKey(up.unit.Primary)] {
				continue
			}
			kept = append(kept, up)
			changed += up.changed
		}
		plan.units = kept
		plan.summary.ChangedTexts = changed
		for _, e := range plan.batch.Errors {
			res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "text", Reason: e})
			res.TextErrors++
		}
		for _, w := range plan.batch.Warnings {
			res.Warnings = append(res.Warnings, "texto: "+w)
		}
		if len(plan.units) > 0 {
			if aerr := s.applyTextImportPlan(part, plan, opts); aerr != nil {
				res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "text", Reason: aerr.Error()})
				res.TextErrors++
			} else {
				// TextsApplied é UNIDADE; ChangedTexts é LINHA. São métricas
				// diferentes e o modal mostra as duas.
				res.TextsApplied = len(plan.units)
				res.ChangedTexts = plan.summary.ChangedTexts
			}
		}
		for _, up := range plan.units {
			textKeys[bulkKey(up.unit.Primary)] = true
		}
	}

	// ---- IMAGEM ----
	imageItems, err := s.bulkImageItems(part, opts.SourceVariant, opts.IncludeExports)
	if err != nil {
		return res, err
	}
	imageVals, err := (&images.ImageService{}).ValidateImagesWithSource(part, source, imageItems)
	if err != nil {
		return res, err
	}
	skipImage := map[string]bool{}
	if mode == BulkModeDefault {
		for k := range binaryKeys {
			skipImage[k] = true
		}
		for k := range textKeys {
			skipImage[k] = true
		}
	}
	type imageGroup struct {
		root    string
		source  string
		variant string
	}
	byGroup := map[imageGroup][]dto.ImageImportSelectionEntry{}
	for i, v := range imageVals {
		for _, w := range v.Warnings {
			res.Warnings = append(res.Warnings, "imagem: "+w)
		}
		for _, e := range v.Errors {
			res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "image", Path: v.Path, Reason: e})
			res.ImageErrors++
		}
		if !v.Found || !v.Compatible {
			continue
		}
		if skipImage[bulkKey(v.Container)] || skipImage[bulkKey(v.Payload)] {
			continue
		}
		src := v.Source
		if src == "" {
			src = dto.ValidationSourceData
		}
		key := imageGroup{root: core.ImageItemRoot(part, imageItems[i]), source: src, variant: opts.Variant}
		byGroup[key] = append(byGroup[key], dto.ImageImportSelectionEntry{ID: v.Path, Image: true})
	}
	for g, entries := range byGroup {
		out, oerr := (&images.ImageService{}).ImportImages(part, dto.ImageImportSelection{
			WriteMods:      opts.WriteMods,
			InsertFilelist: opts.InsertFilelist,
			Variant:        g.variant,
			Source:         g.source,
			Root:           g.root,
			Entries:        entries,
		})
		if oerr != nil {
			res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "image", Reason: oerr.Error()})
			res.ImageErrors++
			continue
		}
		res.ImagesApplied += len(out.Updated)
		for _, f := range out.Failed {
			res.Issues = append(res.Issues, common.BulkImportIssue{Kind: "image", Reason: f})
			res.ImageErrors++
		}
		for _, w := range out.Warnings {
			res.Warnings = append(res.Warnings, "imagem: "+w)
		}
	}

	if mode == BulkModeDefault {
		s.applyBulkBinaries(part, validBinaries, opts, &res)
	}
	res.Applied = res.BinariesApplied + res.TextsApplied + res.ImagesApplied
	return res, nil
}
