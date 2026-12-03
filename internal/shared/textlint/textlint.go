// Package textlint valida as tags de texto do FF13 e do FFX antes de o
// import aplicar a tradução. O lint não conhece os codecs concretos: as
// tabelas de valores fixos entram por callback (Options.FixedValue) e o reset
// de cor por Options.ColorReset.
package textlint

import (
	"regexp"
	"strconv"
	"strings"
)

// Family seleciona a gramática de tags.
type Family int

const (
	FamilyFFX Family = iota
	FamilyFF13
)

// Options configura o lint de um texto.
type Options struct {
	Family Family
	// Disabled desliga todas as regras do lint.
	Disabled bool
	// Dialogue habilita o TODO de limite de 3 linhas de legenda (FF13).
	Dialogue bool
	// FixedValue valida o valor de uma tag de catálogo fixo. nil = só
	// estrutura/nome.
	FixedValue func(inner string) bool
	// ColorReset diz se a tag CLR/COLOR é o reset de cor. nil = fallback por
	// nome (White/WHITE/41).
	ColorReset func(inner string) bool
}

// IssueCode identifica o tipo do problema.
type IssueCode string

const (
	IssueUnclosedTag       IssueCode = "unclosed-tag"
	IssueEmptyTag          IssueCode = "empty-tag"
	IssueMalformedTag      IssueCode = "malformed-tag"
	IssueUnknownTag        IssueCode = "unknown-tag"
	IssueUnknownValue      IssueCode = "unknown-value"
	IssueUnpairedColor     IssueCode = "unpaired-color"
	IssueUnpairedItalic    IssueCode = "unpaired-italic"
	IssueRawNewline        IssueCode = "raw-newline"
	IssueDialogueLineLimit IssueCode = "dialogue-line-limit" // reservado para o TODO
)

// MandatoryClosure diz se o problema é um FECHAMENTO OBRIGATÓRIO ausente:
// cor sem reset, itálico sem par ou tag sem o "}". Esses casos invalidam a
// row para o jogo e o import os trata como ERRO (não como simples aviso).
func MandatoryClosure(code IssueCode) bool {
	switch code {
	case IssueUnclosedTag, IssueUnpairedColor, IssueUnpairedItalic:
		return true
	}
	return false
}

// Issue é um problema encontrado no texto.
type Issue struct {
	Code    IssueCode
	Tag     string
	Message string
	Line    int // linha lógica do texto (1-based)
	Start   int // offset em bytes
	End     int
}

// Lint devolve os problemas das tags do texto. A linha só termina em tag de
// quebra; LF/CR/CRLF cru gera raw-newline e também encerra o estado da linha
// para não gerar erros em cascata.
func Lint(text string, opts Options) []Issue {
	if opts.Disabled {
		return nil
	}
	l := &linter{opts: opts, text: text, line: 1}
	l.run()
	return l.issues
}

type effectKind int

const (
	effectNone effectKind = iota
	effectItalicOpen
	effectItalicClose
	effectItalicToggle
	effectColor
	effectColorReset
	effectLineBreak
)

type effect struct {
	kind  effectKind
	tag   string
	start int
	end   int
}

type linter struct {
	opts   Options
	text   string
	line   int
	issues []Issue

	// FFX: itálico com abre/fecha. FF13: contagem de toggles no texto.
	italicOpen  bool
	italicTag   string
	italicLine  int
	italicStart int
	italicEnd   int

	italicCount    int
	lastItalic     effect
	lastItalicLine int

	colorTag   string
	colorLine  int
	colorStart int
	colorEnd   int
}

func (l *linter) run() {
	for i := 0; i < len(l.text); {
		switch l.text[i] {
		case '\r', '\n':
			end := i + 1
			if l.text[i] == '\r' && end < len(l.text) && l.text[end] == '\n' {
				end++
			}
			l.add(IssueRawNewline, l.text[i:end],
				"quebra de linha crua não é aceita (use tag de quebra)", i, end)
			l.line++
			i = end

		case '{':
			rel := strings.IndexByte(l.text[i+1:], '}')
			if rel < 0 {
				tag := l.text[i:]
				l.add(IssueUnclosedTag, tag, "tag não fechada: "+clip(tag), i, len(l.text))
				l.finishText()
				return
			}
			closeIdx := i + 1 + rel
			inner := l.text[i+1 : closeIdx]
			tag := l.text[i : closeIdx+1]

			if strings.ContainsAny(inner, "\r\n") {
				l.add(IssueMalformedTag, tag, "tag malformada: "+clip(tag), i, closeIdx+1)
				l.reportInnerNewlines(inner, i+1)
				i = closeIdx + 1
				continue
			}
			if strings.ContainsRune(inner, '{') {
				l.add(IssueMalformedTag, tag, "tag malformada: "+clip(tag), i, closeIdx+1)
				i = closeIdx + 1
				continue
			}

			eff, issues := l.validate(inner, tag, i, closeIdx+1)
			l.issues = append(l.issues, issues...)
			if len(issues) == 0 {
				l.apply(eff)
			}
			i = closeIdx + 1

		default:
			i++
		}
	}
	l.finishText()
	if l.opts.Family == FamilyFF13 && l.opts.Dialogue {
		l.issues = append(l.issues, checkDialogueLineLimit(l.text, l.opts)...)
	}
}

func (l *linter) add(code IssueCode, tag, message string, start, end int) {
	l.addAt(l.line, code, tag, message, start, end)
}

func (l *linter) addAt(line int, code IssueCode, tag, message string, start, end int) {
	if line < 1 {
		line = l.line
	}
	l.issues = append(l.issues, Issue{
		Code: code, Tag: tag, Message: message,
		Line: line, Start: start, End: end,
	})
}

func (l *linter) reportInnerNewlines(inner string, base int) {
	for k := 0; k < len(inner); k++ {
		if inner[k] != '\r' && inner[k] != '\n' {
			continue
		}
		end := k + 1
		if inner[k] == '\r' && end < len(inner) && inner[end] == '\n' {
			end++
		}
		l.add(IssueRawNewline, inner[k:end],
			"quebra de linha crua não é aceita (use tag de quebra)", base+k, base+end)
		l.line++
		k = end - 1
	}
}

func (l *linter) apply(eff effect) {
	switch eff.kind {
	case effectItalicToggle:
		l.italicCount++
		l.lastItalic = eff
		l.lastItalicLine = l.line

	case effectItalicOpen:
		l.italicOpen = true
		l.italicTag = eff.tag
		l.italicLine = l.line
		l.italicStart = eff.start
		l.italicEnd = eff.end

	case effectItalicClose:
		if !l.italicOpen {
			l.add(IssueUnpairedItalic, eff.tag,
				"itálico sem par: "+clip(eff.tag)+" sem {TEXT_ITALIC}", eff.start, eff.end)
			return
		}
		l.italicOpen = false
		l.italicTag = ""

	case effectColor:
		l.colorTag = eff.tag
		l.colorLine = l.line
		l.colorStart = eff.start
		l.colorEnd = eff.end

	case effectColorReset:
		l.colorTag = ""

	case effectLineBreak:
		l.line++
	}
}

// finishText fecha a validação no FIM do texto, não em cada quebra de linha:
// cor/itálico podem atravessar {NL}/{LINE} e só precisam fechar antes do fim
// (ou de um reset). Tratar a quebra como fim acusava "sem reset" em textos
// válidos, como o original do próprio jogo.
func (l *linter) finishText() {
	if l.colorTag != "" {
		l.addAt(l.colorLine, IssueUnpairedColor, l.colorTag,
			"cor sem reset: "+clip(l.colorTag), l.colorStart, l.colorEnd)
		l.colorTag = ""
	}
	if l.opts.Family == FamilyFFX && l.italicOpen {
		l.addAt(l.italicLine, IssueUnpairedItalic, l.italicTag,
			"itálico sem par: "+clip(l.italicTag), l.italicStart, l.italicEnd)
		l.italicOpen = false
		l.italicTag = ""
	}
	if l.opts.Family != FamilyFF13 || l.italicCount%2 == 0 {
		return
	}
	tag := l.lastItalic.tag
	if tag == "" {
		tag = "{TEXT_ITALIC}"
	}
	l.addAt(l.lastItalicLine, IssueUnpairedItalic, tag, "itálico sem par: "+clip(tag),
		l.lastItalic.start, l.lastItalic.end)
}

func (l *linter) validate(inner, tag string, start, end int) (effect, []Issue) {
	if strings.TrimSpace(inner) == "" {
		return effect{}, []Issue{{
			Code: IssueEmptyTag, Tag: tag, Message: "tag vazia: " + clip(tag),
			Line: l.line, Start: start, End: end,
		}}
	}
	if l.opts.Family == FamilyFF13 {
		return l.validateFF13(inner, tag, start, end)
	}
	return l.validateFFX(inner, tag, start, end)
}

func (l *linter) validateFF13(inner, tag string, start, end int) (effect, []Issue) {
	head, rest, hasColon := strings.Cut(inner, ":")
	name := strings.ToUpper(strings.TrimSpace(head))

	if name == "" {
		return effect{}, []Issue{{
			Code: IssueEmptyTag, Tag: tag, Message: "tag vazia: " + clip(tag),
			Line: l.line, Start: start, End: end,
		}}
	}

	if ff13Exact[name] {
		if hasColon {
			return effect{}, l.malformed(tag, start, end)
		}
		switch name {
		case "TEXT_ITALIC", "TEXT_NORMAL":
			return effect{kind: effectItalicToggle, tag: tag, start: start, end: end}, nil
		case "LINE":
			return effect{kind: effectLineBreak}, nil
		}
		return effect{}, nil
	}

	if name == "B" {
		if !hasColon || !isHexByte(strings.TrimSpace(rest)) {
			return effect{}, l.malformed(tag, start, end)
		}
		return effect{}, nil
	}

	if ff13Pair[name] {
		if !hasColon {
			return effect{}, l.malformed(tag, start, end)
		}
		if _, _, ok := hexPair(rest); !ok {
			return effect{}, l.malformed(tag, start, end)
		}
		if ff13Fixed[name] && l.opts.FixedValue != nil && !l.opts.FixedValue(inner) {
			return effect{}, l.unknownValue(tag, start, end)
		}
		switch name {
		case "CLR":
			if l.colorReset(inner, true) {
				return effect{kind: effectColorReset}, nil
			}
			return effect{kind: effectColor, tag: tag, start: start, end: end}, nil
		case "NL":
			return effect{kind: effectLineBreak}, nil
		}
		return effect{}, nil
	}

	return effect{}, []Issue{{
		Code: IssueUnknownTag, Tag: tag, Message: "tag desconhecida: " + clip(tag),
		Line: l.line, Start: start, End: end,
	}}
}

func (l *linter) validateFFX(inner, tag string, start, end int) (effect, []Issue) {
	name, rest, hasColon := strings.Cut(inner, ":")

	if !hasColon {
		if ffxExact[name] {
			switch name {
			case "TEXT_ITALIC":
				return effect{kind: effectItalicOpen, tag: tag, start: start, end: end}, nil
			case "TEXT_NORMAL":
				return effect{kind: effectItalicClose, tag: tag, start: start, end: end}, nil
			case "TEXT_NEWLINE", "\\n":
				return effect{kind: effectLineBreak}, nil
			}
			return effect{}, nil
		}
		if ffxPayload[name] {
			return effect{}, l.malformed(tag, start, end)
		}
		return effect{}, []Issue{{
			Code: IssueUnknownTag, Tag: tag, Message: "tag desconhecida: " + clip(tag),
			Line: l.line, Start: start, End: end,
		}}
	}

	if ffxExact[name] {
		return effect{}, l.malformed(tag, start, end)
	}

	switch name {
	case "SPACE", "TIME", "CHOICE", "VAR":
		if !isHexByte(rest) {
			return effect{}, l.malformed(tag, start, end)
		}
	case "KEY":
		parts := strings.SplitN(rest, ":", 2)
		if len(parts) == 0 || !isHexByte(parts[0]) {
			return effect{}, l.malformed(tag, start, end)
		}
	case "CLR", "COLOR":
		if rest == "" {
			return effect{}, l.malformed(tag, start, end)
		}
		if l.opts.FixedValue != nil && !l.opts.FixedValue(inner) {
			return effect{}, l.unknownValue(tag, start, end)
		}
		if l.colorReset(inner, false) {
			return effect{kind: effectColorReset}, nil
		}
		return effect{kind: effectColor, tag: tag, start: start, end: end}, nil
	case "ICON", "BUTTON", "PC":
		parts := strings.SplitN(rest, ":", 2)
		if len(parts) != 2 || !isHexByte(parts[0]) {
			return effect{}, l.malformed(tag, start, end)
		}
		if l.opts.FixedValue != nil && !l.opts.FixedValue(inner) {
			return effect{}, l.unknownValue(tag, start, end)
		}
	case "CMD":
		parts := strings.Split(rest, ":")
		if len(parts) != 2 || !isHexByte(parts[0]) || !isHexByte(parts[1]) {
			return effect{}, l.malformed(tag, start, end)
		}
	case "MCR", "MACRO":
		if !reMCRLint.MatchString(rest) {
			return effect{}, l.malformed(tag, start, end)
		}
	case "HEX":
		parts := strings.Split(rest, ":")
		if len(parts) == 0 {
			return effect{}, l.malformed(tag, start, end)
		}
		for _, p := range parts {
			if len(p) != 2 || !isHexByte(p) {
				return effect{}, l.malformed(tag, start, end)
			}
		}
	case "PUA":
		code, _, _ := strings.Cut(rest, ":")
		if code == "" || !isHex(code) {
			return effect{}, l.malformed(tag, start, end)
		}
		if _, err := strconv.ParseUint(code, 16, 32); err != nil {
			return effect{}, l.malformed(tag, start, end)
		}
	case "UNKOP", "UNKTPLCHR", "UNKDBLCHR", "UNKCHR":
		if !validUnknownBytes(rest) {
			return effect{}, l.malformed(tag, start, end)
		}
	default:
		if ffxPayload[name] {
			return effect{}, l.malformed(tag, start, end)
		}
		return effect{}, []Issue{{
			Code: IssueUnknownTag, Tag: tag, Message: "tag desconhecida: " + clip(tag),
			Line: l.line, Start: start, End: end,
		}}
	}
	return effect{}, nil
}

func (l *linter) malformed(tag string, start, end int) []Issue {
	return []Issue{{
		Code: IssueMalformedTag, Tag: tag, Message: "tag malformada: " + clip(tag),
		Line: l.line, Start: start, End: end,
	}}
}

func (l *linter) unknownValue(tag string, start, end int) []Issue {
	return []Issue{{
		Code: IssueUnknownValue, Tag: tag, Message: "valor fora do catálogo: " + clip(tag),
		Line: l.line, Start: start, End: end,
	}}
}

func (l *linter) colorReset(inner string, ff13 bool) bool {
	if l.opts.ColorReset != nil {
		return l.opts.ColorReset(inner)
	}
	name, rest, _ := strings.Cut(inner, ":")
	if ff13 {
		parts := strings.SplitN(strings.TrimSpace(rest), ":", 3)
		return len(parts) >= 3 && strings.EqualFold(strings.TrimSpace(parts[2]), "White")
	}
	if name != "CLR" && name != "COLOR" {
		return false
	}
	if strings.EqualFold(rest, "WHITE") || strings.EqualFold(rest, "41") {
		return true
	}
	v, err := strconv.ParseUint(rest, 16, 8)
	return err == nil && byte(v) == 0x41
}

var (
	ff13Exact = map[string]bool{
		"END": true, "ESC": true, "TEXT_ITALIC": true, "TEXT_NORMAL": true,
		"TEXT_U3000": true, "LINE": true, "ART": true, "ART2": true,
	}
	ff13Pair = map[string]bool{
		"CLR": true, "ICON": true, "BTN": true, "VAR": true, "CTR": true,
		"KEY": true, "PAGE": true, "NL": true, "SPACE": true, "RAW": true,
	}
	ff13Fixed = map[string]bool{
		"CLR": true, "ICON": true, "BTN": true, "VAR": true, "CTR": true,
		"KEY": true, "PAGE": true, "NL": true, "SPACE": true,
	}

	ffxExact = map[string]bool{
		"PAUSE": true, "BREAK": true, "\\n": true, "TEXT_NEWLINE": true,
		"TEXT_ITALIC": true, "TEXT_NORMAL": true, "BLANK05": true,
		"BLANK0C": true, "BLANK0F": true, "BLANK11": true, "CHOICE-END": true,
	}
	ffxPayload = map[string]bool{
		"SPACE": true, "TIME": true, "CLR": true, "COLOR": true, "ICON": true,
		"BUTTON": true, "CHOICE": true, "VAR": true, "PC": true, "MCR": true,
		"MACRO": true, "KEY": true, "CMD": true, "UNKOP": true,
		"UNKTPLCHR": true, "UNKDBLCHR": true, "UNKCHR": true,
		"HEX": true, "PUA": true,
	}

	reMCRLint = regexp.MustCompile(`^s[0-9A-Fa-f]{1,2}:l[0-9A-Fa-f]{1,2}(?::|$)`)
)

func hexPair(s string) (byte, byte, bool) {
	parts := strings.SplitN(strings.TrimSpace(s), ":", 3)
	if len(parts) < 2 || !isHexByte(parts[0]) || !isHexByte(parts[1]) {
		return 0, 0, false
	}
	b1, _ := parseHexByte(parts[0])
	b2, _ := parseHexByte(parts[1])
	return b1, b2, true
}

func parseHexByte(s string) (byte, bool) {
	v, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return 0, false
	}
	return byte(v), true
}

func isHexByte(s string) bool {
	if len(s) == 0 || len(s) > 2 {
		return false
	}
	_, ok := parseHexByte(s)
	return ok
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

func validUnknownBytes(rest string) bool {
	parts := strings.Split(rest, ":")
	if len(parts) == 0 {
		return false
	}
	seen := false
	for _, part := range parts {
		if part == "??" {
			return seen
		}
		if !isHexByte(part) {
			return false
		}
		seen = true
	}
	return seen
}

func clip(s string) string {
	const max = 80
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "…"
}

// checkDialogueLineLimit é o ponto de extensão do limite de legendas do FF13.
//
// TODO: as falas do FF13 exibem no máximo 3 linhas; a 4ª é cortada. 3 linhas
// já é o limite mecânico (não é conforto visual). Quando a contagem de
// caracteres por linha existir, dividir o texto SOMENTE nas tags de quebra,
// medir cada linha e retornar IssueDialogueLineLimit quando a fala passar de
// 3 linhas. Quebra crua (LF/CR/CRLF) já é bloqueada por raw-newline.
func checkDialogueLineLimit(_ string, _ Options) []Issue {
	return nil
}
