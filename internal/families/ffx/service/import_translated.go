package services

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	"ffresources/internal/platform/uilog"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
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
func TranslatedRoot() string {
	if svc := interactions.NewInteractionService(); svc != nil && svc.TranslateLocation != nil {
		if root := strings.TrimSpace(svc.TranslateLocation.GetTargetDirectory()); root != "" {
			return root
		}
	}
	return common.DefaultTranslatedDir(filepath.Join(common.GetExecDir(), common.DirData))
}

// TranslatedTextRoot é a raiz de TEXTOS traduzidos: <TranslateLocation>/text.
func TranslatedTextRoot() string {
	return filepath.Join(TranslatedRoot(), TranslatedTextSubdir)
}

// TranslatedImagesRoot é a raiz de IMAGENS traduzidas:
// <TranslateLocation>/images.
func TranslatedImagesRoot() string {
	return filepath.Join(TranslatedRoot(), TranslatedImagesSubdir)
}

// walkTranslatedCandidates varre root (recursivo) devolvendo os .json e
// .strings em ordem canônica, relativos a root. Raiz inexistente é lote
// vazio e não erro: o diretório pode ainda não ter sido criado.
func walkTranslatedCandidates(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d == nil || d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext != ".json" && ext != ".strings" {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return nil
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	sort.Strings(out)
	return out, nil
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

func translatedImportCandidates(root string, files []string) ([]translatedArtifactCandidate, int, []string, []string, error) {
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
		c, info, err := formatters.UnmarshalInfo(f, raw, common.ArtifactOptions(nil))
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
func (s *MetadataService) PreviewImportTranslated(version common.GameVersion, kinds []string) (batch dto.ImportBatch, retErr error) {
	op := logging.StartLongOperation("text.import.batch.preview", textOperationFields(version, "batch", "translated", nil))
	defer func() { op.Finish(retErr, countsFromImportBatch(batch)) }()
	return s.importTranslatedBatch(version, kinds, false)
}

// ImportTranslated reexecuta o lote aplicando arquivo a arquivo. Um arquivo
// com erro global é pulado individualmente (o dos demais segue); um arquivo
// com problema em uma ENTRADA aplica as demais entradas e a problemática é
// ignorada. Falhas e avisos voltam agregados em batch.Errors.
func (s *MetadataService) ImportTranslated(version common.GameVersion, kinds []string) (batch dto.ImportBatch, retErr error) {
	op := logging.StartLongOperation("text.import.batch.apply", textOperationFields(version, "batch", "translated", nil))
	defer func() { op.Finish(retErr, countsFromImportBatch(batch)) }()
	return s.importTranslatedBatch(version, kinds, true)
}

func (s *MetadataService) importTranslatedBatch(version common.GameVersion, kinds []string, apply bool) (dto.ImportBatch, error) {
	root := TranslatedTextRoot()
	batch := dto.ImportBatch{
		Root:       root,
		SourceLang: common.DefaultLocalization,
		TargetLang: common.DefaultTargetLocalization,
		Errors:     []string{},
		Warnings:   []string{},
	}

	files, err := walkTranslatedCandidates(root)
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

	candidates, ignored, languageWarnings, candidateErrors, err := translatedImportCandidates(root, files)
	if err != nil {
		return batch, err
	}
	sortTranslatedCandidatesForApply(candidates)
	batch.IgnoredLanguageFiles = ignored
	batch.Warnings = append(batch.Warnings, languageWarnings...)
	batch.Warnings = append(batch.Warnings, translatedConflictWarnings(version, candidates, want)...)
	batch.Errors = append(batch.Errors, candidateErrors...)

	if apply {
		format := "json"
		if len(candidates) > 0 && strings.HasSuffix(strings.ToLower(candidates[0].Name), ".strings") {
			format = "strings"
		}
		uilog.Info("Import", "Iniciando import de %d arquivo(s) de um %s", len(candidates), format)
	}

	found := make(map[string]bool, len(want))
	for _, candidate := range candidates {
		name := candidate.Name
		// O plano é montado AQUI, arquivo a arquivo: prepareImport mede
		// contra a store do momento, então o 2º arquivo precisa enxergar o
		// que o 1º acabou de gravar — um plano pré-montado para todos os
		// arquivos ficaria defasado e regravaria o que o anterior alterou.
		plan, perr := s.prepareImport(candidate.Path, version)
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

		// Detectar formato do primeiro arquivo (todos têm mesmo formato no lote)
		format := detectImportFormat(name)

		// Linha por arquivo (padrão export)
		uilog.Info("Import", "%s: importando", name)

		// applyRecorded loga uma linha por binário com detalhe "importado de um <format>"
		sum, aerr := applyRecorded(version, "Import", "importado de um "+format, func() error {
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
