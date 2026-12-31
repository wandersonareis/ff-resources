package text

// Validação de TEXTO contra o baseline:
//   - bulk e import por nó: visão de baseline por caminho (backup pristine,
//     filelist atual para caminho externo e data/partN como fallback);
//   - ausência nas duas fontes é erro, não aviso.
//
// A compatibilidade é por CHAVE (multiconjunto): pelo menos 1 chave presente
// = compatível (parcial vira aviso); nenhuma = incompatível. Chaves repetidas
// são repetições reais e contam por ocorrência.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/codecs/ztr/encoding"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
)

type codecState struct {
	mu     sync.Mutex
	codecs map[string]*encoding.TextCodec
}

func codecStateFor(env *common.Env) *codecState {
	return common.StoreFor(env, "white.text.codecs", func() *codecState {
		return &codecState{codecs: map[string]*encoding.TextCodec{}}
	})
}

// preparedTextCodec reaproveita o codec entre os workers do lote. O registry
// do encoding é concorrente; aqui só evitamos reconstruir a tabela por item.
func preparedTextCodec(env *common.Env, part, lang string) (*encoding.TextCodec, error) {
	st := codecStateFor(env)
	key := common.NormalizePartID(part) + "|" + strings.ToLower(strings.TrimSpace(lang))
	st.mu.Lock()
	if c, ok := st.codecs[key]; ok {
		st.mu.Unlock()
		return c, nil
	}
	st.mu.Unlock()

	c, err := core.TextCodecForLang(part, lang)
	if err != nil {
		return nil, err
	}
	st.mu.Lock()
	st.codecs[key] = c
	st.mu.Unlock()
	return c, nil
}

// resolveTextUnitSource resolve a unidade na fonte pedida.
func resolveTextUnitSource(env *common.Env, part, id, source string, variant ...string) (*core.TextUnit, error) {
	v := ""
	if len(variant) > 0 {
		v = strings.ToLower(strings.TrimSpace(variant[0]))
	}
	switch source {
	case dto.ValidationSourceData:
		dir, base, err := core.UnitScope(id)
		if err != nil {
			return nil, err
		}
		roots := env.DataReadRoots(part)
		if len(roots) == 0 {
			return nil, fmt.Errorf("raiz de dados vazia para %s", part)
		}
		// SourceIndex vazio = SEM fallback para o white bin.
		return ResolveUnitWithSourcesRoots(env, roots, parts.Get(part), &core.SourceIndex{}, core.UnitID(dir, base))
	case dto.ValidationSourceFilelist:
		return resolveValidatedTextUnitVariant(env, part, id, v)
	case core.ValidationSourceCompress:
		_, u, err := resolveBaselineTextUnit(env, part, id, core.BaselineCompress, v)
		return u, err
	case core.ValidationSourceInsertOnly:
		_, u, err := resolveBaselineTextUnit(env, part, id, core.BaselineInsertOnly, v)
		return u, err
	default:
		return nil, fmt.Errorf("fonte de validação inválida: %s", source)
	}
}

func resolveValidationTextUnit(env *common.Env, part, id, source string, variant ...string) (*core.TextUnit, string, error) {
	v := ""
	if len(variant) > 0 {
		v = strings.ToLower(strings.TrimSpace(variant[0]))
	}
	switch source {
	case dto.ValidationSourceData:
		u, err := resolveTextUnitSource(env, part, id, dto.ValidationSourceData, v)
		return u, dto.ValidationSourceData, err
	case dto.ValidationSourceFilelist:
		u, err := resolveTextUnitSource(env, part, id, dto.ValidationSourceFilelist, v)
		return u, dto.ValidationSourceFilelist, err
	case core.ValidationSourceCompress:
		src, u, err := resolveBaselineTextUnit(env, part, id, core.BaselineCompress, v)
		return u, src, err
	case core.ValidationSourceInsertOnly:
		src, u, err := resolveBaselineTextUnit(env, part, id, core.BaselineInsertOnly, v)
		return u, src, err
	default:
		return nil, source, fmt.Errorf("fonte de validação inválida: %s", source)
	}
}

// loadTextContent lê o conteúdo da unidade. overlayMods=false é o baseline de
// data/ (o bulk); true acompanha o comportamento do editor/filelist.
func loadTextContent(env *common.Env, part string, unit *core.TextUnit, overlayMods bool) (*core.UnitContent, error) {
	return loadTextContentVariant(env, part, unit, overlayMods, "")
}

func loadTextContentVariant(env *common.Env, part string, unit *core.TextUnit, overlayMods bool, variant string) (*core.UnitContent, error) {
	ks, err := preparedTextCodec(env, part, unit.PrimaryLang)
	if err != nil {
		return nil, err
	}
	origRaw, err := core.ReadUnitFile(unit, unit.PrimaryLang)
	if err != nil {
		return nil, fmt.Errorf("lendo original %s: %w", unit.Primary, err)
	}
	orig, err := ztr.Read(origRaw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", unit.Primary, err)
	}
	origTexts, err := ks.DecodeLines(orig.Lines)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", unit.Primary, err)
	}
	content := &core.UnitContent{
		IDs:  orig.IDs,
		Orig: make(map[string]string, len(orig.IDs)),
		Cur:  make(map[string]string, len(orig.IDs)),
	}
	for i, key := range orig.IDs {
		text := ""
		if i < len(origTexts) {
			text = origTexts[i]
		}
		content.Orig[key] = text
		content.Cur[key] = text
	}
	if !overlayMods {
		return content, nil
	}
	if variant == "" {
		FillUnitVariant(env, part, unit)
		variant = core.UnitVariant(unit)
	}
	for _, v := range core.VariantReadCandidates(env, part, variant) {
		modsDir, derr := core.PartRootVariantPath(env, "mods", part, v)
		if derr != nil {
			continue
		}
		b, rerr := os.ReadFile(filepath.Join(modsDir, filepath.FromSlash(unit.Primary)))
		if rerr != nil {
			continue
		}
		if raw, ok := core.UnitTextBytes(b, unit.Container); ok {
			if mf, zerr := ztr.Read(raw); zerr == nil {
				if mt, derr := ks.DecodeLines(mf.Lines); derr == nil {
					for i, k := range mf.IDs {
						if i < len(mt) {
							content.Cur[k] = mt[i]
						}
					}
				}
			}
		}
		break
	}
	return content, nil
}

// findArtifactUnitEntry localiza a entrada da unidade no artefato pelo
// metadata (id ou key "<part>/<unit>"), independente do nome do arquivo.
func findArtifactUnitEntry(c dto.Collection, unitID string) (dto.FileEntry, bool) {
	unitID = strings.TrimSpace(unitID)
	if e, ok := c[unitID]; ok {
		return e, true
	}
	want := strings.ToLower(unitID)
	for _, e := range c {
		if strings.ToLower(strings.TrimSpace(e.Metadata.ID)) == want {
			return e, true
		}
		key := strings.ToLower(strings.TrimSpace(e.Metadata.Key))
		if key == want || strings.HasSuffix(key, "/"+want) {
			return e, true
		}
	}
	return dto.FileEntry{}, false
}

// textMatch é o resultado da comparação por ocorrência de chave.
type textMatch struct {
	present int
	// missing é o total de ocorrências da unidade ausentes no artefato;
	// missingText é o recorte que ainda tem texto no original (o único que
	// gera aviso) e missingEmpty o recorte cujo original já é vazio.
	missing       int
	missingText   int
	missingEmpty  int
	extra         int
	changed       int
	applicable    int
	identicalCur  int
	identicalOrig int
	byKey         map[string]string
	skipped       []dto.ImportRowIssue
	lint          []dto.ImportRowIssue
	// missingKeys lista só as chaves com texto no original (as vazias não
	// têm o que importar) para o aviso não obrigar a abrir o binário.
	missingKeys []string
}

// legacyTextSpace reconhece a grafia antiga do espaço U+3000 (par 81:40).
// O decode novo emite {TEXT_U3000}; artefatos antigos podem trazer
// {RAW:81:40} (com ou sem nome). A comparação de identidade normaliza as duas
// formas para não gerar mod no-op nem "origem divergente".
var legacyTextSpace = regexp.MustCompile(`(?i)\{RAW:81:40(?::[^}]*)?\}`)

func canonicalTextSpace(s string) string {
	return legacyTextSpace.ReplaceAllString(s, "{TEXT_U3000}")
}

// textValueIdentical compara um value importado com os dois baselines do
// import de texto: o texto ATUAL do ZTR (mods-first) e o ORIGINAL/pristine.
func textValueIdentical(content *core.UnitContent, name, target, source string) (identicalCur, identicalOrig bool) {
	if target == "" {
		return false, false
	}
	target = canonicalTextSpace(target)
	if cur, ok := content.Cur[name]; ok && target == cur {
		identicalCur = true
	}
	if source != "" {
		identicalOrig = target == canonicalTextSpace(source)
	} else if orig, ok := content.Orig[name]; ok && orig != "" {
		identicalOrig = target == orig
	}
	return identicalCur, identicalOrig
}

// textIdenticalMessage devolve UM aviso (ou "") para o resultado da comparação
// de values. Nunca gera "100% idêntico" + "nada a importar" como duas linhas:
// o "nada a importar" já é a consequência do 100%.
func textIdenticalMessage(prefix string, applicable, identicalCur, identicalOrig, changed int) string {
	switch {
	case applicable > 0 && identicalCur == applicable && identicalOrig == applicable:
		return fmt.Sprintf(
			"%s100%% dos valores são idênticos ao texto atual do ZTR e ao original (%d/%d); "+
				"artefato sem tradução, nada a importar",
			prefix, applicable, applicable)
	case applicable > 0 && identicalCur == applicable:
		return fmt.Sprintf(
			"%s100%% dos valores são idênticos ao texto atual do ZTR (%d/%d); nada a importar",
			prefix, identicalCur, applicable)
	case applicable > 0 && identicalOrig == applicable:
		return fmt.Sprintf(
			"%s100%% dos valores são iguais ao original (%d/%d); artefato sem tradução, nada a importar",
			prefix, identicalOrig, applicable)
	case changed == 0:
		return prefix + "nada a importar"
	}
	return ""
}

// textRowIdentical é o caso do artefato (dto.TextRow).
func textRowIdentical(content *core.UnitContent, name string, row dto.TextRow) (identicalCur, identicalOrig bool) {
	return textValueIdentical(content, name, row.Target, row.Source)
}

// matchTextRows casa as rows do artefato com as chaves da unidade.
// Chaves repetidas são repetições reais: cada ocorrência consome uma
// ocorrência da unidade.
//
// skipIdentical só é verdadeiro no import de TEXTO com a opção ligada: a
// linha cujo Target é igual ao texto atual do ZTR ou ao original não é
// aplicada (o texto atual permanece). As contagens de idênticos são
// preenchidas SEMPRE, para o aviso de 100%.
func matchTextRows(unitID string, rows []dto.TextRow, content *core.UnitContent, skipIdentical bool, lintRow func(dto.TextRow) []dto.ImportRowIssue) textMatch {
	out := textMatch{byKey: make(map[string]string, len(rows))}
	remaining := make(map[string]int, len(content.IDs))
	unitCounts := make(map[string]int, len(content.IDs))
	for _, k := range content.IDs {
		remaining[k]++
		unitCounts[k]++
	}
	matched := make(map[string]int, len(content.IDs))

	for _, row := range rows {
		name := core.TextNodeRowName(row)
		if name == "" {
			out.extra++
			out.skipped = append(out.skipped, dto.ImportRowIssue{
				ID: unitID, Index: row.Index, Text: truncateImportText(row.Target),
				Reason: "linha sem chave",
			})
			continue
		}
		if remaining[name] == 0 {
			out.extra++
			out.skipped = append(out.skipped, dto.ImportRowIssue{
				ID: unitID, Index: row.Index, Text: truncateImportText(row.Target),
				Reason: "linha não existe na unidade",
			})
			continue
		}
		remaining[name]--
		matched[name]++
		out.present++
		if row.Target == "" {
			continue
		}
		out.applicable++
		identicalCur, identicalOrig := textRowIdentical(content, name, row)
		if identicalCur {
			out.identicalCur++
		}
		if identicalOrig {
			out.identicalOrig++
		}
		if skipIdentical && (identicalCur || identicalOrig) {
			continue
		}
		if row.Target != content.Cur[name] {
			if lintRow != nil {
				if issues := lintRow(row); len(issues) > 0 {
					out.lint = append(out.lint, issues...)
					// Só Issue bloqueante impede a aplicação; aviso
					// (long-tail, control-tag-extra…) é registrado e segue.
					if rowLintBlocks(issues) {
						continue
					}
				}
			}
			out.changed++
			out.byKey[name] = row.Target
		}
	}

	seen := make(map[string]bool, len(unitCounts))
	for _, k := range content.IDs {
		if seen[k] {
			continue
		}
		seen[k] = true
		if n := unitCounts[k]; n > matched[k] {
			gap := n - matched[k]
			out.missing += gap
			// Chave vazia no original não tem tradução a importar: o artefato
			// omiti-la é o esperado e não vira aviso. Só o que tem texto no
			// original é uma lacuna real.
			if strings.TrimSpace(content.Orig[k]) == "" {
				out.missingEmpty += gap
				continue
			}
			out.missingText += gap
			if len(out.missingKeys) < 20 {
				out.missingKeys = append(out.missingKeys, k)
			}
		}
	}
	return out
}

// missingTextKeysDetail descreve as chaves ausentes e o texto do original,
// para o aviso já dizer o que falta sem precisar comparar com o binário.
// Limitado para o modal não crescer sem limite.
func missingTextKeysDetail(content *core.UnitContent, keys []string, total int) string {
	const (
		maxKeys = 10
		maxText = 60
	)
	if len(keys) == 0 {
		return ""
	}
	var b strings.Builder
	for i, k := range keys {
		if i >= maxKeys {
			break
		}
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(k)
		if text := strings.TrimSpace(content.Orig[k]); text != "" {
			b.WriteString(" (")
			b.WriteString(shortArtifactText(text, maxText))
			b.WriteString(")")
		}
	}
	if total > maxKeys {
		fmt.Fprintf(&b, " (+%d)", total-maxKeys)
	}
	return b.String()
}

// shortArtifactText achata quebras de linha e encurta o texto do aviso.
func shortArtifactText(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "…"
}

// ValidateTexts valida UM OU VÁRIOS artefatos contra o baseline pedido.
func (s *TextService) ValidateTexts(part, source string, items []dto.TextValidateItem) ([]dto.TextValidation, error) {
	part = common.NormalizePartID(part)
	src, ok := core.NormalizeValidationSource(source)
	if !ok {
		return nil, fmt.Errorf("fonte de validação inválida: %s", source)
	}
	out := make([]dto.TextValidation, len(items))
	for i := range out {
		out[i].Source = src
		out[i].Warnings = []string{}
		out[i].Errors = []string{}
	}
	core.RunFileWorkers(len(items), func(i int) {
		out[i] = s.validateTextItem(part, src, items[i])
	})
	return out, nil
}

// ValidateText é o caso de UM arquivo (array de 1).
func (s *TextService) ValidateText(part, source string, item dto.TextValidateItem) (dto.TextValidation, error) {
	res, err := s.ValidateTexts(part, source, []dto.TextValidateItem{item})
	if err != nil {
		return dto.TextValidation{}, err
	}
	if len(res) == 0 {
		return dto.TextValidation{}, nil
	}
	return res[0], nil
}

func (s *TextService) validateTextItem(part, source string, item dto.TextValidateItem) dto.TextValidation {
	env := s.env()
	v := dto.TextValidation{
		Path: item.Path, UnitID: item.UnitID, Variant: strings.ToLower(strings.TrimSpace(item.Variant)), Source: source,
		Warnings: []string{}, Errors: []string{},
	}
	unitID := strings.TrimSpace(item.UnitID)
	if unitID == "" {
		v.Errors = append(v.Errors, "artefato sem unidade (metadata ausente)")
		return v
	}
	path := strings.TrimSpace(item.Path)
	if path == "" {
		v.Errors = append(v.Errors, "caminho do artefato vazio")
		return v
	}
	c, _, _, err := parseTextArtifact(env, path)
	if err != nil {
		v.Errors = append(v.Errors, err.Error())
		return v
	}
	entry, ok := findArtifactUnitEntry(c, unitID)
	if !ok {
		v.Errors = append(v.Errors, fmt.Sprintf(
			"unidade %q não encontrada no artefato", unitID))
		return v
	}
	unit, effectiveSource, err := resolveValidationTextUnit(env, part, unitID, source, item.Variant)
	if err != nil {
		if effectiveSource == dto.ValidationSourceData {
			v.Source = dto.ValidationSourceData
			v.Warnings = append(v.Warnings, missingInDataMessage(env, unitID, part))
			return v
		}
		v.Source = effectiveSource
		v.Errors = append(v.Errors, err.Error())
		return v
	}
	v.Source = effectiveSource
	v.Found = true
	v.Kind = unit.Kind
	v.TargetPath = unit.Primary
	if c := filelist.ConflictForUnitVariant(env, part, unit, item.Variant); c.Changed {
		v.Conflict = &c
	}
	overlay := textOverlayMods(source, unit) || item.OverlayMods
	content, err := loadTextContentVariant(env, part, unit, overlay, item.Variant)
	if err != nil {
		v.Errors = append(v.Errors, err.Error())
		return v
	}
	report := core.ValidateTextArtifact(content.IDs, entry.Rows)
	lintOpts := FF13LintOptions(env, part, unit.Kind, unit)
	lintRow := func(row dto.TextRow) []dto.ImportRowIssue {
		return LintTextRowFF13(env, part, unit, unitID, path, row, lintOpts)
	}
	m := matchTextRows(unitID, entry.Rows, content, item.SkipIdentical, lintRow)
	v.Rows = len(entry.Rows)
	v.UnitKeys = len(content.IDs)
	v.KeysPresent = report.Present
	v.KeysMissing = m.missing
	v.KeysMissingText = m.missingText
	v.KeysMissingEmpty = m.missingEmpty
	v.KeysExtra = report.Extra
	v.Changed = m.changed
	v.MissingKeys = m.missingKeys
	v.Compatible = report.Compatible
	if !report.Compatible {
		v.Errors = append(v.Errors, fmt.Sprintf(
			"incompatível: nenhuma chave do artefato existe na unidade %q (%s)", unitID, effectiveSource))
		return v
	}
	// Chave ausente com original vazio não vira aviso: o artefato omiti-la é
	// o esperado e não há tradução a importar. Chave ausente COM texto é
	// lacuna real e o aviso lista as chaves para não exigir abrir o binário.
	if m.missingText > 0 {
		msg := fmt.Sprintf(
			"%s: %d chave(s) da unidade não estão no artefato; permanecem como estão", unitID, m.missingText)
		if detail := missingTextKeysDetail(content, m.missingKeys, m.missingText); detail != "" {
			msg += ": " + detail
		}
		v.Warnings = append(v.Warnings, msg)
	}
	if report.Extra > 0 {
		v.Warnings = append(v.Warnings, fmt.Sprintf(
			"%s: %d linha(s) do artefato não existem na unidade; serão ignoradas", unitID, report.Extra))
	}
	if len(m.lint) > 0 {
		// Issue bloqueante é ERRO no modal e a row fica fora do import; as
		// não bloqueantes continuam como aviso, mas a row já foi aplicada.
		var blocking, nonBlocking []dto.ImportRowIssue
		for _, issue := range m.lint {
			if issue.Blocking {
				blocking = append(blocking, issue)
			} else {
				nonBlocking = append(nonBlocking, issue)
			}
		}
		if len(blocking) > 0 {
			v.Errors = append(v.Errors, lintIssueMessages(unitID, blocking)...)
		}
		if len(nonBlocking) > 0 {
			v.Warnings = append(v.Warnings, lintIssueMessages(unitID, nonBlocking)...)
		}
	} else if !item.SuppressNoopWarnings {
		if msg := textIdenticalMessage(
			unitID+": ", m.applicable, m.identicalCur, m.identicalOrig, m.changed,
		); msg != "" {
			v.Warnings = append(v.Warnings, msg)
		}
	}
	return v
}

// lintIssueMessages espelha as rows bloqueadas no preview de validação. A
// mensagem já traz "key = value"; aqui limitamos a quantidade para não
// inundar o modal.
func lintIssueMessages(unitID string, issues []dto.ImportRowIssue) []string {
	const max = 20
	out := make([]string, 0, len(issues)+1)
	for i, issue := range issues {
		if i >= max {
			out = append(out, fmt.Sprintf(
				"%s: +%d linha(s) bloqueada(s) por tag; detalhes no log", unitID, len(issues)-max))
			break
		}
		out = append(out, fmt.Sprintf("%s: %s", unitID, issue.Reason))
	}
	return out
}

func missingInDataMessage(env *common.Env, unitID, part string) string {
	return fmt.Sprintf(
		"%s: não encontrado em %s — extraia pelo menu de contexto do filelist e importe de novo",
		unitID, common.AppDataDir(env.Platform(), part))
}
