// Package po implementa o formato PO (gettext) de exportação/importação dos
// textos de localização — o artefato que as ferramentas CAT de verdade
// (Poedit, OmegaT, Crowdin) abrem sem reclamar de XML nem de esquema.
//
// Gramática do artefato:
//
//	<header> := msgid "" / msgstr "" + linhas "Campo: valor\n"
//	<entry>  := <comentário extraído> <referência> <msgctxt> <msgid> <msgstr>
//
// O canal de metadados é o comentário extraído "#. import: {json}": o JSON
// carrega o que o import precisa para reconstruir a coordenada da row no
// binário (arquivo, entrada, índice, campo e hash de referência). O msgctxt
// ("<entrada>|<índice>") e o "#:" ("<arquivo>:<índice>") são a cópia legível:
// o tradutor vê onde a string está, e o import ainda funciona se o editor
// bagunçar (ou remover) o JSON.
//
// O par traduzível é o do slot `us`: msgid = o original de data/ (Source) e
// msgstr = a tradução que vive em mods/ (Target). Os demais idiomas PRESENTES
// na Collection (ch/de/fr/it/jp/kr/sp no FFX; gr/ck/uk/ru também no FF13)
// entram como REFERÊNCIAS read-only em "#. ref[<idioma>]", em ordem
// alfabética. O msgstr (target) é sempre o último campo da entrada.
package po

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	logging "ffresources/internal/shared/logging"
	"ffresources/internal/shared/textkey"
)

// extensionPO é a extensão produzida pelo formatter PO.
const extensionPO = ".po"

const (
	// metaPrefix marca o comentário extraído com o JSON de metadados:
	// "#. import: {...}". O prefixo é o que separa o canal de metadados
	// dos comentários "#." que o tradutor escreve à mão.
	metaPrefix = "import:"
	// refPrefix marca o comentário extraído com a referência de um idioma:
	// "#. ref[sp]: texto".
	refPrefix = "ref["
)

// Versões da gramática PO: a v4 (atual) carrega o gtk1 no `key` do JSON de
// metadados, a v3 carregava a SourceKey legada, a v2 saía sem chave e a v1 é a
// sem X-Format-Version (só leitura).
const (
	formatVersion = 4
	keyVersion    = 3
)

// importMeta é o JSON de metadados que viaja no comentário "#. import:".
// É o canal principal do import: com ele a row é reconstruída sem depender
// de parsing de msgctxt nem do "#:" (que o editor pode reformatar/remover).
type importMeta struct {
	// File é a key canônica do store (versão + caminho do arquivo).
	File string `json:"file"`
	// Name é o id da entrada (chave da Collection).
	Name string `json:"name"`
	// Index é a posição da row no binário (a coordenada com Field).
	Index *int `json:"index,omitempty"`
	// Field é o qualificador da row (objects: name/desc/ability1…;
	// lockit: game/utf8). Vazio para events/help/tabelas.
	Field string `json:"field,omitempty"`
	// Lang é o slot do par traduzível (us).
	Lang string `json:"lang"`
	// Hash é o hash do ORIGINAL (data/) no formato de artefato ("$"+hex).
	// Vazio quando o original é em branco (linha sem hash).
	Hash string `json:"hash"`
	// Key é a identidade da row: gtk1 na v4, SourceKey (hash do us +
	// ocorrência) na v3. Ausente em artefatos v1/v2 e no modo v2 atual —
	// o import cai no posicional.
	Key string `json:"key,omitempty"`
}

// POFormatter serializa/deserializa a Collection no formato PO (gettext).
type POFormatter struct{}

// Extension retorna a extensão produzida por este formatter.
func (POFormatter) Extension() string {
	return extensionPO
}

// Marshal serializa a Collection completa (todos os idiomas como
// referência).
func (f POFormatter) Marshal(c dto.Collection) ([]byte, error) {
	return f.MarshalOptions(c, formatters.DefaultOptions())
}

// MarshalOptions serializa com o perfil neutro (idiomas, identidade, dedup).
func (f POFormatter) MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return f.marshal(c, opts)
}

// MarshalLangs serializa a Collection com as REFERÊNCIAS apenas nos idiomas
// pedidos (nil/vazio = todos os idiomas suportados além do `us`).
func (f POFormatter) MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	return f.MarshalOptions(c, opts)
}

// Unmarshal parseia o PO de volta para a Collection (DTO), com rows ordenadas
// por Index para a reconstrução posicional do binário.
func (f POFormatter) Unmarshal(data []byte) (dto.Collection, error) {
	return f.UnmarshalOptions(data, formatters.DefaultOptions())
}

// UnmarshalOptions parseia respeitando o idioma fonte e a identidade.
func (f POFormatter) UnmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
	return unmarshalOptions(data, opts)
}

func (f POFormatter) UnmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	entries, err := parsePO(string(data))
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	info := formatters.DocumentInfo{}
	for _, e := range entries {
		if e.msgctxt != "" || e.msgid != "" {
			continue
		}
		info = poHeaderInfo(e.msgstr)
		break
	}
	c, err := unmarshalOptions(data, opts)
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	return c, info, nil
}

// declaredVersion é a X-Format-Version do cabeçalho (0 = sem declaração,
// artefato v1).
func declaredVersion(entries []poEntry) int {
	for _, e := range entries {
		if e.msgctxt != "" || e.msgid != "" {
			continue
		}
		for line := range strings.SplitSeq(e.msgstr, "\n") {
			name, field, found := strings.Cut(strings.TrimSpace(line), ": ")
			if !found || name != "X-Format-Version" {
				continue
			}
			if n, err := strconv.Atoi(strings.TrimSpace(field)); err == nil {
				return n
			}
		}
		return 0
	}
	return 0
}

func poHeaderInfo(value string) formatters.DocumentInfo {
	info := formatters.DocumentInfo{}
	source, target := "", ""
	version := 0
	for line := range strings.SplitSeq(value, "\n") {
		name, field, found := strings.Cut(strings.TrimSpace(line), ": ")
		if !found {
			continue
		}
		switch name {
		case "X-Source-Language":
			source = strings.ToLower(strings.TrimSpace(field))
		case "X-Target-Language":
			target = strings.ToLower(strings.TrimSpace(field))
		case "X-Format-Version":
			if n, err := strconv.Atoi(strings.TrimSpace(field)); err == nil {
				version = n
			}
		}
	}
	if source == "" || target == "" {
		return info
	}
	if _, err := formatters.LanguagePairSuffix(source, target); err != nil {
		return info
	}
	return formatters.DocumentInfo{
		FormatVersion: version,
		SourceLang:    source,
		TargetLang:    target,
		Declared:      true,
	}
}

// marshal é o motor único da escrita: cabeçalho PO + uma entrada por row,
// na ordem das entradas (SortedKeys) e das rows (Index).
func (f POFormatter) marshal(c dto.Collection, opts formatters.Options) ([]byte, error) {
	refs := referenceLanguages(c, opts)
	blocks := make([]string, 0)
	for _, id := range c.SortedKeys() {
		entry := c[id]
		rows := opts.SortedRows(entry.Rows)
		for _, row := range rows {
			block, err := writeEntry(entry, id, row, refs, opts)
			if err != nil {
				return nil, err
			}
			if block != "" {
				blocks = append(blocks, block)
			}
		}
	}
	var b strings.Builder
	writeHeader(&b, opts)
	for _, block := range blocks {
		b.WriteString("\n") // linha em branco entre as entradas
		b.WriteString(block)
	}
	return []byte(b.String()), nil
}

// writeHeader grava o cabeçalho PO: a entrada msgid ""/msgstr "" que as
// ferramentas CAT leem como metadados do arquivo (o idioma alvo é o PT-BR —
// a tradução vive no slot `us` do binário, como em todo o app).
func writeHeader(b *strings.Builder, opts formatters.Options) {
	// Gramática explícita: Version2/Version3 mantêm as antigas (só as
	// ferramentas avulsas pedem) e o default/VersionCurrent grava a v4.
	version := formatVersion
	switch opts.WriteVersion {
	case formatters.Version2:
		version = 2
	case formatters.Version3:
		version = keyVersion
	}
	b.WriteString("msgid \"\"\n")
	b.WriteString("msgstr \"\"\n")
	for _, field := range []string{
		"Project-Id-Version: FFX Resources",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
		"Language: " + opts.TargetLanguage(),
		"X-Format-Version: " + strconv.Itoa(version),
		"X-Source-Language: " + opts.Source(),
		"X-Target-Language: " + opts.Target(),
	} {
		b.WriteString("\"" + escapePO(field) + "\\n\"\n")
	}
}

// writeEntry monta UMA row como entrada PO: metadados (JSON), referências
// dos outros idiomas, referência de arquivo, contexto e o par msgid/msgstr.
// "" quando a row não tem nem original nem tradução (não vira entrada:
// msgid/msgstr vazios são ruído no PO).
func writeEntry(entry dto.FileEntry, id string, row dto.TextRow, refs []string, opts formatters.Options) (string, error) {
	source := row.Source
	if source == "" {
		source = row.Text[opts.Source()]
	}
	target := row.Target
	if source == "" && target == "" {
		return "", nil
	}

	entryID := entryName(entry, id)
	index := row.Index
	// v4: gtk1 na chave; v3: SourceKey legada; v2: sem chave (o import cai
	// no posicional, como nos artefatos v2 antigos).
	rowKey := ""
	switch opts.WriteVersion {
	case formatters.Version2:
		rowKey = ""
	case formatters.Version3:
		rowKey = row.Key
	default:
		key, err := formatters.KeyForRow(entry, row, formatters.RowAnchorLocale(row, opts), opts)
		if err != nil {
			return "", err
		}
		rowKey = key
	}
	meta := importMeta{
		File:  entry.Metadata.Key,
		Name:  entryID,
		Index: &index,
		Field: row.Name,
		Lang:  opts.Source(),
		Hash:  hash.Prefix(row.Hash[opts.Source()]),
		Key:   rowKey,
	}
	payload, err := json.Marshal(meta)
	if err != nil {
		// json.Marshal de uma struct simples não falha — mas o artefato não
		// pode perder o canal de metadados por causa disso.
		logging.Warn("po: serializando metadados: %v", err)
	}

	var b strings.Builder
	b.WriteString("#. " + metaPrefix + " " + string(payload) + "\n")
	// Sem o idioma-fonte as referências não saem (a row existe só pelo alvo,
	// se houver tradução).
	if source != "" {
		for _, lang := range refs {
			text := row.Text[lang]
			if text == "" {
				continue
			}
			b.WriteString("#. " + refPrefix + lang + "]: " + escapePO(text) + "\n")
		}
	}
	b.WriteString("#: " + entry.Metadata.Key + ":" + strconv.Itoa(row.Index) + "\n")
	b.WriteString("msgctxt \"" + escapePO(contextOf(entryID, row)) + "\"\n")
	b.WriteString("msgid \"" + escapePO(source) + "\"\n")
	b.WriteString("msgstr \"" + escapePO(target) + "\"\n")
	return b.String(), nil
}

// entryName resolve o id da entrada (metadata.ID; a chave da Collection é o
// fallback).
func entryName(entry dto.FileEntry, mapKey string) string {
	if entry.Metadata.ID != "" {
		return entry.Metadata.ID
	}
	return mapKey
}

// contextOf monta o msgctxt: "<entrada>|<índice>" — mais o campo da row
// quando existe (objects/lockit compartilham índice entre campos).
func contextOf(id string, row dto.TextRow) string {
	ctx := id + "|" + strconv.Itoa(row.Index)
	if row.Name != "" {
		ctx += "|" + row.Name
	}
	return ctx
}

// referenceLanguages devolve os idiomas de REFERÊNCIA presentes na própria
// Collection: todas as chaves de Text, menos o `us` (que é o par traduzível),
// ordenadas alfabeticamente. A lista é data-driven de propósito: o FF13 usa
// códigos que não existem no catálogo do FFX (gr, ck, uk, ru) e o PO não pode
// depender de uma lista fixa de outro jogo. langs nil/vazio = todos os
// idiomas presentes; com filtro, só os pedidos que também existem no DTO.
func referenceLanguages(c dto.Collection, opts formatters.Options) []string {
	langs := opts.Languages
	filter := len(langs) > 0
	wanted := make(map[string]bool, len(langs))
	for _, lang := range langs {
		lang = strings.TrimSpace(lang)
		if lang != "" && lang != opts.Source() {
			wanted[lang] = true
		}
	}

	present := make(map[string]bool)
	for _, id := range c.SortedKeys() {
		for _, row := range c[id].Rows {
			for lang := range row.Text {
				if lang == opts.Source() || lang == "" {
					continue
				}
				if filter && !wanted[lang] {
					continue
				}
				present[lang] = true
			}
		}
	}
	out := make([]string, 0, len(present))
	for lang := range present {
		out = append(out, lang)
	}
	sort.Strings(out)
	return out
}

// escapePO escapa um texto para uma string PO (C-like): barra invertida,
// aspas, LF, CR e TAB. O texto do jogo pode trazer qualquer coisa — as tags
// ({TEXT_NEWLINE}, {PC:00:TIDUS}) não precisam de escape; aspas e quebras
// de linha, sim.
func escapePO(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 8)
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// unescapePO desfaz escapePO. Sequência desconhecida mantém o backslash e o
// caractere (leniente, como o parser de .strings do app).
func unescapePO(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	esc := false
	for _, r := range s {
		if esc {
			switch r {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			default:
				b.WriteByte('\\')
				b.WriteRune(r)
			}
			esc = false
			continue
		}
		if r == '\\' {
			esc = true
			continue
		}
		b.WriteRune(r)
	}
	if esc {
		b.WriteByte('\\')
	}
	return b.String()
}

// poEntry é uma entrada já parseada do arquivo PO.
type poEntry struct {
	extracted []string // comentários "#."
	refs      []string // referências "#:"
	msgctxt   string
	msgid     string
	msgstr    string
	hasMsgid  bool
	hasMsgstr bool
	plural    bool // msgid_plural/msgstr[n]: o jogo não tem plurais
	line      int  // linha física do msgstr (1-based)
}

// addComment guarda um comentário da entrada. Só os extraídos ("#.") e as
// referências ("#:") interessam; comentário do tradutor ("# ") e flags
// ("#,") são ignorados.
func (e *poEntry) addComment(line string) {
	switch {
	case strings.HasPrefix(line, "#."):
		e.extracted = append(e.extracted, strings.TrimSpace(line[2:]))
	case strings.HasPrefix(line, "#:"):
		e.refs = append(e.refs, strings.TrimSpace(line[2:]))
	}
}

// parsePO quebra o arquivo em entradas. Tolera: comentários em qualquer
// ordem, entradas sem linha em branco entre elas, strings quebradas em
// linhas de continuação e entradas obsoletas do gettext ("#~").
func parsePO(text string) ([]poEntry, error) {
	var out []poEntry
	var cur poEntry
	flush := func() {
		if cur.hasMsgid || cur.hasMsgstr || cur.msgctxt != "" ||
			len(cur.extracted) > 0 || len(cur.refs) > 0 {
			out = append(out, cur)
		}
		cur = poEntry{}
	}

	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(strings.TrimRight(lines[i], "\r"))
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "#~") {
			continue // entrada obsoleta (gettext): ignorada
		}
		if strings.HasPrefix(line, "#") {
			cur.addComment(line)
			continue
		}

		switch {
		case isPOKeyword(line, "msgctxt"):
			if cur.hasMsgid || cur.hasMsgstr {
				flush() // entrada nova sem linha em branco no meio
			}
			value, last, err := readPOValue(lines, i, "msgctxt")
			if err != nil {
				return nil, err
			}
			cur.msgctxt = value
			i = last
		case isPOKeyword(line, "msgid_plural"):
			cur.plural = true
			i = skipPOValue(lines, i)
		case isPOKeyword(line, "msgid"):
			if cur.hasMsgid || cur.hasMsgstr {
				flush() // entrada nova sem linha em branco no meio
			}
			value, last, err := readPOValue(lines, i, "msgid")
			if err != nil {
				return nil, err
			}
			cur.msgid = value
			cur.hasMsgid = true
			i = last
		case strings.HasPrefix(line, "msgstr["):
			cur.plural = true
			i = skipPOValue(lines, i)
		case isPOKeyword(line, "msgstr"):
			value, last, err := readPOValue(lines, i, "msgstr")
			if err != nil {
				return nil, err
			}
			cur.msgstr = value
			cur.hasMsgstr = true
			cur.line = i + 1
			i = last
		}
	}
	flush()
	return out, nil
}

// isPOKeyword informa se a linha começa pela keyword PO exata (o nome
// precisa ser seguido de espaço — "msgid_plural" não é "msgid").
func isPOKeyword(line, keyword string) bool {
	return line == keyword || strings.HasPrefix(line, keyword+" ")
}

// readPOValue lê o valor de uma keyword PO a partir da linha i, consumindo
// as linhas de continuação ("..."). Devolve o valor e o índice da última
// linha consumida.
func readPOValue(lines []string, i int, keyword string) (string, int, error) {
	rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), keyword))
	if !strings.HasPrefix(rest, "\"") {
		return "", i, fmt.Errorf("po: %s sem valor na linha %d", keyword, i+1)
	}
	var b strings.Builder
	b.WriteString(unescapePO(stripQuotes(rest)))
	last := i
	for last+1 < len(lines) {
		next := strings.TrimSpace(strings.TrimRight(lines[last+1], "\r"))
		if !strings.HasPrefix(next, "\"") {
			break
		}
		b.WriteString(unescapePO(stripQuotes(next)))
		last++
	}
	return b.String(), last, nil
}

// stripQuotes remove as aspas que cercam o valor PO.
func stripQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) {
		return s[1 : len(s)-1]
	}
	return strings.Trim(s, `"`)
}

// skipPOValue consome o valor de uma keyword e as linhas de continuação,
// sem exigir que o valor seja uma string entre aspas — é o caso das
// formas plurais ("msgstr[0] ..."), que o app ignora.
func skipPOValue(lines []string, i int) int {
	last := i
	for last+1 < len(lines) {
		next := strings.TrimSpace(strings.TrimRight(lines[last+1], "\r"))
		if !strings.HasPrefix(next, "\"") {
			break
		}
		last++
	}
	return last
}

// unmarshal parseia o PO de volta para a Collection (DTO).
//
// A row é montada pelo JSON de metadados quando ele existe; sem ele, o
// msgctxt ("<entrada>|<índice>[|<campo>]") e a referência "#:"
// ("<arquivo>:<índice>") reconstroem a mesma coordenada — a redundância é
// proposital: o tradutor sempre vê o contexto, e o import não depende de um
// único canal.
func unmarshal(data []byte) (dto.Collection, error) {
	return unmarshalOptions(data, formatters.DefaultOptions())
}

// unmarshalOptions é o parse com o perfil neutro.
func unmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
	entries, err := parsePO(string(data))
	if err != nil {
		return nil, err
	}
	version := declaredVersion(entries)

	// O artefato multi-escopo pode ter entradas com o mesmo Metadata.ID
	// (path da unidade) em parts/variantes diferentes — o Metadata.Key
	// (partN_v/path) é o discriminador. Agrupa por (key, id) para não fundir
	// parts/variantes distintas; o mesmo key/id em blocos de plataformas
	// diferentes continua sendo a mesma entrada (rows com gtk1 por plataforma).
	type poGroup struct{ key, id string }
	groups := make(map[poGroup]*dto.FileEntry)
	for _, e := range entries {
		if e.plural {
			continue // o jogo não tem plurais
		}
		if e.msgctxt == "" && e.msgid == "" {
			continue // cabeçalho do PO
		}
		row, id, key, ok := e.toRow(opts)
		if !ok {
			continue
		}
		// v4: a chave declarada é gtk1; v3 e anteriores voltam intactas,
		// sem nenhuma reinterpretação.
		if version >= formatVersion && row.Key != "" {
			if _, err := textkey.Parse(row.Key); err != nil {
				return nil, fmt.Errorf("po: chave da row %s[%d] não é gtk1 (v4): %w", id, row.Index, err)
			}
		}
		g := poGroup{key: key, id: id}
		entry, exists := groups[g]
		if !exists {
			entry = &dto.FileEntry{Metadata: dto.Metadata{Key: key, ID: id}}
			groups[g] = entry
		}
		entry.Rows = append(entry.Rows, row)
	}

	keys := make([]poGroup, 0, len(groups))
	for g := range groups {
		keys = append(keys, g)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].key != keys[j].key {
			return keys[i].key < keys[j].key
		}
		return keys[i].id < keys[j].id
	})
	collection := make(dto.Collection, len(groups))
	used := make(map[string]bool, len(groups))
	for _, g := range keys {
		entry := groups[g]
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		entry.Metadata = entry.Metadata.WithRowCount(len(entry.Rows))
		mapKey := g.id
		if mapKey == "" || used[mapKey] {
			mapKey = g.key
			if mapKey == "" || used[mapKey] {
				mapKey = g.key + "\x00" + g.id
			}
		}
		used[mapKey] = true
		collection[mapKey] = *entry
	}
	return collection, nil
}

// toRow monta a row da entrada: coordenada (Index, Name), hash de
// referência, source (msgid) e target (msgstr).
func (e *poEntry) toRow(opts formatters.Options) (dto.TextRow, string, string, bool) {
	meta, hasMeta := e.metadata()

	// msgctxt: "<entrada>|<índice>[|<campo>]".
	ctxParts := strings.Split(e.msgctxt, "|")
	ctxID := strings.TrimSpace(ctxParts[0])
	ctxIndex := -1
	if len(ctxParts) > 1 {
		if n, err := strconv.Atoi(strings.TrimSpace(ctxParts[1])); err == nil && n >= 0 {
			ctxIndex = n
		}
	}
	ctxField := ""
	if len(ctxParts) > 2 {
		ctxField = strings.TrimSpace(strings.Join(ctxParts[2:], "|"))
	}

	// Referência "#: <arquivo>:<índice>".
	refFile, refIndex := "", -1
	if len(e.refs) > 0 {
		refFile, refIndex = splitReference(e.refs[0])
	}

	key := meta.File
	if key == "" {
		key = refFile
	}
	id := meta.Name
	if id == "" {
		id = ctxID
	}
	if id == "" {
		id = stemOf(key)
	}
	if id == "" || key == "" {
		logging.Warn("po: entrada sem arquivo/identificação — ignorada (msgctxt %q)", e.msgctxt)
		return dto.TextRow{}, "", "", false
	}

	index := ctxIndex
	if hasMeta && meta.Index != nil {
		index = *meta.Index
	}
	if index < 0 {
		index = refIndex
	}
	if index < 0 {
		index = 0
	}
	field := meta.Field
	if field == "" {
		field = ctxField
	}

	hashHex := ""
	if hasMeta {
		hashHex, _ = hash.Strip(meta.Hash)
	}

	row := dto.TextRow{
		Index:  index,
		Name:   field,
		Key:    meta.Key,
		Source: e.msgid,
		Target: e.msgstr,
		Text:   map[string]string{},
	}
	row.SetArtifactLine(e.line)
	if row.Source != "" {
		row.Text[opts.Source()] = row.Source
	}
	if hashHex != "" {
		row.Hash = map[string]string{opts.Source(): hashHex}
	}
	for lang, text := range e.referenceTexts() {
		if lang == opts.Source() || text == "" {
			continue
		}
		row.Text[lang] = text
	}

	// Integridade: o hash gravado é o do original de data/ — se o msgid do
	// artefato não bate com ele, o msgid foi editado fora do app.
	if hashHex != "" && row.Source != "" {
		if got := hash.Sum64Hex(row.Source); got != hashHex {
			logging.Warn("po: msgid alterado no artefato (%s: hash %s != %s)",
				id, hashHex, got)
		}
	}
	return row, id, key, true
}

// metadata devolve o JSON de metadados da entrada (quando existe e é válido).
func (e *poEntry) metadata() (importMeta, bool) {
	for _, comment := range e.extracted {
		if !strings.HasPrefix(comment, metaPrefix) {
			continue
		}
		raw := strings.TrimSpace(strings.TrimPrefix(comment, metaPrefix))
		var meta importMeta
		if err := json.Unmarshal([]byte(raw), &meta); err != nil {
			logging.Warn("po: metadados inválidos (%v) — usando msgctxt/referência", err)
			return importMeta{}, false
		}
		return meta, true
	}
	return importMeta{}, false
}

// referenceTexts devolve as referências read-only da entrada, por idioma
// ("#. ref[sp]: texto").
func (e *poEntry) referenceTexts() map[string]string {
	out := make(map[string]string)
	for _, comment := range e.extracted {
		if !strings.HasPrefix(comment, refPrefix) {
			continue
		}
		rest := strings.TrimPrefix(comment, refPrefix)
		before, after, ok := strings.Cut(rest, "]:")
		if !ok {
			continue
		}
		lang := strings.TrimSpace(before)
		text := unescapePO(strings.TrimSpace(after))
		if lang == "" || text == "" {
			continue
		}
		out[lang] = text
	}
	return out
}

// splitReference quebra a referência "#:" em arquivo e índice:
// "<arquivo>:<índice>". Sem índice, devolve -1.
func splitReference(ref string) (file string, index int) {
	ref = strings.TrimSpace(ref)
	idx := strings.LastIndex(ref, ":")
	if idx < 0 {
		return ref, -1
	}
	n, err := strconv.Atoi(strings.TrimSpace(ref[idx+1:]))
	if err != nil || n < 0 {
		return ref, -1
	}
	return strings.TrimSpace(ref[:idx]), n
}

// stemOf devolve o nome do arquivo sem diretório e sem extensão — o id da
// entrada quando o msgctxt não traz o nome.
func stemOf(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	path = strings.ReplaceAll(path, "\\", "/")
	if i := strings.LastIndex(path, "/"); i >= 0 {
		path = path[i+1:]
	}
	if i := strings.LastIndex(path, "."); i > 0 {
		path = path[:i]
	}
	return path
}

func init() {
	formatters.Register("po", POFormatter{})
}
