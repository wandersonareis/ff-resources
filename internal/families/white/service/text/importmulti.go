package text

// IMPORT MULTI-ESCOPO do FF13 (appmenu /w/#multi-import): a contraparte do
// export multi-escopo. Lê a pasta COMPARTILHADA (neutra de plataforma)
// <mods>/translated/text e aplica, numa passada, as plataformas/parts/
// variantes selecionadas — cada plataforma no seu próprio overlay
// (mods/<plataforma>/partN_<sigla>). Independente da aba/plataforma/part ativa.
//
// O import normal do app (lote por plataforma ativa) NÃO passa por aqui.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
	"ffresources/internal/shared/progress"
	"ffresources/internal/shared/textkey"
)

// multiImportPartOrder são as parts do FF13 na ordem estável do import multi.
var multiImportPartOrder = []string{"part1", "part2", "part3"}

// multiImportPlatform é uma plataforma configurável com o nome de artefato
// (steam/ps3/x360) e a plataforma interna (win32/ps3/x360).
type multiImportPlatform struct {
	Name     string
	Platform common.Platform
}

func multiImportPlatforms() []multiImportPlatform {
	ps := common.ConfigurablePlatforms()
	out := make([]multiImportPlatform, 0, len(ps))
	for _, p := range ps {
		out = append(out, multiImportPlatform{Name: common.ArtifactPlatform(p), Platform: p})
	}
	return out
}

type multiImportKey struct {
	Platform string
	Part     string
	Variant  string
}

type multiImportBucket struct {
	Rows  int
	Units map[string]bool
	Files map[string]bool
}

// multiImportDiscovery agrega o que os artefatos da pasta multi declaram nas
// chaves gtk1, por (plataforma, part, variante). common tem Platform "common".
type multiImportDiscovery struct {
	Specific map[multiImportKey]*multiImportBucket
	Common   map[multiImportKey]*multiImportBucket
	Legacy   int
	Warnings []string
	Errors   []string
}

type multiImportParser func(path string) (dto.Collection, string, formatters.DocumentInfo, error)

type multiImportParsed struct {
	coll dto.Collection
	ext  string
	info formatters.DocumentInfo
	err  error
}

// scanMultiArtifacts lê os artefatos da pasta multi (do formato escolhido) e
// coleta a cobertura gtk1. format vazio = todos os formatos presentes.
func scanMultiArtifacts(root, format string, parse multiImportParser) (*multiImportDiscovery, error) {
	artifacts, err := formatters.ListTextArtifacts(root)
	if err != nil {
		return nil, err
	}
	d := &multiImportDiscovery{
		Specific: map[multiImportKey]*multiImportBucket{},
		Common:   map[multiImportKey]*multiImportBucket{},
	}
	for _, a := range artifacts {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(a.Rel)), ".")
		if !formatters.IsTextFormat(ext) {
			continue
		}
		if format != "" && !strings.EqualFold(ext, format) {
			continue
		}
		c, _, _, perr := parse(a.Path)
		if perr != nil {
			d.Errors = append(d.Errors, fmt.Sprintf("%s: %v", a.Rel, perr))
			continue
		}
		legacyInFile := false
		for _, entryKey := range c.SortedKeys() {
			entry := c[entryKey]
			entryPart := textEntryPart(entry)
			entryVariant := textEntryVariant(entry)
			entryUnit := strings.TrimSpace(entry.Metadata.ID)
			if entryUnit == "" {
				entryUnit = strings.TrimSpace(entry.Metadata.Key)
			}
			for _, row := range entry.Rows {
				k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
				if kerr != nil {
					legacyInFile = true
					continue
				}
				platform := normalizeArtifactPlatform(k.Platform)
				if platform == "" {
					continue
				}
				part := strings.ToLower(strings.TrimSpace(k.Part))
				if part == "" {
					part = entryPart
				}
				if part == "" {
					part = common.NormalizePartID("")
				}
				variant := strings.ToLower(strings.TrimSpace(k.Variant))
				if variant == "" {
					variant = entryVariant
				}
				unit := strings.TrimSpace(k.Path)
				if unit == "" {
					unit = entryUnit
				}
				key := multiImportKey{
					Platform: platform,
					Part:     common.NormalizePartID(part),
					Variant:  variant,
				}
				target := d.Specific
				if platform == PlatformCommon {
					target = d.Common
				}
				b := target[key]
				if b == nil {
					b = &multiImportBucket{Units: map[string]bool{}, Files: map[string]bool{}}
					target[key] = b
				}
				b.Rows++
				b.Units[unit] = true
				b.Files[a.Path] = true
			}
		}
		if legacyInFile {
			d.Legacy++
		}
	}
	if d.Legacy > 0 {
		d.Warnings = append(d.Warnings,
			fmt.Sprintf("%d linha(s) sem chave gtk1 ignorada(s): o import multi usa só artefatos v4", d.Legacy))
	}
	return d, nil
}

// availability devolve as plataformas/parts detectadas (na ordem canônica) e
// a contagem por par (plataforma, part). Linhas common contam para a plataforma
// quando a variante é válida naquela part/plataforma.
func (d *multiImportDiscovery) availability() ([]string, []string, []dto.MultiImportAvailability) {
	pf := multiImportPlatforms()
	platforms := make([]string, 0, len(pf))
	versions := make([]string, 0, len(multiImportPartOrder))
	havePlat := map[string]bool{}
	havePart := map[string]bool{}
	out := make([]dto.MultiImportAvailability, 0)
	for _, part := range multiImportPartOrder {
		for _, p := range pf {
			rows := 0
			units := map[string]bool{}
			for _, v := range parts.Get(part).Siglas(p.Platform) {
				if b := d.Specific[multiImportKey{Platform: p.Name, Part: part, Variant: v}]; b != nil {
					rows += b.Rows
					for u := range b.Units {
						units[u] = true
					}
				}
				if b := d.Common[multiImportKey{Platform: PlatformCommon, Part: part, Variant: v}]; b != nil {
					rows += b.Rows
					for u := range b.Units {
						units[u] = true
					}
				}
			}
			if rows == 0 {
				continue
			}
			havePlat[p.Name] = true
			havePart[part] = true
			out = append(out, dto.MultiImportAvailability{
				Platform: p.Name, Version: part, Rows: rows, Units: len(units),
			})
		}
	}
	for _, p := range pf {
		if havePlat[p.Name] {
			platforms = append(platforms, p.Name)
		}
	}
	for _, part := range multiImportPartOrder {
		if havePart[part] {
			versions = append(versions, part)
		}
	}
	return platforms, versions, out
}

type multiImportCombo struct {
	platform multiImportPlatform
	part     string
	variant  string
	files    []string
}

// combos monta a lista de execuções (plataforma × part × variante válida) que
// têm linhas na seleção, com os artefatos que as contêm.
func (d *multiImportDiscovery) combos(selPlatforms, selParts map[string]bool) []multiImportCombo {
	var out []multiImportCombo
	for _, p := range multiImportPlatforms() {
		if !selPlatforms[p.Name] {
			continue
		}
		for _, part := range multiImportPartOrder {
			if !selParts[part] {
				continue
			}
			for _, v := range parts.Get(part).Siglas(p.Platform) {
				files := map[string]bool{}
				if b := d.Specific[multiImportKey{Platform: p.Name, Part: part, Variant: v}]; b != nil {
					for f := range b.Files {
						files[f] = true
					}
				}
				if b := d.Common[multiImportKey{Platform: PlatformCommon, Part: part, Variant: v}]; b != nil {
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
				out = append(out, multiImportCombo{
					platform: p, part: part, variant: v, files: paths,
				})
			}
		}
	}
	return out
}

func multiImportCounts(scopes []dto.MultiImportScope) logging.Counts {
	changed := 0
	for _, sc := range scopes {
		changed += sc.Changed
	}
	return logging.Counts{Total: len(scopes), Processed: len(scopes), ChangedTexts: changed}
}

// recordMultiImportActionLog grava o log próprio da ação (import-multi) em
// logs/, separado do log de sessão, como o export multi. O resumo vai sempre;
// os detalhes completos (avisos e erros) só em VERBOSE_MODE=1.
func recordMultiImportActionLog(res dto.MultiImportResult, runErr error, dur time.Duration) {
	actionLog, err := logging.NewActionLogService("import-multi")
	if err != nil {
		logging.Warn("import multi: falha ao abrir log de ação: %v", err)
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
		logging.Warn("import multi: falha ao gravar log de ação: %v", rerr)
	} else {
		logging.Verbose("import multi: log de ação gravado em %s", actionLog.Path())
	}
}

// PreviewImportMulti detecta formatos/plataformas/parts da pasta multi e
// devolve o resumo da seleção SEM aplicar. format vazio = detecta os formatos
// e usa o primeiro para a detecção; platforms/versions vazios = todas as
// detectadas.
func (s *TextService) PreviewImportMulti(format string, platforms, versions []string) (preview dto.MultiImportPreview, retErr error) {
	op := logging.StartLongOperation("text.import.multi.preview",
		core.TextOperationFields(s.env().ActivePart(), "multi", format, "preview", nil))
	defer func() { op.Finish(retErr, multiImportCounts(preview.Scopes)) }()
	return s.runImportMulti(format, platforms, versions, false)
}

// ImportMultiTranslated aplica a seleção (plataformas/parts) numa passada,
// gravando cada plataforma em mods/<plataforma>/partN_<sigla>.
func (s *TextService) ImportMultiTranslated(sel dto.MultiImportSelection) (res dto.MultiImportResult, retErr error) {
	op := logging.StartLongOperation("text.import.multi.apply",
		core.TextOperationFields(s.env().ActivePart(), "multi", sel.Format, "apply", nil))
	start := time.Now()
	defer func() { recordMultiImportActionLog(res, retErr, time.Since(start)) }()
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

func (s *TextService) runImportMulti(format string, platforms, versions []string, apply bool) (dto.MultiImportPreview, error) {
	env := s.env()
	platformOptions := make([]string, 0, 4)
	for _, p := range multiImportPlatforms() {
		platformOptions = append(platformOptions, p.Name)
	}
	preview := dto.MultiImportPreview{
		Format:           strings.ToLower(strings.TrimSpace(format)),
		AvailableFormats: []dto.MultiImportFormat{},
		Platforms:        []string{},
		Versions:         []string{},
		PlatformOptions:  platformOptions,
		VersionOptions:   append([]string(nil), multiImportPartOrder...),
		Availability:     []dto.MultiImportAvailability{},
		Scopes:           []dto.MultiImportScope{},
		Warnings:         []string{},
		Errors:           []string{},
	}
	root := core.MultiTranslatedTextRoot(env)
	preview.Root = root
	if root == "" {
		preview.Errors = append(preview.Errors, "raiz de mods não configurada")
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
		preview.AvailableFormats = append(preview.AvailableFormats, dto.MultiImportFormat{Format: f.Format, Files: f.Files, Newest: f.Newest})
	}
	// REGRA DE FORMATO (a mesma do import): um formato por vez, nunca dois. Com
	// mais de um na pasta, o MAIS RECENTE (maior mtime) é carregado por padrão;
	// a janela mostra a lista para o usuário trocar. Só o formato escolhido é
	// lido (sem fallback/merge).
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

	parsed := map[string]*multiImportParsed{}
	parse := func(path string) (dto.Collection, string, formatters.DocumentInfo, error) {
		if pa, ok := parsed[path]; ok {
			return pa.coll, pa.ext, pa.info, pa.err
		}
		c, ext, info, perr := parseTextArtifact(env, path)
		parsed[path] = &multiImportParsed{coll: c, ext: ext, info: info, err: perr}
		return c, ext, info, perr
	}

	disc, derr := scanMultiArtifacts(root, preview.Format, parse)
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

	// Seleção: vazio = todas as detectadas.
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
	selParts := map[string]bool{}
	if len(versions) > 0 {
		for _, v := range versions {
			if v = strings.ToLower(strings.TrimSpace(v)); v != "" {
				selParts[common.NormalizePartID(v)] = true
			}
		}
	} else {
		for _, v := range preview.Versions {
			selParts[v] = true
		}
	}

	combos := disc.combos(selPlatforms, selParts)

	var batch *progress.Batch
	var steps []*progress.Step
	if apply {
		labels := make([]string, len(combos))
		for i, c := range combos {
			labels[i] = fmt.Sprintf("%s · %s · %s", c.platform.Name, c.part, strings.ToUpper(c.variant))
		}
		batch = s.progress.WithWindow("multi-import").NewBatch("Importando multi-escopo…")
		steps = batch.Steps(labels...)
		if steps == nil {
			steps = make([]*progress.Step, len(labels))
		}
	}

	source := core.ValidationSourceFor(true, false)
	for i, combo := range combos {
		label := fmt.Sprintf("%s · %s · %s", combo.platform.Name, combo.part, strings.ToUpper(combo.variant))
		var st *progress.Step
		if apply {
			st = steps[i]
			st.Begin(label, len(combo.files))
		}
		envP := env.WithPlatform(combo.platform.Platform)
		svc := *s
		svc.envFn = func() *common.Env { return envP }
		opts := common.TextImportOptions{
			WriteMods:     true,
			Variant:       combo.variant,
			SourceVariant: combo.variant,
			MultiScope:    true,
		}
		scope := dto.MultiImportScope{Platform: combo.platform.Name, Version: combo.part}
		// Sem pasta do jogo validada nem data/ com unidade de texto legível
		// não há pristine para aplicar: reporta o motivo real da validação em
		// vez de uma cascata de "unidade não encontrada".
		if srcStatus := SourceStatusForPart(envP, combo.part, combo.platform.Platform); !srcStatus.Available {
			reason := srcStatus.Reason
			if reason == "" {
				reason = "fonte da plataforma indisponível"
			}
			scope.Error = reason
			preview.Errors = append(preview.Errors,
				fmt.Sprintf("%s/%s/%s: %s", combo.platform.Name, combo.part, combo.variant, reason))
			preview.Scopes = append(preview.Scopes, scope)
			if apply {
				st.Fail(reason)
			}
			continue
		}
		plan, perr := buildTextImportPlanWithParser(envP, combo.part, "", combo.files, nil, false, nil, source, opts, parse)
		if perr != nil {
			scope.Error = perr.Error()
			preview.Scopes = append(preview.Scopes, scope)
			if apply {
				st.Fail(perr.Error())
			}
			continue
		}
		if apply {
			if aerr := svc.applyTextImportPlan(combo.part, plan, opts); aerr != nil {
				scope.Error = aerr.Error()
			}
		}
		scope.Units = plan.summary.EntryCount
		scope.Rows = plan.summary.TotalIndices
		scope.Changed = plan.summary.ChangedTexts
		scope.Applied = len(plan.units)
		scope.Skipped = len(plan.summary.Skipped)
		for _, pc := range plan.summary.Platforms {
			if pc.Platform == PlatformCommon {
				scope.Conflicts += pc.Conflicts
			}
		}
		if scope.Error == "" && len(plan.batch.Errors) > 0 {
			scope.Error = strings.Join(plan.batch.Errors, "; ")
		}
		for _, e := range plan.batch.Errors {
			preview.Errors = append(preview.Errors,
				fmt.Sprintf("%s/%s/%s: %s", combo.platform.Name, combo.part, combo.variant, e))
		}
		for _, w := range plan.batch.Warnings {
			preview.Warnings = append(preview.Warnings,
				fmt.Sprintf("%s/%s/%s: %s", combo.platform.Name, combo.part, combo.variant, w))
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
