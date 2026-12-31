package text

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/images"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/progress"
	"ffresources/internal/shared/textkey"
)

// TranslatedTextRoot devolve a raiz de TEXTOS traduzidos da part:
// <mods>/translated/text/<part> (o mesmo padrão de translated/images/<part>).
func TranslatedTextRoot(env *common.Env, part string) string {
	base := core.TranslatedTextBaseRoot(env)
	if base == "" {
		return ""
	}
	return filepath.Join(base, common.NormalizePartID(part))
}

// textEntryPart devolve a part declarada no Metadata.Key ("part1/<unidade>"
// ou "part1_u/<unidade>" — a variante de áudio embutida no prefixo não
// muda a part) ou "".
func textEntryPart(entry dto.FileEntry) string {
	_, part, _ := dto.VariantOfKey(filepath.ToSlash(entry.Metadata.Key))
	part = strings.ToLower(part)
	if strings.HasPrefix(part, "part") {
		return part
	}
	return ""
}

// textEntryVariant devolve a variante de áudio declarada no prefixo da
// chave da entrada ("u"/"c"/"a"/"v"); "" = neutra (vale para os dois
// alvos no import).
func textEntryVariant(entry dto.FileEntry) string {
	_, _, variant := dto.VariantOfKey(entry.Metadata.Key)
	return variant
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
	env      *common.Env
	units    map[string]*textImportUnit
	files    map[string]bool
	warnings []string
	errors   []string
	// platform é a plataforma ATIVA do import (vocabulário do layout) e
	// platformRows a cobertura por arquivo das linhas gtk1. Vazio = sem
	// filtro de plataforma (chamadas antigas/legado).
	platform     string
	platformRows map[string]*platformCoverage
	// multiScope = import multi-escopo (appmenu): aceita artefato com várias
	// parts (mesmo title/version) e só aplica a part/variante/plataforma da
	// execução, sem avisos de "ignorado na part".
	multiScope bool
	// commonMissingUnits/Rows agregam unidades/rows common que não existem no
	// pristine da plataforma do combo (só no multi): viram UM aviso no fim,
	// não um erro por unidade. commonMissingIDs guarda uma amostra dos IDs.
	commonMissingUnits int
	commonMissingRows  int
	commonMissingIDs   []string
	// pristineChecked/Usable cacheiam uma única consulta por plano/combo.
	pristineChecked bool
	pristineUsable  bool
}

type textImportUnit struct {
	ID       string
	Kind     string
	Rows     map[string]textImportRow
	Files    map[string]bool
	conflict *textImportConflict
}

// onlyCommonPlatformRows diz se a unidade acumulada só tem rows common
// (nenhuma específica de plataforma). No import multi, rows de outra
// plataforma já foram filtradas antes de a unidade ser criada; row legada
// (gtk nil) força false para preservar o erro de resolução do fluxo antigo.
func (u *textImportUnit) onlyCommonPlatformRows() bool {
	if u == nil || len(u.Rows) == 0 {
		return false
	}
	for _, r := range u.Rows {
		if r.gtk == nil || r.platform != PlatformCommon {
			return false
		}
	}
	return true
}

// commonMissingIDLimit limita a amostra de IDs no aviso agregado do import multi.
const commonMissingIDLimit = 5

// hasUsablePristine cacheia a checagem de fonte/pristine do plano (env, part
// e variant são constantes durante a montagem do plano).
func (a *textImportAccumulator) hasUsablePristine(part, variant string) bool {
	if !a.pristineChecked {
		a.pristineChecked = true
		a.pristineUsable = textPlatformHasUsablePristine(a.env, part, variant)
	}
	return a.pristineUsable
}

// textPlatformHasUsablePristine diz se a plataforma ativa tem uma fonte
// utilizável para a part: a mesma régua do export/menu (pasta do jogo
// validada ou unidade de texto legível em data/). Sem isso, unidade common
// ausente não pode virar skip silencioso (seria falso verde de plataforma sem
// pristine).
func textPlatformHasUsablePristine(env *common.Env, part, variant string) bool {
	if env == nil {
		return false
	}
	if src := filelist.BaselineSourcesVariant(env, part, variant); src != nil &&
		(len(src.Units) > 0 || len(src.ByVariant) > 0) {
		return true
	}
	return SourceStatusForPart(env, part, env.Platform()).Available
}

type textImportRow struct {
	target string
	source string
	index  int
	line   int
	key    string
	file   string
	// artifact é o nome exibido do artefato (a chave da cobertura por
	// plataforma); file é o caminho físico da row.
	artifact string
	modTime  time.Time
	// platform/gtk vêm da chave gtk1 da row (v4); vazios no legado
	// (v1/v2/v3), que não passa pelo filtro de plataforma.
	platform string
	gtk      *textkey.Key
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
	unit    *core.TextUnit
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

type variantState struct {
	mu sync.Mutex
	m  map[string]string
}

func variantStateFor(env *common.Env) *variantState {
	return common.StoreFor(env, "white.text.variant", func() *variantState {
		return &variantState{m: map[string]string{}}
	})
}

// VariantForPart devolve a variante de áudio alvo da part para o carimbo
// das ferramentas avulsas e do nome de artefato exportado: a sigla do
// índice que a descoberta prioriza entre os presentes no disco
// configurado (u antes de c; a antes de v, a mesma precedência da visão
// neutra). "" sem jogo configurado.
func VariantForPart(env *common.Env, part string) string {
	st := variantStateFor(env)
	key := part + "|" + env.GameRoot(part)
	st.mu.Lock()
	if v, ok := st.m[key]; ok {
		st.mu.Unlock()
		return v
	}
	st.mu.Unlock()
	resolved := ""
	src := filelist.PartSources(env, parts.Get(part))
	if src != nil {
		present := map[string]bool{}
		for _, byVariant := range src.ByVariant {
			for v := range byVariant {
				present[strings.ToLower(v)] = true
			}
		}
		for _, cand := range []string{"u", "c", "a", "v"} {
			if present[cand] {
				resolved = cand
				break
			}
		}
	}
	st.mu.Lock()
	st.m[key] = resolved
	st.mu.Unlock()
	return resolved
}

// TextArtifactOptions é o MESMO perfil do export do FF13: identidade por
// chave, par source/target da config e sem ordenação posicional.
func TextArtifactOptions(env *common.Env) formatters.Options {
	return formatters.Options{
		SourceLang:         env.DefaultLanguage(),
		TargetLang:         env.TargetLanguage(),
		TargetLanguageName: TargetLanguageName(env),
		Identity:           dto.IdentityKey,
		Ordered:            false,
		StrictSource:       true,
		// Escopo gtk1 das ferramentas avulsas (dedupe/dupe, separar/unir):
		// a identidade v4 do FF13 é a mesma do export, inclusive ao
		// promover uma origem legada (v1/v2/v3) para a versão atual.
		App:      TextKeyTitle,
		Version:  TextKeyVersion,
		Platform: common.ArtifactPlatform(env.Platform()),
		RowKey:   FF13RowKeyHook(env),
		// Guarda de app das ferramentas avulsas (separar/unir, dedupe):
		// as três parts são do mesmo app — a chave é part1|2|3/...
		// (neutra, legada) ou partN_<variante>/... . O conversor limpa
		// o campo.
		ArtifactKeyPrefixes: []string{
			"part1", "part1_u", "part1_c",
			"part2", "part2_u", "part2_c",
			"part3", "part3_a", "part3_v",
		},
		// Variante alvo do disco configurado para o carimbo das
		// ferramentas avulsas (neutro sai carimbado).
		VariantFor: func(part string) string { return VariantForPart(env, part) },
	}
}

// TargetLanguageName devolve o nome humano do idioma alvo para o header PO.
// "br" continua saindo como "pt-BR" (compatibilidade com os artefatos
// existentes); qualquer outro código usa o próprio código como nome.
func TargetLanguageName(env *common.Env) string {
	target := env.TargetLanguage()
	if target == "br" {
		return "pt-BR"
	}
	return target
}

// translatedTextBatchFiles devolve a raiz da part e os artefatos de texto
// DIRETAMENTE nela. A varredura é rasa: subpastas são ignoradas.
func translatedTextBatchFiles(env *common.Env, part string) (root string, files []string, err error) {
	return translatedTextBatchFilesVariant(env, part, core.SourceNeutral)
}

func translatedTextBatchFilesVariant(env *common.Env, part, variant string) (root string, files []string, err error) {
	root = core.TranslatedTextRootVariant(env, part, variant)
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
func parseTextArtifact(env *common.Env, path string) (dto.Collection, string, formatters.DocumentInfo, error) {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	f, ok := formatters.Get(ext)
	if !ok {
		return nil, ext, formatters.DocumentInfo{}, fmt.Errorf("formato não suportado: %s (use .json, .strings, .csv, .xlsx ou .po)", ext)
	}
	c, info, err := formatters.ReadInfo(f, path, TextArtifactOptions(env))
	if err != nil {
		return nil, ext, formatters.DocumentInfo{}, err
	}
	return c, ext, legacyTextArtifactInfo(info), nil
}

func legacyTextArtifactInfo(info formatters.DocumentInfo) formatters.DocumentInfo {
	if info.Declared {
		return info
	}
	return formatters.DocumentInfo{
		FormatVersion: info.FormatVersion,
		SourceLang:    "us",
		TargetLang:    "br",
	}
}

// artifactFormatVersion devolve a versão do FORMATO de um artefato de texto
// (1–4); 0/ausente na leitura = v1 legado. Erro de leitura devolve 0: o
// chamador já reporta o erro da validação.
func artifactFormatVersion(env *common.Env, path string) int {
	_, _, info, err := parseTextArtifact(env, path)
	if err != nil {
		return 0
	}
	if info.FormatVersion <= 0 {
		return 1
	}
	return info.FormatVersion
}

func textArtifactMatchesConfig(env *common.Env, info formatters.DocumentInfo) bool {
	return formatters.AliasSource(env.DefaultLanguage(), info.SourceLang) &&
		formatters.AliasTarget(env.TargetLanguage(), info.TargetLang)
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
func (a *textImportAccumulator) addCollection(part string, p parts.Part, c dto.Collection, file, sourcePath string, modTime time.Time, wants map[string]bool, targetVariant string) bool {
	// Regra 4: o mesmo arquivo não mistura jogo/versão/part. O IMPORT MULTI
	// (appmenu) é a exceção: o artefato multi-escopo reúne várias parts no
	// mesmo arquivo (mesmo title/version) e o filtro de part abaixo escolhe o
	// que aplicar; mistura de jogos/versões continua erro.
	if scopes := mixedTextKeyScopes(c); len(scopes) > 1 {
		if !a.multiScope || len(mixedTextKeyGameVersions(c)) > 1 {
			a.errors = append(a.errors, fmt.Sprintf(
				"%s: escopos incompatíveis no mesmo artefato: %s", file, strings.Join(scopes, ", ")))
			return false
		}
	}
	added := false
	for _, key := range c.SortedKeys() {
		entry := c[key]
		unitID := strings.TrimSpace(entry.Metadata.ID)
		if unitID == "" {
			unitID = strings.TrimSpace(key)
		}
		entryPart, entryVariant := "", ""
		// A metadata.key canônica é "<part>/<unit-id>" (a variante de áudio
		// pode vir embutida no prefixo: "part1_u/<unit-id>"). Se ela aponta
		// para OUTRA part, a unidade não pertence à aba ativa.
		if mk := strings.TrimSpace(entry.Metadata.Key); mk != "" {
			canonical, prefix, declaredVariant := dto.VariantOfKey(mk)
			prefix = strings.ToLower(prefix)
			if strings.HasPrefix(prefix, "part") {
				entryPart = prefix
				entryVariant = strings.ToLower(declaredVariant)
				if _, after, ok := strings.Cut(canonical, "/"); ok {
					if rest := strings.TrimSpace(after); rest != "" {
						unitID = rest
					}
				}
			}
		}
		// v4: a chave gtk1 das rows é a identidade real (path interno da
		// unidade, part e variante de áudio) e vence o metadata legado, que
		// nos formatos tabulares v4 vem só com o path.
		if gtkPath, gtkPart, gtkVariant, ok := rowTextKeyScope(entry.Rows); ok {
			if gtkPath != "" {
				unitID = gtkPath
			}
			if gtkPart != "" {
				entryPart = gtkPart
			}
			if gtkVariant != "" {
				entryVariant = gtkVariant
			}
		}
		if entryPart != "" && entryPart != part {
			if !a.multiScope {
				a.warnings = append(a.warnings,
					fmt.Sprintf("%s: artefato da %s, ignorado na %s", file, entryPart, part))
			}
			continue
		}
		// Variante declarada divergente do alvo desta execução:
		// a entrada é da outra variante de áudio (a tradução pode
		// ter sido feita só para ela) — ignora. Sem declaração
		// (legado), vale para os dois alvos.
		if entryVariant != "" && targetVariant != "" &&
			!strings.EqualFold(entryVariant, targetVariant) {
			if !a.multiScope {
				a.warnings = append(a.warnings,
					fmt.Sprintf("%s: entrada %s da variante %s, ignorada para o alvo %s",
						file, unitID, strings.ToUpper(entryVariant), strings.ToUpper(targetVariant)))
			}
			continue
		}
		if unitID == "" {
			a.warnings = append(a.warnings, fmt.Sprintf("%s: entrada sem id de unidade", file))
			continue
		}
		kind := p.TextKind(unitID)
		if len(wants) > 0 && !wants[kind] {
			continue
		}
		var u *textImportUnit
		ensureUnit := func() *textImportUnit {
			if u != nil {
				return u
			}
			u = a.units[unitID]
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
			a.files[file] = true
			added = true
			return u
		}
		for _, row := range entry.Rows {
			var gtkKey *textkey.Key
			rowPlatform := ""
			if k, err := textkey.Parse(strings.TrimSpace(row.Key)); err == nil {
				// No import multi o artefato reúne várias parts/variantes num só
				// arquivo: a row só pertence a esta execução se part/variante
				// baterem com o escopo do combo (plataforma já é filtrada mais
				// abaixo). Linha de outra part/variante fica de fora sem virar
				// "chave inexistente" no pristine errado.
				if a.multiScope {
					if p := strings.ToLower(strings.TrimSpace(k.Part)); p != "" && p != part {
						continue
					}
					if v := strings.ToLower(strings.TrimSpace(k.Variant)); targetVariant != "" && v != "" &&
						!strings.EqualFold(v, targetVariant) {
						continue
					}
				}
				kk := k
				gtkKey = &kk
				rowPlatform = normalizeArtifactPlatform(k.Platform)
				a.coverageFor(file).present[rowPlatform]++
			} else if a.multiScope {
				// O import multi só consome artefatos v4 (gtk1): linha legada
				// sem chave não tem plataforma e fica de fora.
				continue
			}
			// v4: a row pertence à unidade do seu path gtk1; o ID para
			// gravar no ZTR é o raw (TextNodeRowName), nunca a chave
			// inteira.
			if rowPath := rowTextKeyPath(row); rowPath != "" && !strings.EqualFold(rowPath, unitID) {
				if gtkKey != nil {
					a.coverageFor(file).skipped[rowPlatform]++
				}
				a.warnings = append(a.warnings,
					fmt.Sprintf("%s: linha %q de outra unidade (%s), ignorada", file, row.Name, rowPath))
				continue
			}
			name := core.TextNodeRowName(row)
			if name == "" {
				a.warnings = append(a.warnings,
					fmt.Sprintf("%s: linha sem chave em %s", file, unitID))
				continue
			}
			if row.Target == "" {
				continue // sem tradução: nada a aplicar
			}
			// Só a plataforma ativa e common entram; outra plataforma nunca
			// é escolhida por ausência.
			if gtkKey != nil && rowPlatform != PlatformCommon && !platformMatchesActive(a.platform, rowPlatform) {
				a.coverageFor(file).skipped[rowPlatform]++
				continue
			}
			candidate := textImportRow{
				target:   row.Target,
				source:   row.Source,
				index:    row.Index,
				line:     row.ArtifactLine(),
				key:      name,
				file:     sourcePath,
				artifact: file,
				modTime:  modTime,
				platform: rowPlatform,
				gtk:      gtkKey,
			}
			u = ensureUnit()
			existing, exists := u.Rows[name]
			if !exists {
				u.Rows[name] = candidate
				continue
			}
			if gtkKey != nil && existing.gtk != nil {
				// A row da plataforma ativa vence a common do mesmo ID.
				switch {
				case existing.platform != PlatformCommon && rowPlatform == PlatformCommon:
					a.coverageFor(file).skipped[PlatformCommon]++
					continue
				case existing.platform == PlatformCommon && rowPlatform != PlatformCommon:
					u.Rows[name] = candidate
					continue
				}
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

func resolveValidatedTextUnitVariant(env *common.Env, part, id, variant string) (*core.TextUnit, error) {
	if variant != "" {
		if u, err := filelist.ResolveFilelistTextUnitFrom(env, part, id, filelist.PartSources(env, parts.Get(part)), variant); err == nil {
			return u, nil
		}
	} else if u, err := filelist.ResolveFilelistTextUnitStrict(env, part, id); err == nil {
		return u, nil
	}
	roots := env.DataReadRoots(part)
	if len(roots) == 0 {
		return nil, fmt.Errorf("raiz de dados vazia para %s", part)
	}
	return ResolveUnitRoots(env, roots, parts.Get(part), id)
}

// ReadUnitPrimaryContent é o ReadUnitContent sem as REFERÊNCIAS: o import só
// precisa do pristine e do texto atual do slot default. Evita decodificar
// todos os idiomas (e não usa o cache da coleção de data/, que é de outra
// fonte). O overlay de mods/ acompanha o editor.
func ReadUnitPrimaryContent(env *common.Env, part string, unit *core.TextUnit) (*core.UnitContent, error) {
	return loadTextContent(env, part, unit, true)
}

// buildTextImportPlan monta o plano sem aplicar. single=true é o fluxo de UM
// arquivo ("Importar de…"): erro de parse volta como error; wants vazio = sem
// filtro de kind. single=false é o lote de mods/translated/text/<part>.
// skip contém caminhos (relativos, minúsculos) de unidades que o bulk deixou
// de fora pela precedência binário > texto. nil = importa todas.
// source decide o baseline: data/partN (bulk) ou o filelist (nó do editor).
type textArtifactParser func(path string) (dto.Collection, string, formatters.DocumentInfo, error)

func buildTextImportPlan(env *common.Env, part, root string, files []string, wants map[string]bool, single bool, skip map[string]bool, source string, opts common.TextImportOptions) (*textImportPlan, error) {
	return buildTextImportPlanWithParser(env, part, root, files, wants, single, skip, source, opts,
		func(path string) (dto.Collection, string, formatters.DocumentInfo, error) {
			return parseTextArtifact(env, path)
		})
}

func buildTextImportPlanWithParser(env *common.Env, part, root string, files []string, wants map[string]bool, single bool, skip map[string]bool, source string, opts common.TextImportOptions, parse textArtifactParser) (*textImportPlan, error) {
	p := parts.Get(part)
	variant := strings.ToLower(strings.TrimSpace(opts.Variant))
	if variant != "" && p.SiglaLanguage(variant) == "" {
		return nil, fmt.Errorf("variante de áudio inválida para %s: %q", part, opts.Variant)
	}
	acc := &textImportAccumulator{
		env:          env,
		units:        map[string]*textImportUnit{},
		files:        map[string]bool{},
		platform:     ActiveImportPlatform(env),
		platformRows: map[string]*platformCoverage{},
		multiScope:   opts.MultiScope,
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
		SourceLang: env.DefaultLanguage(),
		TargetLang: env.TargetLanguage(),
		Errors:     []string{},
		Warnings:   []string{},
	}
	summary := dto.ImportSummary{
		Path:        "",
		Version:     part,
		SourceLang:  env.DefaultLanguage(),
		TargetLang:  env.TargetLanguage(),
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
	// Maior versão de FORMATO entre os artefatos do resumo. Um lote pode
	// misturar v3 e v4; mostrar a maior garante que um v4 nunca apareça como
	// legado na UI (o aviso legado é por identidade do arquivo, e os erros de
	// cada arquivo legado continuam listados). 0 = nenhum artefato declarou.
	maxFormatVersion := 0

	for _, file := range files {
		path := file
		if !filepath.IsAbs(file) {
			path = filepath.Join(root, file)
		}
		c, ext, info, err := parse(path)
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
		if info.FormatVersion > maxFormatVersion {
			maxFormatVersion = info.FormatVersion
		}
		if !textArtifactMatchesConfig(env, info) {
			pair := textArtifactPair(info)
			if single {
				acc.warnings = append(acc.warnings, fmt.Sprintf(
					"artefato declara %s, configuração %s→%s; confirme antes de aplicar",
					pair, strings.ToUpper(env.DefaultLanguage()), strings.ToUpper(env.TargetLanguage())))
			} else {
				ignoredPairs[pair]++
			}
		}
		// Variante de áudio declarada (prefixo da chave) divergente do
		// alvo desta execução: no avulso só avisa (o arquivo foi escolhido
		// explicitamente); no lote, addCollection ignora as entradas.
		if single && variant != "" {
			for _, entry := range c {
				if ev := textEntryVariant(entry); ev != "" && !strings.EqualFold(ev, variant) {
					acc.warnings = append(acc.warnings, fmt.Sprintf(
						"artefato da variante %s, esta importação tem como alvo a variante %s; confirme antes de aplicar",
						strings.ToUpper(ev), strings.ToUpper(variant)))
					break
				}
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
		if !single && !textArtifactMatchesConfig(env, info) {
			continue
		}
		for _, entry := range c {
			for _, row := range entry.Rows {
				for lang := range row.Text {
					langs[lang] = true
				}
			}
		}
		targetVar := variant
		if single {
			targetVar = ""
		}
		acc.addCollection(part, p, c, file, path, st.ModTime(), wants, targetVar)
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
	// 0/ausente = v1 legado (o frontend trata igual, mas o número explícito
	// deixa o resumo autoexplicativo).
	if maxFormatVersion <= 0 {
		maxFormatVersion = 1
	}
	summary.FormatVersion = maxFormatVersion
	if single && len(acc.units) == 0 && len(acc.platformRows) == 0 {
		// Erro já classificado (escopo misturado, etc.) vence o genérico.
		if len(acc.errors) > 0 {
			return nil, fmt.Errorf("%s", strings.Join(acc.errors, "; "))
		}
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
		unit, err := resolveTextUnitSource(env, part, unitID, source, variant)
		if err != nil {
			// IMPORT MULTI: uma unidade que no artefato só tem rows common pode
			// simplesmente não existir no pristine desta plataforma (ex.:
			// plataforma sem aquele part/kind). Não é "chave inexistente" para
			// esta plataforma: vira pulo common agregado, sem erro de escopo.
			// Unidade com row específica da ativa (ou legado) continua erro.
			if acc.multiScope && u.onlyCommonPlatformRows() {
				if _, _, idErr := core.UnitScope(unitID); idErr == nil && acc.hasUsablePristine(part, variant) {
					acc.commonMissingUnits++
					if len(acc.commonMissingIDs) < commonMissingIDLimit {
						acc.commonMissingIDs = append(acc.commonMissingIDs, unitID)
					}
					for _, r := range u.Rows {
						acc.commonMissingRows++
						acc.coverageFor(r.artifact).skipped[PlatformCommon]++
						plan.summary.Skipped = append(plan.summary.Skipped, dto.ImportRowIssue{
							ID:     unitID,
							Key:    r.key,
							Index:  r.index,
							File:   r.file,
							Reason: "common: unidade ausente no pristine da plataforma ativa",
						})
					}
					plan.summary.Entries = append(plan.summary.Entries, dto.ImportEntryInfo{
						ID:          unitID,
						Key:         part + "/" + unitID,
						IndexCount:  len(u.Rows),
						SkippedRows: len(u.Rows),
					})
					continue
				}
			}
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
		if c := filelist.ConflictForUnitVariant(env, part, unit, variant); c.Changed {
			if plan.summary.Conflict == nil {
				plan.summary.Conflict = &dto.FilelistConflict{}
			}
			if plan.batch.Conflict == nil {
				plan.batch.Conflict = &dto.FilelistConflict{}
			}
			filelist.MergeFilelistConflict(plan.summary.Conflict, c)
			filelist.MergeFilelistConflict(plan.batch.Conflict, c)
		}
		if skip != nil && skip[bulkKey(unit.Primary)] {
			continue
		}
		content, err := loadTextContentVariant(env, part, unit, textOverlayMods(source, unit), variant)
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
		maps.Copy(byKey, content.Cur)
		names := make([]string, 0, len(u.Rows))
		for name := range u.Rows {
			names = append(names, name)
		}
		sort.Strings(names)

		changed := 0
		warned := 0
		stale := 0
		applicable := 0
		identicalCur := 0
		identicalOrig := 0
		skipped := make([]dto.ImportRowIssue, 0)
		lintOpts := FF13LintOptions(env, part, u.Kind, unit)
		for _, name := range names {
			row := u.Rows[name]
			// common: a identidade (tudo menos platform) tem de existir no
			// pristine da plataforma ATIVA com o mesmo xxh64. Hash diferente
			// é conflito (não aplica); identidade ausente é pulo com aviso.
			if row.gtk != nil && row.platform == PlatformCommon {
				switch commonRowState(row, content, unit.PrimaryLang) {
				case "missing":
					acc.coverageFor(row.artifact).skipped[PlatformCommon]++
					skipped = append(skipped, dto.ImportRowIssue{
						ID:     unitID,
						Key:    name,
						Index:  row.index,
						File:   row.file,
						Reason: "common: identidade ausente no pristine da plataforma ativa",
					})
					continue
				case "conflict":
					acc.coverageFor(row.artifact).conflicts[PlatformCommon]++
					skipped = append(skipped, dto.ImportRowIssue{
						ID:     unitID,
						Key:    name,
						Index:  row.index,
						File:   row.file,
						Reason: "common: xxh64 diferente do pristine da plataforma ativa",
					})
					continue
				}
			}
			cur, ok := content.Cur[name]
			if !ok {
				if row.gtk != nil {
					acc.coverageFor(row.artifact).skipped[row.platform]++
				}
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
				Source: row.source,
				Target: row.target,
			}
			lintRow.SetArtifactLine(row.line)
			if issues := LintTextRowFF13(env, part, unit, unitID, row.file, lintRow, lintOpts); len(issues) > 0 {
				if rowLintBlocks(issues) {
					if row.gtk != nil {
						acc.coverageFor(row.artifact).skipped[row.platform]++
					}
					skipped = append(skipped, issues...)
					continue
				}
				// Aviso não bloqueante (long-tail, control-tag-extra…): o
				// diagnóstico de runtime já foi emitido; a row é aplicada.
				warned++
			}
			byKey[name] = row.target
			changed++
			if row.gtk != nil {
				acc.coverageFor(row.artifact).applied[row.platform]++
			}
		}
		if warned > 0 {
			msg := fmt.Sprintf("%s: %d aviso(s) de tag não bloqueantes (rows aplicadas)", unitID, warned)
			plan.batch.Warnings = append(plan.batch.Warnings, msg)
			plan.summary.Warnings = append(plan.summary.Warnings, msg)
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

	// Import multi: unidades common que não existem no pristine desta
	// plataforma viram UM aviso agregado (não N erros/avisos por unidade).
	if acc.multiScope && acc.commonMissingRows > 0 {
		sample := strings.Join(acc.commonMissingIDs, ", ")
		if extra := acc.commonMissingUnits - len(acc.commonMissingIDs); extra > 0 {
			sample += fmt.Sprintf(" (+%d)", extra)
		}
		msg := fmt.Sprintf(
			"%d linha(s) common de %d unidade(s) sem unidade no pristine de %s ignorada(s) no import multi: %s",
			acc.commonMissingRows, acc.commonMissingUnits, acc.platform, sample)
		plan.batch.Warnings = append(plan.batch.Warnings, msg)
		plan.summary.Warnings = append(plan.summary.Warnings, msg)
	}

	// Regra 3: sem linha da plataforma ativa nem common aplicável, o import
	// falha explicitamente listando o que o artefato tem.
	for file, cov := range acc.platformRows {
		if len(cov.present) == 0 || !cov.unreachable() {
			continue
		}
		msg := fmt.Sprintf(
			"%s: nenhuma linha da plataforma ativa %s nem common aplicável; plataformas no artefato: %s",
			file, cov.active, cov.platformsIn())
		plan.batch.Errors = append(plan.batch.Errors, msg)
	}
	plan.batch.Errors = append(plan.batch.Errors, acc.errors...)
	if len(acc.platformRows) > 0 {
		plan.summary.Platform, plan.summary.Platforms = platformCoverageSummary(acc.platformRows)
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
		filelist.MergeFilelistConflict(dst.Conflict, *src.Conflict)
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
	if src.Platform != "" {
		dst.Platform = src.Platform
	}
	dst.Platforms = mergePlatformCoverage(dst.Platforms, src.Platforms)
	if src.Conflict != nil && src.Conflict.Changed {
		if dst.Conflict == nil {
			dst.Conflict = &dto.FilelistConflict{}
		}
		filelist.MergeFilelistConflict(dst.Conflict, *src.Conflict)
	}
}

// applyTextImportPlan reconstrói e entrega as unidades planejadas.
func (s *TextService) applyTextImportPlan(part string, plan *textImportPlan, opts common.TextImportOptions) error {
	env := s.env()
	if len(plan.units) == 0 {
		return nil
	}
	// Inserir sozinho não toca em mods/: a raiz só é criada quando há escrita.
	// A gravação usa o ALVO da execução (sigla real): o neutro é somente
	// leitura de legado e nunca vira destino.
	var modsDir string
	if opts.WriteMods {
		target, terr := core.RequireSourceVariant(env, part, opts.Variant)
		if terr != nil {
			return terr
		}
		dir, derr := core.PartRootVariant(env, "mods", part, target)
		if derr != nil {
			return derr
		}
		modsDir = dir
	}
	var err error

	// Em import multi-escopo o progresso é dirigido pelo batch externo
	// (janela filha "multi-import"); criar um batch próprio aqui abriria o
	// modal de conclusão na janela principal (modal web sobre a janela Wails).
	var batch *progress.Batch
	if !opts.MultiScope {
		batch = s.progress.NewBatch("Importando textos…")
	}
	step := (*progress.Step)(nil)
	if batch != nil {
		step = batch.Step("Textos")
	}
	if step == nil {
		step = &progress.Step{}
	}
	step.Begin("Textos", len(plan.units))

	var modsWritten, inserted int
	var modsWriteErrors []string
	var insertErr error

	var insertItems []filelist.InsertItem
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
		ks, kerr := core.TextCodecForLang(part, up.unit.PrimaryLang)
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
				plan.source == core.ValidationSourceInsertOnly ||
				(plan.source == core.ValidationSourceCompress && !textUnitFromFilelist(up.unit))
			if useBase {
				raw, rerr := core.ReadUnitFile(up.unit, up.unit.PrimaryLang)
				if rerr != nil {
					msg := up.unitID + ": " + rerr.Error()
					plan.batch.Warnings = append(plan.batch.Warnings, msg)
					plan.summary.Warnings = append(plan.summary.Warnings, msg)
					subtract(up)
					step.Issue(up.unitID, rerr.Error())
					continue
				}
				blob, err = core.PackWpdTextBase(raw, up.unit, ks, up.byKey)
			} else {
				blob, err = core.PackWpdText(modsDir, up.unit, ks, up.byKey)
			}
		} else {
			blob, err = core.WriteZtrText(up.unit, ks, up.byKey)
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
			if werr := images.WriteModsFileVariant(env, part, opts.Variant, up.unit.Primary, blob); werr != nil {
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
			insertItems = append(insertItems, filelist.InsertItem{RelPath: up.unit.Primary, Data: blob, Variant: opts.Variant})
			byRel[core.VariantRelKey(opts.Variant, up.unit.Primary)] = up
		}
		if !wroteMods && !opts.InsertFilelist {
			subtract(up)
			step.Issue(up.unitID, "falha ao gravar em mods/")
			continue
		}
		step.Step(up.unitID)
	}

	if opts.InsertFilelist && len(insertItems) > 0 {
		outcomes, ierr := (&filelist.FilelistService{}).InsertBlobs(part, insertItems, opts.FilelistConflictResolution)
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
			up := byRel[core.VariantRelKey(o.Variant, o.RelPath)]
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
		invalidateCollection(env, part)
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
