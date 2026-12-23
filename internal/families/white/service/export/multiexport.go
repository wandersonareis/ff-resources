package export

// EXPORT MULTI: lê a mesma árvore de texto em VÁRIAS plataformas/parts/variantes
// e grava um artefato por escopo ou um único artefato multi. A chave é gtk1 v4
// (FF13RowKeyHookFor da plataforma do escopo) e a plataforma reservada common
// só aparece quando o PlatformDedupe reduz uma linha portável.

import (
	"fmt"
	"sort"
	"strings"

	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/text"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

// MultiExportRequest é a seleção do export multi. Campos vazios = todos os
// disponíveis/configurados.
type MultiExportRequest struct {
	Parts           []string `json:"parts,omitempty"`
	Platforms       []string `json:"platforms,omitempty"`
	Variants        []string `json:"variants,omitempty"`
	Format          string   `json:"format,omitempty"`
	Merge           bool     `json:"merge,omitempty"`
	DedupePlatforms bool     `json:"dedupe_platforms,omitempty"`
}

// MultiExportScope é o desfecho de UMA combinação part×plataforma×variante.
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

func multiParts(sel []string) []string {
	if len(sel) > 0 {
		out := make([]string, 0, len(sel))
		for _, p := range sel {
			out = append(out, config.NormalizePart(p))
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

func multiVariants(part string, sel []string) []string {
	if len(sel) > 0 {
		out := make([]string, 0, len(sel))
		for _, v := range sel {
			if v = strings.ToLower(strings.TrimSpace(v)); v != "" {
				out = append(out, v)
			}
		}
		return uniqStrings(out)
	}
	return parts.Get(part).Siglas()
}

// pristineEntryRows monta as rows da unidade SÓ do pristine (sem overlay de mods
// da plataforma ativa): o export multi nunca mistura a tradução de outra
// plataforma no conteúdo.
func pristineEntryRows(part string, unit *core.TextUnit) (dto.FileEntry, error) {
	primary := unit.PrimaryLang
	raw, err := core.ReadUnitFile(unit, primary)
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
	refs := map[string]map[string]string{}
	for lang := range unit.Files {
		if lang == primary {
			continue
		}
		rawRef, rerr := core.ReadUnitFile(unit, lang)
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
		texts := map[string]string{}
		if i < len(primaryTexts) {
			texts[primary] = primaryTexts[i]
		}
		for lang, m := range refs {
			if tx, ok := m[id]; ok {
				texts[lang] = tx
			}
		}
		rows = append(rows, dto.TextRow{
			Index: i, Key: id, Name: id, Text: texts,
			Hash: hash.Texts(texts), Source: texts[primary],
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

// readPlatformCollection lê as unidades de (part, plataforma, variante) e
// devolve a Collection já com o prefixo de escopo no metadata.key.
func readPlatformCollection(part, platform, variant string) (dto.Collection, string, error) {
	p := parts.Get(part)
	plat := common.ParsePlatform(platform)
	roots := config.DataReadRootsFor(plat, part) // + common opcional
	units, _, err := text.ScanDataRoots(roots, p)
	if err != nil {
		return nil, "", err
	}
	byID := make(map[string]*core.TextUnit, len(units))
	for _, u := range units {
		byID[u.ID] = u
	}
	// Filelist da plataforma (quando o jogo está configurado): completa as
	// unidades que não foram extraídas para data/.
	if config.GameRootFor(part, platform) != "" {
		d := filelist.DiscoverPartForPlatform(p, plat)
		src := filelist.BuildSourceIndexFromIndexes(p, d.Indexes)
		for id := range src.Units {
			if _, ok := byID[id]; ok {
				continue
			}
			if u, uerr := filelist.ResolveFilelistTextUnitFrom(part, id, src, variant); uerr == nil {
				byID[id] = u
			}
		}
	}
	if len(byID) == 0 {
		return nil, "sem unidades de texto na plataforma", nil
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	coll := make(dto.Collection, len(ids))
	for _, id := range ids {
		entry, eerr := pristineEntryRows(part, byID[id])
		if eerr != nil || len(entry.Rows) == 0 {
			continue
		}
		entry.Metadata.Key = dto.WithVariantPrefix(part+"/"+entry.Metadata.ID, variant)
		coll[id] = entry
	}
	if len(coll) == 0 {
		return nil, "unidades sem linhas de texto", nil
	}
	return coll, "", nil
}

// writeMultiArtifact grava UMA Collection no formato pedido e devolve o
// caminho. platform é a plataforma real do escopo (ou "multi").
func writeMultiArtifact(format, platform string, qualifiers []string, coll dto.Collection, opts formatters.Options) (string, error) {
	if len(coll) == 0 {
		return "", fmt.Errorf("coleção vazia")
	}
	root, err := config.ExportsRoot()
	if err != nil {
		return "", err
	}
	langSuffix, lerr := formatters.LanguagePairSuffix(config.DefaultLanguage(), config.TargetLanguage())
	if lerr != nil {
		return "", lerr
	}
	opts.Platform = platform
	opts.RowKey = text.FF13RowKeyHookFor(platform)
	return formatters.ExportText(formatters.ExportTextRequest{
		Root: root,
		Name: formatters.ArtifactNameSpec{
			Base:       "text",
			LangSuffix: langSuffix,
			Qualifiers: qualifiers,
			Platform:   platform,
		},
		Format:     format,
		Collection: coll,
		Options:    opts,
	})
}

// ExportMultiText exporta a seleção multi. merge=false grava um artefato por
// escopo; merge=true junta tudo (e, com DedupePlatforms, reduz linhas
// portáveis a common).
func (s *ExportService) ExportMultiText(req MultiExportRequest) (MultiExportResult, error) {
	res := MultiExportResult{Files: []string{}, Scopes: []MultiExportScope{}, Warnings: []string{}}
	format, err := normalizeMultiFormat(req.Format)
	if err != nil {
		return res, err
	}
	partsSel := multiParts(req.Parts)
	platformsSel := multiPlatforms(req.Platforms)
	if len(partsSel) == 0 || len(platformsSel) == 0 {
		return res, fmt.Errorf("nenhuma seleção válida de part/plataforma")
	}

	type scope struct{ part, platform, variant string }
	var scopes []scope
	for _, part := range partsSel {
		for _, platform := range platformsSel {
			for _, variant := range multiVariants(part, req.Variants) {
				scopes = append(scopes, scope{part: part, platform: platform, variant: variant})
			}
		}
	}

	collections := map[scope]dto.Collection{}
	var skipReasons []string
	for _, sc := range scopes {
		coll, reason, rerr := readPlatformCollection(sc.part, sc.platform, sc.variant)
		out := MultiExportScope{Part: sc.part, Platform: sc.platform, Variant: sc.variant}
		switch {
		case rerr != nil:
			out.Error = rerr.Error()
			res.Scopes = append(res.Scopes, out)
		case len(coll) == 0:
			out.Skipped = 1
			out.Reason = reason
			res.Skipped++
			skipReasons = append(skipReasons, fmt.Sprintf("%s/%s/%s: %s", sc.part, sc.platform, sc.variant, reason))
			res.Scopes = append(res.Scopes, out)
		default:
			collections[sc] = coll
			out.Rows = collectionRows(coll)
			res.Rows += out.Rows
			res.Scopes = append(res.Scopes, out)
		}
	}
	if len(collections) == 0 {
		return res, fmt.Errorf("nenhuma combinação válida na seleção: %s", strings.Join(skipReasons, "; "))
	}

	if !req.Merge {
		for _, sc := range scopes {
			coll, ok := collections[sc]
			if !ok {
				continue
			}
			qualifiers := []string{sc.part}
			if sc.variant != "" {
				qualifiers = append(qualifiers, sc.variant)
			}
			file, werr := writeMultiArtifact(format, sc.platform, qualifiers, coll, ArtifactOptions(nil))
			if werr != nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s/%s: %v", sc.part, sc.platform, werr))
				continue
			}
			res.Files = append(res.Files, file)
			for i := range res.Scopes {
				if res.Scopes[i].Part == sc.part && res.Scopes[i].Platform == sc.platform && res.Scopes[i].Variant == sc.variant {
					res.Scopes[i].File = file
				}
			}
		}
		return res, nil
	}

	// merge=true: junta preservando a plataforma real de cada linha. As
	// chaves gtk1 são materializadas com o hook DA PLATAFORMA do escopo (a
	// ativa nunca é carimbada em linha de outra) antes do dedupe.
	merged := dto.Collection{}
	nameOpts := ArtifactOptions(nil)
	for _, sc := range scopes {
		coll, ok := collections[sc]
		if !ok {
			continue
		}
		hook := text.FF13RowKeyHookFor(sc.platform)
		for _, key := range coll.SortedKeys() {
			entry := coll[key]
			for i := range entry.Rows {
				locale := formatters.RowAnchorLocale(entry.Rows[i], nameOpts)
				gtk, kerr := hook(entry, entry.Rows[i], locale)
				if kerr != nil {
					return res, kerr
				}
				entry.Rows[i].Key = gtk
			}
			merged[sc.platform+"|"+sc.variant+"|"+key] = entry
		}
	}
	if err := mergedScopeProblem(merged); err != nil {
		return res, err
	}
	opts := ArtifactOptions(nil)
	opts.Platform = "multi"
	if req.DedupePlatforms {
		deduped, stats, warnings, derr := dedupeMergedCollection(merged, platformsSel, true)
		if derr != nil {
			return res, derr
		}
		merged = deduped
		res.Common = stats.Common
		res.Specific = stats.Specific
		res.ContentOnly = stats.ContentOnly
		res.Divergences = stats.Divergences
		res.Warnings = append(res.Warnings, warnings...)
	} else {
		for _, entry := range merged {
			res.Specific += len(entry.Rows)
		}
	}
	qualifier := strings.Join(partsSel, "-")
	if len(req.Variants) > 0 {
		qualifier += "_" + strings.Join(req.Variants, "-")
	}
	file, werr := writeMultiArtifact(format, "multi", []string{qualifier}, merged, opts)
	if werr != nil {
		return res, werr
	}
	res.Files = append(res.Files, file)
	res.Rows = collectionRows(merged)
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
// mantêm a plataforma real.
func dedupeMergedCollection(c dto.Collection, platforms []string, commonMode bool) (dto.Collection, multiDedupeStats, []string, error) {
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
		ek := kind + "|" + k.Path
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

// mergedScopeProblem valida que a mesma identidade (path/raw/order/locale/
// variant) não mistura jogo/versão/part no artefato unido: multi-plataforma é
// o único eixo permitido no merge.
func mergedScopeProblem(c dto.Collection) error {
	type id struct {
		path, raw, locale, variant string
		order                      uint64
	}
	seen := map[id]string{}
	for _, ek := range c.SortedKeys() {
		for _, row := range c[ek].Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				continue
			}
			key := id{path: k.Path, raw: k.Raw, locale: k.Locale, variant: k.Variant, order: k.Order}
			scope := strings.Join([]string{k.Title, k.Version, k.Part}, "|")
			if prev, ok := seen[key]; ok && prev != scope {
				return fmt.Errorf(
					"escopos incompatíveis no artefato multi: %s mistura %s e %s", k.Path, prev, scope)
			}
			seen[key] = scope
		}
	}
	return nil
}

// collectionRows conta as rows de uma Collection.
func collectionRows(c dto.Collection) int {
	n := 0
	for _, entry := range c {
		n += len(entry.Rows)
	}
	return n
}
