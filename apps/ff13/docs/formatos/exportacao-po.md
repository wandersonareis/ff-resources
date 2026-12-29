# Exportação / importação PO (gettext)

O `.po` é o artefato de intercâmbio com ferramentas CAT (Poedit, OmegaT,
Crowdin, Weblate): texto puro, sem XML de esquema próprio, com o par
`msgid`/`msgstr` do slot traduzível e os demais idiomas do jogo como
referências read-only. O tradutor preenche o `msgstr` e devolve o arquivo pelo
import; no FF13 o texto aplicado vai para o arquivo primário da unidade
(`_us` do idioma fonte) em `mods/`.

Pacote: `internal/shared/artifact/po` — formatter registrado como `po`,
extensão `.po`. O DTO é o mesmo `internal/shared/dto` dos demais formatos.

## Onde aparece

- **Exportar** — o seletor de formato do header (**JSON / Strings / CSV / XLSX
  (Excel) / PO (gettext)**) e as janelas de exportação (multi-escopo,
  exportar texto apontado e conversor) aceitam `PO (gettext)`;
- **Importar** — `Importar de…` (o seletor aceita `*.po`), o menu nativo
  `Texto → Importar → <part> → <kind> → Importar PO (gettext)`, o lote de
  `translated/text` e o import por nó do filelist;
- **Nome e destino** — a mesma convenção canônica dos demais formatos, com a
  extensão `.po`, em `<mods>/exports`:

```
resident_all_localizations_US_BR_part1_steam.po
resident_all_localizations_US_BR_part1_u_steam.po
event_ev_comn_000_all_localizations_US_BR_part1_u_steam.po
scenario_all_localizations_US_BR_part3_steam.po
```

O nome inclui o par `_US_BR`, o qualificador da part (e da variante de áudio
quando uniforme) e a plataforma por último. A exportação apontada grava ao
lado do binário de origem (`<nome-do-binário>.po`).

## Estrutura

```po
msgid ""
msgstr ""
"Project-Id-Version: FFX Resources\n"
"MIME-Version: 1.0\n"
"Content-Type: text/plain; charset=UTF-8\n"
"Content-Transfer-Encoding: 8bit\n"
"Language: pt-BR\n"
"X-Format-Version: 4\n"
"X-Source-Language: us\n"
"X-Target-Language: br\n"

#. import: {"file":"part1_u/txtres/resident/book/txtres","name":"txtres/resident/book/txtres","index":0,"field":"book_menu_000","lang":"us","hash":"$9f3c1a7b5d2e8046","key":"gtk1|ff13|hd|steam|part1|us|txtres/resident/book/txtres|u|000000000000|9f3c1a7b5d2e8046|book_menu_000|src=us|dst=br"}
#. ref[fr]: Menu en français
#. ref[jp]: メニュー
#: part1_u/txtres/resident/book/txtres:0
msgctxt "txtres/resident/book/txtres|0|book_menu_000"
msgid "Menu"
msgstr ""
```

### Cabeçalho

A entrada `msgid ""`/`msgstr ""` padrão do gettext, com os campos na ordem:

| Campo | Valor no FF13 |
|---|---|
| `Project-Id-Version` | `FFX Resources` (constante compartilhada do formatter) |
| `MIME-Version` | `1.0` |
| `Content-Type` | `text/plain; charset=UTF-8` |
| `Content-Transfer-Encoding` | `8bit` |
| `Language` | nome humano do alvo: `pt-BR` quando o código é `br`; senão o próprio código (`Options.TargetLanguageName`, via `text.TargetLanguageName(env)`) |
| `X-Format-Version` | `4` na escrita atual (`WriteVersion` v2/v3 nas ferramentas avulsas) |
| `X-Source-Language` | `defaultLanguage` da config (`us` por padrão) |
| `X-Target-Language` | `targetLanguage` da config (`br` por padrão) |

O cabeçalho é a entrada `msgid ""`/`msgstr ""` (sem `msgctxt`) e é dela que a
leitura extrai `X-Format-Version`, `X-Source-Language` e `X-Target-Language`
(`poHeaderInfo`). Sem par declarado (ou par inválido para
`LanguagePairSuffix`), `DocumentInfo` fica sem `Declared`; sem
`X-Format-Version` o arquivo é v1.

### Entradas

Uma entrada por row que tenha `source` ou `target` (row sem os dois não vira
entrada). A ordem é determinística: entradas pela chave da Collection, rows
por `opts.SortedRows` (no FF13, por identidade/chave), com **linha em branco
entre entradas**.

- **`#. import: {json}`** — canal principal de metadados. O JSON é uma linha
  só, com os campos:

| Campo | Origem | Uso no import |
|---|---|---|
| `file` | `metadata.key` (no FF13, `part1_u/<unidade>`) | part, variante e arquivo interno da unidade |
| `name` | `metadata.id` (fallback chave da Collection) | id da entrada na Collection (no FF13, o caminho da unidade) |
| `index` | `row.index` | 1ª parte da coordenada da row |
| `field` | `row.name` (omitido quando vazio) | 2ª parte da coordenada; **no FF13 é o ID bruto do ZTR** (o `raw` da chave) |
| `lang` | `Options.Source()` (idioma fonte) | slot do par traduzível |
| `hash` | `hash.Prefix(row.Hash[source])` (`$` + 16 hex; vazio se não houver hash) | stale-check contra `data/` |
| `key` | identidade da row: `gtk1` na v4 via `KeyForRow(..., RowAnchorLocale)`; `SourceKey` na v3; ausente na v2 | casamento por chave (v4/v3) |

- **`#. ref[<idioma>]: <texto>`** — os textos do jogo nos demais idiomas
  presentes na Collection (`row.Text`, exceto source e vazios) em ordem
  alfabética e filtrados por `Languages`; são read-only (o import nunca
  escreve neles). A lista é data-driven: no FF13 inclui `gr`, `ck`, `uk`,
  `ru` (códigos que não existem no catálogo do FFX). O texto vai numa linha
  só, com `escapePO` (quebras viram `\n`).
- **`#: <metadata.key>:<row.index>`** — referência de arquivo e índice no
  formato gettext.
- **`msgctxt "<id>|<index>[|<field>]"`** — a coordenada legível; no FF13 o
  `field` normalmente aparece (ID bruto do ZTR).
- **`msgid`** — o texto-fonte: `row.Source`, fallback `row.Text[source]`.
- **`msgstr`** — a tradução: `row.Target` (vazio enquanto não traduzida).
- Escapes de `msgid`/`msgstr` (`escapePO`): `\\`, `\"`, `\n`, `\r`, `\t`.
  As tags do jogo (`{CLR:F9:40:White}`, `{NL:40:72}`, ...) saem literais. O
  `unescapePO` do parser é leniente (sequência desconhecida mantém a barra e
  o caractere).

Quando o tradutor preenche o `msgstr`, o import aplica esse texto no slot
fonte do binário primário em `mods/` (Converter) e/ou no filelist (Inserir);
`msgid` e `#. ref[...]` são referência.

## Leitura

`parsePO` quebra o arquivo em entradas e tolera: comentários (`#`, `#.`,
`#:`) em qualquer ordem, entradas **sem linha em branco** entre si, strings
quebradas em linhas de continuação (`"..."`) e entradas obsoletas do gettext
(`#~`, ignoradas). Comentário do tradutor (`# `) e flags (`#,`) são
ignorados. Keyword sem string entre aspas na mesma linha gera
`po: %s sem valor na linha %d`. Os valores continuam nas linhas seguintes que
começam com aspas.

`POFormatter.UnmarshalOptions` usa a versão declarada no cabeçalho
(`declaredVersion`) para validar a chave da row:

- **v4** (`X-Format-Version: 4`) — `key` presente precisa ser `gtk1`
  (`po: chave da row ... não é gtk1 (v4)`); ausente é tolerado (row cai no
  posicional/legado);
- **v3** — `key` é a `SourceKey` legada, sem validação `gtk1`;
- **v2** — sem `key`;
- **v1** — sem `X-Format-Version`; `key` também não é validado como `gtk1`.

### Reconstrução da row (`toRow`)

1. Lê `#. import:` quando existe. JSON inválido gera log
   `po: metadados inválidos (...) - usando msgctxt/referência` e o parser cai
   nos canais legíveis.
2. `msgctxt` fornece `id`, `index` e `field` (segmentos após `|` juntados com
   `|`); `#:` fornece `file` e `index` (último `:` separa o índice). `file` =
   `meta.file` → `refFile`; `id` = `meta.name` → `ctxID` → `stemOf(file)`;
   `index` = `meta.index` → `ctxIndex` → `refIndex` → `0`; `field` =
   `meta.field` → `ctxField`.
3. Sem `file`/id identificável a entrada é ignorada com log
   `po: entrada sem arquivo/identificação - ignorada`.
4. `row.Key` = `meta.key`; `Source` = `msgid`; `Target` = `msgstr`;
   `Text[source]` = `Source` quando não vazio; `Hash[source]` = `meta.hash`
   sem o `$`; as referências (`#. ref[<lang>]`) viram `Text[lang]` (exceto
   source e vazios). A linha física do `msgstr` é registrada
   (`SetArtifactLine`).
5. **Integridade** — se o hash gravado não bate com `Sum64Hex(Source)`, gera
   só log de aviso `po: msgid alterado no artefato (...)` (o texto vence).
6. As entradas se agrupam por `id` em `dto.Collection`; as rows são ordenadas
   pela identidade e `metadata.row_count` é normalizado.

`POFormatter.UnmarshalOptionsInfo` devolve ainda o `DocumentInfo` do
cabeçalho: `FormatVersion`, `SourceLang`, `TargetLang` e `Declared: true`
quando o par é válido; caso contrário, `DocumentInfo` zero.

## Limites

- **Sem plurais**: `msgid_plural`/`msgstr[n]` são reconhecidos e ignorados (a
  entrada sai do artefato; o resto do arquivo não cai). O jogo não usa
  plurais.
- **Sem dedup**: o `msgid` é sempre literal — um `msgid` repetido em
  contextos diferentes é normal em PO e nunca vira referência `$hash`.
- **Só o hash do slot fonte viaja**: o `hash` de `#. import:` é o do texto
  fonte do slot traduzível (usado no stale-check); os hashes de identidade dos
  outros idiomas não são carregados.
- **Outros idiomas apenas como referência**: os idiomas além do fonte não são
  um segundo par traduzível.
- O formato é escrito com a gramática atual (v4, `WriteVersion` default); as
  ferramentas avulsas (separar/unir, dedupe/resolver) podem gravar v2/v3 via
  `WriteVersion`. Não há variante `po-no-dedup` no registry (o dedupe não se
  aplica).
- **Dedupe/Resolver hashes** não aceitam PO: `DedupeArtifact`/`DupeArtifact`
  respondem `PO não usa refs de hash; Dedupe/Dupe não se aplica`.

## Importação

O `.po` vira a mesma `dto.Collection` dos outros formatos e entra no pipeline
comum (`internal/families/white/service/text`):

1. o kind e a part saem da `metadata.key` (`#. import: file`; sem ele, da
   `#:`/`name`); a unidade é localizada pelo `path`/`id` e o kind filtrado
   pelo escopo pedido;
2. no **v4**, a chave `gtk1` reconcilia a row pela identidade (path da
   unidade + `raw` + `order`), filtrando pela **plataforma ativa +
   `common`** (`common` só aplica com identidade e `xxh64` iguais no pristine
   da plataforma ativa; outra plataforma é `skipped`); v1-v3/linhas sem chave
   caem no casamento posicional/legado;
3. o **stale-check** compara o `source` do artefato com o original de
   `data/` (aviso "origem divergente - revisar");
4. o **lint de tags do FF13** valida o `msgstr` antes de aplicar (tag
   malformada/desconhecida, valor fora do catálogo do codec, cor sem reset,
   itálico sem par, LF/CR cru, bytes de tag fora da tabela do destino);
   erro bloqueante ignora a row, aviso não bloqueante registra e aplica;
5. `msgstr` vazio = não traduzido: a row não pede alteração nenhuma;
6. `skip_identical` (opcional) pula values iguais ao ZTR atual ou ao
   original; o texto aplicado vai para o binário primário da unidade em
   `mods/<plataforma>/partN_<sigla>/...` (Converter) e/ou para o filelist
   (Inserir); `data/` nunca é alterado.

O import sempre mostra a prévia antes de aplicar; problema de uma entrada é
aviso (a entrada é ignorada, o resto importa) e nada é salvo sem confirmar.
Round-trip: exportar → importar um `.po` com os mesmos `msgstr` não altera o
binário (`changed = 0`).
