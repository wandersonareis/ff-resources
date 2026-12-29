// Package strings implementa o formato Strings (java-like) de exportação/
// importação dos textos de localização. É um formato texto-para-humanos
// que vive ao lado do JSON: os builders montam o mesmo DTO
// (backend/dto) e cada formatter o serializa à sua maneira.
//
// Gramática:
//
//	<entry-block> := <header> <line>+
//	<header>      := "/*key=" <key> " row_count=" <n> " version=4 source=us target=br*/"
//	<line>        := <keyfields> "║" "$" <hash16> " " "=" " " <value>
//	<keyfields>   := [<prefix> ":"]... <id> [":" <name>] [":k=" <gtk1>] ":" <index> ":" <lang>
//	<value>       := <literal> | "$" <hash16>          // def | ref
//
// A ESCRITA é sempre v4 (o campo k=<gtk1> carrega a chave genérica de texto da
// row); a LEITURA aceita v1, v2, v3 e v4 pelo header de cada bloco (ver o
// parágrafo v1 no fim). Na v4 o k= é obrigatório em toda linha de conteúdo; na
// v3 ele era opcional e só aparecia no modo posicional.
//
// O par CAT (source/target) não existe como campo na linha: cada um
// virou a PRÓPRIA LINHA do seu idioma, e o mapa vivo no header diz qual é
// qual. A linha do idioma FONTE (source=us) carrega o pristine de data/ no
// próprio valor; a linha do idioma ALVO (target=br) carrega a tradução de
// mods/ — o ÚNICO texto que o import aplica. Os demais idiomas da unidade
// continuam saindo como linhas de referência.
//
// Regras da linha alvo: sai sempre que há tradução (target != ""), é SEMPRE
// literal (nunca colapsa em ref "$hash" — tradução repetida não vira ponteiro)
// e o par fonte/target do v3 é sempre exportado: o filtro de idiomas corta só
// as referências extras, nunca o pristine nem a tradução. A linha do fonte só
// não existe quando o pristine é vazio (não há o que escrever).
//
// ORDEM DAS LINHAS de uma row: os idiomas de jogo (incluindo o fonte) em ordem
// alfabética e, por último, a linha do idioma alvo. A ordem alfabética ajuda a
// busca visual nos artefatos grandes; a âncora do target no fim separa o texto
// aplicável das referências.
//
// row_count do header conta ROWS, não linhas: uma row pode ter duas linhas
// (fonte + alvo). O parser casa as linhas por index:name, como sempre.
//
// A versão do FORMATO não vai na linha: vive só no header /*key=*/ (a
// versão do JOGO, essa, segue na metadata.key, como nos demais formatos) —
// a linha começa no arquivo (id) em diante. Âncora semântica à direita:
// último campo = lang, penúltimo = index; campos NOVOS (ex.: path/region)
// crescem pela esquerda sem quebrar o parser — versão no primeiro campo é
// erro de formato, nunca campo tolerado.
// "║" liga a chave ao hash de identidade; "=" liga ao valor com split no
// primeiro ("=" dentro do texto passa intacto; a chave nunca tem espaço).
// def: literal cujo xxh64 == hash da chave (verificação grátis na leitura).
// ref: "$hash" resolvido pela tabela hash→texto do próprio arquivo — só a
// linha do idioma FONTE colapsa (dedup de conteúdo do pristine).
// Name é omitido quando vazio (events/help); objects/macro emitem
// <id>:<name>:<index>:<lang>.
//
// v1 (legado — o parser LÊ, ninguém escreve mais): header sem version e sem
// mapa, e o par source/target como campos na linha do idioma default
// ("<valor>║source = <esc>║target = <esc>"). Artefatos antigos continuam
// importando normalmente.
package strings

import (
	"sort"
	"strconv"
	stdstrings "strings"

	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

// extensionStrings é a extensão produzida pelo formatter Strings.
const extensionStrings = ".strings"

// formatVersion é a versão do formato que o app ESCREVE (v4: par source/target
// por linha + campo k=<gtk1 obrigatório>). pairVersion é a versão que
// introduziu o mapa source/target no header e keyVersion a que introduziu o
// campo k=; a gramática de v2/v3/v4 compartilha o mesmo esqueleto, então o
// parser compara com pairVersion/keyVersion para reconhecer cada acréscimo.
const (
	formatVersion = 4
	pairVersion   = 2
	keyVersion    = 3
)

// opts.Source()/opts.Target() são os códigos do par CAT no formato v2 — declarados
// no header de cada bloco e usados pelo parser para saber qual linha é o
// pristine (fonte) e qual é a tradução (alvo).

// keyValueSep liga a chave ao hash de identidade (U+2566).
const keyValueSep = "║"

// Marshal organiza a Collection pronta no formato Strings (todos os idiomas).
// Recebe apenas DTO pronto; não toca no domínio nem muta a entrada.
func Marshal(c dto.Collection) ([]byte, error) {
	return MarshalOptions(c, formatters.DefaultOptions())
}

// MarshalOptions serializa com o perfil neutro (idiomas, identidade, dedup).
func MarshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	return marshalOptions(c, opts)
}

// MarshalNoDedup serializa SEM o dedup de conteúdo: todo texto sai literal,
// inclusive os que casariam como repetição (não viram ref "$hash"). É a
// direção "dupe/resolve" do menu/CLI: expandir os hashes de conteúdo de
// volta ao texto completo. O campo de identidade (hash da row) continua
// presente, como no Marshal.
func MarshalNoDedup(c dto.Collection) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.DisableDedup = true
	return marshalOptions(c, opts)
}

// MarshalNoDedupLangs é MarshalNoDedup com o filtro de idiomas
// (nil/vazio = todos).
func MarshalNoDedupLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	opts.DisableDedup = true
	return marshalOptions(c, opts)
}

// MarshalLangs organiza a Collection pronta no formato Strings contendo
// só os idiomas pedidos (nil/vazio = todos). Uma linha por (row, idioma)
// não-vazio MAIS a linha do idioma alvo quando há tradução, com chaves e
// rows ordenadas (saída determinística).
func MarshalLangs(c dto.Collection, langs []string) ([]byte, error) {
	opts := formatters.DefaultOptions()
	opts.Languages = langs
	return marshalOptions(c, opts)
}

// marshalLangsOpt é o motor único do Marshal/MarshalNoDedup: dedup=false
// desliga só o colapso do TEXTO repetido em ref "$hash" — o hash de
// identidade da linha permanece em qualquer modo. A saída é a v4 por padrão.
func marshalOptions(c dto.Collection, opts formatters.Options) ([]byte, error) {
	// Gramática explícita: Version2 grava o header v2 (sem k=), Version3
	// mantém a v3 (k=<SourceKey> opcional no modo posicional) e o
	// default/VersionCurrent grava a v4 (k=<gtk1> obrigatório). Só as
	// ferramentas avulsas pedem versão antiga; não há gravador v1 (a
	// política das ferramentas sobe v1 para a versão atual).
	version := formatVersion
	switch opts.WriteVersion {
	case formatters.Version2:
		version = pairVersion
	case formatters.Version3:
		version = keyVersion
	}
	var out stdstrings.Builder
	seen := make(map[string]string) // hashHex bare -> texto (só idioma fonte)
	for _, k := range c.SortedKeys() {
		entry := c[k]
		rows := opts.SortedRows(entry.Rows)
		// Row sem o idioma-fonte e sem tradução não existe no artefato; uma row
		// só com target mantém apenas a linha do alvo (sem referências extras).
		kept := make([]dto.TextRow, 0, len(rows))
		for _, row := range rows {
			if formatters.RowSourceText(row, opts) == "" && row.Target == "" {
				continue
			}
			kept = append(kept, row)
		}
		out.WriteString("/*key=")
		out.WriteString(entry.Metadata.Key)
		out.WriteString(" row_count=")
		out.WriteString(strconv.Itoa(len(kept)))
		// O par CAT vive no header: version=2 + o mapa fonte/alvo. O parser
		// escolhe a gramática por ele — sem estes campos, o arquivo é v1.
		out.WriteString(" version=")
		out.WriteString(strconv.Itoa(version))
		out.WriteString(" source=")
		out.WriteString(opts.Source())
		out.WriteString(" target=")
		out.WriteString(opts.Target())
		out.WriteString("*/\n")
		id := lineID(entry.Metadata, k)
		for _, row := range kept {
			name := formatters.RowIdentityName(row, opts)
			if version >= formatVersion {
				// v4: o name continua o nome intrínseco da row (ex.: ID do
				// ZTR); a identidade gtk1 vive no k= e não substitui o name
				// (senão o round-trip trocaria o name pela própria chave).
				name = row.Name
			}
			// v3: k=<SourceKey> só no modo posicional (FFX) — no modo Key
			// (FF13) a própria identidade da linha já era a chave e não era
			// duplicada.
			legacyKey := ""
			if version >= keyVersion && version < formatVersion && opts.IdentityOf() == dto.IdentityIndex {
				legacyKey = row.Key
			}
			// v4: k=<gtk1> POR LINHA de idioma: locale = lang da linha, par
			// só nos lados source/target (o target herda o hash do source)
			// e referência sem par com o hash do próprio texto. Calcular uma
			// vez por row repetiria o locale do source em todas as linhas.
			lineKey := func(lang string) (string, error) {
				if version >= formatVersion {
					return formatters.KeyForRow(entry, row, lang, opts)
				}
				return legacyKey, nil
			}
			source := formatters.RowSourceText(row, opts)

			// Linhas dos idiomas de jogo em ORDEM ALFABÉTICA: o próprio
			// idioma fonte entra na posição dele (o texto pode vir de
			// row.Source quando o mapa Text não o traz). O par source/target
			// do v3 é SEMPRE escrito — o filtro de idiomas só corta as
			// referências extras. Sem texto-fonte nenhuma referência sai.
			langs := make([]string, 0)
			if source != "" {
				langs = rowLangs(row, opts)
				langs = append(langs, opts.Source())
				sort.Strings(langs)
			}

			for _, lang := range langs {
				key, err := lineKey(lang)
				if err != nil {
					return nil, err
				}
				if lang == opts.Source() {
					// Linha do idioma FONTE: o pristine de data/ no próprio
					// valor — é o "source" do par. Só esta linha colapsa em
					// ref "$hash" (dedup de conteúdo do pristine).
					h := row.Hash[lang]
					if h == "" {
						h = hash.Sum64Hex(source)
					}
					writeLine(&out, id, name, key, row, lang, hash.Prefix(h), dedupValue(opts.DedupEnabled(), seen, h, source, row))
					continue
				}
				text := row.Text[lang]
				if text == "" {
					continue
				}
				h := row.Hash[lang]
				if h == "" {
					h = hash.Sum64Hex(text)
				}
				writeLine(&out, id, name, key, row, lang, hash.Prefix(h), escapeValue(text))
			}

			// Linha do idioma ALVO: a tradução de mods/ — o único texto que
			// o import aplica. Sempre a ÚLTIMA linha da row, sempre literal
			// (nunca ref) e sempre que existe (target != ""), mesmo igual à
			// fonte. Sai mesmo sem a linha do fonte (pristine vazio) e com
			// filtro de idiomas que exclui o fonte: o par é o que se importa.
			if row.Target != "" {
				key, err := lineKey(opts.Target())
				if err != nil {
					return nil, err
				}
				th := hash.Sum64Hex(row.Target)
				writeLine(&out, id, name, key, row, opts.Target(), hash.Prefix(th), escapeValue(row.Target))
			}
		}
	}
	return []byte(out.String()), nil
}

// writeLine emite UMA linha do formato:
// <id>[:<name>][:k=<rowKey>]:<index>:<lang>║$<hash> = <valor>
// O valor vem pronto (escapado, com ou sem ref) — quem decide o escape é o
// chamador. O campo k= existe desde a v3 (na v4 é obrigatório).
func writeLine(out *stdstrings.Builder, id, name, rowKey string, row dto.TextRow, lang, hashPrefix, value string) {
	out.WriteString(id)
	if name != "" {
		out.WriteString(":")
		out.WriteString(name)
	}
	if rowKey != "" {
		out.WriteString(":k=")
		out.WriteString(rowKey)
	}
	out.WriteString(":")
	out.WriteString(strconv.Itoa(row.Index))
	out.WriteString(":")
	out.WriteString(lang)
	out.WriteString(keyValueSep)
	out.WriteString(hashPrefix)
	out.WriteString(" = ")
	out.WriteString(value)
	out.WriteString("\n")
}

// dedupValue decide o valor da linha do idioma fonte: literal na primeira
// ocorrência do texto, ref "$hash" nas repetições (dedup ligado). Row
// divergente (edição só nesta cópia) nunca colapsa.
func dedupValue(dedup bool, seen map[string]string, h, text string, row dto.TextRow) string {
	value := escapeValue(text)
	if !dedup || row.Divergent || !hash.IsDedupEligible(text) {
		return value
	}
	if _, dup := seen[h]; dup {
		return hash.Prefix(h)
	}
	seen[h] = text
	return value
}

// lineID resolve o id da linha a partir da metadata (fallback: chave da
// Collection). A versão do FORMATO não entra na linha — vive só no header
// /*key=*/.
func lineID(m dto.Metadata, mapKey string) string {
	if id := m.ID; id != "" {
		return id
	}
	return mapKey
}

// rowLangs devolve os idiomas de REFERÊNCIA da row com texto, ordenados e
// filtrados. O idioma fonte NÃO entra: o chamador o insere na posição
// alfabética dele e escreve a linha do alvo por último. A tradução do alvo
// não é um idioma de jogo e por isso não vive no mapa Text.
func rowLangs(row dto.TextRow, opts formatters.Options) []string {
	langs := make([]string, 0, len(row.Text))
	for lang, text := range row.Text {
		if lang == opts.Source() || text == "" {
			continue
		}
		if !opts.Includes(lang) {
			continue
		}
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	return langs
}

// escapeValue escapa valor literal para uma linha: backslash, CR, LF e ║.
func escapeValue(s string) string {
	s = stdstrings.ReplaceAll(s, `\`, `\\`)
	s = stdstrings.ReplaceAll(s, "\r", `\r`)
	s = stdstrings.ReplaceAll(s, "\n", `\n`)
	s = stdstrings.ReplaceAll(s, keyValueSep, `\║`)
	return s
}

// unescapeValue desfaz escapeValue (leniente: sequência desconhecida
// mantém backslash + char).
func unescapeValue(s string) string {
	var out stdstrings.Builder
	out.Grow(len(s))
	esc := false
	for _, r := range s {
		if esc {
			switch r {
			case 'n':
				out.WriteRune('\n')
			case 'r':
				out.WriteRune('\r')
			case '\\':
				out.WriteRune('\\')
			case '║':
				out.WriteString(keyValueSep)
			default:
				out.WriteRune('\\')
				out.WriteRune(r)
			}
			esc = false
			continue
		}
		if r == '\\' {
			esc = true
			continue
		}
		out.WriteRune(r)
	}
	if esc {
		out.WriteRune('\\')
	}
	return out.String()
}
