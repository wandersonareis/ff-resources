package export

// EXPORT MULTI: lê a mesma árvore de texto em VÁRIAS plataformas/parts/
// idiomas de áudio e grava UM artefato por KIND. Plataformas são fundidas
// sempre via PlatformDedupe (modo common: common para portável; específicas e
// divergências mantêm a plataforma real) e o conteúdo passa sempre pelo
// ContentPool v2. O nome do artefato segue o padrão do app e carrega as
// versões e plataformas selecionadas (nunca o token "multi").

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/text"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	logging "ffresources/internal/shared/logging"
	"ffresources/internal/shared/progress"
	"ffresources/internal/shared/textkey"
)

const (
	audioEnglish  = "en"
	audioJapanese = "ja"
)

// MultiExportRequest é a seleção do export multi. Campos vazios = todos os
// disponíveis/configurados.
//
// As plataformas selecionadas são SEMPRE fundidas no mesmo artefato com o
// dedupe de plataforma; o dedupe de conteúdo é controlado por DisableDedupe
// (default ligado); cada kind selecionado tem o seu próprio artefato com
// todas as versões/plataformas selecionadas. AudioLangs é semântico
// ("en"/"ja"), nunca a sigla da part. Languages filtra os idiomas de
// localização exportados (vazio = todos).
type MultiExportRequest struct {
	Parts         []string `json:"parts,omitempty"`
	Platforms     []string `json:"platforms,omitempty"`
	AudioLangs    []string `json:"audio_langs,omitempty"`
	Languages     []string `json:"languages,omitempty"`
	DisableDedupe bool     `json:"disable_dedupe,omitempty"`
	Format        string   `json:"format,omitempty"`
}

// MultiExportScope é o desfecho de UMA combinação part×plataforma×áudio.
type MultiExportScope struct {
	Part        string `json:"part"`
	Platform    string `json:"platform"`
	Variant     string `json:"variant,omitempty"`
	File        string `json:"file,omitempty"`
	Rows        int    `json:"rows,omitempty"`
	Common      int    `json:"common,omitempty"`
	Specific    int    `json:"specific,omitempty"`
	ContentOnly int    `json:"content_only,omitempty"`
	Divergences int    `json:"divergences,omitempty"`
	Skipped     int    `json:"skipped,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Error       string `json:"error,omitempty"`
}

// MultiExportResult é o resumo do export multi (por escopo + total).
type MultiExportResult struct {
	Files       []string           `json:"files"`
	Scopes      []MultiExportScope `json:"scopes"`
	Rows        int                `json:"rows"`
	Common      int                `json:"common"`
	Specific    int                `json:"specific"`
	ContentOnly int                `json:"content_only"`
	Divergences int                `json:"divergences"`
	Skipped     int                `json:"skipped"`
	Warnings    []string           `json:"warnings"`
}

// MultiExportPlatformStatus informa se a plataforma tem fonte de texto
// pronta para o export multi. Platform usa a identidade do artefato
// (steam/ps3/x360), a mesma dos chips e do request.
type MultiExportPlatformStatus struct {
	Platform  string `json:"platform"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

func normalizeMultiFormat(format string) (string, error) {
	switch f := strings.ToLower(strings.TrimSpace(format)); f {
	case "":
		return "json", nil
	case "json", "strings", "csv", "xlsx", "po":
		return f, nil
	default:
		return "", fmt.Errorf("formato de export desconhecido: %s", format)
	}
}

// uniqStrings mantém a primeira ocorrência de cada valor.
func uniqStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// normalizeExportLanguages limpa a seleção de idiomas de localização (vazio =
// todos). Códigos do backend são minúsculos; mantém a ordem e remove
// duplicatas.
func normalizeExportLanguages(sel []string) []string {
	if len(sel) == 0 {
		return nil
	}
	out := make([]string, 0, len(sel))
	seen := make(map[string]bool, len(sel))
	for _, raw := range sel {
		lang := strings.ToLower(strings.TrimSpace(raw))
		if lang == "" || seen[lang] {
			continue
		}
		seen[lang] = true
		out = append(out, lang)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func multiParts(sel []string) []string {
	if len(sel) > 0 {
		out := make([]string, 0, len(sel))
		for _, p := range sel {
			out = append(out, common.NormalizePartID(p))
		}
		return uniqStrings(out)
	}
	return []string{"part1", "part2", "part3"}
}

func multiPlatforms(sel []string) []string {
	if len(sel) > 0 {
		out := make([]string, 0, len(sel))
		for _, p := range sel {
			// Identidade do artefato: Steam é "steam" (win32 é interno).
			out = append(out, common.ArtifactPlatform(common.ParsePlatform(p)))
		}
		return uniqStrings(out)
	}
	ps := common.ConfigurablePlatforms()
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, common.ArtifactPlatform(p))
	}
	return out
}

// normalizeAudioLangs traduz a seleção semântica da UI (Inglês/Japonês) em
// tokens estáveis. Vazio = todas as variantes de áudio de cada part.
func normalizeAudioLangs(sel []string) ([]string, error) {
	if len(sel) == 0 {
		return nil, nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(lang string) {
		if !seen[lang] {
			seen[lang] = true
			out = append(out, lang)
		}
	}
	for _, raw := range sel {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "en", "english", "ingles", "inglês":
			add(audioEnglish)
		case "ja", "jp", "japanese", "japones", "japonês":
			add(audioJapanese)
		default:
			return nil, fmt.Errorf("idioma de áudio desconhecido: %q", raw)
		}
	}
	return out, nil
}

// audioSigla resolve a sigla REAL da part/plataforma para o idioma semântico:
// part1/2 u/c; part3 Steam a/v e part3 PS3/Xbox 360 u (índice único de áudio,
// o mesmo para inglês/japonês - derivado de parts.Part.Siglas).
func audioSigla(part, platform, lang string) string {
	part = common.NormalizePartID(part)
	plat := common.ParsePlatform(platform)
	siglas := parts.Get(part).Siglas(plat)
	if len(siglas) == 0 {
		return common.LangU
	}
	if len(siglas) == 1 {
		return siglas[0]
	}
	if lang == audioJapanese {
		return siglas[1]
	}
	return siglas[0]
}

// multiVariants resolve as siglas a ler para a part/plataforma/idiomas.
func multiVariants(part, platform string, langs []string) []string {
	if len(langs) == 0 {
		langs = []string{audioEnglish, audioJapanese}
	}
	out := make([]string, 0, len(langs))
	for _, lang := range langs {
		out = append(out, audioSigla(part, platform, lang))
	}
	return uniqStrings(out)
}

// multiLocalizationSet decide quais idiomas de localização ler da unidade:
// vazio = todos; senão só os selecionados + o primário (fonte/tamanho das
// rows). O filtro de saída do artefato continua sendo Options.Languages.
func multiLocalizationSet(unit *core.TextUnit, primary string, selected []string) map[string]bool {
	out := make(map[string]bool, len(unit.Files))
	if len(selected) == 0 {
		for lang := range unit.Files {
			out[lang] = true
		}
		return out
	}
	want := make(map[string]bool, len(selected)+1)
	for _, raw := range selected {
		if code := strings.ToLower(strings.TrimSpace(raw)); code != "" {
			want[code] = true
		}
	}
	if p := strings.ToLower(strings.TrimSpace(primary)); p != "" {
		want[p] = true
	}
	for lang := range unit.Files {
		if want[strings.ToLower(lang)] {
			out[lang] = true
		}
	}
	return out
}

// pristineEntryRows monta as rows da unidade SÓ do pristine (sem overlay de mods
// da plataforma ativa): o export multi nunca mistura a tradução de outra
// plataforma no conteúdo.
func pristineEntryRows(part string, unit *core.TextUnit, languages []string, cache *whitebin.ReaderCache) (dto.FileEntry, error) {
	primary := unit.PrimaryLang
	raw, err := core.ReadUnitFileWithCache(unit, primary, cache)
	if err != nil {
		return dto.FileEntry{}, err
	}
	zf, err := ztr.Read(raw)
	if err != nil {
		return dto.FileEntry{}, err
	}
	ks, err := core.TextCodecForLang(part, primary)
	if err != nil {
		return dto.FileEntry{}, err
	}
	primaryTexts, err := ks.DecodeLines(zf.Lines)
	if err != nil {
		return dto.FileEntry{}, err
	}
	readLangs := multiLocalizationSet(unit, primary, languages)
	refs := map[string]map[string]string{}
	for lang := range unit.Files {
		if lang == primary || !readLangs[lang] {
			continue
		}
		rawRef, rerr := core.ReadUnitFileWithCache(unit, lang, cache)
		if rerr != nil {
			continue
		}
		zfRef, rerr := ztr.Read(rawRef)
		if rerr != nil {
			continue
		}
		refKS, rerr := core.TextCodecForLang(part, lang)
		if rerr != nil {
			continue
		}
		refTexts, rerr := refKS.DecodeLines(zfRef.Lines)
		if rerr != nil {
			continue
		}
		m := make(map[string]string, len(zfRef.IDs))
		for i, id := range zfRef.IDs {
			if i < len(refTexts) {
				m[id] = refTexts[i]
			}
		}
		refs[lang] = m
	}
	rows := make([]dto.TextRow, 0, len(zf.IDs))
	for i, id := range zf.IDs {
		primaryText := ""
		if i < len(primaryTexts) {
			primaryText = primaryTexts[i]
		}
		// Sem o idioma-fonte a row não existe no artefato: referências de
		// outros idiomas não são promovidas nem populadas.
		if primaryText == "" {
			continue
		}
		texts := map[string]string{primary: primaryText}
		for lang, m := range refs {
			if tx, ok := m[id]; ok {
				texts[lang] = tx
			}
		}
		rows = append(rows, dto.TextRow{
			Index: i, Key: id, Name: id, Text: texts,
			Hash: hash.Texts(texts), Source: primaryText,
		})
	}
	return dto.FileEntry{
		Metadata: dto.Metadata{
			Key: part + "/" + unit.ID, ID: unit.ID,
			RowCount: len(rows), Files: unit.Files,
		},
		Rows: rows,
	}, nil
}

// readPlatformCollections lê (part, plataforma) uma vez e devolve, por
// variante de áudio e por kind, a Collection pronta (metadata.key com o
// prefixo de escopo). step (opcional) recebe um tick por unidade lida.
//
// A fonte é validada antes: pasta do jogo configurada inválida (filelist/white
// bin ausente, ilegível ou inconsistente) vira erro com as mensagens reais da
// validação; data/<plataforma> só conta quando tem unidade de texto legível.
// Erros de leitura das unidades (ZTR/WPD/white bin) são acumulados e
// reportados em vez de virar o genérico "unidades sem linhas de texto".
func readPlatformCollections(env *common.Env, part, platform string, variants []string, languages []string, cache *whitebin.ReaderCache, step *progress.Step) (map[string]map[string]dto.Collection, string, error) {
	p := parts.Get(part)
	plat := common.ParsePlatform(platform)
	status := text.SourceStatusForPart(env, part, plat)
	roots := env.DataReadRootsFor(plat, part) // + common opcional
	units, _, err := text.ScanDataRoots(env, roots, p)
	if err != nil {
		return nil, "", fmt.Errorf("erro lendo data de %s (%s): %w",
			versionLabel(part), multiPlatformLabel(platform), err)
	}
	baseByID := make(map[string]*core.TextUnit, len(units))
	for _, u := range units {
		baseByID[u.ID] = u
	}
	// Filelist da plataforma completa as unidades que não estão em data/.
	var filelistByID map[string]map[string]*core.TextUnit
	gameRoot := strings.TrimSpace(env.GameRootFor(part, platform))
	filelistHadUnit := false
	if gameRoot != "" && !status.GameRootInvalid {
		d := filelist.DiscoverPartForPlatform(env, p, plat)
		src := filelist.BuildSourceIndexFromIndexes(env, p, d.Indexes)
		sourceLang := env.DefaultLanguage()
		filelistByID = make(map[string]map[string]*core.TextUnit, len(variants))
		for _, variant := range variants {
			byID := make(map[string]*core.TextUnit, len(baseByID))
			for id, u := range baseByID {
				byID[id] = u
			}
			for id := range src.Units {
				if _, ok := byID[id]; ok {
					continue
				}
				if u, uerr := filelist.ResolveFilelistTextUnitFromSource(part, id, src, variant, sourceLang); uerr == nil {
					byID[id] = u
					filelistHadUnit = true
				}
			}
			filelistByID[variant] = byID
		}
	}
	total := 0
	for _, variant := range variants {
		if m := filelistByID[variant]; m != nil {
			total += len(m)
		} else {
			total += len(baseByID)
		}
	}
	if step != nil {
		step.SetTotal(total)
	}
	out := map[string]map[string]dto.Collection{}
	var readErrors []string
	const maxReadErrors = 3
	readFailures := 0
	for _, variant := range variants {
		byID := filelistByID[variant]
		if byID == nil {
			byID = baseByID
		}
		if len(byID) == 0 {
			continue
		}
		ids := make([]string, 0, len(byID))
		for id := range byID {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			entry, eerr := pristineEntryRows(part, byID[id], languages, cache)
			if step != nil {
				step.Step(id)
			}
			if eerr != nil {
				readFailures++
				if len(readErrors) < maxReadErrors {
					readErrors = append(readErrors, fmt.Sprintf("%s: %v", id, eerr))
				}
				continue
			}
			if len(entry.Rows) == 0 {
				continue
			}
			kind := strings.ToLower(strings.TrimSpace(byID[id].Kind))
			if kind == "" {
				kind = parts.KindText
			}
			entry.Metadata.Key = dto.WithVariantPrefix(part+"/"+entry.Metadata.ID, variant)
			byKind := out[variant]
			if byKind == nil {
				byKind = map[string]dto.Collection{}
				out[variant] = byKind
			}
			coll := byKind[kind]
			if coll == nil {
				coll = dto.Collection{}
				byKind[kind] = coll
			}
			coll[id] = entry
		}
	}
	any := false
	for _, byKind := range out {
		for _, coll := range byKind {
			if len(coll) > 0 {
				any = true
			}
		}
	}
	if any {
		return out, "", nil
	}
	if readFailures > 0 {
		sample := strings.Join(readErrors, "; ")
		if readFailures > len(readErrors) {
			sample += fmt.Sprintf(" (+%d)", readFailures-len(readErrors))
		}
		return nil, "", fmt.Errorf("erro lendo unidades de texto de %s (%s): %s",
			versionLabel(part), multiPlatformLabel(platform), sample)
	}
	if status.GameRootInvalid && !status.DataAvailable {
		return nil, "", fmt.Errorf("%s", status.GameRootReason)
	}
	if len(units) > 0 || filelistHadUnit {
		return nil, fmt.Sprintf(
			"unidades de texto de %s (%s) encontradas, mas sem linhas no idioma %s (variantes %s)",
			versionLabel(part), multiPlatformLabel(platform), env.DefaultLanguage(),
			strings.Join(variants, ", ")), nil
	}
	if gameRoot != "" && !status.GameRootInvalid {
		return nil, fmt.Sprintf(
			"instalação de %s (%s) validada em %s, mas nenhuma unidade de texto foi lida do filelist (variantes %s)",
			multiPlatformLabel(platform), versionLabel(part), gameRoot,
			strings.Join(variants, ", ")), nil
	}
	if status.Reason != "" {
		return nil, status.Reason, nil
	}
	return nil, "sem unidades de texto na fonte", nil
}

// writeMultiArtifact grava UMA Collection no formato pedido e devolve o
// caminho. platform é a plataforma real do escopo (ou "multi" no metadata/
// hook); namePlatform é o token do NOME (versões/plataformas selecionadas, ex.
// "steam-ps3") — nunca o literal "multi".
func writeMultiArtifact(env *common.Env, format, kind, platform, namePlatform string, qualifiers []string, coll dto.Collection, opts formatters.Options) (string, error) {
	if len(coll) == 0 {
		return "", fmt.Errorf("coleção vazia")
	}
	root, err := env.ExportsRoot()
	if err != nil {
		return "", err
	}
	langSuffix, lerr := formatters.LanguagePairSuffix(env.DefaultLanguage(), env.TargetLanguage())
	if lerr != nil {
		return "", lerr
	}
	opts.Platform = platform
	opts.RowKey = text.FF13RowKeyHookFor(env, platform)
	return formatters.ExportText(formatters.ExportTextRequest{
		Root: root,
		Name: formatters.ArtifactNameSpec{
			Base:       sanitizeExportKind(kind),
			LangSuffix: langSuffix,
			Qualifiers: qualifiers,
			Platform:   namePlatform,
		},
		Format:     format,
		Collection: coll,
		Options:    opts,
	})
}

func versionLabel(part string) string {
	switch common.NormalizePartID(part) {
	case "part2":
		return "FFXIII-2"
	case "part3":
		return "LRFFXIII"
	default:
		return "FFXIII"
	}
}

func multiPlatformLabel(platform string) string {
	switch common.ArtifactPlatform(common.ParsePlatform(platform)) {
	case "ps3":
		return "PS3"
	case "x360":
		return "Xbox 360"
	default:
		return "Steam"
	}
}

// MultiExportPlatformAvailability informa, por plataforma configurável, se
// existe fonte de texto para o export multi. A checagem usa a mesma régua do
// runtime: instalação configurada precisa passar na validação real (par
// filelist/white bin legível e consistente) e data/<plataforma>/partN só
// conta quando tem unidade de texto legível. Sem fonte, a UI desativa o chip
// com o motivo específico da validação.
func (s *ExportService) MultiExportPlatformAvailability() []MultiExportPlatformStatus {
	env := s.env()
	platforms := common.ConfigurablePlatforms()
	out := make([]MultiExportPlatformStatus, 0, len(platforms))
	for _, platform := range platforms {
		status := MultiExportPlatformStatus{Platform: common.ArtifactPlatform(platform)}
		available, reason := text.SourceStatusForPlatform(env, platform)
		status.Available = available
		if !available {
			status.Reason = reason
		}
		out = append(out, status)
	}
	return out
}

// MultiScopeAvailability diz se a plataforma ATIVA tem fonte de texto válida
// (pasta do jogo validada ou data/ utilizável). É o estado dos itens de menu
// Exportar/Importar multi-escopo: app limpo com Steam detectada mantém os
// itens ativos, mas trocar para um console sem pasta/data válida os desativa.
func (s *ExportService) MultiScopeAvailability() MultiExportPlatformStatus {
	env := s.env()
	if env == nil {
		return MultiExportPlatformStatus{Reason: "ambiente sem configuração"}
	}
	status := MultiExportPlatformStatus{Platform: common.ArtifactPlatform(env.Platform())}
	available, reason := text.SourceStatusForPlatform(env, env.Platform())
	status.Available = available
	if !available {
		status.Reason = reason
	}
	return status
}

// ExportMultiText exporta a seleção multi. Gera UM artefato por kind; cada
// artefato reúne todas as versões × plataformas × áudios selecionados, com
// dedupe de plataforma e dedupe de conteúdo sempre ativos.
func (s *ExportService) ExportMultiText(req MultiExportRequest) (res MultiExportResult, retErr error) {
	env := s.env()
	res = MultiExportResult{Files: []string{}, Scopes: []MultiExportScope{}, Warnings: []string{}}
	format, err := normalizeMultiFormat(req.Format)
	if err != nil {
		return res, err
	}
	partsSel := multiParts(req.Parts)
	platformsSel := multiPlatforms(req.Platforms)
	if len(partsSel) == 0 || len(platformsSel) == 0 {
		return res, fmt.Errorf("nenhuma seleção válida de part/plataforma")
	}
	audioLangs, err := normalizeAudioLangs(req.AudioLangs)
	if err != nil {
		return res, err
	}
	languages := normalizeExportLanguages(req.Languages)

	// Steps declarados antes de começar: leitura por plataforma×versão
	// (plataforma-major), dedupe de plataforma, dedupe de conteúdo e gravação
	// por kind.
	var kindList []string
	seenKind := map[string]bool{}
	for _, part := range partsSel {
		for _, kind := range parts.Kinds(part) {
			if !seenKind[kind] {
				seenKind[kind] = true
				kindList = append(kindList, kind)
			}
		}
	}
	type readSpec struct {
		part, platform string
		variants       []string
		label          string
	}
	var reads []readSpec
	for _, platform := range platformsSel {
		for _, part := range partsSel {
			reads = append(reads, readSpec{
				part: part, platform: platform,
				variants: multiVariants(part, platform, audioLangs),
				label:    fmt.Sprintf("Lendo %s · %s", versionLabel(part), multiPlatformLabel(platform)),
			})
		}
	}
	labels := make([]string, 0, len(reads)+2+len(kindList))
	for _, rd := range reads {
		labels = append(labels, rd.label)
	}
	labels = append(labels, "Dedupe de plataforma (gtk1)", "Dedupe de conteúdo (v2)")
	kindStepAt := map[string]int{}
	for _, kind := range kindList {
		kindStepAt[kind] = len(labels)
		labels = append(labels, "Gravando "+exportKindLabelOf(kind))
	}
	batch := s.progress.WithWindow("multi-export").NewBatch(fmt.Sprintf("Exportando multi-escopo (%s)…", exportFormatLabel(format)))
	defer func() {
		if retErr != nil {
			batch.Fail()
		}
		batch.End()
	}()
	steps := batch.Steps(labels...)
	if steps == nil {
		steps = make([]*progress.Step, len(labels))
	}

	type scopeKey struct{ part, platform, variant string }
	collections := map[scopeKey]map[string]dto.Collection{}
	var skipReasons []string
	var rawRows int
	// Um cache de white bins por export: os containers ficam abertos e são
	// lidos por ReadAt durante todas as parts/plataformas, sem open/close por
	// arquivo de texto.
	cache := whitebin.NewReaderCache()
	defer func() { _ = cache.Close() }()
	readStart := time.Now()
	for i, rd := range reads {
		st := steps[i]
		st.Begin(rd.label, 0)
		byVariant, reason, rerr := readPlatformCollections(env, rd.part, rd.platform, rd.variants, languages, cache, st)
		st.End()
		for _, variant := range rd.variants {
			out := MultiExportScope{Part: rd.part, Platform: rd.platform, Variant: variant}
			switch {
			case rerr != nil:
				out.Error = rerr.Error()
				res.Scopes = append(res.Scopes, out)
				skipReasons = append(skipReasons, fmt.Sprintf("%s/%s/%s: %v", rd.part, rd.platform, variant, rerr))
			case len(byVariant[variant]) == 0:
				out.Skipped = 1
				out.Reason = reason
				if out.Reason == "" {
					out.Reason = "sem texto"
				}
				res.Skipped++
				skipReasons = append(skipReasons, fmt.Sprintf("%s/%s/%s: %s", rd.part, rd.platform, variant, out.Reason))
				res.Scopes = append(res.Scopes, out)
			default:
				colls := byVariant[variant]
				collections[scopeKey{part: rd.part, platform: rd.platform, variant: variant}] = colls
				rows := 0
				for _, c := range colls {
					rows += collectionRows(c)
				}
				out.Rows = rows
				rawRows += rows
				res.Scopes = append(res.Scopes, out)
			}
		}
		if rerr != nil {
			st.Fail(rerr.Error())
		}
	}
	logging.Verbose("export multi: leitura %s (%d escopo(s) com dados)", time.Since(readStart), len(collections))
	if len(collections) == 0 {
		retErr = fmt.Errorf("nenhuma combinação válida na seleção: %s", strings.Join(skipReasons, "; "))
		return res, retErr
	}

	type kindSource struct {
		part, platform, variant string
		coll                    dto.Collection
	}
	kindSources := map[string][]kindSource{}
	for key, byKind := range collections {
		for kind, coll := range byKind {
			kindSources[kind] = append(kindSources[kind], kindSource{
				part: key.part, platform: key.platform, variant: key.variant, coll: coll,
			})
		}
	}
	// Garante um step de gravação para kinds descobertos fora da união prevista.
	for kind := range kindSources {
		if _, ok := kindStepAt[kind]; ok {
			continue
		}
		kindList = append(kindList, kind)
		kindStepAt[kind] = len(labels)
		labels = append(labels, "Gravando "+exportKindLabelOf(kind))
		extra := batch.Step(labels[len(labels)-1])
		steps = append(steps, extra)
	}

	// 1) Dedupe de plataforma por kind.
	dedupeStart := time.Now()
	pStep := steps[len(reads)]
	pStep.Begin("Dedupe de plataforma (gtk1)", rawRows)
	tickPlatform := func() { pStep.Step("") }
	kindMerged := map[string]dto.Collection{}
	for _, kind := range kindList {
		sources := kindSources[kind]
		if len(sources) == 0 {
			continue
		}
		merged := dto.Collection{}
		nameOpts := ArtifactOptions(env, nil)
		for _, src := range sources {
			hook := text.FF13RowKeyHookFor(env, src.platform)
			for _, key := range src.coll.SortedKeys() {
				entry := src.coll[key]
				for i := range entry.Rows {
					locale := formatters.RowAnchorLocale(entry.Rows[i], nameOpts)
					gtk, kerr := hook(entry, entry.Rows[i], locale)
					if kerr != nil {
						pStep.Fail(kerr.Error())
						retErr = kerr
						return res, retErr
					}
					entry.Rows[i].Key = gtk
				}
				merged[src.part+"|"+src.platform+"|"+src.variant+"|"+key] = entry
			}
		}
		deduped, stats, warnings, derr := dedupeMergedCollection(merged, platformsSel, true, tickPlatform)
		if derr != nil {
			pStep.Fail(derr.Error())
			retErr = derr
			return res, retErr
		}
		res.Common += stats.Common
		res.Specific += stats.Specific
		res.ContentOnly += stats.ContentOnly
		res.Divergences += stats.Divergences
		res.Warnings = append(res.Warnings, warnings...)
		kindMerged[kind] = deduped
	}
	pStep.End()

	// 2) Dedupe de conteúdo v2 (opcional; default ligado). O step continua
	// declarado mesmo quando desligado para o roteiro de progresso ser estável.
	contentRows := 0
	if !req.DisableDedupe {
		for _, kind := range kindList {
			contentRows += collectionRows(kindMerged[kind])
		}
	}
	cStep := steps[len(reads)+1]
	cStep.Begin("Dedupe de conteúdo (v2)", contentRows)
	tickContent := func() { cStep.Step("") }
	if !req.DisableDedupe {
		for _, kind := range kindList {
			coll := kindMerged[kind]
			if len(coll) == 0 {
				continue
			}
			_, warnings := formatters.DedupeContentCollection(coll, env.DefaultLanguage(), env.TargetLanguage(), tickContent)
			res.Warnings = append(res.Warnings, warnings...)
		}
	}
	cStep.End()
	logging.Verbose("export multi: dedupe %s", time.Since(dedupeStart))

	// 3) Grava um artefato por kind.
	writeStart := time.Now()
	qualifier := strings.Join(partsSel, "-")
	if len(audioLangs) > 0 {
		qualifier += "_" + strings.Join(audioLangs, "-")
	}
	namePlatform := strings.Join(platformsSel, "-")
	metaPlatform := "multi"
	if len(platformsSel) == 1 {
		metaPlatform = platformsSel[0]
	}
	res.Rows = 0
	for _, kind := range kindList {
		coll := kindMerged[kind]
		wStep := steps[kindStepAt[kind]]
		if len(coll) == 0 {
			wStep.Begin("Gravando "+exportKindLabelOf(kind), 0)
			wStep.End()
			continue
		}
		wStep.Begin("Gravando "+exportKindLabelOf(kind), len(coll))
		for _, key := range coll.SortedKeys() {
			wStep.Step(key)
		}
		opts := ArtifactOptions(env, languages)
		opts.DisableDedup = req.DisableDedupe
		file, werr := writeMultiArtifact(env, format, kind, metaPlatform, namePlatform, []string{qualifier}, coll, opts)
		if werr != nil {
			wStep.Fail(werr.Error())
			retErr = werr
			return res, retErr
		}
		wStep.End()
		res.Files = append(res.Files, file)
		res.Rows += collectionRows(coll)
	}
	logging.Verbose("export multi: gravação %s (%d arquivo(s))", time.Since(writeStart), len(res.Files))

	// Log por ação: arquivo .log próprio (separado do log de sessão do app),
	// no formato JSON Lines do app. O resumo vai sempre; em VERBOSE_MODE=1 o
	// arquivo recebe também os detalhes completos (arquivos e warnings).
	actionLog, logSetupErr := logging.NewActionLogService("export-multi")
	if logSetupErr != nil {
		logging.Warn("export multi: falha ao abrir log de ação: %v", logSetupErr)
	} else {
		defer func() { _ = actionLog.Close() }()
		scopes := make([]map[string]any, 0, len(res.Scopes))
		for _, sc := range res.Scopes {
			scopes = append(scopes, map[string]any{
				"part":         sc.Part,
				"platform":     sc.Platform,
				"variant":      sc.Variant,
				"rows":         sc.Rows,
				"common":       sc.Common,
				"specific":     sc.Specific,
				"content_only": sc.ContentOnly,
				"divergences":  sc.Divergences,
				"skipped":      sc.Skipped,
				"reason":       sc.Reason,
				"error":        sc.Error,
			})
		}
		summary := map[string]any{
			"files":        len(res.Files),
			"rows":         res.Rows,
			"common":       res.Common,
			"specific":     res.Specific,
			"content_only": res.ContentOnly,
			"divergences":  res.Divergences,
			"skipped":      res.Skipped,
			"scopes":       scopes,
			"warnings":     len(res.Warnings),
		}
		var details map[string]any
		if actionLog.Verbose() {
			details = map[string]any{
				"files":    res.Files,
				"warnings": res.Warnings,
			}
		}
		if err := actionLog.Record(summary, details); err != nil {
			logging.Warn("export multi: falha ao gravar log de ação: %v", err)
		} else {
			logging.Verbose("export multi: log de ação gravado em %s", actionLog.Path())
		}
	}
	return res, nil
}

// multiDedupeStats são as contagens do merge com common.
type multiDedupeStats struct {
	Common      int
	Specific    int
	ContentOnly int
	Divergences int
}

// dedupeMergedCollection aplica o PlatformDedupe (modo common quando common é
// true) por (part, variant, locale) e remonta a Collection: linhas portáveis
// viram UMA row com platform common; específicas, ContentOnly e divergências
// mantêm a plataforma real. tick (opcional) é chamado por row processada.
func dedupeMergedCollection(c dto.Collection, platforms []string, commonMode bool, tick func()) (dto.Collection, multiDedupeStats, []string, error) {
	var st multiDedupeStats
	var warnings []string
	if len(platforms) == 0 {
		return c, st, warnings, nil
	}
	type scope struct{ part, variant, locale string }
	groups := map[scope]*textkey.PlatformDedupe{}
	byIdentity := map[string]dto.TextRow{}
	rowsByKey := map[string]dto.TextRow{}
	alwaysKeep := map[string]bool{}
	for _, ek := range c.SortedKeys() {
		for _, row := range c[ek].Rows {
			if tick != nil {
				tick()
			}
			k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
			if kerr != nil {
				continue
			}
			rowsByKey[k.String()] = row
			id := k
			id.Platform = ""
			id.XXH64 = ""
			if _, ok := byIdentity[id.String()]; !ok {
				byIdentity[id.String()] = row
			}
			sc := scope{part: k.Part, variant: k.Variant, locale: k.Locale}
			d := groups[sc]
			if d == nil {
				d = textkey.NewPlatformDedupe(platforms[0], platforms[1:]...)
				if commonMode {
					d.WithCommonPlatform()
				}
				groups[sc] = d
			}
			txt := row.Source
			if txt == "" {
				txt = row.Text[k.Locale]
			}
			if aerr := d.Add(k, txt); aerr != nil {
				warnings = append(warnings, fmt.Sprintf("%s: %v", k.String(), aerr))
				alwaysKeep[k.String()] = true
			}
		}
	}

	commonRows := map[string]dto.TextRow{}
	specificKeys := map[string]bool{}
	for _, d := range groups {
		result := d.Result()
		st.Common += len(result.Common)
		st.ContentOnly += len(result.ContentOnly)
		st.Divergences += len(result.Divergences)
		for _, cm := range result.Common {
			id := cm.Key
			id.Platform = ""
			id.XXH64 = ""
			orig, ok := byIdentity[id.String()]
			if !ok {
				continue
			}
			orig.Key = cm.Key.String()
			commonRows[cm.Key.String()] = orig
		}
		for _, sp := range result.Specifics {
			for _, entry := range sp.Entries {
				specificKeys[entry.Key.String()] = true
			}
		}
	}
	for key := range alwaysKeep {
		specificKeys[key] = true
	}
	st.Specific = len(specificKeys)

	out := dto.Collection{}
	add := func(kind string, row dto.TextRow) {
		k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
		if kerr != nil {
			return
		}
		ek := kind + "|" + k.Part + "|" + k.Variant + "|" + k.Path
		entry := out[ek]
		if entry.Metadata.ID == "" {
			entry.Metadata = dto.Metadata{
				Key: dto.WithVariantPrefix(k.Part+"/"+k.Path, k.Variant),
				ID:  k.Path,
			}
		}
		entry.Metadata.RowCount = len(entry.Rows) + 1
		entry.Rows = append(entry.Rows, row)
		out[ek] = entry
	}
	for _, row := range commonRows {
		add(textkey.CommonPlatform, row)
	}
	for key := range specificKeys {
		row, ok := rowsByKey[key]
		if !ok {
			continue
		}
		add(strings.ToLower(strings.TrimSpace(rowPlatform(row))), row)
	}
	return out, st, warnings, nil
}

// rowPlatform devolve a plataforma da chave gtk1 da row ("" se ilegível).
func rowPlatform(row dto.TextRow) string {
	k, err := textkey.Parse(strings.TrimSpace(row.Key))
	if err != nil {
		return ""
	}
	return k.Platform
}

// collectionRows conta as rows de uma Collection.
func collectionRows(c dto.Collection) int {
	n := 0
	for _, entry := range c {
		n += len(entry.Rows)
	}
	return n
}
