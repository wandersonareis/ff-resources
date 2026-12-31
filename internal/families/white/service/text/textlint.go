package text

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"ffresources/internal/families/white/codecs/ztr/encoding"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	loggingService "ffresources/internal/shared/logging"
	"ffresources/internal/shared/textkey"
	"ffresources/internal/shared/textlint"
)

// FF13LintOptions monta o lint da unidade: catálogo de pares do codec do
// idioma primário e o reset de cor = par "White" da tabela. Sem codec, valida
// só estrutura/nome.
func FF13LintOptions(env *common.Env, part, kind string, unit *core.TextUnit) textlint.Options {
	opts := textlint.Options{
		Family: textlint.FamilyFF13,
		// O limite de legendas é o TODO do textlint; o kind fica provisório.
		Dialogue: kind == parts.KindEvent || kind == parts.KindScenario,
	}
	// Descomente para desabilitar a validação de tags no FF13.
	// opts.Disabled = true
	if unit == nil {
		return opts
	}
	tc, err := preparedTextCodec(env, part, unit.PrimaryLang)
	if err != nil {
		return opts
	}
	opts.FixedValue = tc.HasTag

	var whiteB1, whiteB2 byte
	foundWhite := false
	for _, color := range tc.Colors {
		if strings.EqualFold(color.Name, "White") {
			whiteB1, whiteB2 = color.B1, color.B2
			foundWhite = true
			break
		}
	}
	opts.ColorReset = func(inner string) bool {
		if b1, b2, ok := ff13TagPair(inner); ok && foundWhite {
			return b1 == whiteB1 && b2 == whiteB2
		}
		return ff13WhiteName(inner)
	}
	return opts
}

// LintTextRowFF13 valida UMA row do artefato: lint PAREADO do source (pristine)
// com o target (tradução) e conferência dos BYTES das tags no jogo/idioma de
// destino da unidade.
//
// Só Issues target-only bloqueiam/contam como erro da tradução (LintPair
// suprime por multiset de Code o que o source já tem); os Issues do source
// continuam no diagnóstico do log. nl-mismatch e bytes estrangeiros são
// bloqueantes (MandatoryClosure) por serem erros estruturais da tradução.
func LintTextRowFF13(env *common.Env, part string, unit *core.TextUnit, unitID, file string, row dto.TextRow, opts textlint.Options) []dto.ImportRowIssue {
	target := row.Target
	if strings.TrimSpace(target) == "" {
		return nil
	}
	sourceIssues := textlint.Lint(row.Source, opts)
	// Quando a fonte está vazia (pristine ausente) ou é uma referência $hash
	// (dedup, cujo texto canônico não está disponível para comparação), o
	// LintPair acusaria todos os tags do target como "extras" (falso
	// positivo). Nesse caso validamos só a forma do target (e os bytes das
	// tags de par no destino).
	var issues []textlint.Issue
	src := strings.TrimSpace(row.Source)
	if src == "" || hash.IsRef(src) {
		// Fonte vazia (pristine ausente) ou referência $hash (dedup): não há
		// texto canônico para comparar, então pulamos as comparações
		// pareadas (control-tag-extra, nl-mismatch, control-tag-missing) que
		// acusariam todos os tags do target como "extras" (falso positivo).
		// A validação de forma/bytes do target continua.
		issues = textlint.Lint(target, opts)
	} else {
		issues = textlint.LintPair(row.Source, target, opts)
	}
	issues = append(issues, foreignTagByteIssues(env, part, unit, unitID, file, row)...)
	if len(issues) == 0 {
		return nil
	}
	return textLintIssuesToRowIssue(unitID, file, row, issues, sourceIssues)
}

// textLintIssuesToRowIssue converte os issues em UMA row ignorada e registra o
// log estruturado (motivo, arquivo, linha física, key e índice). sourceIssues
// são os do pristine: diagnóstico, nunca bloqueio.
func textLintIssuesToRowIssue(unitID, file string, row dto.TextRow, issues, sourceIssues []textlint.Issue) []dto.ImportRowIssue {
	key := core.TextNodeRowName(row)
	if key == "" {
		key = strconv.Itoa(row.Index)
	}
	line := row.ArtifactLine()
	lineLabel := "?"
	if line > 0 {
		lineLabel = strconv.Itoa(line)
	}
	if file == "" {
		file = "?"
	}

	reasons := make([]string, 0, len(issues))
	blocking := false
	for _, issue := range issues {
		reasons = append(reasons, issue.Message)
		if textlint.MandatoryClosure(issue.Code) {
			blocking = true
		}
	}
	joined := strings.Join(reasons, "; ")
	// Chave e valor no mesmo par do .strings ("key = value"): o revisor vê o
	// texto exato que falhou, em qualquer formato de artefato.
	reason := fmt.Sprintf("linha %s: %s = %q: tag inválida: %s", lineLabel, key, truncateImportText(row.Target), joined)

	// O log persistido NÃO leva chave/valor (conteúdo do jogo): o par
	// "key = value" vive no Reason, que o modal exibe. Aqui fica só a
	// coordenada técnica.
	loggingService.DiagWarn("text-lint",
		fmt.Sprintf("tag inválida na linha %s", lineLabel),
		map[string]any{
			"line":          line,
			"index":         row.Index,
			"issues":        len(issues),
			"blocking":      blocking,
			"source_issues": len(sourceIssues),
			"source_codes":  codesSummary(sourceIssues),
		})

	return []dto.ImportRowIssue{{
		ID:       unitID,
		Key:      key,
		Index:    row.Index,
		Line:     line,
		File:     file,
		Text:     truncateImportText(row.Target),
		Reason:   reason,
		Blocking: blocking,
	}}
}

// rowLintBlocks diz se alguma Issue da row é BLOQUEANTE (MandatoryClosure).
// Aviso não bloqueante (long-tail, control-tag-extra, control-tag-missing-
// lenient…) é registrado mas nunca impede a aplicação da row.
func rowLintBlocks(issues []dto.ImportRowIssue) bool {
	for _, issue := range issues {
		if issue.Blocking {
			return true
		}
	}
	return false
}

// foreignTagByteIssues tokeniza as tags de par do target e confere cada
// (classe, bytes) na tabela do JOGO/IDIOMA de destino. O multiset do SOURCE
// (msgid) é descontado: token herdado do source não bloqueia; só o excedente
// do target é Issue bloqueante. Loga a coordenada técnica (nunca o texto).
func foreignTagByteIssues(env *common.Env, part string, unit *core.TextUnit, unitID, file string, row dto.TextRow) []textlint.Issue {
	if unit == nil {
		return nil
	}
	destLang := encoding.NormalizeLanguage(unit.PrimaryLang)
	game := core.GameCodeForPart(part)
	tokens := tokenizePairTags(row.Target)
	if len(tokens) == 0 {
		return nil
	}
	sourceTokens := map[string]int{}
	for _, tok := range tokenizePairTags(row.Source) {
		sourceTokens[tok.key()]++
	}
	key := core.TextNodeRowName(row)
	sourceLang := rowSourceLang(env, row)
	var out []textlint.Issue
	for _, tok := range tokens {
		expected, ok := tagBytesExpected(game, destLang, tok)
		if ok {
			continue
		}
		// Herdado do source (mesma classe+bytes): o erro não é da tradução.
		if sourceTokens[tok.key()] > 0 {
			sourceTokens[tok.key()]--
			continue
		}
		out = append(out, textlint.Issue{
			Code: textlint.IssueForeignTagBytes,
			Tag:  tok.tagText(),
			Message: fmt.Sprintf(
				"%s %02X:%02X não existe no destino %s/%s; esperado %s",
				tok.class, tok.b1, tok.b2, game, destLang, expected),
			Line: tok.line, Start: tok.start, End: tok.end,
		})
		loggingService.DiagWarn("text-tag-bytes",
			fmt.Sprintf("tag %s com bytes %02X:%02X fora da tabela do destino", tok.class, tok.b1, tok.b2),
			map[string]any{
				"file":        file,
				"line":        row.ArtifactLine(),
				"index":       row.Index,
				"key":         key,
				"msgctxt":     fmt.Sprintf("%s|%d|%s", unitID, row.Index, key),
				"class":       tok.class,
				"got":         fmt.Sprintf("%02X:%02X", tok.b1, tok.b2),
				"expected":    expected,
				"dest_lang":   destLang,
				"source_lang": sourceLang,
				"blocking":    true,
			})
	}
	return out
}

// tagBytesExpected decide se o token é aceito no destino e, quando não é,
// descreve o esperado. O espaço ideográfico JP (81:40, {RAW:81:40} ou
// {TEXT_U3000}) só vale no destino jp.
func tagBytesExpected(game encoding.GameCode, destLang string, tok pairTagToken) (expected string, ok bool) {
	if tok.b1 == 0x81 && tok.b2 == 0x40 && tok.class == "RAW" {
		if destLang == "jp" {
			return "", true
		}
		return "jp (U+3000)", false
	}
	if encoding.AcceptsTag(game, destLang, tok.class, tok.b1, tok.b2) {
		return "", true
	}
	return expectedPairsText(encoding.ExpectedPairs(game, destLang, tok.class)), false
}

// expectedPairsText resume os pares esperados em faixas por classe
// ("F0:40-F0:48,F2:40-F2:6C"), limitado para o log não crescer sem limite.
func expectedPairsText(pairs []encoding.Tag) string {
	if len(pairs) == 0 {
		return "nenhum par da classe neste jogo/idioma"
	}
	const maxRanges = 8
	var ranges []string
	start, prev := pairs[0], pairs[0]
	flush := func() {
		if start.B2 == prev.B2 && start.B1 == prev.B1 {
			ranges = append(ranges, fmt.Sprintf("%02X:%02X", start.B1, start.B2))
			return
		}
		ranges = append(ranges, fmt.Sprintf("%02X:%02X-%02X:%02X", start.B1, start.B2, prev.B1, prev.B2))
	}
	for _, p := range pairs[1:] {
		if p.B1 == prev.B1 && p.B2 == prev.B2+1 {
			prev = p
			continue
		}
		flush()
		start, prev = p, p
	}
	flush()
	if len(ranges) > maxRanges {
		ranges = append(ranges[:maxRanges], "…")
	}
	return strings.Join(ranges, ",")
}

// pairTagToken é uma tag de par reconhecida no texto: classe + dois bytes.
type pairTagToken struct {
	class      string
	b1, b2     byte
	start, end int
	line       int
}

func (t pairTagToken) tagText() string {
	return fmt.Sprintf("{%s:%02X:%02X}", t.class, t.b1, t.b2)
}

// key é a identidade do token no multiset (classe + bytes).
func (t pairTagToken) key() string {
	return fmt.Sprintf("%s:%02X:%02X", t.class, t.b1, t.b2)
}

// tokenizePairTags varre o texto e devolve só as tags de par com dois bytes hex
// válidos (as demais ficam para o lint estrutural). {TEXT_U3000} entra como
// RAW 81:40 (o par nomeado que ele codifica).
func tokenizePairTags(s string) []pairTagToken {
	var out []pairTagToken
	line := 1
	for i := 0; i < len(s); {
		switch s[i] {
		case '\r', '\n':
			line++
			i++
		case '{':
			rel := strings.IndexByte(s[i+1:], '}')
			if rel < 0 {
				return out
			}
			closeIdx := i + 1 + rel
			inner := s[i+1 : closeIdx]
			start := i
			i = closeIdx + 1
			if strings.ContainsAny(inner, "\r\n") {
				continue
			}
			head, rest, hasColon := strings.Cut(inner, ":")
			class := strings.ToUpper(strings.TrimSpace(head))
			if !hasColon {
				if class == "TEXT_U3000" {
					out = append(out, pairTagToken{class: "RAW", b1: 0x81, b2: 0x40, start: start, end: i, line: line})
				}
				continue
			}
			hexes := strings.SplitN(rest, ":", 3)
			if len(hexes) < 2 {
				continue
			}
			b1, ok1 := parseTagHexByte(hexes[0])
			b2, ok2 := parseTagHexByte(hexes[1])
			if !ok1 || !ok2 {
				continue
			}
			out = append(out, pairTagToken{class: class, b1: b1, b2: b2, start: start, end: i, line: line})
		default:
			i++
		}
	}
	return out
}

func parseTagHexByte(s string) (byte, bool) {
	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 2 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return 0, false
	}
	return byte(v), true
}

// rowSourceLang é o idioma de origem da row para o diagnóstico: o locale da
// chave gtk1 quando existe, senão o idioma fonte da config.
func rowSourceLang(env *common.Env, row dto.TextRow) string {
	if k, err := textkey.Parse(strings.TrimSpace(row.Key)); err == nil && k.Locale != "" {
		return k.Locale
	}
	return textkey.CanonicalLocale(env.DefaultLanguage())
}

// codesSummary conta Issues por Code para o log ("unpaired-italic=2,...").
func codesSummary(issues []textlint.Issue) string {
	if len(issues) == 0 {
		return ""
	}
	counts := map[textlint.IssueCode]int{}
	for _, issue := range issues {
		counts[issue.Code]++
	}
	keys := make([]string, 0, len(counts))
	for code := range counts {
		keys = append(keys, string(code))
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, code := range keys {
		out = append(out, fmt.Sprintf("%s=%d", code, counts[textlint.IssueCode(code)]))
	}
	return strings.Join(out, ",")
}

// ff13TagPair devolve os dois primeiros bytes hex da tag (CLR:F9:40:White).
func ff13TagPair(inner string) (byte, byte, bool) {
	_, rest, hasColon := strings.Cut(inner, ":")
	if !hasColon {
		return 0, 0, false
	}
	parts := strings.SplitN(strings.TrimSpace(rest), ":", 3)
	if len(parts) < 2 {
		return 0, 0, false
	}
	b1, ok1 := ff13HexByte(parts[0])
	b2, ok2 := ff13HexByte(parts[1])
	return b1, b2, ok1 && ok2
}

// ff13WhiteName é o fallback de reset quando não há codec: nome display White.
func ff13WhiteName(inner string) bool {
	_, rest, _ := strings.Cut(inner, ":")
	parts := strings.SplitN(strings.TrimSpace(rest), ":", 3)
	return len(parts) >= 3 && strings.EqualFold(strings.TrimSpace(parts[2]), "White")
}

func ff13HexByte(s string) (byte, bool) {
	if len(s) == 0 || len(s) > 2 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return 0, false
	}
	return byte(v), true
}
