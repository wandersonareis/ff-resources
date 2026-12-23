// Package textlint valida as tags de texto do FF13 e do FFX antes de o
// import aplicar a tradução. O lint não conhece os codecs concretos: as
// tabelas de valores fixos entram por callback (Options.FixedValue) e o reset
// de cor por Options.ColorReset.
package textlint

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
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
	IssueTagAfterEnd       IssueCode = "tag-after-end"
	IssueNLMismatch        IssueCode = "nl-mismatch"
	IssueForeignTagBytes   IssueCode = "foreign-tag-bytes"   // par de bytes não aceito no destino
	IssueLongTail          IssueCode = "long-tail"           // aviso: cauda depois de END/ESC
	IssueTailTooLong       IssueCode = "tail-too-long"       // erro: cauda acima do máximo
	IssueControlTagMissing IssueCode = "control-tag-missing" // erro: controle estrutural ausente
	// IssueControlTagMissingLenient: controle não estrutural ausente no target.
	IssueControlTagMissingLenient IssueCode = "control-tag-missing-lenient"
	IssueControlTagExtra          IssueCode = "control-tag-extra"   // aviso: controle sobrando
	IssueDialogueLineLimit        IssueCode = "dialogue-line-limit" // reservado para o TODO
)

// Limites de texto (runes, sem tags) depois do último {END}/{ESC}: a cauda
// deve ser um nome curto de falante. Acima do aviso vira long-tail; acima do
// máximo vira tail-too-long (bloqueante).
const (
	tailWarnRunes = 30
	tailMaxRunes  = 60
)

// MandatoryClosure diz se o problema é um FECHAMENTO OBRIGATÓRIO ausente:
// cor sem reset, itálico sem par, tag sem o "}", quebra crua, descompasso de
// quebras do par (nl-mismatch é erro ESTRUTURAL da tradução) ou bytes de tag
// que o jogo/idioma de destino não conhece. Esses casos invalidam a row para o
// jogo e o import os trata como ERRO (não como simples aviso).
func MandatoryClosure(code IssueCode) bool {
	switch code {
	case IssueUnclosedTag, IssueUnpairedColor, IssueUnpairedItalic, IssueRawNewline,
		IssueTagAfterEnd, IssueTailTooLong, IssueNLMismatch, IssueForeignTagBytes,
		IssueControlTagMissing:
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
// quebra; LF/CR/CRLF cru gera raw-newline (bloqueante, para correção manual:
// nunca é convertido em {NL} nem removido) e também encerra o estado da linha
// para não gerar erros em cascata.
func Lint(text string, opts Options) []Issue {
	return lint(text, opts).issues
}

// LintPair valida o target em relação ao source: roda o lint dos dois com as
// mesmas opções, suprime do target os Issues cujo Code ainda tem saldo no
// source (multiset por Code) e acrescenta as comparações pareadas: runs de
// padding de quebra (nl-mismatch) e tags de controle (control-tag-missing/
// control-tag-extra). Devolve só o que sobra no target. Tags de formatação
// (itálico/normal, cor/reset) NÃO seguem o source em presença/número: cada
// texto é validado pelas próprias regras. Os Issues do source continuam
// disponíveis chamando Lint(source, opts).
func LintPair(source, target string, opts Options) []Issue {
	src := lint(source, opts)
	tgt := lint(target, opts)

	budget := make(map[IssueCode]int, len(src.issues))
	for _, issue := range src.issues {
		budget[issue.Code]++
	}
	out := make([]Issue, 0, len(tgt.issues))
	for _, issue := range tgt.issues {
		if budget[issue.Code] > 0 {
			budget[issue.Code]--
			continue
		}
		out = append(out, issue)
	}
	out = append(out, compareBreaks(src.breaks, tgt.breaks)...)
	return append(out, compareControls(src.controls, tgt.controls)...)
}

// lintResult é o que a análise de um texto produz: Issues próprios, runs de
// quebra e tags de controle (as duas últimas alimentam o LintPair).
type lintResult struct {
	issues   []Issue
	breaks   []breakRun
	controls []controlToken
}

func lint(text string, opts Options) lintResult {
	if opts.Disabled {
		return lintResult{}
	}
	l := &linter{opts: opts, text: text, line: 1}
	l.run()
	return lintResult{issues: l.issues, breaks: l.breaks, controls: l.controls}
}

type effectKind int

const (
	effectNone effectKind = iota
	effectItalicOpen
	effectItalicClose
	effectColor
	effectColorReset
	effectLineBreak
	effectEnd
	effectEsc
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

	// Itálico com abre/fecha de verdade: {TEXT_ITALIC} abre e {TEXT_NORMAL}
	// fecha (nas duas famílias), nunca paridade de toggles.
	italicOpen  bool
	italicTag   string
	italicLine  int
	italicStart int
	italicEnd   int

	colorTag   string
	colorLine  int
	colorStart int
	colorEnd   int

	// escaped: já passou por {ESC}, o fim definitivo do bloco (FF13).
	escaped bool
	// afterEnd: passou por {END} e ainda não veio {ESC}; só ESC/ART/ART2/LINE
	// são aceitas nesse trecho.
	afterEnd bool
	// breaks: runs de tags de quebra consecutivas, comparados no LintPair.
	breaks []breakRun
	// controls: tags de controle (tudo que não é formatação nem quebra),
	// comparadas por multiset no LintPair.
	controls []controlToken

	// Cauda de texto depois do último {END}/{ESC}: contada em runes (tags não
	// contam), com sinais agregados e um clip curto para o log de runtime.
	seenEnd      bool
	tailRunes    int
	tailTags     int
	tailLine     int
	tailStart    int
	tailEnd      int
	tailTextEnd  int
	tailText     []rune
	tailWord     []rune
	tailHasAmp   bool
	tailHasConj  bool
	tailHasPunct bool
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
			l.flushTailWord()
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
			if l.seenEnd {
				l.tailTags++
			}
			if len(issues) == 0 {
				l.recordControl(inner, eff, i, closeIdx+1)
				l.apply(eff)
			}
			i = closeIdx + 1

		default:
			r, size := utf8.DecodeRuneInString(l.text[i:])
			l.trackTailRune(r, i, size)
			i += size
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
	case effectItalicOpen:
		// Reabrir itálico já aberto é idempotente (texto real repete
		// {TEXT_ITALIC} para fechar no codec por toggle); a posição passa a
		// ser a da última abertura, apontada se ficar sem par.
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
		if l.colorTag != "" {
			l.add(IssueUnpairedColor, eff.tag,
				"cor reaberta sem reset da anterior ("+clip(l.colorTag)+"): "+clip(eff.tag),
				eff.start, eff.end)
		}
		l.colorTag = eff.tag
		l.colorLine = l.line
		l.colorStart = eff.start
		l.colorEnd = eff.end

	case effectColorReset:
		l.colorTag = ""

	case effectLineBreak:
		l.recordBreak(eff)
		l.line++

	case effectEnd, effectEsc:
		// {END} encerra o bloco de formatação e {ESC} o texto: os dois são
		// reset de estado (itálico/cor), não no-op.
		l.italicOpen = false
		l.italicTag = ""
		l.colorTag = ""
		l.seenEnd = true
		l.tailRunes = 0
		l.tailTags = 0
		l.tailText = l.tailText[:0]
		l.tailWord = l.tailWord[:0]
		l.tailHasAmp = false
		l.tailHasConj = false
		l.tailHasPunct = false
		l.tailLine = l.line
		l.tailStart = eff.start
		l.tailEnd = eff.end
		l.tailTextEnd = eff.end
		if eff.kind == effectEsc {
			l.afterEnd = false
			l.escaped = true
		} else {
			l.afterEnd = true
		}
	}
}

// trackTailRune agrega o texto que vem depois do último {END}/{ESC}: conta
// runes, guarda um clip curto (até 81 runes) e sinais (&, conjunção,
// pontuação) para a mensagem de diagnóstico do log de runtime.
func (l *linter) trackTailRune(r rune, pos, size int) {
	if !l.seenEnd {
		return
	}
	l.tailRunes++
	l.tailTextEnd = pos + size
	if len(l.tailText) <= 80 {
		l.tailText = append(l.tailText, r)
	}
	switch {
	case r == '&':
		l.tailHasAmp = true
	case unicode.IsPunct(r):
		l.tailHasPunct = true
	}
	if unicode.IsLetter(r) {
		if len(l.tailWord) < 16 {
			l.tailWord = append(l.tailWord, unicode.ToLower(r))
		}
		return
	}
	l.flushTailWord()
}

func (l *linter) flushTailWord() {
	if len(l.tailWord) == 0 {
		return
	}
	if tailConjunctions[string(l.tailWord)] {
		l.tailHasConj = true
	}
	l.tailWord = l.tailWord[:0]
}

// tailIssue monta o aviso/erro da cauda com um clip curto do texto: isso é
// diagnóstico local do log de runtime (pode inflar o log, é aceitável). O
// texto do jogo nunca vai para testes, fixtures ou docs; aqui ele só existe na
// mensagem gerada em runtime a partir dos dados. Line/Start/End localizam o
// bloco (o chamador acrescenta a chave/índice do artefato).
func (l *linter) tailIssue(code IssueCode, prefix string) Issue {
	line := l.tailLine
	start := l.tailEnd
	end := l.tailTextEnd
	if end < start {
		end = start
	}
	return Issue{
		Code: code,
		Message: fmt.Sprintf(
			"%s: %d caracteres, %d tag(s), & %s, conjunção %s, pontuação %s, linha %d, offsets %d-%d, cauda %q",
			prefix, l.tailRunes, l.tailTags,
			yesNo(l.tailHasAmp), yesNo(l.tailHasConj), yesNo(l.tailHasPunct),
			line, start, end, clip(string(l.tailText))),
		Line: line, Start: start, End: end,
	}
}

func yesNo(v bool) string {
	if v {
		return "sim"
	}
	return "não"
}

// finishText fecha a validação no FIM do texto, não em cada quebra de linha:
// cor/itálico podem atravessar {NL}/{LINE} e só precisam fechar antes do fim
// (ou de um reset). Tratar a quebra como fim acusava "sem reset" em textos
// válidos, como o original do próprio jogo. {END}/{ESC} já resetam o estado
// antes daqui, então só sobra o que ficou aberto sem bloco de fim.
func (l *linter) finishText() {
	if l.colorTag != "" {
		l.addAt(l.colorLine, IssueUnpairedColor, l.colorTag,
			"cor sem reset: "+clip(l.colorTag), l.colorStart, l.colorEnd)
		l.colorTag = ""
	}
	if l.italicOpen {
		l.addAt(l.italicLine, IssueUnpairedItalic, l.italicTag,
			"itálico sem par: "+clip(l.italicTag), l.italicStart, l.italicEnd)
		l.italicOpen = false
		l.italicTag = ""
	}
	l.flushTailWord()
	if l.tailRunes > tailMaxRunes {
		l.issues = append(l.issues,
			l.tailIssue(IssueTailTooLong, "texto após fim de bloco excede o limite"))
	} else if l.tailRunes > tailWarnRunes {
		l.issues = append(l.issues,
			l.tailIssue(IssueLongTail, "texto longo após fim de bloco"))
	}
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

	// {ESC} é o fim definitivo do bloco: depois dele não pode haver NENHUMA
	// tag, só texto (nome curto de falante/falantes com &/conjunção).
	if l.escaped {
		return effect{}, l.tagAfterEnd(tag, start, end)
	}
	// Depois de {END} só continuam o bloco {ESC}, {ART}, {ART2} e {LINE}.
	if l.afterEnd && !afterEndAllowed[name] {
		return effect{}, l.tagAfterEnd(tag, start, end)
	}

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
		case "TEXT_ITALIC":
			return effect{kind: effectItalicOpen, tag: tag, start: start, end: end}, nil
		case "TEXT_NORMAL":
			return effect{kind: effectItalicClose, tag: tag, start: start, end: end}, nil
		case "LINE":
			return effect{kind: effectLineBreak, tag: tag, start: start, end: end}, nil
		case "END":
			return effect{kind: effectEnd, tag: tag, start: start, end: end}, nil
		case "ESC":
			return effect{kind: effectEsc, tag: tag, start: start, end: end}, nil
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
			return effect{kind: effectLineBreak, tag: tag, start: start, end: end}, nil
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

func (l *linter) tagAfterEnd(tag string, start, end int) []Issue {
	return []Issue{{
		Code: IssueTagAfterEnd, Tag: tag, Message: "tag depois de {ESC}: " + clip(tag),
		Line: l.line, Start: start, End: end,
	}}
}

// breakRun é um run de tags de quebra imediatamente consecutivas. LINE e NL
// (FF13) e TEXT_NEWLINE/\n (FFX) contam igualmente como quebra: o que importa é
// a sequência de runs, não o nome da tag.
type breakRun struct {
	count int
	line  int
	start int
	end   int
}

func (l *linter) recordBreak(eff effect) {
	if n := len(l.breaks); n > 0 && l.breaks[n-1].end == eff.start {
		l.breaks[n-1].count++
		l.breaks[n-1].end = eff.end
		return
	}
	l.breaks = append(l.breaks, breakRun{count: 1, line: l.line, start: eff.start, end: eff.end})
}

// compareBreaks compara SÓ os runs de padding (N >= 2). Um {NL} sozinho é
// quebra natural: o tradutor pode mover, remover ou acrescentar. Um run de N
// >= 2 (padding/parágrafo) do source precisa existir no target com a mesma
// contagem e na mesma ordem; padding a mais, a menos, com contagem diferente
// ou fora de ordem vira nl-mismatch (bloqueante). NL e LINE contam como a
// mesma quebra.
func compareBreaks(source, target []breakRun) []Issue {
	src := paddingRuns(source)
	tgt := paddingRuns(target)
	total := len(src)
	if len(tgt) > total {
		total = len(tgt)
	}
	var issues []Issue
	for i := 0; i < total; i++ {
		want, got := 0, 0
		if i < len(src) {
			want = src[i].count
		}
		if i < len(tgt) {
			got = tgt[i].count
		}
		if want == got {
			continue
		}
		issue := Issue{
			Code: IssueNLMismatch,
			Tag:  "{NL}",
			Message: fmt.Sprintf(
				"padding de quebra diferente na posição %d: source=%d, target=%d", i+1, want, got),
			Line: 1,
		}
		if i < len(tgt) {
			issue.Line = tgt[i].line
			issue.Start = tgt[i].start
			issue.End = tgt[i].end
		}
		issues = append(issues, issue)
	}
	return issues
}

func paddingRuns(runs []breakRun) []breakRun {
	out := make([]breakRun, 0, len(runs))
	for _, run := range runs {
		if run.count >= 2 {
			out = append(out, run)
		}
	}
	return out
}

// controlToken é uma tag de controle (classe + payload normalizado) com a
// posição da primeira ocorrência.
type controlToken struct {
	token string
	tag   string
	line  int
	start int
	end   int
}

// recordControl guarda as tags que não são formatação nem quebra: elas são
// comparadas por multiset no LintPair. Formatação (itálico/normal, cor/reset)
// é livre e quebras têm regra própria (compareBreaks).
func (l *linter) recordControl(inner string, eff effect, start, end int) {
	switch eff.kind {
	case effectItalicOpen, effectItalicClose, effectColor, effectColorReset, effectLineBreak:
		return
	}
	name, rest, hasColon := strings.Cut(inner, ":")
	token := strings.ToUpper(strings.TrimSpace(name))
	if hasColon {
		parts := strings.Split(rest, ":")
		for i := range parts {
			parts[i] = strings.ToUpper(strings.TrimSpace(parts[i]))
		}
		token += ":" + strings.Join(parts, ":")
	}
	l.controls = append(l.controls, controlToken{
		token: token, tag: l.text[start:end],
		line: l.line, start: start, end: end,
	})
}

// controlKey é a identidade de comparação da tag de controle: classe+payload,
// exceto SPACE/RAW/END/ESC, que comparam só a presença da classe (os bytes de
// SPACE/RAW variam por idioma).
func controlKey(token string) (class, key string) {
	class, _, _ = strings.Cut(token, ":")
	switch class {
	case "SPACE", "RAW", "END", "ESC":
		return class, class
	}
	return class, token
}

// compareControls exige no target cada tag de controle do source (multiset):
// faltou uma estrutural → control-tag-missing (bloqueante); faltou qualquer
// outra → control-tag-missing-lenient (aviso); sobrou → control-tag-extra
// (aviso). A ordem não importa.
func compareControls(source, target []controlToken) []Issue {
	srcCount := make(map[string]int, len(source))
	tgtCount := make(map[string]int, len(target))
	tgtFirst := make(map[string]controlToken, len(target))
	for _, tok := range source {
		_, key := controlKey(tok.token)
		srcCount[key]++
	}
	for _, tok := range target {
		_, key := controlKey(tok.token)
		tgtCount[key]++
		if _, ok := tgtFirst[key]; !ok {
			tgtFirst[key] = tok
		}
	}

	var issues []Issue
	seen := make(map[string]bool, len(source))
	for _, tok := range source {
		class, key := controlKey(tok.token)
		if seen[key] {
			continue
		}
		seen[key] = true
		missing := srcCount[key] - tgtCount[key]
		if missing <= 0 {
			continue
		}
		code := IssueControlTagMissingLenient
		if strictControls[class] {
			code = IssueControlTagMissing
		}
		issues = append(issues, Issue{
			Code: code, Tag: tok.tag,
			Message: fmt.Sprintf("tag de controle ausente no target: %s (%d)", key, missing),
			Line:    1,
		})
	}
	seen = make(map[string]bool, len(target))
	for _, tok := range target {
		_, key := controlKey(tok.token)
		if seen[key] {
			continue
		}
		seen[key] = true
		extra := tgtCount[key] - srcCount[key]
		if extra <= 0 {
			continue
		}
		first := tgtFirst[key]
		issues = append(issues, Issue{
			Code: IssueControlTagExtra, Tag: first.tag,
			Message: fmt.Sprintf("tag de controle sobrando no target: %s (%d)", key, extra),
			Line:    first.line, Start: first.start, End: first.end,
		})
	}
	return issues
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

	// afterEndAllowed são as únicas tags que continuam o bloco depois de
	// {END}: o par normal {ESC} e as transições de arte/sistema.
	afterEndAllowed = map[string]bool{"ESC": true, "ART": true, "ART2": true, "LINE": true}
	// strictControls são as tags de controle ESTRUTURAIS: faltando no target
	// viram control-tag-missing (bloqueante). As demais viram
	// control-tag-missing-lenient (aviso).
	strictControls = map[string]bool{
		"ART": true, "ART2": true, "B": true, "BTN": true,
		"ICON": true, "VAR": true, "CTR": true, "PAGE": true,
	}
	// tailConjunctions alimenta só o resumo da cauda (nunca o texto).
	tailConjunctions = map[string]bool{
		"e": true, "ou": true, "mas": true, "porem": true, "porém": true,
		"contudo": true, "entretanto": true, "todavia": true,
		"and": true, "or": true, "but": true, "y": true, "et": true,
	}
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
