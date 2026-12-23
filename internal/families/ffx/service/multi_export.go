package services

// EXPORT MULTI do FFX: lê a mesma árvore de texto em VÁRIAS versões×plataformas
// e grava um artefato por escopo ou um único artefato multi. A chave é gtk1 v4
// (common.TextRowKey) carimbada com a plataforma REAL do escopo e o
// PlatformDedupe (modo common) reduz linhas portáveis a "common".
//
// O FFX não tem parts nem variantes de áudio: Part e Variant ficam vazios (o
// variant só aparece se a Metadata.Key o trouxer). As versões ffx/eternalcalm
// dividem a árvore ffx e ffx2/lastmiss a ffx2, mas cada uma é um escopo gtk1
// próprio (version).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/progress"
	"ffresources/internal/shared/textkey"
)

// MultiExportRequest é a seleção do export multi. Campos vazios = todos os
// disponíveis/configurados.
type MultiExportRequest struct {
	Versions        []string `json:"versions,omitempty"`
	Platforms       []string `json:"platforms,omitempty"`
	Format          string   `json:"format,omitempty"`
	Merge           bool     `json:"merge,omitempty"`
	DedupePlatforms bool     `json:"dedupe_platforms,omitempty"`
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

// ExportMultiText exporta a seleção multi de texto do FFX. merge=false grava
// um artefato por escopo; merge=true junta tudo (e, com DedupePlatforms,
// reduz linhas portáveis a common).
func (s *MetadataService) ExportMultiText(req MultiExportRequest) (MultiExportResult, error) {
	res := MultiExportResult{
		Files: []string{}, Scopes: []MultiExportScope{}, Warnings: []string{},
	}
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

	var cfg interactions.IAppConfig
	if svc := interactions.NewInteractionService(); svc != nil {
		cfg = svc.FFXAppConfig()
	}

	collections := map[multiScopeKey]dto.Collection{}
	var skipReasons []string
	var scopes []multiScopeKey
	for _, version := range versions {
		for _, platform := range platforms {
			sc := multiScopeKey{version: version, platform: platform}
			scopes = append(scopes, sc)
			out := MultiExportScope{Version: version.String(), Platform: platform.String()}
			coll, reason, rerr := s.readMultiScope(cfg, version, platform)
			switch {
			case rerr != nil:
				out.Error = rerr.Error()
				res.Scopes = append(res.Scopes, out)
			case len(coll) == 0:
				out.Skipped = 1
				out.Reason = reason
				res.Skipped++
				skipReasons = append(skipReasons, fmt.Sprintf("%s/%s: %s", version, platform, reason))
				res.Scopes = append(res.Scopes, out)
			default:
				collections[sc] = coll
				out.Rows = collectionRows(coll)
				res.Rows += out.Rows
				res.Scopes = append(res.Scopes, out)
			}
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
			file, werr := s.writeMultiExportArtifact(format, sc.platform.String(),
				[]string{sc.version.String()}, coll, common.TextArtifactOptions(sc.version, nil))
			if werr != nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s/%s: %v", sc.version, sc.platform, werr))
				continue
			}
			res.Files = append(res.Files, file)
			for i := range res.Scopes {
				if res.Scopes[i].Version == sc.version.String() && res.Scopes[i].Platform == sc.platform.String() {
					res.Scopes[i].File = file
				}
			}
		}
		return res, nil
	}

	// merge=true: junta preservando a plataforma real de cada linha (as chaves
	// já foram carimbadas no escopo, nunca com a ativa de outra plataforma).
	merged := dto.Collection{}
	metaByPath := map[string]dto.Metadata{}
	for _, sc := range scopes {
		coll, ok := collections[sc]
		if !ok {
			continue
		}
		for _, id := range coll.SortedKeys() {
			entry := coll[id]
			if entry.Metadata.Key != "" {
				if _, ok := metaByPath[entry.Metadata.Key]; !ok {
					metaByPath[entry.Metadata.Key] = entry.Metadata
				}
			}
			merged[sc.platform.String()+"|"+sc.version.String()+"|"+id] = entry
		}
	}
	if err := mergedScopeProblem(merged); err != nil {
		return res, err
	}

	opts := common.TextArtifactOptions(common.GameVersionFFX, nil)
	opts.Platform = platformMulti
	if req.DedupePlatforms {
		deduped, stats, warnings, derr := dedupeMergedCollection(merged, platforms, metaByPath, true)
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

	qualifiers := make([]string, 0, len(versions))
	for _, v := range versions {
		qualifiers = append(qualifiers, v.String())
	}
	file, werr := s.writeMultiExportArtifact(format, platformMulti, qualifiers, merged, opts)
	if werr != nil {
		return res, werr
	}
	res.Files = append(res.Files, file)
	res.Rows = collectionRows(merged)
	return res, nil
}

// platformMulti é a plataforma do metadata de um artefato multi (documento
// que mistura plataformas; nunca uma única carimbada).
const platformMulti = "multi"

// readMultiScope lê TODO o texto de (versão, plataforma) na árvore daquela
// plataforma e devolve a Collection com as chaves gtk1 já carimbadas.
func (s *MetadataService) readMultiScope(cfg interactions.IAppConfig, version common.GameVersion, platform common.Platform) (dto.Collection, string, error) {
	root, cleanup, reason := multiPlatformRoot(cfg, platform)
	if root == "" {
		return nil, reason, nil
	}
	defer cleanup()

	restore := enterMultiScope(root, platform, version)
	defer restore()

	if err := ensureVersionReady(version); err != nil {
		return nil, "", err
	}
	_ = s.ensureAllEventsLoaded(version)

	out := dto.Collection{}
	var kindErrors []string
	for _, kind := range searchKindsFor(version) {
		c, err := s.collectionFromSource(kind, version, nil, originalSource, progress.Nop())
		if err != nil {
			kindErrors = append(kindErrors, fmt.Sprintf("%s: %v", kind, err))
			continue
		}
		for id, entry := range c {
			if prev, ok := out[id]; ok {
				if prev.Metadata.Key != entry.Metadata.Key {
					return nil, "", fmt.Errorf("id %q colide entre %q e %q",
						id, prev.Metadata.Key, entry.Metadata.Key)
				}
				entry.Rows = append(prev.Rows, entry.Rows...)
				dto.SortRows(entry.Rows)
			}
			out[id] = entry
		}
	}
	if len(out) == 0 {
		if len(kindErrors) > 0 {
			return nil, strings.Join(kindErrors, "; "), nil
		}
		return nil, "sem texto na árvore", nil
	}
	if err := stampMultiScopeKeys(out, version, platform); err != nil {
		return nil, "", err
	}
	return out, "", nil
}

// enterMultiScope troca os globals para a árvore do escopo (plataforma/versão
// reais) e devolve a restauração. O estado derivado da árvore é invalidado nos
// dois sentidos para a leitura não herdar cache de outra plataforma.
func enterMultiScope(root string, platform common.Platform, version common.GameVersion) func() {
	prevRoot := common.GameFilesRoot
	prevPlatform := common.CurrentPlatform()
	prevVersion := common.CurrentGameVersion()
	prevDisableMods := common.DisableMods

	common.SetCurrentPlatform(platform)
	common.SetGameFilesRoot(root)
	common.SetCurrentGameVersion(version)
	common.DisableMods = true
	common.ReopenPsarcForRoot(root, version)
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

// multiPlatformRoot resolve a árvore de texto da plataforma: a pasta
// configurada (NSW prioriza o dump do romfs) ou, se ela for um container/dump,
// uma extração temporária só do texto servível.
func multiPlatformRoot(cfg interactions.IAppConfig, platform common.Platform) (root string, cleanup func(), reason string) {
	cleanup = func() {}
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
		return "", cleanup, "fonte não configurada"
	}
	root = common.EffectiveRoot(configured, platform)
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		return "", cleanup, fmt.Sprintf("fonte inexistente: %s", root)
	}
	if isGameTreeDir(root) {
		return root, cleanup, ""
	}
	dir, why := materializeTextTree(platform, root)
	if dir == "" {
		return "", cleanup, why
	}
	return dir, func() { _ = os.RemoveAll(dir) }, ""
}

// materializeTextTree extrai só os arquivos de texto servíveis de um
// container/dump para um diretório temporário (leitura pura da fonte).
func materializeTextTree(platform common.Platform, root string) (string, string) {
	ix, err := populate.BuildIndex(platform, []string{root}, []string{root})
	if err != nil {
		return "", fmt.Sprintf("sem índice de textos: %v", err)
	}
	defer ix.Close()
	dir, err := os.MkdirTemp("", "ffx-multi-")
	if err != nil {
		return "", err.Error()
	}
	keys := ix.Keys()
	sort.Strings(keys)
	written := 0
	for _, rel := range keys {
		if !IsServableRel(rel) || strings.HasSuffix(strings.ToLower(rel), ".dds.phyre") {
			continue
		}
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
	}
	if written == 0 {
		_ = os.RemoveAll(dir)
		return "", "sem textos servíveis no container"
	}
	return dir, ""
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
// caminho. platform é a plataforma real do escopo (ou "multi").
func (s *MetadataService) writeMultiExportArtifact(format, platform string, qualifiers []string, coll dto.Collection, opts formatters.Options) (string, error) {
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

// multiDedupeStats são as contagens do merge com common.
type multiDedupeStats struct {
	Common      int
	Specific    int
	ContentOnly int
	Divergences int
}

// dedupeMergedCollection aplica o PlatformDedupe (modo common quando common é
// true) por (title, version, locale) e remonta a Collection: linhas portáveis
// viram UMA row com platform common; específicas, ContentOnly e divergências
// mantêm a plataforma real.
func dedupeMergedCollection(c dto.Collection, platforms []common.Platform, metaByPath map[string]dto.Metadata, commonMode bool) (dto.Collection, multiDedupeStats, []string, error) {
	var st multiDedupeStats
	var warnings []string
	names := make([]string, 0, len(platforms))
	for _, p := range platforms {
		names = append(names, p.String())
	}
	if len(names) == 0 {
		return c, st, warnings, nil
	}

	type scope struct{ title, version, locale string }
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
		if entry.Metadata.Key == "" {
			meta := metaByPath[k.Path]
			meta.Key = k.Path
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
