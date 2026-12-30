package strings

import (
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	stdstrings "strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	logging "ffresources/internal/shared/logging"
	"ffresources/internal/shared/textkey"
)

// parsedLine é uma linha de conteúdo decomposta.
type parsedLine struct {
	id     string
	name   string
	key    string // chave da row (v3: campo k=)
	index  int
	lang   string
	hash   string // hex bare
	ref    bool
	value  string // literal (com escapes desfeitos) ou "" quando ref
	source string // referência us de data/ (v1: campo da linha do idioma default)
	target string // tradução de mods/ — o texto que o import aplica
	lineno int    // linha física do artefato (1-based)
}

// headerInfo é o cabeçalho de bloco /*key=… row_count=… version=… source=…
// target=…*/. A versão escolhe a gramática da linha: ausente (ou 1) = v1,
// com o par source/target como CAMPOS na linha do idioma default; 2/v3 (a
// partir de pairVersion) = par como LINHAS próprias do idioma fonte/alvo do
// mapa, com o campo k=<rowkey> a partir de v3.
type headerInfo struct {
	key      string
	rowCount int
	version  int
	source   string // idioma fonte do mapa (v2+)
	target   string // idioma alvo do mapa (v2+)
}

// Unmarshal parseia o formato Strings de volta para a Collection (DTO),
// com rows ordenadas por Index para reconstrução posicional do binário.
//
// O header (key/row_count) é informativo: a key ancora a metadata da
// entrada e row_count é conferido com LogVerbose (o import reconta).
// Como no JSON, o hash é ponteiro opaco no import: refs "$hash" são
// resolvidas pela tabela hash→texto do próprio arquivo, e defs com
// xxh64(literal) != hash da chave geram só LogVerbose (texto vence).
// Literal diferente sob o mesmo hash é marcado Divergent: um editor externo
// pode ter trocado o conteúdo $hash de uma cópia por texto válido.
//
// As TRÊS versões são lidas aqui, escolhidas pelo header de cada bloco:
// v1 (artefatos antigos, sem version) mantém o par source/target como
// campos na linha do idioma default; v2/v3 têm uma linha própria para o
// idioma alvo — ela vira row.Target, o ÚNICO texto que o import aplica (a
// linha do idioma fonte é referência pristine). O v3 acrescenta o campo
// k=<rowkey> na chave da linha.
func Unmarshal(data []byte) (dto.Collection, error) {
	return unmarshalOptions(data, formatters.DefaultOptions())
}

// unmarshalOptions parseia respeitando o idioma fonte, a identidade e os
// prefixos reservados do documento.
func unmarshalOptions(data []byte, opts formatters.Options) (dto.Collection, error) {
	c, _, err := unmarshalOptionsInfo(data, opts)
	return c, err
}

func unmarshalOptionsInfo(data []byte, opts formatters.Options) (dto.Collection, formatters.DocumentInfo, error) {
	info, err := documentInfo(data)
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	c, err := unmarshalOptionsDocument(data, opts)
	if err != nil {
		return nil, formatters.DocumentInfo{}, err
	}
	return c, info, nil
}

func documentInfo(data []byte) (formatters.DocumentInfo, error) {
	info := formatters.DocumentInfo{}
	declared := false
	for raw := range stdstrings.SplitSeq(string(data), "\n") {
		h, ok, err := parseHeader(stdstrings.TrimRight(raw, "\r"))
		if err != nil {
			return formatters.DocumentInfo{}, err
		}
		if !ok {
			continue
		}
		if h.version < pairVersion {
			// Header v1: sem par declarado, mas a versão é detectável.
			if info.FormatVersion == 0 {
				info.FormatVersion = h.version
			}
			continue
		}
		if declared && (info.SourceLang != h.source || info.TargetLang != h.target) {
			return formatters.DocumentInfo{}, fmt.Errorf(
				"strings: par source/target inconsistente entre blocos (%s→%s e %s→%s)",
				info.SourceLang, info.TargetLang, h.source, h.target)
		}
		info = formatters.DocumentInfo{
			FormatVersion: h.version,
			SourceLang:    h.source,
			TargetLang:    h.target,
			Declared:      true,
		}
		declared = true
	}
	return info, nil
}

func unmarshalOptionsDocument(data []byte, opts formatters.Options) (dto.Collection, error) {
	// Um artefato multi-escopo tem VÁRIOS blocos /*key=partN_v/path*/ com o
	// mesmo id de linha (o path da unidade): o bloco (metadata.key) é a
	// identidade da entrada e o id da linha é só a coordenada dentro dela.
	// Agrupar por (blockKey, id) mantém parts/variantes separados e funde os
	// blocos do MESMO metadata.key (ex.: linhas common + específicas de
	// plataforma no artefato multi).
	type entryGroup struct {
		blockKey string
		id       string
	}
	entries := make(map[entryGroup]*dto.FileEntry)
	rows := make(map[entryGroup]map[string]*dto.TextRow) // group -> "index\x00name" -> row
	type pendingRef struct {
		group  entryGroup
		rkey   string
		lang   string
		hash   string
		target bool // linha do idioma alvo: resolve em Target, não em Text
		source bool // linha do idioma fonte (v2): o texto resolvido também é o Source
		lineno int
	}
	var refs []pendingRef
	table := make(map[string]string) // bare hash -> texto (defs do arquivo)
	blockKey := ""
	block := headerInfo{}
	expectedRows := make(map[string]int) // metadata.key -> row_count do header
	lineno := 0

	for raw := range stdstrings.SplitSeq(string(data), "\n") {
		lineno++
		line := stdstrings.TrimRight(raw, "\r")
		if stdstrings.TrimSpace(line) == "" {
			continue
		}
		h, ok, herr := parseHeader(line)
		if herr != nil {
			return nil, herr
		}
		if ok {
			if opts.StrictSource {
				if h.version >= pairVersion {
					if h.source == "" || !formatters.AliasSource(opts.Source(), h.source) {
						return nil, fmt.Errorf("strings: bloco %q declara source=%q, incompatível com source=%q da config", h.key, h.source, opts.Source())
					}
				} else if opts.Source() != "us" {
					// v1 não declara o código do source; só é seguro aceitar
					// quando a config continua no default histórico.
					return nil, fmt.Errorf("strings: bloco %q sem source declarado (formato v1); re-exporte com source=%q", h.key, opts.Source())
				}
			}
			blockKey = h.key
			block = h
			expectedRows[h.key] = h.rowCount
			continue
		}
		pl, err := parseLine(line, lineno, opts, block.version)
		if err != nil {
			return nil, err
		}
		group := entryGroup{blockKey: blockKey, id: pl.id}
		entry := entries[group]
		if entry == nil {
			entry = &dto.FileEntry{Metadata: dto.Metadata{Key: blockKey, ID: pl.id}}
			entries[group] = entry
			rows[group] = make(map[string]*dto.TextRow)
		} else if entry.Metadata.Key == "" && blockKey != "" {
			entry.Metadata.Key = blockKey
		}
		rkey := rowIdentityKey(pl, opts, block.version)
		row := rows[group][rkey]
		if row == nil {
			newRow := dto.TextRow{Index: pl.index, Name: pl.name}
			if opts.IdentityOf() == dto.IdentityKey {
				newRow.Key = pl.name
			}
			entry.Rows = append(entry.Rows, newRow)
			row = &entry.Rows[len(entry.Rows)-1]
			rows[group][rkey] = row
		}
		if pl.key != "" {
			switch {
			case block.version >= formatVersion:
				// v4: cada linha tem o seu k=<gtk1>; a row fica com a do
				// lado source (ou a do target, quando não há source) e a
				// referência só preenche se nada melhor existir.
				switch {
				case pl.lang == block.source:
					row.Key = pl.key
				case pl.lang == block.target && row.Source == "":
					row.Key = pl.key
				case row.Key == "" || !isGTK1Key(row.Key):
					row.Key = pl.key
				}
			case opts.IdentityOf() == dto.IdentityIndex:
				// v3: k=<SourceKey> só no modo posicional, onde o name não
				// é a chave.
				row.Key = pl.key
			}
		}
		if row.Hash == nil {
			row.Hash = make(map[string]string)
		}
		if row.Text == nil {
			row.Text = make(map[string]string)
		}
		row.Hash[pl.lang] = pl.hash
		// v2/v3: a linha do idioma ALVO é a tradução (Target) — o único texto
		// que o import aplica. Nunca entra em Text, que continua só com
		// idiomas de jogo. O mapa do header diz qual idioma é o alvo.
		if block.version >= pairVersion && pl.lang == block.target {
			if pl.ref {
				refs = append(refs, pendingRef{
					group: group, rkey: rkey, lang: pl.lang, hash: pl.hash,
					target: true, lineno: pl.lineno,
				})
				continue
			}
			registerDef(table, pl.hash, pl.value)
			row.Target = pl.value
			row.SetArtifactLine(pl.lineno)
			continue
		}
		// v1: o par source/target vive como CAMPOS na linha do idioma
		// default (e vale inclusive para refs — o valor pode ser "$hash" e
		// a tradução continuar explícita no target).
		if block.version < pairVersion && pl.lang == opts.Source() {
			row.Source = pl.source
			row.Target = pl.target
			if pl.target != "" {
				row.SetArtifactLine(pl.lineno)
			}
		}
		// Linha do idioma-fonte: no v2/v3 é a do mapa do header (o valor dela
		// É o source); no v1 é a do idioma default, onde o par vivia — é nela
		// que o dedup/divergente do pristine se apoia.
		isSourceLine := block.version >= pairVersion && pl.lang == block.source
		isPairLine := isSourceLine || (block.version < pairVersion && pl.lang == opts.Source())
		if pl.ref {
			refs = append(refs, pendingRef{
				group: group, rkey: rkey, lang: pl.lang, hash: pl.hash,
				source: isSourceLine, lineno: pl.lineno,
			})
			continue
		}
		if pl.hash != "" {
			if got := hash.Sum64Hex(pl.value); got != pl.hash {
				logging.Verbose("strings hash mismatch for %s[%d] lang %s: file %s vs text %s",
					pl.id, pl.index, pl.lang, pl.hash, got)
			}
			if pl.value != "" {
				if canonical, dup := table[pl.hash]; !dup {
					table[pl.hash] = pl.value
				} else if isPairLine && canonical != pl.value {
					// Literal diferente sob o mesmo hash: provavelmente um
					// editor externo substituiu $hash numa cópia. Mantê-la
					// separada do texto canônico ao aplicar o import.
					row.Divergent = true
				}
			}
		}
		row.Text[pl.lang] = pl.value
		// v2: a linha do idioma FONTE carrega o source no próprio valor —
		// preencher Source mantém a paridade com o import do v1 e com quem
		// relê o artefato pelo registry.
		if isSourceLine {
			row.Source = pl.value
		}
	}
	// Segunda passada: resolve refs pela tabela do próprio arquivo.
	for _, r := range refs {
		row := rows[r.group][r.rkey]
		if row == nil {
			continue
		}
		v, ok := table[r.hash]
		if !ok {
			logging.Verbose("strings orphan dedup reference $%s kept as-is", r.hash)
			v = hash.Prefix(r.hash)
		}
		if r.target {
			row.Target = v
			row.SetArtifactLine(r.lineno)
			continue
		}
		row.Text[r.lang] = v
		if r.source {
			row.Source = v
		}
	}
	groups := make([]entryGroup, 0, len(entries))
	for g := range entries {
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].blockKey != groups[j].blockKey {
			return groups[i].blockKey < groups[j].blockKey
		}
		return groups[i].id < groups[j].id
	})
	out := make(dto.Collection, len(entries))
	used := make(map[string]bool, len(entries))
	for _, g := range groups {
		entry := entries[g]
		dto.SortRowsBy(entry.Rows, opts.IdentityOf())
		entry.Metadata = entry.Metadata.WithRowCount(len(entry.Rows))
		if want, ok := expectedRows[entry.Metadata.Key]; ok && len(entry.Rows) != want {
			logging.Verbose("strings row_count mismatch for %s: header %d vs %d rows",
				entry.Metadata.Key, want, len(entry.Rows))
		}
		// A chave da Collection continua o id da linha quando ele é único
		// (compatível com o formato legado); com colisão entre blocks/parts,
		// usa o metadata.key (partN_v/path), que é único por escopo.
		key := g.id
		if key == "" || used[key] {
			key = entry.Metadata.Key
			if key == "" || used[key] {
				key = g.blockKey + "\x00" + g.id
			}
		}
		used[key] = true
		out[key] = *entry
	}
	return out, nil
}

// registerDef grava um literal na tabela hash→texto (a mesa das refs). Sem
// efeito quando o hash já tem def — a primeira ocorrência é a canônica.
func registerDef(table map[string]string, h, value string) {
	if value == "" {
		return
	}
	if _, dup := table[h]; !dup {
		table[h] = value
	}
}

// parseHeader lê /*key=<key> row_count=<n> [version=<v> source=<lang> target=<lang>]*/.
// Campos novos crescem pela direita e são opcionais: sem version/mapa o
// bloco é v1 (gramática legada, par como campo na linha). version
// desconhecida — ou um bloco v2 sem o mapa source/target — é ERRO: parsear
// errado em silêncio é pior que falhar.
func parseHeader(line string) (h headerInfo, ok bool, err error) {
	t := stdstrings.TrimSpace(line)
	if !stdstrings.HasPrefix(t, "/*key=") || !stdstrings.HasSuffix(t, "*/") {
		return headerInfo{}, false, nil
	}
	inner := stdstrings.TrimSuffix(stdstrings.TrimPrefix(t, "/*key="), "*/")
	idx := stdstrings.LastIndex(inner, " row_count=")
	if idx < 0 {
		return headerInfo{}, false, nil
	}
	key := stdstrings.TrimSpace(inner[:idx])
	if key == "" {
		return headerInfo{}, false, nil
	}
	// Depois do row_count vêm os pares chave=valor do formato (version,
	// source, target). O row_count é o primeiro token; o resto são campos.
	rest := stdstrings.TrimSpace(inner[idx+len(" row_count="):])
	head, tail := rest, ""
	if before, after, ok := stdstrings.Cut(rest, " "); ok {
		head, tail = before, after
	}
	n, aerr := strconv.Atoi(head)
	if aerr != nil {
		return headerInfo{}, false, nil
	}
	out := headerInfo{key: key, rowCount: n, version: 1}
	for field := range stdstrings.FieldsSeq(tail) {
		name, value, found := stdstrings.Cut(field, "=")
		if !found {
			return headerInfo{}, false, nil
		}
		switch name {
		case "version":
			v, verr := strconv.Atoi(value)
			if verr != nil || v < 1 {
				return headerInfo{}, false, nil
			}
			if v > formatVersion {
				return headerInfo{}, false, fmt.Errorf("strings: versão de formato %d não suportada (máximo %d)", v, formatVersion)
			}
			out.version = v
		case "source":
			out.source = value
		case "target":
			out.target = value
			// Campo futuro no header é ignorado (cresce pela direita).
		}
	}
	if out.version >= pairVersion {
		if out.source == "" || out.target == "" {
			return headerInfo{}, false, fmt.Errorf("strings: bloco v%d sem o mapa source=/target= do par CAT", out.version)
		}
		if out.source == out.target {
			return headerInfo{}, false, fmt.Errorf("strings: source e target do bloco são o mesmo idioma (%q)", out.source)
		}
	}
	return out, true, nil
}

// parseLine decompõe uma linha de conteúdo com âncora à direita:
// último campo = lang, penúltimo = index, resto = prefixo opaco
// (campos futuros crescem pela esquerda) com id [:name]. A versão do
// FORMATO não é campo da linha: vive só no header /*key=*/ — no primeiro
// campo da chave ela é erro de formato, nunca absorvida como prefixo.
//
// O valor pode trazer a projeção do export no formato v1:
// `<valor>║source = <esc>` e `<valor>║target = <esc>` (o escapeValue
// garante que ║ literal não existe no texto), inclusive em linha de ref
// "$hash". No v2 não há campos: o par são linhas próprias.
func parseLine(line string, lineno int, opts formatters.Options, version int) (parsedLine, error) {
	fail := func(format string, args ...any) (parsedLine, error) {
		return parsedLine{}, fmt.Errorf("strings line %d: %s", lineno, fmt.Sprintf(format, args...))
	}
	before, after, ok0 := stdstrings.Cut(line, keyValueSep)
	if !ok0 {
		return fail("missing %q separator", keyValueSep)
	}
	keyPart, rest := before, after
	before0, after0, ok00 := stdstrings.Cut(rest, "=")
	if !ok00 {
		return fail("missing = separator")
	}
	rawHash := stdstrings.TrimSpace(before0)
	bare, ok := hash.Strip(rawHash)
	if !ok || bare == "" {
		return fail("missing $hash before =")
	}
	if len(bare) != 16 {
		return fail("hash must be 16 hex chars, got %q", bare)
	}
	if _, err := hex.DecodeString(bare); err != nil {
		return fail("hash is not hex: %q", bare)
	}
	raw := stdstrings.TrimPrefix(after0, " ")
	value, source, target := splitProjection(raw)
	fields := stdstrings.Split(keyPart, ":")
	if len(fields) < 3 {
		return fail("key needs at least id:index:lang, got %q", keyPart)
	}
	lang := fields[len(fields)-1]
	if stdstrings.TrimSpace(lang) == "" {
		return fail("empty lang in %q", keyPart)
	}
	index, err := strconv.Atoi(fields[len(fields)-2])
	if err != nil || index < 0 {
		return fail("invalid index in %q", keyPart)
	}
	left := fields[:len(fields)-2]
	// v3+: o último campo do prefixo é a chave da row (v3 k=<hash#n[|name]>,
	// v4 k=<gtk1>). Removemos ANTES da regra id/name, que continua valendo
	// para o resto.
	rowKey := ""
	if version >= keyVersion && len(left) > 0 && stdstrings.HasPrefix(left[len(left)-1], "k=") {
		rowKey = stdstrings.TrimPrefix(left[len(left)-1], "k=")
		left = left[:len(left)-1]
	}
	if version >= formatVersion {
		if rowKey == "" {
			return fail("v%d sem o campo k=<gtk1> na chave %q", version, keyPart)
		}
		if _, err := textkey.Parse(rowKey); err != nil {
			return fail("k= não é gtk1: %v", err)
		}
	}
	if len(left) > 0 {
		// A versão vive só no header /*key=*/ (ParseKey a recupera). No
		// primeiro campo da chave ela é erro de formato: sem isto, seria
		// absorvida como prefixo futuro e a linha parsearia ERRADO em
		// silêncio (id="ffx", name=<id>).
		if isReservedKeyPrefix(left[0], opts) {
			return fail("unexpected version prefix in key %q", keyPart)
		}
	}
	var id, name string
	switch len(left) {
	case 0:
		return fail("missing id in %q", keyPart)
	case 1:
		id = left[0]
	default:
		// Crescimento futuro entra pela esquerda: id = penúltimo,
		// name = último do prefixo.
		id = left[len(left)-2]
		name = left[len(left)-1]
	}
	if stdstrings.TrimSpace(id) == "" {
		return fail("empty id in %q", keyPart)
	}
	pl := parsedLine{id: id, name: name, key: rowKey, index: index, lang: lang, hash: bare, source: source, target: target, lineno: lineno}
	if rv, isRef := hash.Strip(value); isRef && rv == bare {
		pl.ref = true
		return pl, nil
	}
	pl.value = unescapeValue(value)
	return pl, nil
}

// splitProjection separa o valor literal da projeção source/target gravada
// pelo export (`║source = …` e `║target = …`). Os textos vêm escapados.
func splitProjection(raw string) (value, source, target string) {
	srcMark := keyValueSep + "source = "
	trgMark := keyValueSep + "target = "
	if idx := indexUnescaped(raw, srcMark); idx >= 0 {
		value = raw[:idx]
		rest := raw[idx+len(srcMark):]
		if tIdx := indexUnescaped(rest, trgMark); tIdx >= 0 {
			source = unescapeValue(rest[:tIdx])
			target = unescapeValue(rest[tIdx+len(trgMark):])
		} else {
			source = unescapeValue(rest)
		}
		return value, source, target
	}
	if idx := indexUnescaped(raw, trgMark); idx >= 0 {
		value = raw[:idx]
		target = unescapeValue(raw[idx+len(trgMark):])
		return value, "", target
	}
	return raw, "", ""
}

// indexUnescaped devolve o índice da primeira ocorrência de marker que NÃO
// está escapada: escapeValue grava `\║` para um ║ literal, então o marcador
// só vale quando o ║ tem um número PAR de backslashes imediatamente antes.
func indexUnescaped(s, marker string) int {
	from := 0
	for from <= len(s) {
		idx := stdstrings.Index(s[from:], marker)
		if idx < 0 {
			return -1
		}
		idx += from
		backslashes := 0
		for j := idx - 1; j >= 0 && s[j] == '\\'; j-- {
			backslashes++
		}
		if backslashes%2 == 0 {
			return idx
		}
		from = idx + len(marker)
	}
	return -1
}

// isGTK1Key diz se a chave já é gtk1 válida (a identidade da v4).
func isGTK1Key(s string) bool {
	_, err := textkey.Parse(s)
	return err == nil
}

// rowIdentityKey devolve a chave de agrupamento da linha conforme a identidade.
// No v4, cada linha traz o k=<gtk1>: a identidade da row exclui locale,
// xxh64 e par (que variam entre as linhas de idioma da mesma row) mas mantém
// plataforma/part/variante/order/raw — linhas da mesma unidade com a mesma
// raw em outra plataforma/part são rows distintas, não a mesma row (vale para
// os dois modos de identidade: o artefato multi sempre carrega o escopo).
func rowIdentityKey(pl parsedLine, opts formatters.Options, version int) string {
	if version >= formatVersion && pl.key != "" {
		if k, err := textkey.Parse(pl.key); err == nil {
			return stdstrings.Join([]string{
				k.Title, k.Version, k.Platform, k.Part, k.Path, k.Variant,
				strconv.FormatUint(k.Order, 10), k.Raw,
			}, "|")
		}
	}
	if opts.IdentityOf() == dto.IdentityKey {
		if pl.name != "" {
			return pl.name
		}
		return strconv.Itoa(pl.index)
	}
	return strconv.Itoa(pl.index) + "\x00" + pl.name
}

// isReservedKeyPrefix diz se o prefixo não pode abrir a chave da row.
func isReservedKeyPrefix(prefix string, opts formatters.Options) bool {
	for _, reserved := range opts.ReservedKeyPrefixes {
		if stdstrings.EqualFold(prefix, reserved) {
			return true
		}
	}
	return false
}
