package service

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
	"ffresources/internal/families/white/profile/config"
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
	root, err := config.PartRoot("mods", part)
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
	Rel  string // caminho relativo à raiz (para mensagens)
	Root string // raiz da varredura
}

// bulkTextFiles devolve os artefatos do formato escolhido em translated/text e
// edits (exportados/avulsos) e quantos ficaram de fora por serem de outro
// formato.
func bulkTextFiles(part, format string) (files []bulkTextArtifact, other int, err error) {
	roots := []string{TranslatedTextRoot(part)}
	if modsRoot, rerr := config.DataRoot("mods"); rerr == nil {
		roots = append(roots, filepath.Join(modsRoot, "edits"))
	}
	seen := map[string]bool{}
	for _, root := range roots {
		all, werr := walkTextArtifacts(root)
		if werr != nil {
			return nil, 0, werr
		}
		for _, rel := range all {
			path := filepath.Join(root, filepath.FromSlash(rel))
			if seen[path] {
				continue
			}
			seen[path] = true
			ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(rel)), ".")
			if format == "" || ext == format {
				files = append(files, bulkTextArtifact{Path: path, Rel: rel, Root: root})
				continue
			}
			other++
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, other, nil
}

// bulkTextItems enumera (unidade, artefato) a partir do metadata dos
// artefatos. É a entrada do serviço de validação: um job por unidade.
func (s *Service) bulkTextItems(part, format string) (items []dto.TextValidateItem, other, ignoredLanguage int, warnings, errs []string, err error) {
	files, other, err := bulkTextFiles(part, format)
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
		for _, key := range c.SortedKeys() {
			entry := c[key]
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
			items = append(items, dto.TextValidateItem{UnitID: id, Path: path})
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

// bulkImageItems varre as DUAS pastas de imagem: os DDS exportados pelo app
// (mods/edits/images/<part> — o caminho do export é o rastro) e a pasta de
// tradução (mods/translated/images/<part>).
func (s *Service) bulkImageItems(part string) ([]dto.ImageValidateItem, error) {
	mods, err := config.DataRoot("mods")
	if err != nil {
		return nil, err
	}
	roots := []string{
		filepath.Join(mods, "edits", "images", config.NormalizePart(part)),
		TranslatedImagesRoot(part),
	}
	seen := map[string]bool{}
	items := make([]dto.ImageValidateItem, 0)
	for _, root := range roots {
		rels, err := walkTranslatedDDS(root)
		if err != nil {
			return nil, err
		}
		for _, rel := range rels {
			key := bulkKey(rel)
			if seen[key] {
				continue
			}
			seen[key] = true
			items = append(items, dto.ImageValidateItem{Path: rel, Root: root})
		}
	}
	return items, nil
}

// PreviewBulkImport monta o sumário SEM aplicar com o destino padrão
// (Comprimir). Mantido para compatibilidade; a UI usa a variante com options.
func (s *Service) PreviewBulkImport(part, mode, textFormat string) (dto.BulkImportPreview, error) {
	return s.PreviewBulkImportWithOptions(part, mode, textFormat, dto.TextImportOptions{WriteMods: true})
}

// PreviewBulkImportWithOptions monta o sumário SEM aplicar. Conta tudo o que
// foi encontrado e calcula o que o modo/destino escolhido realmente aplica.
func (s *Service) PreviewBulkImportWithOptions(part, mode, textFormat string, opts dto.TextImportOptions) (preview dto.BulkImportPreview, retErr error) {
	part = config.NormalizePart(part)
	op := logging.StartLongOperation("bulk.import.preview", textOperationFields(part, "bulk", textFormat, mode, nil))
	defer func() { op.Finish(retErr, countsFromBulkPreview(preview)) }()
	opts = normalizedTextImportOptions(opts)
	if opts.InsertFilelist && !insertAvailable(part) {
		return dto.BulkImportPreview{}, fmt.Errorf(
			"inserir no filelist exige uma instalação válida do jogo para %s", part)
	}
	mode = normalizeBulkMode(mode)
	format := normalizeBulkTextFormat(textFormat)
	source := validationSourceFor(opts.WriteMods, opts.InsertFilelist)
	baseMode := baselineModeFor(opts.WriteMods, opts.InsertFilelist)
	root, _ := config.PartRoot("mods", part)
	out := dto.BulkImportPreview{
		Mode: mode, Format: format, Root: root,
		SourceLang: config.DefaultLanguage(),
		TargetLang: config.TargetLanguage(),
		Issues:     []dto.BulkImportIssue{},
		Warnings:   []string{},
		Errors:     []string{},
	}

	binaries, err := scanBulkBinaries(part)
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
				out.Issues = append(out.Issues, dto.BulkImportIssue{Kind: "binary", Path: v.Rel, Reason: e})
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

	// ---- TEXTO: translated/text + edits, baseline pelo destino ----
	textItems, other, ignoredLanguage, textWarn, textErrs, err := s.bulkTextItems(part, format)
	if err != nil {
		return out, err
	}
	out.IgnoredLanguageArtifacts = ignoredLanguage
	if format != "" && other > 0 && len(textItems) == 0 {
		out.Warnings = append(out.Warnings, fmt.Sprintf(
			"nenhum artefato .%s em translated/text nem edits; %d artefato(s) de outro formato ignorado(s)",
			format, other))
	}
	out.Warnings = append(out.Warnings, textWarn...)
	for _, e := range textErrs {
		out.Errors = append(out.Errors, e)
		out.Issues = append(out.Issues, dto.BulkImportIssue{Kind: "text", Reason: e})
	}
	textVals, err := s.ValidateTexts(part, source, textItems)
	if err != nil {
		return out, err
	}
	textUnits := map[string]dto.TextValidation{}
	allTextUnits := map[string]bool{}
	seenText := map[string]bool{}
	for _, it := range textItems {
		allTextUnits[it.UnitID] = true
	}
	for _, v := range textVals {
		out.Warnings = append(out.Warnings, v.Warnings...)
		for _, e := range v.Errors {
			out.Errors = append(out.Errors, e)
			out.Issues = append(out.Issues, dto.BulkImportIssue{Kind: "text", Path: v.Path, Reason: e})
		}
		if v.Found && v.Compatible {
			if !seenText[v.UnitID] {
				seenText[v.UnitID] = true
				textUnits[v.UnitID] = v
			}
		}
	}
	out.Texts = len(allTextUnits)

	// ---- IMAGEM: edits/images + translated/images, baseline pelo destino ----
	imageItems, err := s.bulkImageItems(part)
	if err != nil {
		return out, err
	}
	imageVals, err := s.ValidateImagesWithSource(part, source, imageItems)
	if err != nil {
		return out, err
	}
	out.Images = len(imageVals)
	imageFound := make([]dto.ImageValidation, 0, len(imageVals))
	for _, v := range imageVals {
		out.Warnings = append(out.Warnings, v.Warnings...)
		for _, e := range v.Errors {
			out.Errors = append(out.Errors, e)
			out.Issues = append(out.Issues, dto.BulkImportIssue{Kind: "image", Path: v.Path, Reason: e})
		}
		if v.Found && v.Compatible {
			imageFound = append(imageFound, v)
		}
	}

	// ---- seleção pelo modo + precedência ----
	switch mode {
	case BulkModeBinary:
		out.SelectedBinaries = len(validBinaries)
	case BulkModeTextImage:
		out.SelectedTexts = len(textUnits)
		out.SelectedImages = len(imageFound)
	default:
		out.SelectedBinaries = len(validBinaries)
		for _, v := range textUnits {
			if binaryKeys[bulkKey(v.TargetPath)] {
				out.IgnoredTexts++
				continue
			}
			out.SelectedTexts++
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
	return out, nil
}

// bulkBinarySizeWarnings compara o tamanho do binário de mods/ com o original
// da fonte do destino. Fonte ausente = aviso (o conteúdo já foi validado).
func bulkBinarySizeWarnings(part string, files []bulkBinaryFile, mode baselineMode) []string {
	out := make([]string, 0)
	for _, f := range files {
		st, serr := os.Stat(f.Path)
		if serr != nil {
			out = append(out, fmt.Sprintf("binário %s: %v", f.Rel, serr))
			continue
		}
		_, orig, oerr := resolveBaseline(part, f.Rel, mode)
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
func (s *Service) applyBulkBinaries(part string, files []bulkBinaryFile, opts dto.TextImportOptions, res *dto.BulkImportResult) {
	if !opts.InsertFilelist || len(files) == 0 {
		return
	}
	items := make([]InsertItem, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f.Path)
		if err != nil {
			res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "binary", Path: f.Rel, Reason: err.Error()})
			res.BinaryErrors++
			continue
		}
		items = append(items, InsertItem{RelPath: f.Rel, Data: b})
	}
	if len(items) == 0 {
		return
	}
	outcomes, err := s.InsertBlobs(part, items)
	if err != nil {
		res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "binary", Reason: "filelist: " + err.Error()})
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

// ImportBulk valida de novo e aplica o lote no modo escolhido.
func (s *Service) ImportBulk(part, mode, textFormat string, opts dto.TextImportOptions) (res dto.BulkImportResult, retErr error) {
	part = config.NormalizePart(part)
	op := logging.StartLongOperation("bulk.import.apply", textOperationFields(part, "bulk", textFormat, mode, nil))
	defer func() { op.Finish(retErr, countsFromBulkResult(res)) }()
	opts = normalizedTextImportOptions(opts)
	if opts.InsertFilelist && !insertAvailable(part) {
		return dto.BulkImportResult{}, fmt.Errorf(
			"inserir no filelist exige uma instalação válida do jogo para %s", part)
	}
	mode = normalizeBulkMode(mode)
	format := normalizeBulkTextFormat(textFormat)
	source := validationSourceFor(opts.WriteMods, opts.InsertFilelist)
	baseMode := baselineModeFor(opts.WriteMods, opts.InsertFilelist)
	res = dto.BulkImportResult{
		Mode:     mode,
		Issues:   []dto.BulkImportIssue{},
		Warnings: []string{},
	}

	binaries, err := scanBulkBinaries(part)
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
				res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "binary", Path: v.Rel, Reason: e})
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

	// ---- TEXTO ----
	textItems, _, _, textWarn, textErrs, err := s.bulkTextItems(part, format)
	if err != nil {
		return res, err
	}
	for _, w := range textWarn {
		res.Warnings = append(res.Warnings, "texto: "+w)
	}
	for _, e := range textErrs {
		res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "text", Reason: e})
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
			res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "text", Path: v.Path, Reason: e})
			res.TextErrors++
		}
		if v.Found && v.Compatible {
			compatible[v.UnitID] = true
		}
	}
	planArtifacts, _, ferr := bulkTextFiles(part, format)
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
	// Só entram unidades compatíveis e, no modo Padrão, sem binário no mesmo
	// alvo (precedência binário > texto).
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
		res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "text", Reason: e})
		res.TextErrors++
	}
	for _, w := range plan.batch.Warnings {
		res.Warnings = append(res.Warnings, "texto: "+w)
	}
	if len(plan.units) > 0 {
		if aerr := s.applyTextImportPlan(part, plan, opts); aerr != nil {
			res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "text", Reason: aerr.Error()})
			res.TextErrors++
		} else {
			res.TextsApplied = plan.summary.ChangedTexts
		}
	}
	textKeys := make(map[string]bool, len(plan.units))
	for _, up := range plan.units {
		textKeys[bulkKey(up.unit.Primary)] = true
	}

	// ---- IMAGEM ----
	imageItems, err := s.bulkImageItems(part)
	if err != nil {
		return res, err
	}
	imageVals, err := s.ValidateImagesWithSource(part, source, imageItems)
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
		root   string
		source string
	}
	byGroup := map[imageGroup][]dto.ImageImportSelectionEntry{}
	for i, v := range imageVals {
		for _, w := range v.Warnings {
			res.Warnings = append(res.Warnings, "imagem: "+w)
		}
		for _, e := range v.Errors {
			res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "image", Path: v.Path, Reason: e})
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
		key := imageGroup{root: imageItemRoot(part, imageItems[i]), source: src}
		byGroup[key] = append(byGroup[key], dto.ImageImportSelectionEntry{ID: v.Path, Image: true})
	}
	for g, entries := range byGroup {
		out, oerr := s.ImportImages(part, dto.ImageImportSelection{
			WriteMods:      opts.WriteMods,
			InsertFilelist: opts.InsertFilelist,
			Source:         g.source,
			Root:           g.root,
			Entries:        entries,
		})
		if oerr != nil {
			res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "image", Reason: oerr.Error()})
			res.ImageErrors++
			continue
		}
		res.ImagesApplied += len(out.Updated)
		for _, f := range out.Failed {
			res.Issues = append(res.Issues, dto.BulkImportIssue{Kind: "image", Reason: f})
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
