package formatters

// Separar/Unir artefato avulso: reestruturação sobre o mesmo DTO do
// conversor, sem trocar de formato nem tocar no jogo.
//
//   - Separar: 1 artefato _all -> um artefato por arquivo interno, numa
//     SUBPASTA ao lado da entrada (<pasta>/<stem da entrada>/).
//   - Unir: N artefatos por arquivo interno -> um único _all (na pasta
//     pai da subpasta de separação, quando é o caso).
//
// Versão de escrita (a política é das ferramentas avulsas, nunca do
// export): manter a da entrada — v2 sai v2, v3 sai v3 — ou subir para a
// mais recente quando SplitJoinParams.Upgrade está ligado. A única
// exceção é o v1, que não tem gravador em nenhum formato e sobe para a
// atual com aviso no preview. Nunca há downgrade.
//
// O dedup é por ARQUIVO DE SAÍDA (a tabela de repetições é do marshal):
// unir+dedup colapsa repetições entre os arquivos de origem; separar+
// dedup só dentro de cada arquivo separado — ref cruzando arquivos não
// resolveria na leitura.
//
// A guarda de app (Options.ArtifactKeyPrefixes) roda no probe: item
// incompatível é ignorado com status próprio e nada grava — no unir, os
// compatíveis seguem e o incompatível fica só listado no preview.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/shared/dto"
)

// Status de item/saída do separar/unir (plano e execução compartilham o
// vocabulário, como no lote do conversor).
const (
	SplitItemReady        = "ready"
	SplitItemAlready      = "already"
	SplitItemWritten      = "written"
	SplitItemError        = "error"
	SplitItemIncompatible = "incompatible"

	JoinStatusReady        = "ready"
	JoinStatusAlready      = "already"
	JoinStatusWritten      = "written"
	JoinStatusConflict     = "conflict"
	JoinStatusBlocked      = "blocked"
	JoinStatusError        = "error"
	JoinInputDuplicate     = "duplicate"
	joinDetailMaxConflicts = 5
)

// SplitJoinParams são as escolhas da operação. SingularBase/PluralBase
// traduzem a base do nome canônico entre o escopo bulk e o de entrada
// (o chamador conhece o jogo: FFX "events" <-> "event"; nil = a própria).
type SplitJoinParams struct {
	// Upgrade grava tudo na gramática atual; desligado mantém a versão
	// da entrada (v1 sobe mesmo assim — ver KeepVersion).
	Upgrade bool
	// SingularBase traduz a base bulk para o nome por entrada.
	SingularBase func(base string) string
	// PluralBase traduz a base por entrada de volta para o bulk.
	PluralBase func(base string) string
}

func (p SplitJoinParams) requestedWriteVersion() int {
	if p.Upgrade {
		return ConvertVersion
	}
	return 0
}

// ---- Separar ------------------------------------------------------------

// SplitOutputItem é o plano de UM arquivo separado (uma entrada do _all).
type SplitOutputItem struct {
	EntryID     string `json:"entry_id"`
	Path        string `json:"path"`
	Rows        int    `json:"rows"`
	Status      string `json:"status"` // ready | already | written | error
	Overwritten bool   `json:"overwritten,omitempty"`
	Error       string `json:"error,omitempty"`
}

// SplitItem é o plano de UM artefato de entrada do separar.
type SplitItem struct {
	Input       string            `json:"input"`
	OutputDir   string            `json:"output_dir"`
	FromFormat  string            `json:"from_format"`
	FromVersion int               `json:"from_version"`
	ToVersion   int               `json:"to_version"`
	Platform    string            `json:"platform,omitempty"`
	Status      string            `json:"status"` // ready | already | error | incompatible
	Entries     int               `json:"entries"`
	Rows        int               `json:"rows"`
	Outputs     []SplitOutputItem `json:"outputs,omitempty"`
	Warnings    []string          `json:"warnings"`
	Error       string            `json:"error,omitempty"`
	Detail      string            `json:"detail,omitempty"`
}

// SplitPlan é o sumário do separar ANTES de gravar.
type SplitPlan struct {
	Items []SplitItem `json:"items"`
}

// splitWork é um item com o DTO em memória para a escrita.
type splitWork struct {
	item       SplitItem
	collection dto.Collection
	opts       Options
	toVersion  int
}

// ProbeSplitArtifacts planeja o separar sem gravar nada.
func ProbeSplitArtifacts(paths []string, opts Options, params SplitJoinParams) (SplitPlan, error) {
	works, err := probeSplitArtifacts(paths, opts, params)
	if err != nil {
		return SplitPlan{}, err
	}
	out := SplitPlan{}
	for _, w := range works {
		out.Items = append(out.Items, w.item)
	}
	return out, nil
}

// SplitArtifacts executa o separar: reprobe por dentro (o arquivo pode
// ter mudado desde o preview) e grava cada saída pronta. Com
// overwrite=false, saídas existentes viram erro individual.
func SplitArtifacts(paths []string, opts Options, params SplitJoinParams, overwrite bool) (SplitPlan, error) {
	works, err := probeSplitArtifacts(paths, opts, params)
	if err != nil {
		return SplitPlan{}, err
	}
	out := SplitPlan{}
	for _, w := range works {
		item := w.item
		if item.Status == SplitItemReady {
			for i := range item.Outputs {
				o := &item.Outputs[i]
				if o.Status != SplitItemReady {
					continue
				}
				if o.Overwritten && !overwrite {
					o.Status = SplitItemError
					o.Error = fmt.Sprintf("%s: %s", ErrConvertOutputExists.Error(), o.Path)
					continue
				}
				sub := dto.Collection{o.EntryID: w.collection[o.EntryID]}
				wopts := w.opts
				wopts.WriteVersion = w.toVersion
				tf, _ := Get(item.FromFormat)
				if _, werr := NewWriter(tf, sub, o.Path, wopts).Write(); werr != nil {
					o.Status = SplitItemError
					o.Error = werr.Error()
				} else {
					o.Status = SplitItemWritten
				}
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func probeSplitArtifacts(paths []string, opts Options, params SplitJoinParams) ([]splitWork, error) {
	uniq, err := dedupePaths(paths)
	if err != nil {
		return nil, err
	}
	works := make([]splitWork, 0, len(uniq))
	for _, p := range uniq {
		works = append(works, probeSplitOne(p, opts, params))
	}
	sort.SliceStable(works, func(a, b int) bool {
		return convertPathKey(works[a].item.Input) < convertPathKey(works[b].item.Input)
	})
	return works, nil
}

func probeSplitOne(path string, opts Options, params SplitJoinParams) splitWork {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	dir := filepath.Dir(path)
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	item := SplitItem{
		Input:      path,
		OutputDir:  filepath.Join(dir, stem),
		FromFormat: ext,
		Warnings:   []string{},
	}
	pa, err := probeArtifact(path, ext, opts)
	if err != nil {
		item.Status = SplitItemError
		item.Error = err.Error()
		if pa.plan.FromFormat != "" {
			item.FromFormat = pa.plan.FromFormat
			item.FromVersion = pa.plan.FromVersion
		}
		return splitWork{item: item}
	}
	item.FromFormat = pa.plan.FromFormat
	item.FromVersion = pa.plan.FromVersion
	item.Platform = pa.plan.Platform
	item.Entries = pa.plan.Entries
	item.Rows = pa.plan.Rows
	item.Warnings = append(item.Warnings, splitJoinWarnings(pa.plan.Warnings)...)
	item.ToVersion = OutputVersion(pa.plan.FromVersion, params.requestedWriteVersion())
	if pa.incompatible {
		item.Status = SplitItemIncompatible
		item.Detail = "artefato de outro app: ignorado"
		return splitWork{item: item}
	}
	if pa.plan.FromVersion <= 1 && !params.Upgrade {
		item.Warnings = append(item.Warnings,
			fmt.Sprintf("origem v1 sem gravador: as saídas serão gravadas como v%d", item.ToVersion))
	}
	if sp, ok := Get(ext); ok {
		for _, id := range pa.collection.SortedKeys() {
			entry := pa.collection[id]
			outPath := filepath.Join(item.OutputDir, splitFileName(stem, id, sp.Extension(), params))
			o := SplitOutputItem{EntryID: id, Path: outPath, Rows: len(entry.Rows), Status: SplitItemReady}
			if _, statErr := os.Stat(outPath); statErr == nil {
				o.Overwritten = true
				if existingSplitOutput(outPath, ext, pa, id) {
					o.Status = SplitItemAlready
					o.Overwritten = false
				}
			}
			item.Outputs = append(item.Outputs, o)
		}
	}
	item.Status = SplitItemReady
	allAlready := len(item.Outputs) > 0
	for _, o := range item.Outputs {
		if o.Status != SplitItemAlready {
			allAlready = false
			break
		}
	}
	if allAlready {
		item.Status = SplitItemAlready
	}
	return splitWork{item: item, collection: pa.collection, opts: pa.opts, toVersion: item.ToVersion}
}

// existingSplitOutput diz se o arquivo já separado contém exatamente
// esta entrada (mesma assinatura de conteúdo da sub-Collection).
func existingSplitOutput(path, ext string, pa probedArtifact, id string) bool {
	existing, err := probeArtifact(path, ext, pa.opts)
	if err != nil || existing.incompatible {
		return false
	}
	sub := dto.Collection{id: pa.collection[id]}
	return collectionSignature(sub, pa.opts) == existing.signature
}

// ---- Unir ---------------------------------------------------------------

// JoinInputItem é o desfecho de UM arquivo de origem na união.
type JoinInputItem struct {
	Input       string `json:"input"`
	FromFormat  string `json:"from_format"`
	FromVersion int    `json:"from_version"`
	Status      string `json:"status"` // ready | duplicate | conflict | incompatible | error
	Entries     int    `json:"entries"`
	Rows        int    `json:"rows"`
	Error       string `json:"error,omitempty"`
	Detail      string `json:"detail,omitempty"`
}

// JoinPlan é o plano da união: N origens -> um artefato _all.
// O mesmo tipo carrega o resultado (status vira written/already).
type JoinPlan struct {
	Output       string          `json:"output"`
	Format       string          `json:"format"`
	FromVersions []int           `json:"from_versions,omitempty"`
	ToVersion    int             `json:"to_version"`
	Status       string          `json:"status"` // ready | already | written | conflict | blocked | error
	Entries      int             `json:"entries"`
	Rows         int             `json:"rows"`
	Inputs       []JoinInputItem `json:"inputs"`
	Warnings     []string        `json:"warnings"`
	Overwritten  bool            `json:"overwritten,omitempty"`
	Detail       string          `json:"detail,omitempty"`
}

type joinWork struct {
	plan      JoinPlan
	merged    dto.Collection
	opts      Options
	toVersion int
	format    string
}

// ProbeJoinArtifacts planeja a união sem gravar nada. outputName vazio
// deriva o nome _all das origens; preenchido é o nome de arquivo
// escolhido (a extensão do formato é aplicada).
func ProbeJoinArtifacts(paths []string, opts Options, params SplitJoinParams, outputName string) (JoinPlan, error) {
	w, err := probeJoinArtifacts(paths, opts, params, outputName)
	if err != nil {
		return JoinPlan{}, err
	}
	return w.plan, nil
}

// JoinArtifacts executa a união: reprobe por dentro e grava o _all.
func JoinArtifacts(paths []string, opts Options, params SplitJoinParams, outputName string, overwrite bool) (JoinPlan, error) {
	w, err := probeJoinArtifacts(paths, opts, params, outputName)
	if err != nil {
		return w.plan, err
	}
	plan := w.plan
	if plan.Status == JoinStatusReady {
		if plan.Overwritten && !overwrite {
			plan.Status = JoinStatusError
			plan.Detail = fmt.Sprintf("%s: %s", ErrConvertOutputExists.Error(), plan.Output)
		} else {
			wopts := w.opts
			wopts.WriteVersion = w.toVersion
			tf, _ := Get(w.format)
			if _, werr := NewWriter(tf, w.merged, plan.Output, wopts).Write(); werr != nil {
				plan.Status = JoinStatusError
				plan.Detail = werr.Error()
			} else {
				plan.Status = JoinStatusWritten
			}
		}
	}
	return plan, nil
}

func probeJoinArtifacts(paths []string, opts Options, params SplitJoinParams, outputName string) (joinWork, error) {
	uniq, err := dedupePaths(paths)
	if err != nil {
		return joinWork{}, err
	}
	plan := JoinPlan{Warnings: []string{}, Status: JoinStatusBlocked}
	var usable []joinProbed
	versionsSeen := map[int]bool{}
	anyV1 := false
	for _, p := range uniq {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), ".")
		in := JoinInputItem{Input: p, FromFormat: ext, Status: SplitItemReady}
		idx := len(plan.Inputs)
		plan.Inputs = append(plan.Inputs, in)
		pa, perr := probeArtifact(p, ext, opts)
		if perr != nil {
			plan.Inputs[idx].Status = SplitItemError
			plan.Inputs[idx].Error = perr.Error()
			if pa.plan.FromFormat != "" {
				plan.Inputs[idx].FromFormat = pa.plan.FromFormat
				plan.Inputs[idx].FromVersion = pa.plan.FromVersion
			}
			continue
		}
		plan.Inputs[idx].FromFormat = pa.plan.FromFormat
		plan.Inputs[idx].FromVersion = pa.plan.FromVersion
		plan.Inputs[idx].Entries = pa.plan.Entries
		plan.Inputs[idx].Rows = pa.plan.Rows
		versionsSeen[pa.plan.FromVersion] = true
		if pa.plan.FromVersion <= 1 {
			anyV1 = true
		}
		if pa.incompatible {
			plan.Inputs[idx].Status = SplitItemIncompatible
			plan.Inputs[idx].Detail = "artefato de outro app: ignorado"
			continue
		}
		usable = append(usable, joinProbed{pa: pa, index: idx})
	}
	for v := range versionsSeen {
		plan.FromVersions = append(plan.FromVersions, v)
	}
	sort.Ints(plan.FromVersions)

	if len(usable) == 0 {
		plan.Detail = "nenhum artefato compatível selecionado"
		return joinWork{plan: plan}, nil
	}
	// Formato e par de idiomas únicos entre os compatíveis.
	format := usable[0].pa.plan.FromFormat
	for _, u := range usable[1:] {
		if u.pa.plan.FromFormat != format {
			plan.Detail = fmt.Sprintf("formatos de entrada mistos: %s e %s", format, u.pa.plan.FromFormat)
			return joinWork{plan: plan}, nil
		}
		if u.pa.plan.SourceLang != usable[0].pa.plan.SourceLang || u.pa.plan.TargetLang != usable[0].pa.plan.TargetLang {
			plan.Detail = fmt.Sprintf("pares de idiomas diferentes: %s→%s e %s→%s",
				usable[0].pa.plan.SourceLang, usable[0].pa.plan.TargetLang,
				u.pa.plan.SourceLang, u.pa.plan.TargetLang)
			return joinWork{plan: plan}, nil
		}
	}
	// Variantes de áudio diferentes não se misturam num _all só: na
	// origem o texto é o mesmo (cópias exatas entre variantes), então
	// sem este bloqueio o merge trataria u+c como duplicata/conflito
	// genérico e perderia a proveniência em silêncio.
	{
		seen := map[string]bool{}
		for _, u := range usable {
			for _, v := range CollectionVariants(u.pa.collection) {
				seen[v] = true
			}
		}
		if len(seen) > 1 {
			vs := make([]string, 0, len(seen))
			for v := range seen {
				vs = append(vs, v)
			}
			sort.Strings(vs)
			plan.Detail = fmt.Sprintf("artefatos de variantes diferentes (%s) não se unem", strings.Join(vs, ", "))
			return joinWork{plan: plan}, nil
		}
	}
	warnings := []string{}
	seenWarnings := map[string]bool{}
	for _, u := range usable {
		for _, w := range splitJoinWarnings(u.pa.plan.Warnings) {
			if !seenWarnings[w] {
				seenWarnings[w] = true
				warnings = append(warnings, w)
			}
		}
	}
	// Versão de saída: manter exige versões efetivas iguais.
	effective := map[int]bool{}
	maxVersion := 0
	for _, u := range usable {
		eff := OutputVersion(u.pa.plan.FromVersion, params.requestedWriteVersion())
		effective[eff] = true
		if eff > maxVersion {
			maxVersion = eff
		}
	}
	toVersion := maxVersion
	if !params.Upgrade && len(effective) > 1 {
		plan.Detail = fmt.Sprintf("versões de entrada mistas (%s): marque atualizar para v%d ou separe por versão",
			joinVersions(plan.FromVersions), ConvertVersion)
		return joinWork{plan: plan}, nil
	}
	if anyV1 && !params.Upgrade {
		warnings = append(warnings,
			fmt.Sprintf("há artefato(s) v1 sem gravador: a união será gravada como v%d", toVersion))
	}
	plan.Warnings = warnings
	plan.Format = format
	plan.ToVersion = toVersion

	// Mescla: entrada repetida idêntica é duplicata; divergente é
	// conflito e bloqueia a gravação inteira (a saída é um arquivo só).
	merged := dto.Collection{}
	sigByEntry := map[string]string{}
	var conflicts []string
	for _, u := range usable {
		for _, id := range u.pa.collection.SortedKeys() {
			entry := u.pa.collection[id]
			sig := collectionSignature(dto.Collection{id: entry}, u.pa.opts)
			_, exists := merged[id]
			if !exists {
				merged[id] = entry
				sigByEntry[id] = sig
				continue
			}
			if sig == sigByEntry[id] {
				plan.Inputs[u.index].Detail = appendDetail(plan.Inputs[u.index].Detail,
					fmt.Sprintf("entrada %s já veio de outro arquivo com o mesmo conteúdo", id))
				plan.Inputs[u.index].Status = JoinInputDuplicate
				continue
			}
			plan.Inputs[u.index].Status = JoinStatusConflict
			plan.Inputs[u.index].Detail = appendDetail(plan.Inputs[u.index].Detail,
				fmt.Sprintf("entrada %s com conteúdo diferente do já mesclado", id))
			conflicts = append(conflicts, fmt.Sprintf("%s (em %s)", id, filepath.Base(plan.Inputs[u.index].Input)))
		}
	}
	plan.Entries = len(merged)
	for _, e := range merged {
		plan.Rows += len(e.Rows)
	}
	if len(conflicts) > 0 {
		sort.Strings(conflicts)
		shown := conflicts
		if len(shown) > joinDetailMaxConflicts {
			shown = shown[:joinDetailMaxConflicts]
		}
		plan.Status = JoinStatusConflict
		plan.Detail = "entradas com conteúdo divergente: " + strings.Join(shown, ", ")
		if len(conflicts) > joinDetailMaxConflicts {
			plan.Detail += fmt.Sprintf(" … e mais %d", len(conflicts)-joinDetailMaxConflicts)
		}
		plan.Output = joinOutputPath(usable, format, outputName, params)
		return joinWork{plan: plan, merged: merged, opts: usable[0].pa.opts, toVersion: toVersion, format: format}, nil
	}

	plan.Output = joinOutputPath(usable, format, outputName, params)
	plan.Status = JoinStatusReady
	if _, statErr := os.Stat(plan.Output); statErr == nil {
		plan.Overwritten = true
		if existing, perr := probeArtifact(plan.Output, format, usable[0].pa.opts); perr == nil && !existing.incompatible {
			if collectionSignature(merged, usable[0].pa.opts) == existing.signature {
				plan.Status = JoinStatusAlready
				plan.Overwritten = false
			}
		}
	}
	return joinWork{plan: plan, merged: merged, opts: usable[0].pa.opts, toVersion: toVersion, format: format}, nil
}

type joinProbed struct {
	pa    probedArtifact
	index int // índice em JoinPlan.Inputs
}

// joinOutputPath resolve o destino do _all: nome derivado das origens
// (ou o override do usuário) ao lado da primeira origem — exceto
// quando as origens estão na subpasta de separação (nome = stem do
// _all de origem), caso em que a saída volta para a pasta pai.
func joinOutputPath(usable []joinProbed, format, outputName string, params SplitJoinParams) string {
	tf, _ := Get(format)
	ext := tf.Extension()
	stems := make([]string, 0, len(usable))
	for _, u := range usable {
		p := u.pa.plan.Input
		stems = append(stems, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)))
	}
	bulk := bulkStem(stems, params)
	name := bulk + ext
	if override := sanitizeJoinOutputName(outputName, format); override != "" {
		name = override
	}
	dir := filepath.Dir(usable[0].pa.plan.Input)
	if filepath.Base(dir) == bulk {
		dir = filepath.Dir(dir)
	}
	return filepath.Join(dir, name)
}

// sanitizeJoinOutputName aceita só o nome de arquivo (sem caminho) e
// força a extensão do formato; vazio = derivar das origens.
func sanitizeJoinOutputName(outputName, format string) string {
	tf, ok := Get(format)
	if !ok {
		return ""
	}
	base := filepath.Base(strings.TrimSpace(outputName))
	if base == "." || base == "" || base == string(filepath.Separator) {
		return ""
	}
	if e := filepath.Ext(base); e != "" {
		base = strings.TrimSuffix(base, e)
	}
	if base == "" {
		return ""
	}
	return base + tf.Extension()
}

// splitJoinWarnings filtra os avisos que só fazem sentido na CONVERSÃO
// (mesmo formato regravado como v4 e geração de gtk1): no separar/unir a
// saída é outro arquivo por desenho, a versão mantida/subida já vai no badge e
// o v3 mantido continua com a SourceKey. O conversor não passa por aqui.
func splitJoinWarnings(warnings []string) []string {
	out := make([]string, 0, len(warnings))
	for _, w := range warnings {
		if strings.Contains(w, "regravada como") || strings.Contains(w, "saída será gravada como") ||
			strings.Contains(w, "sem gtk1") {
			continue
		}
		out = append(out, w)
	}
	return out
}

func appendDetail(detail, add string) string {
	if detail == "" {
		return add
	}
	return detail + "; " + add
}

func joinVersions(versions []int) string {
	parts := make([]string, 0, len(versions))
	for _, v := range versions {
		parts = append(parts, fmt.Sprintf("v%d", v))
	}
	return strings.Join(parts, ", ")
}

// dedupePaths é a dedupe de seleção do lote do conversor, compartilhada.
func dedupePaths(paths []string) ([]string, error) {
	seen := map[string]bool{}
	uniq := make([]string, 0, len(paths))
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		key := convertPathKey(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		uniq = append(uniq, p)
	}
	if len(uniq) == 0 {
		return nil, fmt.Errorf("nenhum arquivo selecionado")
	}
	return uniq, nil
}

// ---- Nomes --------------------------------------------------------------

// splitFileName monta o nome do artefato separado de UMA entrada:
// insere o id sanitizado antes de "_all_localizations" (com a base
// traduzida pelo hook do app), preservando o resto do stem — par de
// idiomas, qualificadores e plataforma ficam como vieram da origem.
func splitFileName(stem, id, ext string, params SplitJoinParams) string {
	sanitized := SanitizeArtifactID(id)
	if idx := strings.Index(stem, "_all_localizations"); idx >= 0 {
		head := stem[:idx]
		if params.SingularBase != nil {
			head = params.SingularBase(head)
		}
		return head + "_" + sanitized + stem[idx:] + ext
	}
	return stem + "_" + sanitized + ext
}

// bulkStem deriva o stem do _all unido a partir dos stems das origens:
// o prefixo comum dos "heads" (base+id) cortado no último "_" remove o
// segmento de id variável; a base volta ao escopo bulk pelo hook.
func bulkStem(stems []string, params SplitJoinParams) string {
	if len(stems) == 0 {
		return ""
	}
	heads := make([]string, 0, len(stems))
	for _, s := range stems {
		heads = append(heads, stemHead(s))
	}
	common := heads[0]
	for _, h := range heads[1:] {
		common = commonPrefix(common, h)
	}
	bulk := common
	if cut := strings.LastIndex(bulk, "_"); cut >= 0 {
		bulk = bulk[:cut]
	}
	if bulk == "" {
		bulk = stripLastSegment(heads[0])
	}
	if params.PluralBase != nil {
		bulk = params.PluralBase(bulk)
	}
	return bulk + stemSuffix(stems[0])
}

func stemHead(stem string) string {
	if before, _, ok := strings.Cut(stem, "_all_localizations"); ok {
		return before
	}
	return stem
}

func stemSuffix(stem string) string {
	if idx := strings.Index(stem, "_all_localizations"); idx >= 0 {
		return stem[idx:]
	}
	return ""
}

func stripLastSegment(s string) string {
	if cut := strings.LastIndex(s, "_"); cut >= 0 {
		return s[:cut]
	}
	return s
}

func commonPrefix(a, b string) string {
	n := min(len(b), len(a))
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return a[:i]
}
