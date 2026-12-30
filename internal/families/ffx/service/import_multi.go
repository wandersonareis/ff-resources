package services

// IMPORT MULTI-ESCOPO do FFX (appmenu /w/#multi-import): a contraparte do
// export multi-escopo. Lê a pasta COMPARTILHADA (neutra de plataforma) do
// tradutor: <TranslateLocation>/text e aplica, numa passada, as
// versões/plataformas selecionadas — cada plataforma no seu próprio overlay
// (mods/<segmento>/...). Independente da aba/versão/plataforma ativa.
//
// O import normal do app (arquivo avulso / lote) NÃO passa por aqui e continua
// lendo só a plataforma e a versão ativas.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ffresources/internal/families/ffx/profile/common"
	formatters "ffresources/internal/shared/artifact"
	jsonfmt "ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
	"ffresources/internal/shared/progress"
	"ffresources/internal/shared/textkey"
)

// MultiTranslatedTextRoot devolve a pasta dos artefatos multi-escopo:
// <TranslateLocation>/text. O gtk1 de cada row carrega versão/plataforma; o
// import multi aplica as selecionadas e o import normal continua filtrando a
// plataforma e a versão ativas.
func MultiTranslatedTextRoot(env *common.Env) string {
	return TranslatedTextRoot(env)
}

// ffxMultiVersions é a ordem estável das versões no import multi (mesma do
// export multi).
var ffxMultiVersions = []common.GameVersion{
	common.GameVersionFFX, common.GameVersionEternalCalm,
	common.GameVersionFFX2, common.GameVersionLastMiss,
}

type ffxMultiKey struct {
	Platform string
	Version  string
}

type ffxMultiBucket struct {
	Rows  int
	Units map[string]bool
	Files map[string]bool
}

type ffxParsedArtifact struct {
	coll dto.Collection
	info formatters.DocumentInfo
}

type ffxMultiDiscovery struct {
	Specific map[ffxMultiKey]*ffxMultiBucket
	Common   map[ffxMultiKey]*ffxMultiBucket
	Parsed   map[string]*ffxParsedArtifact
	Legacy   int
	Warnings []string
	Errors   []string
}

func scanFFXMultiArtifacts(env *common.Env, root, format string) (*ffxMultiDiscovery, error) {
	artifacts, err := formatters.ListTextArtifacts(root)
	if err != nil {
		return nil, err
	}
	d := &ffxMultiDiscovery{
		Specific: map[ffxMultiKey]*ffxMultiBucket{},
		Common:   map[ffxMultiKey]*ffxMultiBucket{},
		Parsed:   map[string]*ffxParsedArtifact{},
	}
	for _, a := range artifacts {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(a.Rel)), ".")
		if !formatters.IsTextFormat(ext) {
			continue
		}
		if format != "" && !strings.EqualFold(ext, format) {
			continue
		}
		raw, rerr := common.ReadFile(a.Path)
		if rerr != nil {
			d.Errors = append(d.Errors, fmt.Sprintf("%s: %v", a.Rel, rerr))
			continue
		}
		f, ok := formatters.Get(ext)
		if !ok {
			d.Errors = append(d.Errors, fmt.Sprintf("%s: formatador %s não registrado", a.Rel, ext))
			continue
		}
		c, info, uerr := formatters.UnmarshalInfo(f, raw, env.ArtifactOptions(nil))
		if uerr != nil {
			d.Errors = append(d.Errors, fmt.Sprintf("%s: %v", a.Rel, uerr))
			continue
		}
		info = common.LegacyArtifactInfo(info)
		d.Parsed[a.Path] = &ffxParsedArtifact{coll: c, info: info}
		legacy := false
		for _, ek := range c.SortedKeys() {
			entry := c[ek]
			unit := strings.TrimSpace(entry.Metadata.ID)
			if unit == "" {
				unit = ek
			}
			for _, row := range entry.Rows {
				k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
				if kerr != nil {
					legacy = true
					continue
				}
				platform := normalizeArtifactPlatform(k.Platform)
				if platform == "" {
					continue
				}
				fv, verr := common.ParseGameVersionStrict(k.Version)
				if verr != nil {
					legacy = true
					continue
				}
				key := ffxMultiKey{Platform: platform, Version: fv.String()}
				target := d.Specific
				if platform == PlatformCommon {
					target = d.Common
				}
				b := target[key]
				if b == nil {
					b = &ffxMultiBucket{Units: map[string]bool{}, Files: map[string]bool{}}
					target[key] = b
				}
				b.Rows++
				b.Units[unit] = true
				b.Files[a.Path] = true
			}
		}
		if legacy {
			d.Legacy++
		}
	}
	if d.Legacy > 0 {
		d.Warnings = append(d.Warnings,
			fmt.Sprintf("%d linha(s) sem chave gtk1 ignorada(s): o import multi usa só artefatos v4", d.Legacy))
	}
	return d, nil
}

func (d *ffxMultiDiscovery) availability() ([]string, []string, []dto.MultiImportAvailability) {
	pf := common.ConfigurablePlatforms()
	platforms := make([]string, 0, len(pf))
	versions := make([]string, 0, len(ffxMultiVersions))
	haveP := map[string]bool{}
	haveV := map[string]bool{}
	out := make([]dto.MultiImportAvailability, 0)
	for _, v := range ffxMultiVersions {
		for _, p := range pf {
			pname := normalizeArtifactPlatform(p.String())
			rows := 0
			units := map[string]bool{}
			if b := d.Specific[ffxMultiKey{Platform: pname, Version: v.String()}]; b != nil {
				rows += b.Rows
				for u := range b.Units {
					units[u] = true
				}
			}
			if b := d.Common[ffxMultiKey{Platform: PlatformCommon, Version: v.String()}]; b != nil {
				rows += b.Rows
				for u := range b.Units {
					units[u] = true
				}
			}
			if rows == 0 {
				continue
			}
			haveP[pname] = true
			haveV[v.String()] = true
			out = append(out, dto.MultiImportAvailability{
				Platform: pname, Version: v.String(), Rows: rows, Units: len(units),
			})
		}
	}
	for _, p := range pf {
		pname := normalizeArtifactPlatform(p.String())
		if haveP[pname] {
			platforms = append(platforms, pname)
		}
	}
	for _, v := range ffxMultiVersions {
		if haveV[v.String()] {
			versions = append(versions, v.String())
		}
	}
	return platforms, versions, out
}

type ffxMultiCombo struct {
	platformName string
	platform     common.Platform
	version      common.GameVersion
	files        []string
}

func (d *ffxMultiDiscovery) combos(selPlatforms, selVersions map[string]bool) []ffxMultiCombo {
	var out []ffxMultiCombo
	for _, p := range common.ConfigurablePlatforms() {
		pname := normalizeArtifactPlatform(p.String())
		if !selPlatforms[pname] {
			continue
		}
		for _, v := range ffxMultiVersions {
			if !selVersions[v.String()] {
				continue
			}
			files := map[string]bool{}
			if b := d.Specific[ffxMultiKey{Platform: pname, Version: v.String()}]; b != nil {
				for f := range b.Files {
					files[f] = true
				}
			}
			if b := d.Common[ffxMultiKey{Platform: PlatformCommon, Version: v.String()}]; b != nil {
				for f := range b.Files {
					files[f] = true
				}
			}
			if len(files) == 0 {
				continue
			}
			paths := make([]string, 0, len(files))
			for f := range files {
				paths = append(paths, f)
			}
			sort.Strings(paths)
			out = append(out, ffxMultiCombo{
				platformName: pname, platform: p, version: v, files: paths,
			})
		}
	}
	return out
}

// count de escopos para o log de long operation.
func ffxMultiCounts(scopes []dto.MultiImportScope) logging.Counts {
	changed := 0
	applied := 0
	for _, sc := range scopes {
		changed += sc.Changed
		applied += sc.Applied
	}
	return logging.Counts{Total: len(scopes), Processed: len(scopes), Written: applied, ChangedTexts: changed}
}

// recordFFXMultiImportActionLog grava o log próprio da ação (import-multi) em
// logs/, separado do log de sessão, como o export multi. O resumo vai sempre;
// os detalhes completos (avisos e erros) só em VERBOSE_MODE=1.
func recordFFXMultiImportActionLog(res dto.MultiImportResult, runErr error, dur time.Duration) {
	actionLog, err := logging.NewActionLogService("import-multi")
	if err != nil {
		common.LogWarning("import multi: falha ao abrir log de ação: %v", err)
		return
	}
	defer func() { _ = actionLog.Close() }()
	scopes := make([]map[string]any, 0, len(res.Scopes))
	for _, sc := range res.Scopes {
		scopes = append(scopes, map[string]any{
			"platform":  sc.Platform,
			"version":   sc.Version,
			"rows":      sc.Rows,
			"units":     sc.Units,
			"applied":   sc.Applied,
			"changed":   sc.Changed,
			"conflicts": sc.Conflicts,
			"skipped":   sc.Skipped,
			"error":     sc.Error,
			"reason":    sc.Reason,
		})
	}
	summary := map[string]any{
		"root":        res.Root,
		"format":      res.Format,
		"platforms":   res.Platforms,
		"versions":    res.Versions,
		"scopes":      scopes,
		"applied":     res.Applied,
		"changed":     res.Changed,
		"warnings":    len(res.Warnings),
		"errors":      len(res.Errors),
		"duration_ms": dur.Milliseconds(),
	}
	if runErr != nil {
		summary["error"] = runErr.Error()
	}
	var details map[string]any
	if actionLog.Verbose() {
		details = map[string]any{
			"warnings": res.Warnings,
			"errors":   res.Errors,
		}
	}
	if rerr := actionLog.Record(summary, details); rerr != nil {
		common.LogWarning("import multi: falha ao gravar log de ação: %v", rerr)
	} else {
		common.LogVerbose("import multi: log de ação gravado em %s", actionLog.Path())
	}
}

// PreviewImportMulti detecta formatos/versões/plataformas da pasta multi e
// devolve o resumo da seleção SEM aplicar. format vazio = carrega o formato
// mais recente (um formato por vez); platforms/versions vazios = todas as
// detectadas.
func (s *MetadataService) PreviewImportMulti(format string, platforms, versions []string) (preview dto.MultiImportPreview, retErr error) {
	env := s.env()
	s = s.forEnv(env)
	op := logging.StartLongOperation("text.import.multi.preview",
		textOperationFields(common.GameVersionFFX, "multi", format, nil))
	defer func() { op.Finish(retErr, ffxMultiCounts(preview.Scopes)) }()
	return s.runImportMulti(format, platforms, versions, false)
}

// ImportMultiTranslated aplica a seleção (plataformas/versões) numa passada,
// gravando cada plataforma em mods/<segmento>/...
func (s *MetadataService) ImportMultiTranslated(sel dto.MultiImportSelection) (res dto.MultiImportResult, retErr error) {
	env := s.env()
	s = s.forEnv(env)
	op := logging.StartLongOperation("text.import.multi.apply",
		textOperationFields(common.GameVersionFFX, "multi", sel.Format, nil))
	start := time.Now()
	defer func() { recordFFXMultiImportActionLog(res, retErr, time.Since(start)) }()
	defer func() {
		op.Finish(retErr, logging.Counts{
			Total: len(res.Scopes), Processed: len(res.Scopes),
			Written: res.Applied, ChangedTexts: res.Changed,
		})
	}()
	preview, err := s.runImportMulti(sel.Format, sel.Platforms, sel.Versions, true)
	if err != nil {
		return dto.MultiImportResult{}, err
	}
	res = dto.MultiImportResult{
		Root:      preview.Root,
		Format:    preview.Format,
		Platforms: preview.Platforms,
		Versions:  preview.Versions,
		Scopes:    preview.Scopes,
		Warnings:  preview.Warnings,
		Errors:    preview.Errors,
	}
	for _, sc := range preview.Scopes {
		res.Applied += sc.Applied
		res.Changed += sc.Changed
	}
	return res, nil
}

func (s *MetadataService) runImportMulti(format string, platforms, versions []string, apply bool) (dto.MultiImportPreview, error) {
	env := s.env()
	base := s.forEnv(env)
	platformOptions := make([]string, 0, 4)
	for _, p := range common.ConfigurablePlatforms() {
		platformOptions = append(platformOptions, normalizeArtifactPlatform(p.String()))
	}
	versionOptions := make([]string, 0, len(ffxMultiVersions))
	for _, v := range ffxMultiVersions {
		versionOptions = append(versionOptions, v.String())
	}
	preview := dto.MultiImportPreview{
		Format:           strings.ToLower(strings.TrimSpace(format)),
		AvailableFormats: []dto.MultiImportFormat{},
		Platforms:        []string{},
		Versions:         []string{},
		PlatformOptions:  platformOptions,
		VersionOptions:   versionOptions,
		Availability:     []dto.MultiImportAvailability{},
		Scopes:           []dto.MultiImportScope{},
		Warnings:         []string{},
		Errors:           []string{},
	}
	root := MultiTranslatedTextRoot(env)
	preview.Root = root
	if root == "" {
		preview.Errors = append(preview.Errors, "raiz de tradução não configurada")
		return preview, nil
	}
	// Abrir a tela de import multi cria a pasta necessária (translated/text).
	if err := os.MkdirAll(root, 0o755); err != nil {
		return preview, fmt.Errorf("criando pasta do import multi: %w", err)
	}
	formats, ferr := formatters.DetectTextFormats(root)
	if ferr != nil {
		return preview, ferr
	}
	for _, f := range formats {
		preview.AvailableFormats = append(preview.AvailableFormats,
			dto.MultiImportFormat{Format: f.Format, Files: f.Files, Newest: f.Newest})
	}
	// REGRA DE FORMATO (a mesma do import): um formato por vez, nunca dois. Com
	// mais de um na pasta, o MAIS RECENTE (maior mtime) é carregado por padrão;
	// a janela mostra a lista para o usuário trocar.
	sort.SliceStable(preview.AvailableFormats, func(i, j int) bool {
		return preview.AvailableFormats[i].Newest > preview.AvailableFormats[j].Newest
	})
	if preview.Format == "" {
		if len(preview.AvailableFormats) == 0 {
			return preview, nil
		}
		preview.Format = preview.AvailableFormats[0].Format
	}
	if !formatters.IsTextFormat(preview.Format) {
		return preview, fmt.Errorf("formato de texto desconhecido: %s", preview.Format)
	}

	disc, derr := scanFFXMultiArtifacts(env, root, preview.Format)
	if derr != nil {
		return preview, derr
	}
	preview.Warnings = append(preview.Warnings, disc.Warnings...)
	preview.Errors = append(preview.Errors, disc.Errors...)

	preview.Platforms, preview.Versions, preview.Availability = disc.availability()
	if len(disc.Specific) == 0 && len(disc.Common) == 0 {
		preview.Warnings = append(preview.Warnings,
			fmt.Sprintf("nenhum artefato multi-escopo (gtk1) encontrado em %s", root))
		return preview, nil
	}

	selPlatforms := map[string]bool{}
	if len(platforms) > 0 {
		for _, p := range platforms {
			if name := normalizeArtifactPlatform(p); name != "" {
				selPlatforms[name] = true
			}
		}
	} else {
		for _, p := range preview.Platforms {
			selPlatforms[p] = true
		}
	}
	selVersions := map[string]bool{}
	if len(versions) > 0 {
		for _, raw := range versions {
			if v, verr := common.ParseGameVersionStrict(raw); verr == nil {
				selVersions[v.String()] = true
			}
		}
	} else {
		for _, v := range preview.Versions {
			selVersions[v] = true
		}
	}

	combos := disc.combos(selPlatforms, selVersions)

	var batch *progress.Batch
	var steps []*progress.Step
	if apply {
		labels := make([]string, len(combos))
		for i, c := range combos {
			labels[i] = fmt.Sprintf("%s · %s", versionLabel(c.version), multiPlatformLabel(c.platform))
		}
		batch = s.progress.WithWindow("multi-import").NewBatch("Importando multi-escopo…")
		steps = batch.Steps(labels...)
		if steps == nil {
			steps = make([]*progress.Step, len(labels))
		}
	}

	tmp := ""
	if len(combos) > 0 {
		dir, terr := os.MkdirTemp("", "ffx-multi-import-")
		if terr != nil {
			return preview, fmt.Errorf("criando diretório temporário: %w", terr)
		}
		tmp = dir
		defer os.RemoveAll(tmp)
	}

	var curPlatform string
	var preparedRoot, platformReason string
	var platformErr error
	var cleanup func() = func() {}
	finishPlatform := func() {
		if cleanup != nil {
			cleanup()
			cleanup = nil
		}
		preparedRoot = ""
		platformReason = ""
		platformErr = nil
	}
	defer finishPlatform()

	for i, combo := range combos {
		label := fmt.Sprintf("%s · %s", versionLabel(combo.version), multiPlatformLabel(combo.platform))
		var st *progress.Step
		if apply {
			st = steps[i]
			st.Begin(label, len(combo.files))
		}
		scope := dto.MultiImportScope{Platform: combo.platformName, Version: combo.version.String()}

		if combo.platformName != curPlatform {
			finishPlatform()
			curPlatform = combo.platformName
			configuredRoot, configuredReason, configuredReadErr := multiPlatformConfiguredRoot(env, combo.platform)
			r, c, why, perr, _ := prepareMultiPlatformRoot(env, combo.platform, configuredRoot, configuredReason, configuredReadErr, nil)
			preparedRoot, cleanup, platformReason, platformErr = r, c, why, perr
		}
		if preparedRoot == "" {
			if platformErr != nil {
				scope.Error = platformErr.Error()
				preview.Errors = append(preview.Errors,
					fmt.Sprintf("%s/%s: %s", combo.version.String(), combo.platformName, scope.Error))
			} else {
				scope.Reason = platformReason
				if scope.Reason == "" {
					scope.Reason = "fonte da plataforma indisponível"
				}
			}
			preview.Scopes = append(preview.Scopes, scope)
			if apply {
				if scope.Error != "" {
					st.Fail(scope.Error)
				} else {
					st.End()
				}
			}
			continue
		}

		platformEnv := ffxMultiImportEnvFor(env, preparedRoot, combo.platform, combo.version)
		svc := base.forEnv(platformEnv)
		for _, artPath := range combo.files {
			pa := disc.Parsed[artPath]
			if pa == nil {
				continue
			}
			filtered := filterFFXCollectionForVersion(pa.coll, combo.version)
			if len(filtered) == 0 {
				continue
			}
			opts := env.TextArtifactOptions(combo.version, nil)
			opts.Platform = combo.platform.String()
			raw, merr := jsonfmt.JSONFormatter{}.MarshalOptions(filtered, opts)
			if merr != nil {
				scope.Error = joinScopeError(scope.Error, fmt.Sprintf("%s: %v", filepath.Base(artPath), merr))
				continue
			}
			path := filepath.Join(tmp, "scope.json")
			if werr := os.WriteFile(path, raw, 0o644); werr != nil {
				scope.Error = joinScopeError(scope.Error, fmt.Sprintf("%s: %v", filepath.Base(artPath), werr))
				continue
			}
			plan, perr := svc.prepareImport(platformEnv, path, combo.version)
			if perr != nil {
				scope.Error = joinScopeError(scope.Error, fmt.Sprintf("%s: %v", filepath.Base(artPath), perr))
				continue
			}
			scope.Units += plan.summary.EntryCount
			scope.Rows += plan.summary.TotalIndices
			scope.Changed += plan.summary.ChangedTexts
			scope.Skipped += len(plan.summary.Skipped)
			for _, pc := range plan.summary.Platforms {
				if pc.Platform == PlatformCommon {
					scope.Conflicts += pc.Conflicts
				}
			}
			for _, e := range plan.summary.Errors {
				preview.Errors = append(preview.Errors,
					fmt.Sprintf("%s/%s: %s", combo.version.String(), combo.platformName, e))
			}
			for _, w := range plan.summary.Warnings {
				preview.Warnings = append(preview.Warnings,
					fmt.Sprintf("%s/%s: %s", combo.version.String(), combo.platformName, w))
			}
			if len(plan.summary.Errors) > 0 {
				scope.Error = joinScopeError(scope.Error, strings.Join(plan.summary.Errors, "; "))
				continue
			}
			if len(plan.merged) == 0 {
				continue
			}
			scope.Applied += len(plan.merged)
			if apply {
				if aerr := svc.applyTextCollection(plan.kind, combo.version, plan.merged); aerr != nil {
					scope.Error = joinScopeError(scope.Error, fmt.Sprintf("%s: %v", filepath.Base(artPath), aerr))
				}
			}
		}
		preview.Scopes = append(preview.Scopes, scope)
		if apply {
			if scope.Error != "" {
				st.Fail(scope.Error)
			} else {
				st.End()
			}
		}
	}
	if apply {
		batch.End()
	}
	return preview, nil
}

func joinScopeError(existing, add string) string {
	if add == "" {
		return existing
	}
	if existing == "" {
		return add
	}
	return existing + "; " + add
}

// ffxMultiImportEnvFor deriva o Env da plataforma para o import multi: árvore
// preparada da plataforma, ModsEnabled do base (lê/grava os mods daquela
// plataforma) e sem PSARC (árvore materializada). O segmento de binário do NSW
// usa o title/romfs da origem configurada daquela plataforma.
func ffxMultiImportEnvFor(base *common.Env, root string, platform common.Platform, version common.GameVersion) *common.Env {
	cfg := base.Config()
	cfg.Root = root
	cfg.Platform = platform
	cfg.Version = version
	cfg.PSARC = nil
	if platform == common.PlatformNSW {
		if origin := strings.TrimSpace(base.PlatformLocation(platform)); origin != "" {
			cfg.NSWTitleSegment = common.ResolveNSWTitleSegment(origin)
		} else if origin := strings.TrimSpace(base.GameExeLocation()); origin != "" {
			cfg.NSWTitleSegment = common.ResolveNSWTitleSegment(origin)
		}
	}
	return common.NewEnv(cfg)
}

// filterFFXCollectionForVersion filtra a Collection do artefato multi para a
// versão pedida (rows gtk1 com a versão exata), re-chaveando por Metadata.ID
// (o import espera o id da entrada no mapa) e corrigindo o prefixo de versão
// da metadata.key quando divergir da árvore da versão ativa.
func filterFFXCollectionForVersion(c dto.Collection, version common.GameVersion) dto.Collection {
	out := make(dto.Collection, len(c))
	for key, entry := range c {
		rows := make([]dto.TextRow, 0, len(entry.Rows))
		for _, row := range entry.Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				continue
			}
			fv, verr := common.ParseGameVersionStrict(k.Version)
			if verr != nil || fv.String() != version.String() {
				continue
			}
			rows = append(rows, row)
		}
		if len(rows) == 0 {
			continue
		}
		entry.Rows = rows
		entry.Metadata = entry.Metadata.WithRowCount(len(rows))
		if p, ok := dto.ParseKey(entry.Metadata.Key); ok {
			if fv, verr := common.ParseGameVersionStrict(p.Version); verr != nil ||
				common.VersionPathName(fv) != common.VersionPathName(version) {
				entry.Metadata.Key = common.VersionPathName(version) + "/" + p.LocalizationPattern
			}
		}
		id := strings.TrimSpace(entry.Metadata.ID)
		if id == "" {
			id = key
		}
		// O artefato multi-escopo do export multi espalha as rows de um mesmo
		// arquivo em entradas por plataforma (common/steam/ps3...), todas com o
		// mesmo Metadata.ID. O prepareImport espera UMA entrada por ID de store:
		// soma as rows das entradas irmãs em vez de sobrescrever (o filtro de
		// plataforma do prepareImport escolhe as rows da execução).
		if prev, exists := out[id]; exists {
			prev.Rows = append(prev.Rows, entry.Rows...)
			prev.Metadata = prev.Metadata.WithRowCount(len(prev.Rows))
			out[id] = prev
			continue
		}
		out[id] = entry
	}
	return out
}
