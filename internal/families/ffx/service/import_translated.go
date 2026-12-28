package services

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/uilog"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/fsutil"
	logging "ffresources/internal/shared/logging"
)

// Subpastas sob a raiz de tradução (TranslateLocation): textos em text/,
// imagens em images/ — o padrão é <game>/mods/translated.
const (
	TranslatedTextSubdir   = "text"
	TranslatedImagesSubdir = "images"
)

// TranslatedRoot devolve a raiz de tradução configurada no app
// (TranslateLocation, padrão <game>/mods/translated).
func TranslatedRoot(env *common.Env) string {
	if root := strings.TrimSpace(env.TranslatedRoot()); root != "" {
		return root
	}
	return common.DefaultTranslatedDir(filepath.Join(common.GetExecDir(), common.DirData))
}

// TranslatedTextRoot é a raiz de TEXTOS traduzidos: <TranslateLocation>/text.
func TranslatedTextRoot(env *common.Env) string {
	return filepath.Join(TranslatedRoot(env), TranslatedTextSubdir)
}

// TranslatedImagesRoot é a raiz de IMAGENS traduzidas:
// <TranslateLocation>/images.
func TranslatedImagesRoot(env *common.Env) string {
	return filepath.Join(TranslatedRoot(env), TranslatedImagesSubdir)
}

// walkTranslatedCandidates devolve os nomes dos artefatos do formato escolhido
// DIRETAMENTE em root. A varredura é RASA: subpastas são ignoradas. format
// vazio = nenhum formato escolhido (o lote não lê texto).
func walkTranslatedCandidates(root, format string) ([]string, error) {
	if format == "" {
		return nil, nil
	}
	artifacts, err := formatters.ListTextArtifacts(root)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(artifacts))
	for _, a := range artifacts {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(a.Rel)), ".")
		if ext == format {
			out = append(out, a.Rel)
		}
	}
	return out, nil
}

// detectTranslatedFormats conta os formatos presentes no TOPO de
// <TranslateLocation>/text. Subpastas são ignoradas.
func detectTranslatedFormats(env *common.Env) ([]dto.BulkTextFormat, error) {
	return formatters.DetectTextFormats(TranslatedTextRoot(env))
}

// EnsureTranslatedDirs garante <TranslateLocation>/text e
// <TranslateLocation>/images. É chamado SOMENTE nos cliques de import; o
// startup e as demais operações não criam essas pastas.
func EnsureTranslatedDirs(env *common.Env) error {
	return fsutil.EnsureDirs(TranslatedTextRoot(env), TranslatedImagesRoot(env))
}

type translatedArtifactCandidate struct {
	Name       string
	Path       string
	Collection dto.Collection
	Info       formatters.DocumentInfo
	ModTime    time.Time
}

type translatedRowCandidate struct {
	target  string
	name    string
	modTime time.Time
}

type translatedConflictKey struct {
	kind string
	id   string
}

type translatedConflict struct {
	count  int
	winner string
	loser  string
}

type translatedRowKey struct {
	kind string
	id   string
	row  string
}

func translatedPairMatches(info formatters.DocumentInfo) bool {
	return formatters.AliasSource(common.DefaultLocalization, info.SourceLang) &&
		formatters.AliasTarget(common.DefaultTargetLocalization, info.TargetLang)
}

func translatedPair(info formatters.DocumentInfo) string {
	return strings.ToUpper(info.SourceLang) + "→" + strings.ToUpper(info.TargetLang)
}

// bulkFormatList monta a lista legível dos formatos detectados.
func bulkFormatList(formats []dto.BulkTextFormat) string {
	names := make([]string, 0, len(formats))
	for _, f := range formats {
		names = append(names, strings.ToUpper(f.Format))
	}
	return strings.Join(names, ", ")
}

// candidateMatchesVersion diz se TODAS as entradas identificáveis do artefato
// pertencem à versão ativa (o mesmo VersionPathName usado no detectImportKind,
// que agrupa FFX+Eternal Calm e FFX-2+Last Mission). Artefato sem metadata
// válida não é filtrado aqui: o prepareImport devolve o erro específico.
func candidateMatchesVersion(c dto.Collection, active common.GameVersion) bool {
	for _, id := range c.SortedKeys() {
		key := strings.TrimSpace(c[id].Metadata.Key)
		if key == "" {
			continue
		}
		p, ok := dto.ParseKey(key)
		if !ok {
			continue
		}
		fv, err := common.ParseGameVersionStrict(p.Version)
		if err != nil {
			continue
		}
		if common.VersionPathName(fv) != common.VersionPathName(active) {
			return false
		}
	}
	return true
}

// filterCandidatesByVersion mantém só os artefatos da versão ativa e devolve
// quantos foram ignorados (as 4 versões compartilham a mesma pasta).
func filterCandidatesByVersion(candidates []translatedArtifactCandidate, active common.GameVersion) ([]translatedArtifactCandidate, int) {
	kept := candidates[:0]
	skipped := 0
	for _, candidate := range candidates {
		if !candidateMatchesVersion(candidate.Collection, active) {
			skipped++
			continue
		}
		kept = append(kept, candidate)
	}
	return kept, skipped
}

func translatedImportCandidates(env *common.Env, root string, files []string) ([]translatedArtifactCandidate, int, []string, []string, error) {
	candidates := make([]translatedArtifactCandidate, 0, len(files))
	ignoredPairs := map[string]int{}
	errs := make([]string, 0)
	for _, name := range files {
		path := filepath.Join(root, name)
		raw, err := common.ReadFile(path)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		format := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
		f, ok := formatters.Get(format)
		if !ok {
			errs = append(errs, fmt.Sprintf("%s: formato não suportado: %s", name, format))
			continue
		}
		c, info, err := formatters.UnmarshalInfo(f, raw, env.ArtifactOptions(nil))
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		info = common.LegacyArtifactInfo(info)
		if !translatedPairMatches(info) {
			ignoredPairs[translatedPair(info)]++
			continue
		}
		st, serr := os.Stat(path)
		if serr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", name, serr))
			continue
		}
		candidates = append(candidates, translatedArtifactCandidate{
			Name:       name,
			Path:       path,
			Collection: c,
			Info:       info,
			ModTime:    st.ModTime(),
		})
	}
	warnings := make([]string, 0, len(ignoredPairs))
	ignored := 0
	pairs := make([]string, 0, len(ignoredPairs))
	for pair := range ignoredPairs {
		pairs = append(pairs, pair)
	}
	sort.Strings(pairs)
	for _, pair := range pairs {
		warnings = append(warnings, fmt.Sprintf(
			"%d artefato(s) %s ignorado(s); configure o par ou re-exporte",
			ignoredPairs[pair], pair))
		ignored += ignoredPairs[pair]
	}
	return candidates, ignored, warnings, errs, nil
}

func translatedCandidateWins(a, b translatedRowCandidate) bool {
	if !a.modTime.Equal(b.modTime) {
		return a.modTime.After(b.modTime)
	}
	return strings.ToLower(a.name) < strings.ToLower(b.name)
}

func translatedConflictWarnings(version common.GameVersion, candidates []translatedArtifactCandidate, want map[string]bool) []string {
	rows := map[translatedRowKey]translatedRowCandidate{}
	conflicts := map[translatedConflictKey]*translatedConflict{}
	for _, candidate := range candidates {
		kind, err := detectImportKind(version, candidate.Collection)
		if err != nil {
			continue
		}
		if len(want) > 0 && !want[kind] {
			continue
		}
		for _, id := range candidate.Collection.SortedKeys() {
			for _, row := range candidate.Collection[id].Rows {
				target := importText(row)
				if target == "" {
					continue
				}
				key := translatedRowKey{kind: kind, id: id, row: binaryRowKey(row)}
				current := translatedRowCandidate{target: target, name: candidate.Name, modTime: candidate.ModTime}
				existing, ok := rows[key]
				if !ok {
					rows[key] = current
					continue
				}
				if existing.target == current.target {
					continue
				}
				winner, loser := existing, current
				if translatedCandidateWins(current, existing) {
					winner, loser = current, existing
					rows[key] = current
				}
				ck := translatedConflictKey{kind: kind, id: id}
				conflict := conflicts[ck]
				if conflict == nil {
					conflict = &translatedConflict{}
					conflicts[ck] = conflict
				}
				conflict.count++
				conflict.winner = winner.name
				conflict.loser = loser.name
			}
		}
	}
	keys := make([]translatedConflictKey, 0, len(conflicts))
	for key := range conflicts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].kind != keys[j].kind {
			return keys[i].kind < keys[j].kind
		}
		return keys[i].id < keys[j].id
	})
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		conflict := conflicts[key]
		out = append(out, fmt.Sprintf(
			"%s/%s: %d coordenada(s) divergentes entre artefatos do mesmo par; vencedor: %s, alternativa: %s",
			key.kind, key.id, conflict.count, conflict.winner, conflict.loser))
	}
	return out
}

func sortTranslatedCandidatesForApply(candidates []translatedArtifactCandidate) {
	sort.SliceStable(candidates, func(i, j int) bool {
		if !candidates[i].ModTime.Equal(candidates[j].ModTime) {
			return candidates[i].ModTime.Before(candidates[j].ModTime)
		}
		return strings.ToLower(candidates[i].Name) > strings.ToLower(candidates[j].Name)
	})
}

// PreviewImportTranslated varre <TranslateLocation>/text e monta o resumo do
// lote SEM aplicar nada — é o que alimenta o diálogo de confirmação.
// format vazio = nenhum formato escolhido: só detecta os formatos presentes.
func (s *MetadataService) PreviewImportTranslated(version common.GameVersion, kinds []string, format string) (batch dto.ImportBatch, retErr error) {
	env := s.env()
	s = s.forEnv(env)
	op := logging.StartLongOperation("text.import.batch.preview", textOperationFields(version, "batch", "translated", nil))
	defer func() { op.Finish(retErr, countsFromImportBatch(batch)) }()
	return s.importTranslatedBatch(env, version, kinds, format, false)
}

// ImportTranslated reexecuta o lote aplicando arquivo a arquivo. Um arquivo
// com erro global é pulado individualmente (o dos demais segue); um arquivo
// com problema em uma ENTRADA aplica as demais entradas e a problemática é
// ignorada. Falhas e avisos voltam agregados em batch.Errors.
// format vazio + formatos detectados = erro: a escolha é explícita.
func (s *MetadataService) ImportTranslated(version common.GameVersion, kinds []string, format string) (batch dto.ImportBatch, retErr error) {
	env := s.env()
	s = s.forEnv(env)
	op := logging.StartLongOperation("text.import.batch.apply", textOperationFields(version, "batch", "translated", nil))
	defer func() { op.Finish(retErr, countsFromImportBatch(batch)) }()
	return s.importTranslatedBatch(env, version, kinds, format, true)
}

func (s *MetadataService) importTranslatedBatch(env *common.Env, version common.GameVersion, kinds []string, format string, apply bool) (dto.ImportBatch, error) {
	root := TranslatedTextRoot(env)
	batch := dto.ImportBatch{
		Root:       root,
		Format:     format,
		SourceLang: common.DefaultLocalization,
		TargetLang: common.DefaultTargetLocalization,
		Errors:     []string{},
		Warnings:   []string{},
	}

	formats, ferr := detectTranslatedFormats(env)
	if ferr != nil {
		if apply {
			uilog.Error("Import", "lote translated/ falhou ao detectar formatos em %s: %v", root, ferr)
		}
		return batch, ferr
	}
	batch.AvailableFormats = formats
	if format == "" {
		if apply && len(formats) > 0 {
			return batch, fmt.Errorf("selecione o formato do texto (detectado: %s)", bulkFormatList(formats))
		}
		return batch, nil
	}

	files, err := walkTranslatedCandidates(root, format)
	if err != nil {
		if apply {
			uilog.Error("Import", "lote translated/ falhou ao varrer %s: %v", root, err)
		}
		return batch, err
	}

	want := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		if k = strings.ToLower(strings.TrimSpace(k)); k != "" {
			want[k] = true
		}
	}
	if len(want) == 0 {
		return batch, fmt.Errorf("nenhum kind pedido")
	}

	candidates, ignored, languageWarnings, candidateErrors, err := translatedImportCandidates(env, root, files)
	if err != nil {
		return batch, err
	}
	// A pasta é única para as 4 versões. Artefato de outra versão é pulado,
	// não é erro: ele simplesmente não pertence à aba ativa.
	candidates, skippedVersion := filterCandidatesByVersion(candidates, version)
	if skippedVersion > 0 {
		// Arquivo de outra versão é ignorado em silêncio: a pasta é
		// compartilhada pelas 4 versões e avisar poluiria o quadro de avisos
		// (o usuário está na aba certa para o lote dele).
		common.LogVerbose("%d artefato(s) de outra versão ignorado(s) na aba %s", skippedVersion, version.String())
	}
	sortTranslatedCandidatesForApply(candidates)
	batch.IgnoredLanguageFiles = ignored
	batch.Warnings = append(batch.Warnings, languageWarnings...)
	batch.Warnings = append(batch.Warnings, translatedConflictWarnings(version, candidates, want)...)
	batch.Errors = append(batch.Errors, candidateErrors...)

	if apply {
		uilog.Info("Import", "Iniciando import de %d arquivo(s) de um %s", len(candidates), format)
	}

	found := make(map[string]bool, len(want))
	for _, candidate := range candidates {
		name := candidate.Name
		// Expansão (Eternal Calm/Last Mission) compartilha a árvore do
		// jogo-pai; a aba do jogo-pai esconde o grupo exclusivo. Em vez de
		// uma enxurrada de "entrada não existe nesta versão", pula o
		// artefato inteiro com o aviso certo.
		if why := expansionSkipReason(version, candidate.Collection); why != "" {
			// Expansão na aba do jogo-pai: ignora o arquivo inteiro em
			// silêncio. O uso correto é a aba da expansão; avisar aqui só
			// polui o quadro (o lote pode varrer a pasta compartilhada).
			common.LogVerbose("%s ignorado: %s", name, why)
			continue
		}
		// O plano é montado AQUI, arquivo a arquivo: prepareImport mede
		// contra a store do momento, então o 2º arquivo precisa enxergar o
		// que o 1º acabou de gravar — um plano pré-montado para todos os
		// arquivos ficaria defasado e regravaria o que o anterior alterou.
		plan, perr := s.prepareImport(env, candidate.Path, version)
		if perr != nil {
			batch.Errors = append(batch.Errors, fmt.Sprintf("%s: %s", name, perr.Error()))
			if apply {
				uilog.File("Import", name, uilog.StatusFailed, perr.Error())
			}
			continue
		}
		if !want[plan.kind] {
			continue
		}
		found[plan.kind] = true
		batch.Files = append(batch.Files, name)
		batch.EntryCount += plan.summary.EntryCount
		batch.ChangedTexts += plan.summary.ChangedTexts
		for _, e := range plan.summary.Errors {
			batch.Errors = append(batch.Errors, fmt.Sprintf("%s: %s", name, e))
		}
		// Avisos de entrada (entrada inexistente/medida/limite): só aquela
		// entrada fica de fora — as demais entradas do arquivo importam.
		for _, w := range plan.summary.Warnings {
			batch.Warnings = append(batch.Warnings, fmt.Sprintf("%s: %s", name, w))
		}
		if n := len(plan.summary.Skipped); n > 0 {
			batch.Warnings = append(batch.Warnings,
				fmt.Sprintf("%s: %d linha(s) ignorada(s) — detalhes no log", name, n))
		}

		// Erros globais (dicionário macro) pulam o arquivo inteiro; sem
		// entrada mesclada não há o que aplicar.
		if len(plan.summary.Errors) > 0 {
			if apply {
				uilog.File("Import", name, uilog.StatusFailed, strings.Join(plan.summary.Errors, "; "))
			}
			continue
		}
		if !apply || len(plan.merged) == 0 {
			continue
		}

		// Linha por arquivo (padrão export)
		uilog.Info("Import", "%s: importando", name)

		// applyRecorded loga uma linha por binário com detalhe "importado de um <format>"
		sum, aerr := applyRecorded(env, version, "Import", "importado de um "+format, func() error {
			return s.applyTextCollection(plan.kind, version, plan.merged)
		})
		if aerr != nil {
			batch.Errors = append(batch.Errors, fmt.Sprintf("%s: %s", name, aerr.Error()))
			if apply {
				uilog.File(importAction, name, uilog.StatusFailed, aerr.Error())
			}
			continue
		}
		if sum.Written == 0 {
			uilog.File(importAction, name, uilog.StatusOk, "sem alteração — nenhum binário gravado")
		}
	}

	// Kinds pedidos sem arquivo nenhum não são erro (dá para marcar mais
	// kinds do que a pasta tem): entram só como achados, para o diálogo
	// mostrar o que de fato será importado.
	for k := range want {
		if found[k] {
			batch.Kinds = append(batch.Kinds, k)
		}
	}
	sort.Strings(batch.Kinds)
	sort.Strings(batch.Files)

	if apply {
		if len(batch.Errors) > 0 {
			uilog.Warn("Import", "lote translated/ concluído com %d erro(s) — %d texto(s) em %d arquivo(s)",
				len(batch.Errors), batch.ChangedTexts, len(batch.Files))
		} else {
			uilog.Success("Import", "lote translated/ concluído — %d texto(s) em %d arquivo(s)",
				batch.ChangedTexts, len(batch.Files))
		}
	}
	return batch, nil
}

// expansionSkipReason reconhece um artefato de EXPANSÃO que compartilha a
// árvore do jogo-pai: events de Eternal Calm (grupo sc) ou Last Mission
// (grupo lm). Na aba do jogo-pai esse grupo é escondido de propósito; o lote
// deve pular o artefato inteiro e dizer em qual aba importá-lo.
func expansionSkipReason(version common.GameVersion, c dto.Collection) string {
	if len(c) == 0 {
		return ""
	}
	allSc, allLm, events := true, true, true
	for _, id := range c.SortedKeys() {
		key := strings.ToLower(strings.TrimSpace(c[id].Metadata.Key))
		if !strings.Contains(key, "/event/") {
			events = false
			break
		}
		if !strings.Contains(key, "/event/obj_ps3/sc/") {
			allSc = false
		}
		if !strings.Contains(key, "/event/obj_ps3/lm/") {
			allLm = false
		}
	}
	if !events {
		return ""
	}
	switch {
	case version == common.GameVersionFFX && allSc:
		return "artefato do Eternal Calm (grupo sc); importe na aba Eternal Calm"
	case version == common.GameVersionFFX2 && allLm:
		return "artefato do Last Mission (grupo lm); importe na aba Last Mission"
	}
	return ""
}
