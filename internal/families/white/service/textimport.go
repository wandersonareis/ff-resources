package service

// IMPORT DE TEXTO DO FF13.
//
// O artefato (JSON/Strings/CSV/XLSX/PO) traz, por unidade, as rows do ZTR:
//
//	Name   = ID da linha no ZTR (a chave estável do FF13)
//	Source = o pristine (us) no momento do export
//	Target = a tradução de mods/ — o ÚNICO texto que o import aplica
//
// Diferente do FFX, a identidade é a CHAVE, não o índice: a ordem do ZTR pode
// mudar sem invalidar a linha. Por isso o import é PARCIAL por natureza — uma
// linha inexistente na unidade é pulada, as demais entram; o arquivo nunca é
// rejeitado por causa de uma row. Um Source divergente só gera aviso (a
// tradução continua sendo aplicada pela chave).
//
// A fonte do PRISTINE é a visão de baseline por caminho: o backup do app para
// caminhos limpos (o próprio filelist vivo quando não há backup), o filelist
// atual para caminhos alterados fora do app (mods externos são esperados) e
// data/partN só como fallback quando a unidade não está indexada. Ausência nas
// duas fontes é erro.
//
// Destinos independentes (TextImportOptions):
//
//	WriteMods      → reconstrói .ztr/WPD e grava em mods/partN
//	InsertFilelist → insere o binário no filelist (InsertBlobs)
//
// Nada em data/ é alterado.

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	formatters "ffresources/internal/shared/artifact"
	_ "ffresources/internal/shared/artifact/csv"
	_ "ffresources/internal/shared/artifact/json"
	_ "ffresources/internal/shared/artifact/po"
	_ "ffresources/internal/shared/artifact/strings"
	_ "ffresources/internal/shared/artifact/xlsx"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/fsutil"
	logging "ffresources/internal/shared/logging"
	"ffresources/internal/shared/progress"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
)

// translatedTextSubdir é a pasta, dentro de mods/, dos artefatos de texto.
const translatedTextSubdir = "translated/text"

// TranslatedTextBaseRoot devolve a raiz de TEXTOS traduzidos:
// <mods>/translated/text. Cada part tem a sua subpasta (translated/text/<part>);
// a varredura do lote é SOMENTE dentro dela e NÃO é recursiva.
func TranslatedTextBaseRoot() string {
	mods, err := config.DataRoot("mods")
	if err != nil {
		return ""
	}
	return filepath.Join(mods, filepath.FromSlash(translatedTextSubdir))
}

// TranslatedTextRoot devolve a raiz de TEXTOS traduzidos da part:
// <mods>/translated/text/<part> (o mesmo padrão de translated/images/<part>).
func TranslatedTextRoot(part string) string {
	base := TranslatedTextBaseRoot()
	if base == "" {
		return ""
	}
	return filepath.Join(base, config.NormalizePart(part))
}

// EnsureTranslatedDirs garante <mods>/translated/text/<part> e
// <mods>/translated/images/<part>. É chamado SOMENTE pelos cliques de import
// (bulk e seletores de arquivo): o app não cria pastas de tradução no startup
// nem em outras operações. Se a pasta já existe, é reaproveitada.
func (Service) EnsureTranslatedDirs(part string) error {
	part = config.NormalizePart(part)
	return fsutil.EnsureDirs(TranslatedTextRoot(part), TranslatedImagesRoot(part))
}

// textEntryPart devolve a part declarada no Metadata.Key ("part1/<unidade>")
// ou "".
func textEntryPart(entry dto.FileEntry) string {
	mk := strings.ToLower(strings.TrimSpace(filepath.ToSlash(entry.Metadata.Key)))
	if i := strings.IndexByte(mk, '/'); i > 0 {
		prefix := mk[:i]
		if strings.HasPrefix(prefix, "part") {
			return prefix
		}
	}
	return ""
}

// textEntryMatchesPart é a proteção contra um arquivo misturado: mesmo
// estando na pasta da part, uma entrada que declara OUTRA part no Metadata.Key
// fica de fora. Sem Metadata.Key, a pasta é a autoridade e a entrada é aceita.
func textEntryMatchesPart(entry dto.FileEntry, part string) bool {
	p := textEntryPart(entry)
	return p == "" || p == part
}

// textImportAccumulator agrupa as rows por UNIDADE antes de montar o plano:
// o mesmo unit ID pode aparecer em mais de um arquivo, e a unidade é gravada
// UMA vez.
type textImportAccumulator struct {
	units    map[string]*textImportUnit
	files    map[string]bool
	warnings []string
}

type textImportUnit struct {
	ID       string
	Kind     string
	Rows     map[string]textImportRow
	Files    map[string]bool
	conflict *textImportConflict
}

type textImportRow struct {
	target  string
	source  string
	index   int
	line    int
	key     string
	file    string
	modTime time.Time
}

type textImportConflict struct {
	count  int
	winner string
	loser  string
}

// textImportUnitPlan é a unidade já validada contra o pristine atual.
type textImportUnitPlan struct {
	unitID  string
	kind    string
	unit    *TextUnit
	byKey   map[string]string
	rows    int
	changed int
}

type textImportPlan struct {
	units   []*textImportUnitPlan
	batch   dto.ImportBatch
	summary dto.ImportSummary
	format  string
	source  string
	variant string
}

// textArtifactOptions é o MESMO perfil do export do FF13: identidade por
// chave, par source/target da config e sem ordenação posicional.
func textArtifactOptions() formatters.Options {
	return formatters.Options{
		SourceLang:         config.DefaultLanguage(),
		TargetLang:         config.TargetLanguage(),
		TargetLanguageName: TargetLanguageName(),
		Identity:           dto.IdentityKey,
		Ordered:            false,
		StrictSource:       true,
	}
}

// TargetLanguageName devolve o nome humano do idioma alvo para o header PO.
// "br" continua saindo como "pt-BR" (compatibilidade com os artefatos
// existentes); qualquer outro código usa o próprio código como nome.
func TargetLanguageName() string {
	target := config.TargetLanguage()
	if target == "br" {
		return "pt-BR"
	}
	return target
}

// translatedTextBatchFiles devolve a raiz da part e os artefatos de texto
// DIRETAMENTE nela. A varredura é rasa: subpastas são ignoradas.
func translatedTextBatchFiles(part string) (root string, files []string, err error) {
	return translatedTextBatchFilesVariant(part, sourceNeutral)
}

func translatedTextBatchFilesVariant(part, variant string) (root string, files []string, err error) {
	root = TranslatedTextRootVariant(part, variant)
	if root == "" {
		return "", nil, nil
	}
	artifacts, err := formatters.ListTextArtifacts(root)
	if err != nil {
		if os.IsNotExist(err) {
			return root, nil, nil
		}
		return "", nil, err
	}
	files = make([]string, 0, len(artifacts))
	for _, a := range artifacts {
		files = append(files, a.Rel)
	}
	return root, files, nil
}

// parseTextArtifact lê UM artefato pelo registry de formatters.
func parseTextArtifact(path string) (dto.Collection, string, formatters.DocumentInfo, error) {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	f, ok := formatters.Get(ext)
	if !ok {
		return nil, ext, formatters.DocumentInfo{}, fmt.Errorf("formato não suportado: %s (use .json, .strings, .csv, .xlsx ou .po)", ext)
	}
	c, info, err := formatters.ReadInfo(f, path, textArtifactOptions())
	if err != nil {
		return nil, ext, formatters.DocumentInfo{}, err
	}
	return c, ext, legacyTextArtifactInfo(info), nil
}

func legacyTextArtifactInfo(info formatters.DocumentInfo) formatters.DocumentInfo {
	if info.Declared {
		return info
	}
	return formatters.DocumentInfo{SourceLang: "us", TargetLang: "br"}
}

func textArtifactMatchesConfig(info formatters.DocumentInfo) bool {
	return formatters.AliasSource(config.DefaultLanguage(), info.SourceLang) &&
		formatters.AliasTarget(config.TargetLanguage(), info.TargetLang)
}

func textArtifactPair(info formatters.DocumentInfo) string {
	return strings.ToUpper(info.SourceLang) + "→" + strings.ToUpper(info.TargetLang)
}

func sortedTextImportPairs(in map[string]int) []string {
	out := make([]string, 0, len(in))
	for pair := range in {
		out = append(out, pair)
	}
	sort.Strings(out)
	return out
}

func textImportCandidateWins(a, b textImportRow) bool {
	if !a.modTime.Equal(b.modTime) {
		return a.modTime.After(b.modTime)
	}
	return strings.ToLower(filepath.ToSlash(a.file)) < strings.ToLower(filepath.ToSlash(b.file))
}

// normalizedTextImportOptions garante um destino: a UI manda os flags
// explícitos; chamadas antigas continuam gravando em mods/.
func normalizedTextImportOptions(opts common.TextImportOptions) common.TextImportOptions {
	if !opts.WriteMods && !opts.InsertFilelist {
		opts.WriteMods = true
	}
	return opts
}

// textKindSet normaliza o escopo de kinds do lote.
func textKindSet(kinds []string) map[string]bool {
	out := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		if k = strings.ToLower(strings.TrimSpace(k)); k != "" {
			out[k] = true
		}
	}
	return out
}

// addCollection acumula as entradas de UM artefato. Devolve true quando pelo
// menos uma unidade/row entrou no escopo.
func (a *textImportAccumulator) addCollection(part string, p parts.Part, c dto.Collection, file, sourcePath string, modTime time.Time, wants map[string]bool) bool {
	added := false
	for _, key := range c.SortedKeys() {
		entry := c[key]
		unitID := strings.TrimSpace(entry.Metadata.ID)
		if unitID == "" {
			unitID = strings.TrimSpace(key)
		}
		// A metadata.key canônica é "<part>/<unit-id>". Se ela aponta para
		// OUTRA part, a unidade não pertence à aba ativa.
		if mk := strings.TrimSpace(entry.Metadata.Key); mk != "" {
			if i := strings.IndexByte(mk, '/'); i > 0 {
				prefix := strings.ToLower(mk[:i])
				if strings.HasPrefix(prefix, "part") {
					if prefix != part {
						a.warnings = append(a.warnings,
							fmt.Sprintf("%s: artefato da %s, ignorado na %s", file, prefix, part))
						continue
					}
					if rest := strings.TrimSpace(mk[i+1:]); rest != "" {
						unitID = rest
					}
				}
			}
		}
		if unitID == "" {
			a.warnings = append(a.warnings, fmt.Sprintf("%s: entrada sem id de unidade", file))
			continue
		}
		kind := p.TextKind(unitID)
		if len(wants) > 0 && !wants[kind] {
			continue
		}
		u := a.units[unitID]
		if u == nil {
			u = &textImportUnit{
				ID:    unitID,
				Kind:  kind,
				Rows:  map[string]textImportRow{},
				Files: map[string]bool{},
			}
			a.units[unitID] = u
		}
		u.Files[file] = true
		added = true
		a.files[file] = true
		for _, row := range entry.Rows {
			name := strings.TrimSpace(row.Name)
			if name == "" {
				name = strings.TrimSpace(row.Key)
			}
			if name == "" {
				a.warnings = append(a.warnings,
					fmt.Sprintf("%s: linha sem chave em %s", file, unitID))
				continue
			}
			if row.Target == "" {
				continue // sem tradução: nada a aplicar
			}
			candidate := textImportRow{
				target:  row.Target,
				source:  row.Source,
				index:   row.Index,
				line:    row.ArtifactLine(),
				key:     name,
				file:    sourcePath,
				modTime: modTime,
			}
			existing, exists := u.Rows[name]
			if !exists {
				u.Rows[name] = candidate
				continue
			}
			if existing.target != candidate.target {
				winner, loser := existing, candidate
				if textImportCandidateWins(candidate, existing) {
					winner, loser = candidate, existing
					u.Rows[name] = candidate
				}
				if u.conflict == nil {
					u.conflict = &textImportConflict{winner: filepath.Base(winner.file), loser: filepath.Base(loser.file)}
				} else {
					u.conflict.winner = filepath.Base(winner.file)
					u.conflict.loser = filepath.Base(loser.file)
				}
				u.conflict.count++
				continue
			}
			if textImportCandidateWins(candidate, existing) {
				u.Rows[name] = candidate
			}
		}
	}
	return added
}

// resolveValidatedTextUnit resolve a unidade pela fonte VALIDADA (filelist/
// white bin) e só cai em data/ quando ela não está indexada (jogo não
// configurado ou arquivo só extraído).
func resolveValidatedTextUnit(part, id string) (*TextUnit, error) {
	return resolveValidatedTextUnitVariant(part, id, "")
}

func resolveValidatedTextUnitVariant(part, id, variant string) (*TextUnit, error) {
	if variant != "" {
		if u, err := resolveFilelistTextUnitFrom(part, id, PartSources(parts.Get(part)), variant); err == nil {
			return u, nil
		}
	} else if u, err := resolveFilelistTextUnitStrict(part, id); err == nil {
		return u, nil
	}
	dataDir, err := config.PartRoot("data", part)
	if err != nil {
		return nil, err
	}
	return ResolveUnit(dataDir, parts.Get(part), id)
}

// ReadUnitPrimaryContent é o ReadUnitContent sem as REFERÊNCIAS: o import só
// precisa do pristine e do texto atual do slot default. Evita decodificar
// todos os idiomas (e não usa o cache da coleção de data/, que é de outra
// fonte). O overlay de mods/ acompanha o editor.
func ReadUnitPrimaryContent(part string, unit *TextUnit) (*UnitContent, error) {
	return loadTextContent(part, unit, true)
}

// buildTextImportPlan monta o plano sem aplicar. single=true é o fluxo de UM
// arquivo ("Importar de…"): erro de parse volta como error; wants vazio = sem
// filtro de kind. single=false é o lote de mods/translated/text/<part>.
// skip contém caminhos (relativos, minúsculos) de unidades que o bulk deixou
// de fora pela precedência binário > texto. nil = importa todas.
// source decide o baseline: data/partN (bulk) ou o filelist (nó do editor).
func buildTextImportPlan(part, root string, files []string, wants map[string]bool, single bool, skip map[string]bool, source string, opts common.TextImportOptions) (*textImportPlan, error) {
	p := parts.Get(part)
	variant := strings.ToLower(strings.TrimSpace(opts.Variant))
	if variant != "" && p.SiglaLanguage(variant) == "" {
		return nil, fmt.Errorf("variante de áudio inválida para %s: %q", part, opts.Variant)
	}
	acc := &textImportAccumulator{
		units: map[string]*textImportUnit{},
		files: map[string]bool{},
	}
	batchSources := append([]string(nil), opts.Sources...)
	if len(batchSources) == 0 && opts.SourceVariant != "" {
		batchSources = []string{opts.SourceVariant}
	}
	batch := dto.ImportBatch{
		Root:       root,
		Sources:    batchSources,
		Variant:    variant,
		Kinds:      []string{},
		Files:      []string{},
		SourceLang: config.DefaultLanguage(),
		TargetLang: config.TargetLanguage(),
		Errors:     []string{},
		Warnings:   []string{},
	}
	summary := dto.ImportSummary{
		Path:        "",
		Version:     part,
		SourceLang:  config.DefaultLanguage(),
		TargetLang:  config.TargetLanguage(),
		Languages:   []string{},
		SavesBinary: opts.WriteMods,
		Entries:     []dto.ImportEntryInfo{},
		Usages:      []dto.ImportUsage{},
		Warnings:    []string{},
		Skipped:     []dto.ImportRowIssue{},
		Errors:      []string{},
	}
	summary.Variant = variant
	summary.Sources = append([]string(nil), opts.Sources...)
	if len(summary.Sources) == 0 && opts.SourceVariant != "" {
		summary.Sources = []string{opts.SourceVariant}
	}
	langs := map[string]bool{}
	format := ""
	kindCounts := map[string]int{}
	ignoredPairs := map[string]int{}
	var artifactInfo formatters.DocumentInfo

	for _, file := range files {
		path := file
		if !filepath.IsAbs(file) {
			path = filepath.Join(root, file)
		}
		c, ext, info, err := parseTextArtifact(path)
		if err != nil {
			if single {
				return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
			}
			batch.Errors = append(batch.Errors, fmt.Sprintf("%s: %v", file, err))
			continue
		}
		if format == "" {
			format = ext
		}
		artifactInfo = info
		if !textArtifactMatchesConfig(info) {
			pair := textArtifactPair(info)
			if single {
				acc.warnings = append(acc.warnings, fmt.Sprintf(
					"artefato declara %s, configuração %s→%s; confirme antes de aplicar",
					pair, strings.ToUpper(config.DefaultLanguage()), strings.ToUpper(config.TargetLanguage())))
			} else {
				ignoredPairs[pair]++
			}
		}
		st, serr := os.Stat(path)
		if serr != nil {
			if single {
				return nil, fmt.Errorf("%s: %w", filepath.Base(path), serr)
			}
			batch.Errors = append(batch.Errors, fmt.Sprintf("%s: %v", file, serr))
			continue
		}
		if !single && !textArtifactMatchesConfig(info) {
			continue
		}
		for _, entry := range c {
			for _, row := range entry.Rows {
				for lang := range row.Text {
					langs[lang] = true
				}
			}
		}
		acc.addCollection(part, p, c, file, path, st.ModTime(), wants)
		if single {
			summary.Path = path
		}
	}
	for _, pair := range sortedTextImportPairs(ignoredPairs) {
		acc.warnings = append(acc.warnings, fmt.Sprintf(
			"%d artefato(s) %s ignorado(s); configure o par ou re-exporte",
			ignoredPairs[pair], pair))
	}
	for _, count := range ignoredPairs {
		batch.IgnoredLanguageFiles += count
	}
	if single && (artifactInfo.SourceLang != "" || artifactInfo.TargetLang != "") {
		summary.SourceLang = artifactInfo.SourceLang
		summary.TargetLang = artifactInfo.TargetLang
	}
	if single && summary.Path == "" && len(files) == 1 {
		summary.Path = files[0]
	}

	summary.Format = format
	if single && len(acc.units) == 0 {
		return nil, fmt.Errorf("nenhuma unidade de texto do FF13 encontrada no arquivo %s", filepath.Base(summary.Path))
	}

	unitIDs := make([]string, 0, len(acc.units))
	for id := range acc.units {
		unitIDs = append(unitIDs, id)
	}
	sort.Strings(unitIDs)

	plan := &textImportPlan{
		batch:   batch,
		summary: summary,
		format:  format,
		source:  source,
		variant: variant,
	}
	langList := make([]string, 0, len(langs))
	for lang := range langs {
		langList = append(langList, lang)
	}
	sort.Strings(langList)
	plan.summary.Languages = langList

	var totalApplicable, totalIdenticalCur, totalIdenticalOrig int
	unitIdenticalWarnings := make([]string, 0)
	identicalAgg := &identicalWarningAgg{}

	for _, unitID := range unitIDs {
		u := acc.units[unitID]
		kindCounts[u.Kind]++
		unit, err := resolveTextUnitSource(part, unitID, source, variant)
		if err != nil {
			msg := fmt.Sprintf("%s: %v", unitID, err)
			plan.batch.Errors = append(plan.batch.Errors, msg)
			plan.summary.Errors = append(plan.summary.Errors, msg)
			plan.summary.Entries = append(plan.summary.Entries, dto.ImportEntryInfo{
				ID:    unitID,
				Key:   part + "/" + unitID,
				Error: err.Error(),
			})
			continue
		}
		if c := ConflictForUnitVariant(part, unit, variant); c.Changed {
			if plan.summary.Conflict == nil {
				plan.summary.Conflict = &dto.FilelistConflict{}
			}
			if plan.batch.Conflict == nil {
				plan.batch.Conflict = &dto.FilelistConflict{}
			}
			MergeFilelistConflict(plan.summary.Conflict, c)
			MergeFilelistConflict(plan.batch.Conflict, c)
		}
		if skip != nil && skip[bulkKey(unit.Primary)] {
			continue
		}
		content, err := loadTextContentVariant(part, unit, textOverlayMods(source, unit), variant)
		if err != nil {
			msg := fmt.Sprintf("%s: %v", unitID, err)
			plan.batch.Warnings = append(plan.batch.Warnings, msg)
			plan.summary.Warnings = append(plan.summary.Warnings, msg)
			plan.summary.Entries = append(plan.summary.Entries, dto.ImportEntryInfo{
				ID:    unitID,
				Key:   part + "/" + unitID,
				Error: err.Error(),
			})
			continue
		}
		byKey := make(map[string]string, len(content.Cur))
		for key, text := range content.Cur {
			byKey[key] = text
		}
		names := make([]string, 0, len(u.Rows))
		for name := range u.Rows {
			names = append(names, name)
		}
		sort.Strings(names)

		changed := 0
		stale := 0
		applicable := 0
		identicalCur := 0
		identicalOrig := 0
		skipped := make([]dto.ImportRowIssue, 0)
		lintOpts := ff13LintOptions(part, u.Kind, unit)
		for _, name := range names {
			row := u.Rows[name]
			cur, ok := content.Cur[name]
			if !ok {
				skipped = append(skipped, dto.ImportRowIssue{
					ID:     unitID,
					Index:  row.index,
					Text:   truncateImportText(row.target),
					Reason: "linha não existe na unidade",
				})
				continue
			}
			if row.source != "" {
				if orig := content.Orig[name]; orig != "" && canonicalTextSpace(row.source) != orig {
					stale++
				}
			}
			if row.target == "" {
				continue
			}
			applicable++
			rowIdenticalCur, rowIdenticalOrig := textValueIdentical(content, name, row.target, row.source)
			if rowIdenticalCur {
				identicalCur++
			}
			if rowIdenticalOrig {
				identicalOrig++
			}
			if opts.SkipIdentical && (rowIdenticalCur || rowIdenticalOrig) {
				continue
			}
			if row.target == cur {
				continue
			}
			lintRow := dto.TextRow{
				Index:  row.index,
				Key:    row.key,
				Name:   row.key,
				Target: row.target,
			}
			lintRow.SetArtifactLine(row.line)
			if issues := lintTextRowFF13(unitID, row.file, lintRow, lintOpts); len(issues) > 0 {
				skipped = append(skipped, issues...)
				continue
			}
			byKey[name] = row.target
			changed++
		}

		info := dto.ImportEntryInfo{
			ID:              unitID,
			Key:             part + "/" + unitID,
			IndexCount:      len(u.Rows),
			StoreIndexCount: len(content.IDs),
			ChangedTexts:    changed,
			SkippedRows:     len(skipped),
		}
		plan.summary.Entries = append(plan.summary.Entries, info)
		plan.summary.Skipped = append(plan.summary.Skipped, skipped...)
		if len(skipped) > 0 {
			plan.batch.Warnings = append(plan.batch.Warnings,
				fmt.Sprintf("%s: %d linha(s) ignorada(s)", unitID, len(skipped)))
		}
		if stale > 0 {
			plan.batch.Warnings = append(plan.batch.Warnings,
				fmt.Sprintf("%s: %d linha(s) com origem divergente — revisar", unitID, stale))
		}
		totalApplicable += applicable
		totalIdenticalCur += identicalCur
		totalIdenticalOrig += identicalOrig
		if msg := textIdenticalMessage(
			unitID+": ", applicable, identicalCur, identicalOrig, changed,
		); msg != "" {
			if changed == 0 {
				identicalAgg.add(unitID, applicable, identicalCur, identicalOrig)
			} else {
				// 100% igual ao original, mas ainda reverteria tradução:
				// aviso próprio, não entra no agregado "nada a importar".
				unitIdenticalWarnings = append(unitIdenticalWarnings, msg)
			}
		}
		if changed > 0 {
			plan.units = append(plan.units, &textImportUnitPlan{
				unitID:  unitID,
				kind:    u.Kind,
				unit:    unit,
				byKey:   byKey,
				rows:    len(u.Rows),
				changed: changed,
			})
		}
		plan.batch.EntryCount++
		plan.batch.ChangedTexts += changed
		plan.summary.EntryCount++
		plan.summary.TotalIndices += len(u.Rows)
		plan.summary.ChangedTexts += changed
	}

	for _, unitID := range unitIDs {
		u := acc.units[unitID]
		if u.conflict == nil {
			continue
		}
		acc.warnings = append(acc.warnings, fmt.Sprintf(
			"%s: %d chave(s) divergentes entre artefatos do mesmo par; vencedor: %s, alternativa: %s",
			unitID, u.conflict.count, u.conflict.winner, u.conflict.loser))
	}

	// Um aviso só para o artefato inteiro quando ele não muda nada (ou é 100%
	// igual ao original): evita N linhas "100% idêntico" + N "nada a importar"
	// num _all.
	if msg := textIdenticalMessage(
		"artefato: ", totalApplicable, totalIdenticalCur, totalIdenticalOrig, plan.summary.ChangedTexts,
	); msg != "" {
		plan.batch.Warnings = append(plan.batch.Warnings, msg)
		plan.summary.Warnings = append(plan.summary.Warnings, msg)
	} else {
		if msg := identicalAgg.message(); msg != "" {
			plan.batch.Warnings = append(plan.batch.Warnings, msg)
			plan.summary.Warnings = append(plan.summary.Warnings, msg)
		}
		plan.batch.Warnings = append(plan.batch.Warnings, unitIdenticalWarnings...)
		plan.summary.Warnings = append(plan.summary.Warnings, unitIdenticalWarnings...)
	}

	kinds := make([]string, 0, len(kindCounts))
	for kind := range kindCounts {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	plan.batch.Kinds = kinds
	if len(kinds) == 1 {
		plan.summary.Kind = kinds[0]
	} else if len(kinds) > 1 {
		plan.summary.Kind = parts.KindText
	} else {
		plan.summary.Kind = parts.KindText
	}

	for file := range acc.files {
		plan.batch.Files = append(plan.batch.Files, file)
	}
	sort.Strings(plan.batch.Files)
	plan.batch.Warnings = append(plan.batch.Warnings, acc.warnings...)
	plan.summary.Warnings = append(plan.summary.Warnings, acc.warnings...)
	plan.summary.Errors = plan.batch.Errors
	return plan, nil
}

// identicalWarningAgg agrega unidades que não mudam nada para não inflar o
// resumo/log com uma linha de "100% idêntico" por unidade.
type identicalWarningAgg struct {
	units         []string
	applicable    int
	identicalCur  int
	identicalOrig int
}

func (a *identicalWarningAgg) add(unitID string, applicable, identicalCur, identicalOrig int) {
	if applicable <= 0 {
		return
	}
	a.units = append(a.units, unitID)
	a.applicable += applicable
	a.identicalCur += identicalCur
	a.identicalOrig += identicalOrig
}

func (a *identicalWarningAgg) message() string {
	if a == nil || len(a.units) == 0 {
		return ""
	}
	if len(a.units) == 1 {
		return textIdenticalMessage(a.units[0]+": ", a.applicable, a.identicalCur, a.identicalOrig, 0)
	}
	const examples = 5
	shown := a.units
	suffix := ""
	if len(shown) > examples {
		shown = shown[:examples]
		suffix = fmt.Sprintf(" (+%d)", len(a.units)-examples)
	}
	return fmt.Sprintf(
		"artefato: %d unidade(s) sem mudanças (100%% idênticas ao texto atual/original); nada a importar nelas: %s%s",
		len(a.units), strings.Join(shown, ", "), suffix)
}

// truncateImportText encurta o texto para o resumo de rows ignoradas.
func truncateImportText(s string) string {
	const max = 120
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "…"
}

// PreviewImportTranslated varre <mods>/translated/text/<part> e devolve o
// resumo do lote SEM aplicar.
func (s *Service) PreviewImportTranslated(part string, kinds []string) (dto.ImportBatch, error) {
	return s.PreviewImportTranslatedWithOptions(part, kinds, common.TextImportOptions{WriteMods: true})
}

// PreviewImportTranslatedWithOptions é o preview do lote com o destino
// explícito; a fonte do baseline segue o destino (Comprimir/Inserir).
func (s *Service) PreviewImportTranslatedWithOptions(part string, kinds []string, opts common.TextImportOptions) (batch dto.ImportBatch, retErr error) {
	part = config.NormalizePart(part)
	op := logging.StartLongOperation("text.import.batch.preview", textOperationFields(part, "batch", "translated", "preview", nil))
	defer func() { op.Finish(retErr, countsFromImportBatch(batch)) }()
	opts = normalizedTextImportOptions(opts)
	wants := textKindSet(kinds)
	if len(wants) == 0 {
		return dto.ImportBatch{}, fmt.Errorf("nenhum tipo de texto selecionado")
	}
	if opts.Sources == nil {
		root, files, err := translatedTextBatchFiles(part)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		source := validationSourceFor(opts.WriteMods, opts.InsertFilelist)
		plan, err := buildTextImportPlan(part, root, files, wants, false, nil, source, opts)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		return plan.batch, nil
	}
	targets, err := ResolveTargetSources(part, opts.Sources)
	if err != nil {
		return dto.ImportBatch{}, err
	}
	source := validationSourceFor(opts.WriteMods, opts.InsertFilelist)
	var out dto.ImportBatch
	first := true
	for _, target := range parts.Get(part).Siglas() {
		srcVariant, ok := targets[target]
		if !ok {
			continue
		}
		root, files, err := translatedTextBatchFilesVariant(part, srcVariant)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		if len(files) == 0 {
			continue
		}
		o := opts
		o.Variant = target
		o.SourceVariant = target
		if o.SourceVariant == "" {
			o.SourceVariant = sourceNeutral
		}
		plan, err := buildTextImportPlan(part, root, files, wants, false, nil, source, o)
		if err != nil {
			return dto.ImportBatch{}, err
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

// ImportTranslated aplica o lote de texto com os destinos escolhidos.
func (s *Service) ImportTranslated(part string, kinds []string, opts common.TextImportOptions) (batch dto.ImportBatch, retErr error) {
	part = config.NormalizePart(part)
	op := logging.StartLongOperation("text.import.batch.apply", textOperationFields(part, "batch", "translated", "apply", nil))
	defer func() { op.Finish(retErr, countsFromImportBatch(batch)) }()
	opts = normalizedTextImportOptions(opts)
	wants := textKindSet(kinds)
	if len(wants) == 0 {
		return dto.ImportBatch{}, fmt.Errorf("nenhum tipo de texto selecionado")
	}
	if opts.Sources == nil {
		root, files, err := translatedTextBatchFiles(part)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		source := validationSourceFor(opts.WriteMods, opts.InsertFilelist)
		plan, err := buildTextImportPlan(part, root, files, wants, false, nil, source, opts)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		if err := s.applyTextImportPlan(part, plan, opts); err != nil {
			return plan.batch, err
		}
		return plan.batch, nil
	}
	targets, err := ResolveTargetSources(part, opts.Sources)
	if err != nil {
		return dto.ImportBatch{}, err
	}
	source := validationSourceFor(opts.WriteMods, opts.InsertFilelist)
	var out dto.ImportBatch
	first := true
	for _, target := range parts.Get(part).Siglas() {
		srcVariant, ok := targets[target]
		if !ok {
			continue
		}
		root, files, err := translatedTextBatchFilesVariant(part, srcVariant)
		if err != nil {
			return dto.ImportBatch{}, err
		}
		if len(files) == 0 {
			continue
		}
		o := opts
		o.Variant = target
		o.SourceVariant = target
		if o.SourceVariant == "" {
			o.SourceVariant = sourceNeutral
		}
		plan, err := buildTextImportPlan(part, root, files, wants, false, nil, source, o)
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

// PreviewImport lê UM arquivo e devolve o resumo do modal "Importar de…".
func (s *Service) PreviewImport(part, path string, opts common.TextImportOptions) (summary dto.ImportSummary, retErr error) {
	part = config.NormalizePart(part)
	opts = normalizedTextImportOptions(opts)
	op := logging.StartLongOperation("text.import.preview", textOperationFields(part, "artifact", nodeImportFormat(path), "single", nil))
	defer func() { op.Finish(retErr, countsFromImportSummary(summary)) }()
	source := validationSourceFor(opts.WriteMods, opts.InsertFilelist)
	wants := textKindSet(opts.Kinds)
	var out dto.ImportSummary
	for i, target := range targetRunVariants(part, path) {
		o := opts
		o.Variant = target
		o.SourceVariant = target
		if o.SourceVariant == "" {
			o.SourceVariant = sourceNeutral
		}
		plan, err := buildTextImportPlan(part, "", []string{path}, wants, true, nil, source, o)
		if err != nil {
			return dto.ImportSummary{}, err
		}
		if i == 0 {
			out = plan.summary
			continue
		}
		mergeImportSummary(&out, plan.summary)
	}
	op.SetFields(textOperationFields(part, out.Kind, out.Format, "single", out.Languages))
	return out, nil
}

// ImportFile aplica UM arquivo e devolve quantos textos mudaram.
func (s *Service) ImportFile(part, path string, opts common.TextImportOptions) (changed int, retErr error) {
	part = config.NormalizePart(part)
	opts = normalizedTextImportOptions(opts)
	op := logging.StartLongOperation("text.import.apply", textOperationFields(part, "artifact", nodeImportFormat(path), "single", nil))
	defer func() {
		failed := 0
		if retErr != nil {
			failed = 1
		}
		op.Finish(retErr, logging.Counts{Total: 1, Processed: 1, Failed: failed, ChangedTexts: changed})
	}()
	source := validationSourceFor(opts.WriteMods, opts.InsertFilelist)
	wants := textKindSet(opts.Kinds)
	total := 0
	for _, target := range targetRunVariants(part, path) {
		o := opts
		o.Variant = target
		o.SourceVariant = target
		if o.SourceVariant == "" {
			o.SourceVariant = sourceNeutral
		}
		plan, err := buildTextImportPlan(part, "", []string{path}, wants, true, nil, source, o)
		if err != nil {
			return total, err
		}
		op.SetFields(textOperationFields(part, plan.summary.Kind, plan.summary.Format, "single", plan.summary.Languages))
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

func mergeImportBatch(dst *dto.ImportBatch, src dto.ImportBatch) {
	if dst == nil {
		return
	}
	if dst.Root == "" {
		dst.Root = src.Root
	}
	if dst.Format == "" {
		dst.Format = src.Format
	}
	dst.Sources = mergeStrings(dst.Sources, src.Sources...)
	if src.Variant != "" {
		dst.Variant = strings.Join(mergeStrings([]string{dst.Variant}, src.Variant), ",")
	}
	dst.AvailableFormats = append(dst.AvailableFormats, src.AvailableFormats...)
	dst.Kinds = mergeStrings(dst.Kinds, src.Kinds...)
	dst.Files = append(dst.Files, src.Files...)
	dst.IgnoredLanguageFiles += src.IgnoredLanguageFiles
	dst.EntryCount += src.EntryCount
	dst.ChangedTexts += src.ChangedTexts
	dst.Errors = append(dst.Errors, src.Errors...)
	dst.Warnings = append(dst.Warnings, src.Warnings...)
	if src.Conflict != nil && src.Conflict.Changed {
		if dst.Conflict == nil {
			dst.Conflict = &dto.FilelistConflict{}
		}
		MergeFilelistConflict(dst.Conflict, *src.Conflict)
	}
}

func mergeImportSummary(dst *dto.ImportSummary, src dto.ImportSummary) {
	if dst == nil {
		return
	}
	if dst.Path == "" {
		dst.Path = src.Path
	}
	if dst.Format == "" {
		dst.Format = src.Format
	}
	if dst.Kind == "" {
		dst.Kind = src.Kind
	}
	if dst.Version == "" {
		dst.Version = src.Version
	}
	dst.Compatible = dst.Compatible && src.Compatible
	dst.Binary = dst.Binary || src.Binary
	dst.SavesBinary = dst.SavesBinary || src.SavesBinary
	dst.EntryCount += src.EntryCount
	dst.TotalIndices += src.TotalIndices
	dst.ChangedTexts += src.ChangedTexts
	dst.Rows += src.Rows
	dst.UnitKeys += src.UnitKeys
	dst.KeysPresent += src.KeysPresent
	dst.KeysMissing += src.KeysMissing
	dst.KeysExtra += src.KeysExtra
	dst.MissingKeys = append(dst.MissingKeys, src.MissingKeys...)
	dst.Entries = append(dst.Entries, src.Entries...)
	dst.Usages = append(dst.Usages, src.Usages...)
	dst.Warnings = append(dst.Warnings, src.Warnings...)
	dst.Errors = append(dst.Errors, src.Errors...)
	dst.Skipped = append(dst.Skipped, src.Skipped...)
	dst.Languages = mergeStrings(dst.Languages, src.Languages...)
	if src.Variant != "" {
		dst.Variant = strings.Join(mergeStrings([]string{dst.Variant}, src.Variant), ",")
	}
	dst.Sources = mergeStrings(dst.Sources, src.Sources...)
	if src.Conflict != nil && src.Conflict.Changed {
		if dst.Conflict == nil {
			dst.Conflict = &dto.FilelistConflict{}
		}
		MergeFilelistConflict(dst.Conflict, *src.Conflict)
	}
}

// applyTextImportPlan reconstrói e entrega as unidades planejadas.
func (s *Service) applyTextImportPlan(part string, plan *textImportPlan, opts common.TextImportOptions) error {
	if len(plan.units) == 0 {
		return nil
	}
	// Inserir sozinho não toca em mods/: a raiz só é criada quando há escrita.
	sourceVariant := opts.SourceVariant
	if sourceVariant == "" {
		sourceVariant = sourceNeutral
	}
	var modsDir string
	if opts.WriteMods {
		dir, derr := PartRootVariant("mods", part, sourceVariant)
		if derr != nil {
			return derr
		}
		modsDir = dir
	}
	var err error

	batch := s.progress.NewBatch("Importando textos…")
	step := batch.Step("Textos")
	if step == nil {
		step = &progress.Step{}
	}
	step.Begin("Textos", len(plan.units))

	var modsWritten, inserted int
	var modsWriteErrors []string
	var insertErr error

	var insertItems []InsertItem
	byRel := make(map[string]*textImportUnitPlan, len(plan.units))
	subtract := func(up *textImportUnitPlan) {
		plan.batch.ChangedTexts -= up.changed
		if plan.batch.ChangedTexts < 0 {
			plan.batch.ChangedTexts = 0
		}
		plan.summary.ChangedTexts -= up.changed
		if plan.summary.ChangedTexts < 0 {
			plan.summary.ChangedTexts = 0
		}
	}

	for _, up := range plan.units {
		if up.changed == 0 {
			// Nada a aplicar: não grava um binário no-op nem reaponta o filelist.
			continue
		}
		ks, kerr := TextCodecForLang(part, up.unit.PrimaryLang)
		if kerr != nil {
			msg := up.unitID + ": " + kerr.Error()
			plan.batch.Warnings = append(plan.batch.Warnings, msg)
			plan.summary.Warnings = append(plan.summary.Warnings, msg)
			subtract(up)
			step.Issue(up.unitID, kerr.Error())
			continue
		}
		var blob []byte
		if up.unit.Container == "wpd" {
			useBase := plan.source == dto.ValidationSourceData ||
				plan.source == validationSourceInsertOnly ||
				(plan.source == validationSourceCompress && !textUnitFromFilelist(up.unit))
			if useBase {
				raw, rerr := ReadUnitFile(up.unit, up.unit.PrimaryLang)
				if rerr != nil {
					msg := up.unitID + ": " + rerr.Error()
					plan.batch.Warnings = append(plan.batch.Warnings, msg)
					plan.summary.Warnings = append(plan.summary.Warnings, msg)
					subtract(up)
					step.Issue(up.unitID, rerr.Error())
					continue
				}
				blob, err = PackWpdTextBase(raw, up.unit, ks, up.byKey)
			} else {
				blob, err = PackWpdText(modsDir, up.unit, ks, up.byKey)
			}
		} else {
			blob, err = WriteZtrText(up.unit, ks, up.byKey)
		}
		if err != nil {
			msg := up.unitID + ": " + err.Error()
			plan.batch.Warnings = append(plan.batch.Warnings, msg)
			plan.summary.Warnings = append(plan.summary.Warnings, msg)
			subtract(up)
			step.Issue(up.unitID, err.Error())
			continue
		}
		wroteMods := false
		if opts.WriteMods {
			if werr := writeModsFileVariant(part, sourceVariant, up.unit.Primary, blob); werr != nil {
				msg := up.unitID + ": " + werr.Error()
				modsWriteErrors = append(modsWriteErrors, msg)
				if opts.InsertFilelist {
					// Falha em mods não impede o destino independente Inserir.
					plan.batch.Warnings = append(plan.batch.Warnings, msg)
					plan.summary.Warnings = append(plan.summary.Warnings, msg)
				} else {
					// Só Comprimir: sem gravar, a importação falhou.
					plan.batch.Errors = append(plan.batch.Errors, msg)
					plan.summary.Errors = append(plan.summary.Errors, msg)
				}
			} else {
				wroteMods = true
				modsWritten++
			}
		}
		if opts.InsertFilelist {
			insertItems = append(insertItems, InsertItem{RelPath: up.unit.Primary, Data: blob, Variant: opts.Variant})
			byRel[variantRelKey(opts.Variant, up.unit.Primary)] = up
		}
		if !wroteMods && !opts.InsertFilelist {
			subtract(up)
			step.Issue(up.unitID, "falha ao gravar em mods/")
			continue
		}
		step.Step(up.unitID)
	}

	if opts.InsertFilelist && len(insertItems) > 0 {
		outcomes, ierr := s.InsertBlobs(part, insertItems, opts.FilelistConflictResolution)
		if ierr != nil {
			insertErr = ierr
			plan.batch.Errors = append(plan.batch.Errors, "filelist: "+ierr.Error())
			plan.summary.Errors = append(plan.summary.Errors, "filelist: "+ierr.Error())
		}
		for _, o := range outcomes {
			if o.Inserted {
				inserted++
				continue
			}
			up := byRel[variantRelKey(o.Variant, o.RelPath)]
			msg := o.RelPath + ": " + o.Reason
			if opts.WriteMods {
				plan.batch.Warnings = append(plan.batch.Warnings, msg)
				plan.summary.Warnings = append(plan.summary.Warnings, msg)
				continue
			}
			plan.batch.Errors = append(plan.batch.Errors, msg)
			plan.summary.Errors = append(plan.summary.Errors, msg)
			if up != nil {
				subtract(up)
			}
		}
	}

	if opts.WriteMods && !opts.InsertFilelist && modsWritten == 0 && len(modsWriteErrors) > 0 {
		step.End()
		batch.Fail()
		batch.End()
		return fmt.Errorf("falha ao gravar em mods/: %s", modsWriteErrors[0])
	}
	if opts.InsertFilelist && !opts.WriteMods && inserted == 0 {
		reason := "nenhum binário inserido no filelist"
		if insertErr != nil {
			reason = "filelist: " + insertErr.Error()
		}
		step.End()
		batch.Fail()
		batch.End()
		return fmt.Errorf("%s", reason)
	}
	// Os dois destinos marcados: falha total (nada gravado nem inserido) também
	// não pode terminar como sucesso.
	if opts.WriteMods && opts.InsertFilelist && modsWritten == 0 && inserted == 0 &&
		(len(modsWriteErrors) > 0 || insertErr != nil) {
		reason := "nenhum binário gravado em mods/ nem inserido no filelist"
		if len(modsWriteErrors) > 0 {
			reason = modsWriteErrors[0]
		} else if insertErr != nil {
			reason = "filelist: " + insertErr.Error()
		}
		step.End()
		batch.Fail()
		batch.End()
		return fmt.Errorf("%s", reason)
	}

	if opts.WriteMods {
		invalidateCollection(part)
	}
	written := modsWritten
	destination := modsDir
	if !opts.WriteMods {
		written = inserted
		destination = "filelist (white bin)"
	} else if opts.InsertFilelist {
		destination = modsDir + " + filelist"
	}
	step.End()
	batch.SetSummary(written, destination)
	batch.End()
	return nil
}
