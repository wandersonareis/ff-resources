package services

// EXPORT MULTI do FFX: lê a mesma árvore de texto em VÁRIAS versões×
// plataformas e grava UM artefato por KIND. Plataformas são fundidas sempre
// via PlatformDedupe (modo common); o dedupe de conteúdo é controlado por
// DisableDedupe (default ligado). O nome do artefato segue o padrão do app e
// carrega as versões e plataformas selecionadas (nunca o token "multi").
//
// O FFX não tem parts nem variantes de áudio: Part e Variant ficam vazios (o
// variant só aparece se a Metadata.Key o trouxer). As versões ffx/eternalcalm
// dividem a árvore ffx e ffx2/lastmiss a ffx2, mas cada uma é um escopo gtk1
// próprio (version).

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/reader"
	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/logging"
	"ffresources/internal/shared/progress"
	"ffresources/internal/shared/textkey"
)

// MultiExportRequest é a seleção do export multi. Campos vazios = todos os
// disponíveis/configurados; Languages filtra os idiomas de localização
// exportados (vazio = todos) e DisableDedupe desliga o dedupe de conteúdo
// (default ligado).
type MultiExportRequest struct {
	Versions      []string `json:"versions,omitempty"`
	Platforms     []string `json:"platforms,omitempty"`
	Languages     []string `json:"languages,omitempty"`
	DisableDedupe bool     `json:"disable_dedupe,omitempty"`
	Format        string   `json:"format,omitempty"`
}

// MultiExportScope é o desfecho de UMA combinação versão×plataforma.
type MultiExportScope struct {
	Version     string `json:"version"`
	Platform    string `json:"platform"`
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

// MultiExportPlatformStatus diz se a plataforma tem fonte de texto pronta
// para o export multi (árvore extraída ou container/dump apontado). A UI usa
// isto para desativar os chips sem fonte em vez de deixar escolher um escopo
// que o backend pularia.
type MultiExportPlatformStatus struct {
	Platform  string `json:"platform"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// multiExportTimings é o bloco de benchmark gravado no log de ação do export
// multi (sempre no resumo; não depende de VERBOSE_MODE). Tempos em ms.
type multiExportTimings struct {
	TotalMS        int64                 `json:"total_ms"`
	PrepareTotalMS int64                 `json:"prepare_total_ms"`
	PrepareWallMS  int64                 `json:"prepare_wall_ms"`
	ReadMS         int64                 `json:"read_ms"`
	ReadWaitMS     int64                 `json:"read_wait_ms"`
	DedupeMS       int64                 `json:"dedupe_ms"`
	WriteMS        int64                 `json:"write_ms"`
	Platforms      []multiPlatformTiming `json:"platforms"`
}

// multiPlatformTiming detalha o custo de UMA plataforma no pipeline:
// preparação do container (carga), espera do export pela carga, leitura das
// versões, troca de contexto/restauração e remoção da árvore temporária.
type multiPlatformTiming struct {
	Platform  string               `json:"platform"`
	PrepareMS int64                `json:"prepare_ms"`
	WaitMS    int64                `json:"wait_ms"`
	EnterMS   int64                `json:"enter_ms"`
	ReadMS    int64                `json:"read_ms"`
	RestoreMS int64                `json:"restore_ms"`
	CleanupMS int64                `json:"cleanup_ms"`
	ConsumeMS int64                `json:"consume_ms"`
	Files     int                  `json:"files,omitempty"`
	Bytes     int64                `json:"bytes,omitempty"`
	Versions  []multiVersionTiming `json:"versions,omitempty"`
}

// multiVersionTiming é o tempo de leitura/export de UMA versão na plataforma.
type multiVersionTiming struct {
	Version string `json:"version"`
	ReadMS  int64  `json:"read_ms"`
}

// multiPrepareStats conta o que a preparação da plataforma materializou.
type multiPrepareStats struct {
	Files int
	Bytes int64
}

// multiReadSpec é a leitura/export de UMA versão dentro de uma plataforma.
type multiReadSpec struct {
	version common.GameVersion
	label   string
	step    int
}

// multiPlatformRead é o job de UMA plataforma no pipeline: a preparação do
// container (produtor sequencial) e a leitura das versões (consumidor
// sequencial). configuredRoot/configuredReason são resolvidos antes de
// disparar o produtor (snapshot leve do config; o produtor não lê o config
// nem toca globals do export).
type multiPlatformRead struct {
	platform         common.Platform
	prepLabel        string
	prepStep         int
	configuredRoot   string
	configuredReason string
	reads            []multiReadSpec
}

// multiPreparedPlatform é o resultado da carga de UMA plataforma, entregue ao
// consumidor export pelo canal do pipeline.
type multiPreparedPlatform struct {
	root    string
	cleanup func()
	reason  string
	stats   multiPrepareStats
	prepare time.Duration
	// wait é preenchido pelo coordenador (tempo que o consumidor esperou a
	// carga desta plataforma ficar pronta).
	wait time.Duration
}

// runMultiPlatformPipeline é o núcleo do pipeline de preparação × export:
//
//   - UMA goroutine produtora prepara os containers em ORDEM e um por vez
//     (carga sequencial; nunca duas cargas concorrentes), sem esperar o
//     consumidor — o canal com buffer len(platforms) deixa ela enfileirar
//     todas as plataformas.
//   - O consumidor (esta goroutine) exporta UMA plataforma por vez, em ORDEM,
//     esperando o resultado da carga daquela plataforma (se já estiver pronto
//     no buffer, começa na hora).
//
// Devolve o tempo de parede do produtor (do início da primeira carga ao fim da
// última) para o log de benchmark.
func runMultiPlatformPipeline(
	platforms []multiPlatformRead,
	prepare func(multiPlatformRead) multiPreparedPlatform,
	consume func(multiPlatformRead, multiPreparedPlatform),
) time.Duration {
	results := make(chan multiPreparedPlatform, len(platforms))
	producerWall := make(chan time.Duration, 1)
	go func() {
		defer close(results)
		start := time.Now()
		for _, pr := range platforms {
			results <- prepare(pr)
		}
		producerWall <- time.Since(start)
	}()
	for _, pr := range platforms {
		waitStart := time.Now()
		prep := <-results
		prep.wait = time.Since(waitStart)
		consume(pr, prep)
	}
	return <-producerWall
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

// normalizeMultiFormat normaliza o formato pedido ("" = json).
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

// multiVersions resolve a seleção de versões (vazio = todas as quatro).
func multiVersions(sel []string) ([]common.GameVersion, error) {
	if len(sel) == 0 {
		return []common.GameVersion{
			common.GameVersionFFX, common.GameVersionEternalCalm,
			common.GameVersionFFX2, common.GameVersionLastMiss,
		}, nil
	}
	seen := map[string]bool{}
	out := make([]common.GameVersion, 0, len(sel))
	for _, raw := range sel {
		v, err := common.ParseGameVersionStrict(raw)
		if err != nil {
			return nil, fmt.Errorf("versão inválida %q: %w", raw, err)
		}
		if seen[v.String()] {
			continue
		}
		seen[v.String()] = true
		out = append(out, v)
	}
	return out, nil
}

// multiPlatforms resolve a seleção de plataformas (vazio = as configuráveis).
func multiPlatforms(sel []string) []common.Platform {
	if len(sel) == 0 {
		return common.ConfigurablePlatforms()
	}
	seen := map[string]bool{}
	out := make([]common.Platform, 0, len(sel))
	for _, raw := range sel {
		p := common.ParsePlatform(raw)
		if seen[p.String()] {
			continue
		}
		seen[p.String()] = true
		out = append(out, p)
	}
	return out
}

// multiScopeKey identifica um escopo do export multi.
type multiScopeKey struct {
	version  common.GameVersion
	platform common.Platform
}

// platformMulti é a plataforma do metadata de um artefato multi (documento
// que mistura plataformas; nunca uma única carimbada).
const platformMulti = "multi"

// joinedPlatformNames é o token de NOME do artefato para as plataformas
// selecionadas (nunca o literal "multi"): ex. "steam-ps3".
func joinedPlatformNames(platforms []common.Platform) string {
	names := make([]string, 0, len(platforms))
	for _, p := range platforms {
		names = append(names, p.String())
	}
	return strings.Join(names, "-")
}

func versionLabel(version common.GameVersion) string {
	switch version {
	case common.GameVersionFFX:
		return "FFX"
	case common.GameVersionEternalCalm:
		return "FFX Eternal Calm"
	case common.GameVersionFFX2:
		return "FFX-2"
	case common.GameVersionLastMiss:
		return "FFX-2 Last Mission"
	default:
		return version.String()
	}
}

func multiPlatformLabel(platform common.Platform) string {
	switch platform {
	case common.PlatformPS3:
		return "PS3"
	case common.PlatformPS4:
		return "PS4"
	case common.PlatformNSW:
		return "NSW"
	default:
		return "Steam"
	}
}

// multiKindBase é a base física canônica do kind no nome do artefato,
// espelhando os nomes do export normal do FFX.
func multiKindBase(kind string) string {
	switch kind {
	case KindEvents:
		return "events"
	case KindObjects:
		return "objects"
	case KindMacro:
		return "macro_dictionary"
	case KindHelp:
		return "help"
	case KindLockit:
		return "lockit"
	}
	if base, ok := tableBulkNames[kind]; ok {
		return base
	}
	return kind
}

func multiKindSubdir(kind string) string {
	if kind == KindMacro {
		return "macrodic"
	}
	return ""
}

func multiKindLabel(kind string) string {
	if label, ok := kindStepLabels[kind]; ok {
		return label
	}
	return kind
}

// ExportMultiText exporta a seleção multi de texto do FFX. Gera UM artefato
// por kind; cada artefato reúne todas as versões × plataformas selecionadas,
// com dedupe de plataforma e dedupe de conteúdo sempre ativos.
func (s *MetadataService) ExportMultiText(req MultiExportRequest) (res MultiExportResult, retErr error) {
	exportStart := time.Now()
	timings := multiExportTimings{Platforms: []multiPlatformTiming{}}
	res = MultiExportResult{Files: []string{}, Scopes: []MultiExportScope{}, Warnings: []string{}}
	format, err := normalizeMultiFormat(req.Format)
	if err != nil {
		return res, err
	}
	versions, err := multiVersions(req.Versions)
	if err != nil {
		return res, err
	}
	platforms := multiPlatforms(req.Platforms)
	if len(versions) == 0 || len(platforms) == 0 {
		return res, fmt.Errorf("nenhuma seleção válida de versão/plataforma")
	}
	languages := normalizeExportLanguages(req.Languages)

	var cfg interactions.IAppConfig
	if svc := interactions.NewInteractionService(); svc != nil {
		cfg = svc.FFXAppConfig()
	}

	// Steps declarados antes de começar: preparação por plataforma, leitura
	// por versão×plataforma (plataforma-major), dedupe de plataforma, dedupe
	// de conteúdo e gravação por kind.
	var kindList []string
	seenKind := map[string]bool{}
	for _, version := range versions {
		for _, kind := range searchKindsFor(version) {
			if !seenKind[kind] {
				seenKind[kind] = true
				kindList = append(kindList, kind)
			}
		}
	}
	platformReads := make([]multiPlatformRead, 0, len(platforms))
	labels := make([]string, 0, len(platforms)*(len(versions)+1)+2+len(kindList))
	for _, platform := range platforms {
		configuredRoot, configuredReason := multiPlatformConfiguredRoot(cfg, platform)
		pr := multiPlatformRead{
			platform:         platform,
			prepLabel:        fmt.Sprintf("Preparando %s", multiPlatformLabel(platform)),
			prepStep:         len(labels),
			configuredRoot:   configuredRoot,
			configuredReason: configuredReason,
		}
		labels = append(labels, pr.prepLabel)
		for _, version := range versions {
			label := fmt.Sprintf("Lendo %s · %s", versionLabel(version), multiPlatformLabel(platform))
			pr.reads = append(pr.reads, multiReadSpec{version: version, label: label, step: len(labels)})
			labels = append(labels, label)
		}
		platformReads = append(platformReads, pr)
	}
	dedupeStepIdx := len(labels)
	labels = append(labels, "Dedupe de plataforma (gtk1)", "Dedupe de conteúdo (v2)")
	kindStepAt := map[string]int{}
	for _, kind := range kindList {
		kindStepAt[kind] = len(labels)
		labels = append(labels, "Gravando "+multiKindLabel(kind))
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

	collections := map[multiScopeKey]map[string]dto.Collection{}
	var skipReasons []string
	var rawRows int
	recordScope := func(version common.GameVersion, platform common.Platform, st *progress.Step, byKind map[string]dto.Collection, reason string, rerr error) {
		out := MultiExportScope{Version: version.String(), Platform: platform.String()}
		switch {
		case rerr != nil:
			st.Fail(rerr.Error())
			out.Error = rerr.Error()
			res.Scopes = append(res.Scopes, out)
		case len(byKind) == 0:
			out.Skipped = 1
			out.Reason = reason
			if out.Reason == "" {
				out.Reason = "sem texto na árvore"
			}
			res.Skipped++
			skipReasons = append(skipReasons, fmt.Sprintf("%s/%s: %s", version, platform, out.Reason))
			res.Scopes = append(res.Scopes, out)
		default:
			collections[multiScopeKey{version: version, platform: platform}] = byKind
			rows := 0
			for _, c := range byKind {
				rows += collectionRows(c)
			}
			out.Rows = rows
			rawRows += rows
			res.Scopes = append(res.Scopes, out)
		}
	}
	readStart := time.Now()
	prepare := func(pr multiPlatformRead) multiPreparedPlatform {
		prepStep := steps[pr.prepStep]
		prepStep.Begin(pr.prepLabel, 0)
		prepStart := time.Now()
		root, cleanup, reason, stats := prepareMultiPlatformRoot(pr.platform, pr.configuredRoot, pr.configuredReason, prepStep)
		prepared := multiPreparedPlatform{
			root:    root,
			cleanup: cleanup,
			reason:  reason,
			stats:   stats,
			prepare: time.Since(prepStart),
		}
		prepStep.End()
		return prepared
	}
	consume := func(pr multiPlatformRead, prep multiPreparedPlatform) {
		consumeStart := time.Now()
		pt := multiPlatformTiming{
			Platform:  pr.platform.String(),
			PrepareMS: prep.prepare.Milliseconds(),
			WaitMS:    prep.wait.Milliseconds(),
			Files:     prep.stats.Files,
			Bytes:     prep.stats.Bytes,
		}
		timings.ReadWaitMS += pt.WaitMS
		if prep.root == "" {
			for _, rd := range pr.reads {
				st := steps[rd.step]
				st.Begin(rd.label, 0)
				st.End()
				recordScope(rd.version, pr.platform, st, nil, prep.reason, nil)
			}
			pt.ConsumeMS = pt.WaitMS + time.Since(consumeStart).Milliseconds()
			timings.Platforms = append(timings.Platforms, pt)
			return
		}
		func() {
			var restore func()
			cleaned := false
			cleanup := func() {
				if cleaned {
					return
				}
				cleaned = true
				cleanupStart := time.Now()
				prep.cleanup()
				pt.CleanupMS = time.Since(cleanupStart).Milliseconds()
			}
			defer func() {
				if restore != nil {
					restoreStart := time.Now()
					restore()
					pt.RestoreMS = time.Since(restoreStart).Milliseconds()
				}
				cleanup()
			}()
			enterStart := time.Now()
			restore = enterMultiPlatform(prep.root, pr.platform)
			pt.EnterMS = time.Since(enterStart).Milliseconds()
			prepared := map[common.GameVersion]bool{}
			readPlatformStart := time.Now()
			for _, rd := range pr.reads {
				st := steps[rd.step]
				readVersionStart := time.Now()
				byKind, rreason, rerr := s.readMultiScopes(prep.root, rd.version, pr.platform, languages, prepared, st, rd.label)
				recordScope(rd.version, pr.platform, st, byKind, rreason, rerr)
				pt.Versions = append(pt.Versions, multiVersionTiming{
					Version: rd.version.String(),
					ReadMS:  time.Since(readVersionStart).Milliseconds(),
				})
			}
			pt.ReadMS = time.Since(readPlatformStart).Milliseconds()
		}()
		pt.ConsumeMS = pt.WaitMS + time.Since(consumeStart).Milliseconds()
		timings.Platforms = append(timings.Platforms, pt)
	}
	prepareWall := runMultiPlatformPipeline(platformReads, prepare, consume)
	timings.PrepareTotalMS = 0
	for _, pt := range timings.Platforms {
		timings.PrepareTotalMS += pt.PrepareMS
	}
	timings.PrepareWallMS = prepareWall.Milliseconds()
	timings.ReadMS = time.Since(readStart).Milliseconds()
	common.LogVerbose("export multi: leitura %s (%d escopo(s) com dados)", time.Since(readStart), len(collections))
	if len(collections) == 0 {
		retErr = fmt.Errorf("nenhuma combinação válida na seleção: %s", strings.Join(skipReasons, "; "))
		return res, retErr
	}

	type kindSource struct {
		version  common.GameVersion
		platform common.Platform
		coll     dto.Collection
	}
	kindSources := map[string][]kindSource{}
	for sc, byKind := range collections {
		for kind, coll := range byKind {
			kindSources[kind] = append(kindSources[kind], kindSource{
				version: sc.version, platform: sc.platform, coll: coll,
			})
		}
	}
	for kind := range kindSources {
		if _, ok := kindStepAt[kind]; ok {
			continue
		}
		kindList = append(kindList, kind)
		kindStepAt[kind] = len(labels)
		labels = append(labels, "Gravando "+multiKindLabel(kind))
		steps = append(steps, batch.Step(labels[len(labels)-1]))
	}

	// 1) Dedupe de plataforma por kind.
	dedupeStart := time.Now()
	pStep := steps[dedupeStepIdx]
	pStep.Begin("Dedupe de plataforma (gtk1)", rawRows)
	tickPlatform := func() { pStep.Step("") }
	kindMerged := map[string]dto.Collection{}
	allDivergences := make([]multiExportDivergenceLog, 0)
	for _, kind := range kindList {
		sources := kindSources[kind]
		if len(sources) == 0 {
			continue
		}
		merged := dto.Collection{}
		metaByPath := map[string]dto.Metadata{}
		for _, src := range sources {
			for _, id := range src.coll.SortedKeys() {
				entry := src.coll[id]
				if entry.Metadata.Key != "" {
					path := common.TextRowKeyPath(entry.Metadata)
					if _, ok := metaByPath[path]; !ok {
						metaByPath[path] = entry.Metadata
					}
				}
				merged[src.platform.String()+"|"+src.version.String()+"|"+id] = entry
			}
		}
		deduped, stats, detail, warnings, derr := dedupeMergedCollection(merged, platforms, metaByPath, true, tickPlatform)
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
		for _, d := range detail.Divergences {
			allDivergences = append(allDivergences, multiExportDivergenceLog{Kind: kind, IdentityDivergence: d})
		}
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
	cStep := steps[dedupeStepIdx+1]
	cStep.Begin("Dedupe de conteúdo (v2)", contentRows)
	tickContent := func() { cStep.Step("") }
	if !req.DisableDedupe {
		for _, kind := range kindList {
			coll := kindMerged[kind]
			if len(coll) == 0 {
				continue
			}
			_, warnings := formatters.DedupeContentCollection(coll, common.DefaultLocalization, common.DefaultTargetLocalization, tickContent)
			res.Warnings = append(res.Warnings, warnings...)
		}
	}
	cStep.End()
	timings.DedupeMS = time.Since(dedupeStart).Milliseconds()
	common.LogVerbose("export multi: dedupe %s", time.Since(dedupeStart))

	// 3) Grava um artefato por kind.
	writeStart := time.Now()
	qualifiers := make([]string, 0, len(versions))
	for _, v := range versions {
		qualifiers = append(qualifiers, v.String())
	}
	namePlatform := joinedPlatformNames(platforms)
	metaPlatform := platformMulti
	if len(platforms) == 1 {
		metaPlatform = platforms[0].String()
	}
	res.Rows = 0
	for _, kind := range kindList {
		coll := kindMerged[kind]
		wStep := steps[kindStepAt[kind]]
		if len(coll) == 0 {
			wStep.Begin("Gravando "+multiKindLabel(kind), 0)
			wStep.End()
			continue
		}
		wStep.Begin("Gravando "+multiKindLabel(kind), len(coll))
		for _, id := range coll.SortedKeys() {
			wStep.Step(id)
		}
		opts := common.TextArtifactOptions(common.GameVersionFFX, languages)
		opts.Platform = metaPlatform
		opts.DisableDedup = req.DisableDedupe
		file, werr := s.writeMultiExportArtifact(format, metaPlatform, namePlatform,
			multiKindSubdir(kind), multiKindBase(kind), qualifiers, coll, opts)
		if werr != nil {
			wStep.Fail(werr.Error())
			retErr = werr
			return res, retErr
		}
		wStep.End()
		res.Files = append(res.Files, file)
		res.Rows += collectionRows(coll)
	}
	common.LogVerbose("export multi: gravação %s (%d arquivo(s))", time.Since(writeStart), len(res.Files))
	timings.WriteMS = time.Since(writeStart).Milliseconds()
	timings.TotalMS = time.Since(exportStart).Milliseconds()
	for _, pt := range timings.Platforms {
		common.LogVerbose("export multi: plataforma %s preparo=%dms espera=%dms entrada=%dms leitura=%dms restauro=%dms limpeza=%dms total_consumo=%dms (%d arquivo(s), %d bytes)",
			pt.Platform, pt.PrepareMS, pt.WaitMS, pt.EnterMS, pt.ReadMS, pt.RestoreMS, pt.CleanupMS, pt.ConsumeMS, pt.Files, pt.Bytes)
	}

	// Log por ação: arquivo .log próprio (separado do log de sessão do app),
	// no formato JSON Lines do app. O resumo vai sempre; em VERBOSE_MODE=1 o
	// arquivo recebe também os detalhes completos (arquivos, divergências,
	// warnings).
	actionLog, logSetupErr := loggingService.NewActionLogService("export-multi")
	if logSetupErr != nil {
		common.LogWarning("export multi: falha ao abrir log de ação: %v", logSetupErr)
	} else {
		defer func() { _ = actionLog.Close() }()
		scopes := make([]map[string]any, 0, len(res.Scopes))
		for _, sc := range res.Scopes {
			scopes = append(scopes, map[string]any{
				"version":      sc.Version,
				"platform":     sc.Platform,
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
			"timings":      timings,
		}
		var details map[string]any
		if actionLog.Verbose() {
			details = map[string]any{
				"files":       res.Files,
				"warnings":    res.Warnings,
				"divergences": allDivergences,
			}
		}
		if err := actionLog.Record(summary, details); err != nil {
			common.LogWarning("export multi: falha ao gravar log de ação: %v", err)
		} else {
			common.LogVerbose("export multi: log de ação gravado em %s", actionLog.Path())
		}
	}
	return res, nil
}

// readMultiScopes lê TODOS os kinds de (versão, plataforma) na árvore já
// preparada da plataforma e devolve as Collections com as chaves gtk1 já
// carimbadas. A plataforma é preparada uma vez por export (platform-major);
// aqui só trocamos a versão ativa e preparamos os charsets/macros dela.
func (s *MetadataService) readMultiScopes(root string, version common.GameVersion, platform common.Platform, languages []string, prepared map[common.GameVersion]bool, st *progress.Step, label string) (map[string]dto.Collection, string, error) {
	common.SetCurrentGameVersion(version)
	if isGameTreeDir(root) {
		common.ReopenPsarcForRoot(root, version)
	}
	cv := common.CharsetVersion(version)
	if !prepared[cv] {
		if err := reader.PrepareVersion(cv); err != nil {
			st.Begin(label, 0)
			st.End()
			return nil, "", err
		}
		prepared[cv] = true
	}

	kinds := searchKindsFor(version)
	st.Begin(label, len(kinds))
	out := map[string]dto.Collection{}
	var kindErrors []string
	for _, kind := range kinds {
		var ids []string
		if kind == KindEvents {
			eventIDs, derr := discoverMultiEventIDs(version)
			if derr != nil {
				kindErrors = append(kindErrors, fmt.Sprintf("%s: %v", kind, derr))
				st.Step(kind)
				continue
			}
			ids = eventIDs
		}
		c, err := s.collectionFromSource(kind, version, ids, originalSource, progress.Nop(), languages...)
		st.Step(kind)
		if err != nil {
			kindErrors = append(kindErrors, fmt.Sprintf("%s: %v", kind, err))
			continue
		}
		if len(c) == 0 {
			continue
		}
		if err := stampMultiScopeKeys(c, version, platform); err != nil {
			st.Fail(err.Error())
			st.End()
			return nil, "", err
		}
		out[kind] = c
	}
	st.End()
	if len(out) == 0 {
		if len(kindErrors) > 0 {
			return nil, strings.Join(kindErrors, "; "), nil
		}
		return nil, "sem texto na árvore", nil
	}
	return out, "", nil
}

// discoverMultiEventIDs descobre o universo de events da versão SÓ com
// ReadDir (sem carregar o store global): o export multi lê cada event direto
// da fonte, então não precisa da carga completa que o fluxo da árvore usa.
func discoverMultiEventIDs(version common.GameVersion) ([]string, error) {
	b := event.NewEventsBinaryFile(version)
	if err := b.Discover(); err != nil {
		if errors.Is(err, event.ErrEventsTreeMissing) {
			return nil, nil
		}
		return nil, err
	}
	ids := filterEventIDsForVersion(b.Discovered, version)
	sort.Strings(ids)
	return ids, nil
}

// enterMultiPlatform troca os globals para a árvore da plataforma (já
// preparada) e devolve a restauração. O estado derivado da árvore é
// invalidado uma vez por plataforma, não por versão: as versões da mesma
// plataforma compartilham o temp tree e os caches de charsets/macros.
func enterMultiPlatform(root string, platform common.Platform) func() {
	prevRoot := common.GameFilesRoot
	prevPlatform := common.CurrentPlatform()
	prevVersion := common.CurrentGameVersion()
	prevDisableMods := common.DisableMods

	common.SetCurrentPlatform(platform)
	common.SetGameFilesRoot(root)
	common.DisableMods = true
	if isGameTreeDir(root) {
		common.ReopenPsarcForRoot(root, prevVersion)
	} else {
		common.ClosePsarcArchive()
	}
	InvalidateViewCaches()

	return func() {
		common.SetCurrentPlatform(prevPlatform)
		common.SetGameFilesRoot(prevRoot)
		common.SetCurrentGameVersion(prevVersion)
		common.DisableMods = prevDisableMods
		if prevRoot != "" {
			common.ReopenPsarcForRoot(prevRoot, prevVersion)
		} else {
			common.ClosePsarcArchive()
		}
		InvalidateViewCaches()
	}
}

// isGameTreeDir diz se dir já é uma árvore de texto extraída do jogo.
func isGameTreeDir(dir string) bool {
	st, err := os.Stat(filepath.Join(dir, "ffx_ps2"))
	return err == nil && st.IsDir()
}

// MultiExportPlatformAvailability informa, para cada plataforma configurável,
// se existe uma fonte de texto pronta para o export multi. É uma checagem
// LEVE (sem materializar containers): a mesma raiz que o export usaria mais a
// presença de árvore extraída (ffx_ps2/) ou de container/dump reconhecido
// (VBF/PSARC reais na pasta/data). Sem fonte, a UI desativa o chip.
func (s *MetadataService) MultiExportPlatformAvailability() []MultiExportPlatformStatus {
	var cfg interactions.IAppConfig
	if svc := interactions.NewInteractionService(); svc != nil {
		cfg = svc.FFXAppConfig()
	}
	platforms := common.ConfigurablePlatforms()
	out := make([]MultiExportPlatformStatus, 0, len(platforms))
	for _, platform := range platforms {
		status := MultiExportPlatformStatus{Platform: platform.String()}
		root, reason := multiPlatformConfiguredRoot(cfg, platform)
		switch {
		case root == "":
			status.Reason = reason
		case isGameTreeDir(root):
			status.Available = true
		case len(populate.FindSources(platform, root)) > 0:
			status.Available = true
		default:
			status.Reason = "sem jogo ou dados válidos na pasta apontada"
		}
		out = append(out, status)
	}
	return out
}

// multiPlatformConfiguredRoot resolve a raiz configurada da plataforma e a
// normaliza (EffectiveRoot). Devolve reason quando não há fonte/pasta.
func multiPlatformConfiguredRoot(cfg interactions.IAppConfig, platform common.Platform) (root, reason string) {
	configured := ""
	if cfg != nil {
		if platform == common.PlatformNSW {
			configured = strings.TrimSpace(cfg.GetGameExeLocation())
			if configured == "" {
				configured = cfg.GetPlatformLocation(platform)
			}
		} else {
			configured = cfg.GetPlatformLocation(platform)
		}
	}
	if platform == common.PlatformSteam && strings.TrimSpace(configured) == "" {
		configured = filepath.Join(common.GetExecDir(), common.DirData, platform.String())
	}
	if configured == "" {
		return "", "fonte não configurada"
	}
	root = common.EffectiveRoot(configured, platform)
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		return "", fmt.Sprintf("fonte inexistente: %s", root)
	}
	return root, ""
}

// prepareMultiPlatformRoot resolve a árvore de texto da plataforma a partir da
// raiz já configurada (a pasta configurada, NSW prioriza o dump do romfs) ou,
// se ela for um container/dump, extrai para um diretório temporário só o texto
// servível. Roda na goroutine de preparação: não toca globals do export nem lê
// o config (configuredRoot/configuredReason já vieram resolvidos do snapshot).
// Devolve também as contagens da materialização (para o benchmark).
func prepareMultiPlatformRoot(platform common.Platform, configuredRoot, configuredReason string, st *progress.Step) (root string, cleanup func(), reason string, stats multiPrepareStats) {
	cleanup = func() {}
	if configuredRoot == "" {
		return "", cleanup, configuredReason, stats
	}
	if isGameTreeDir(configuredRoot) {
		return configuredRoot, cleanup, "", stats
	}
	dir, files, bytes, why := materializeTextTree(platform, configuredRoot, st)
	if dir == "" {
		return "", cleanup, why, stats
	}
	return dir, func() { _ = os.RemoveAll(dir) }, "", multiPrepareStats{Files: files, Bytes: bytes}
}

// materializeTextTree extrai só os arquivos de texto servíveis de um
// container/dump para um diretório temporário (leitura pura da fonte) e
// devolve arquivos/bytes escritos (benchmark). É pura em relação aos globals
// do export (plataforma/raiz por parâmetro, handles próprios do índice), então
// pode rodar na goroutine de preparação do pipeline.
func materializeTextTree(platform common.Platform, root string, st *progress.Step) (dir string, files int, bytes int64, reason string) {
	ix, err := populate.BuildIndex(platform, []string{root}, []string{root})
	if err != nil {
		return "", 0, 0, fmt.Sprintf("sem índice de textos: %v", err)
	}
	defer ix.Close()
	dir, err = os.MkdirTemp("", "ffx-multi-")
	if err != nil {
		return "", 0, 0, err.Error()
	}
	keys := ix.Keys()
	sort.Strings(keys)
	servable := make([]string, 0, len(keys))
	for _, rel := range keys {
		if !IsServableRel(rel) || strings.HasSuffix(strings.ToLower(rel), ".dds.phyre") {
			continue
		}
		servable = append(servable, rel)
	}
	if st != nil {
		st.SetTotal(len(servable))
	}
	written := 0
	var writtenBytes int64
	for _, rel := range servable {
		ref, ok := ix.Lookup(rel)
		if !ok {
			continue
		}
		data, rerr := ref.Read()
		if rerr != nil {
			continue
		}
		target := filepath.Join(dir, filepath.FromSlash(rel))
		if os.MkdirAll(filepath.Dir(target), 0o755) != nil {
			continue
		}
		if os.WriteFile(target, data, 0o644) != nil {
			continue
		}
		written++
		writtenBytes += int64(len(data))
		if st != nil {
			st.Step(rel)
		}
	}
	if written == 0 {
		_ = os.RemoveAll(dir)
		return "", 0, 0, "sem textos servíveis no container"
	}
	return dir, written, writtenBytes, ""
}

// stampMultiScopeKeys materializa a chave gtk1 de cada row com o hook do FFX,
// na plataforma do escopo (nunca a ativa de outra).
func stampMultiScopeKeys(c dto.Collection, version common.GameVersion, platform common.Platform) error {
	opts := common.TextArtifactOptions(version, nil)
	opts.Platform = platform.String()
	hook := common.TextRowKey(version)
	for id, entry := range c {
		for i := range entry.Rows {
			locale := formatters.RowAnchorLocale(entry.Rows[i], opts)
			key, err := hook(entry, entry.Rows[i], locale)
			if err != nil {
				return fmt.Errorf("%s[%d]: %w", id, entry.Rows[i].Index, err)
			}
			entry.Rows[i].Key = key
		}
		c[id] = entry
	}
	return nil
}

// writeMultiExportArtifact grava UMA Collection no formato pedido e devolve o
// caminho. platform é a plataforma real do escopo (ou "multi" no metadata/
// hook); namePlatform é o token do NOME (versões/plataformas selecionadas, ex.
// "steam-ps3") — nunca o literal "multi". opts.DisableDedup é preservado (o
// caller decide pelo request).
func (s *MetadataService) writeMultiExportArtifact(format, platform, namePlatform, subdir, base string, qualifiers []string, coll dto.Collection, opts formatters.Options) (string, error) {
	if len(coll) == 0 {
		return "", fmt.Errorf("coleção vazia")
	}
	root := strings.TrimSpace(common.ModsExportsDir())
	if root == "" {
		return "", fmt.Errorf("pasta de exports não configurada")
	}
	langSuffix, err := formatters.LanguagePairSuffix(common.DefaultLocalization, common.DefaultTargetLocalization)
	if err != nil {
		return "", err
	}
	opts.Platform = platform
	return formatters.ExportText(formatters.ExportTextRequest{
		Root:   root,
		Subdir: subdir,
		Name: formatters.ArtifactNameSpec{
			Base:       base,
			LangSuffix: langSuffix,
			Qualifiers: qualifiers,
			Platform:   namePlatform,
		},
		Format:     format,
		Collection: coll,
		Options:    opts,
	})
}

// multiDedupeStats são as contagens do merge com common.
type multiDedupeStats struct {
	Common      int
	Specific    int
	ContentOnly int
	Divergences int
}

// multiDedupeDetail carrega os detalhes (só gravados no log em modo verbose).
type multiDedupeDetail struct {
	Divergences []textkey.IdentityDivergence `json:"divergences,omitempty"`
}

// multiExportDivergenceLog é uma divergência tagueada com o kind de origem.
type multiExportDivergenceLog struct {
	Kind string `json:"kind"`
	textkey.IdentityDivergence
}

// dedupeMergedCollection aplica o PlatformDedupe (modo common quando common é
// true) por (title, version, locale) e remonta a Collection: linhas portáveis
// viram UMA row com platform common; específicas, ContentOnly e divergências
// mantêm a plataforma real. tick (opcional) é chamado por row processada.
func dedupeMergedCollection(c dto.Collection, platforms []common.Platform, metaByPath map[string]dto.Metadata, commonMode bool, tick func()) (dto.Collection, multiDedupeStats, multiDedupeDetail, []string, error) {
	var st multiDedupeStats
	var warnings []string
	names := make([]string, 0, len(platforms))
	for _, p := range platforms {
		names = append(names, p.String())
	}
	if len(names) == 0 {
		return c, st, multiDedupeDetail{}, warnings, nil
	}

	type scope struct{ title, version, locale string }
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
			sc := scope{title: k.Title, version: k.Version, locale: k.Locale}
			d := groups[sc]
			if d == nil {
				d = textkey.NewPlatformDedupe(names[0], names[1:]...)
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
	detail := multiDedupeDetail{}
	for _, d := range groups {
		result := d.Result()
		st.Common += len(result.Common)
		st.ContentOnly += len(result.ContentOnly)
		st.Divergences += len(result.Divergences)
		detail.Divergences = append(detail.Divergences, result.Divergences...)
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
		ek := kind + "|" + k.Version + "|" + k.Part + "|" + k.Path
		entry := out[ek]
		if entry.Metadata.Key == "" {
			meta := metaByPath[k.Path]
			if meta.Key == "" {
				meta.Key = k.Path
			}
			entry.Metadata = meta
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
	for _, entry := range out {
		sort.SliceStable(entry.Rows, func(a, b int) bool {
			ka, erra := textkey.Parse(strings.TrimSpace(entry.Rows[a].Key))
			kb, errb := textkey.Parse(strings.TrimSpace(entry.Rows[b].Key))
			if erra != nil || errb != nil {
				return entry.Rows[a].Index < entry.Rows[b].Index
			}
			return textkey.Compare(ka, kb) < 0
		})
	}
	return out, st, detail, warnings, nil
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
