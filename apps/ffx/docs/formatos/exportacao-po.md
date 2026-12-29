# Exportação / importação PO (gettext)

O `.po` é o artefato de intercâmbio com ferramentas CAT (Poedit, OmegaT,
Crowdin, Weblate): texto puro, sem XML de esquema próprio, com o par
`msgid`/`msgstr` do slot traduzível e os demais idiomas do jogo como
referências read-only. O tradutor preenche o `msgstr` e devolve o arquivo pelo
import; só o `us` (slot traduzível) é gravado no binário em `mods/`.

Pacote: `internal/shared/artifact/po` — formatter registrado como `po`,
extensão `.po`. O DTO é o mesmo `internal/shared/dto` dos demais formatos.

## Onde aparece

- **Exportar** — o seletor de formato do header (**JSON / Strings / CSV / XLSX
  (Excel) / PO (gettext)**) e as janelas de exportação (multi-escopo,
  exportar texto apontado e conversor) aceitam `PO (gettext)`.
- **Importar** — `Importar de…` (o seletor aceita `*.po`) e o menu nativo
  `Texto ▸ Importar ▸ <tipo> ▸ Importar PO (gettext)`.
- **Nome e destino** — o nome canônico dos demais formatos, com a extensão
  `.po`, em `<mods>/exports`:

```
battletext_all_localizations_US_BR_ffx_steam.po
event_azit0000_all_localizations_US_BR_ffx_ps3.po
macrodic/macro_dictionary_all_localizations_US_BR_ffx_ps3.po
```

O nome inclui o par `_US_BR`, a versão do jogo e a plataforma no fim (ver
[Nomes e caminhos](exportacao-json-strings.md)).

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

#. import: {"file":"ffx/battle/btl/bika00_10/bika00_10.bin","name":"bika00_10","index":0,"lang":"us","hash":"$9f3c1a7b5d2e8046","key":"gtk1|ffx|ffx|steam||us|ffx/battle/btl/bika00_10/bika00_10.bin||000000000000|9f3c1a7b5d2e8046||src=us|dst=br"}
#. ref[fr]: Ouf !
#. ref[sp]: ¡Ufa!
#: ffx/battle/btl/bika00_10/bika00_10.bin:0
msgctxt "bika00_10|0"
msgid "{PC:00:TIDUS}{TEXT_NEWLINE}Whew!"
msgstr ""

#. import: {"file":"ffx/battle/kernel/btl_txt.bin","name":"btl_txt","index":3,"field":"name","lang":"us","hash":"$7c41e2b9a0d63f58","key":"gtk1|ffx|ffx|steam||us|ffx/battle/kernel/btl_txt.bin||000000000003|7c41e2b9a0d63f58|name|src=us|dst=br"}
#: ffx/battle/kernel/btl_txt.bin:3
msgctxt "btl_txt|3|name"
msgid "Buster Sword"
msgstr "Espada Buster"
```

### Cabeçalho

A entrada `msgid ""`/`msgstr ""` padrão do gettext, com os campos (na ordem):

| Campo | Valor no FFX |
|---|---|
| `Project-Id-Version` | `FFX Resources` |
| `MIME-Version` | `1.0` |
| `Content-Type` | `text/plain; charset=UTF-8` |
| `Content-Transfer-Encoding` | `8bit` |
| `Language` | `pt-BR` (`Options.TargetLanguageName`; o código do slot é `br`) |
| `X-Format-Version` | `4` na escrita atual (`WriteVersion` v2/v3 nas ferramentas avulsas) |
| `X-Source-Language` | idioma fonte do perfil (`us`) |
| `X-Target-Language` | código do slot alvo do perfil (`br`) |

O cabeçalho é a entrada `msgid ""`/`msgstr ""` (sem `msgctxt`), e é dela que a
leitura extrai `X-Format-Version`, `X-Source-Language` e `X-Target-Language`
(`poHeaderInfo`). Sem o par declarado (ou com par inválido para
`LanguagePairSuffix`), `DocumentInfo` fica sem `Declared`; sem
`X-Format-Version` o arquivo é v1.

### Entradas

Uma entrada por row que tenha `source` ou `target` (row sem os dois não vira
entrada). A ordem é determinística: entradas pela chave da Collection, rows
por `Index` (`opts.SortedRows` no FFX), com **linha em branco entre entradas**.

- **`#. import: {json}`** — canal principal de metadados. O JSON é uma linha
  só (sem quebras), com os campos:

| Campo | Origem | Uso no import |
|---|---|---|
| `file` | `metadata.key` | versão + kind + arquivo canônico |
| `name` | `metadata.id` (fallback chave da Collection) | id da entrada na Collection |
| `index` | `row.index` | 1ª parte da coordenada da row |
| `field` | `row.name` (omitido quando vazio) | 2ª parte da coordenada (objects/lockit: `name`, `desc`, `ability1`, `game`, `utf8`...) |
| `lang` | `Options.Source()` (`us`) | slot do par traduzível |
| `hash` | `hash.Prefix(row.Hash[us])` (`$` + 16 hex; vazio se não houver hash) | stale-check contra `data/` |
| `key` | identidade da row: `gtk1` na v4 via `KeyForRow(..., RowAnchorLocale)`; `SourceKey` na v3; ausente na v2 | casamento por chave (v4/v3) |

- **`#. ref[<idioma>]: <texto>`** — os textos do jogo nos demais idiomas
  presentes na Collection (`row.Text`, exceto `us` e vazios), em ordem
  alfabética e filtrados por `Languages`; são read-only (o import nunca
  escreve neles). O texto vai numa linha só, com `escapePO` (quebras viram
  `\n`).
- **`#: <metadata.key>:<row.index>`** — referência de arquivo e índice no
  formato gettext.
- **`msgctxt "<id>|<index>[|<field>]"`** — a coordenada legível; `field` é
  acrescentado quando `row.Name` não é vazio.
- **`msgid`** — o texto-fonte: `row.Source`, fallback `row.Text[us]`.
- **`msgstr`** — a tradução: `row.Target` (vazio enquanto não traduzida).
- Escapes de `msgid`/`msgstr` (`escapePO`): `\\`, `\"`, `\n`, `\r`, `\t`. As
  tags do jogo (`{PC:…}`, `{TEXT_NEWLINE}`, `{CLR:BLUE}`...) saem literais. O
  `unescapePO` do parser é leniente: sequência desconhecida mantém a barra e
  o caractere.

Quando o tradutor preenche o `msgstr`, o import grava esse texto no slot `us`
do binário em `mods/` — ele é o único texto aplicado; `msgid` e `#. ref[...]`
são referência.

## Leitura

`parsePO` quebra o arquivo em entradas e tolera: comentários (`#`/`#.`/`#:`)
em qualquer ordem, entradas **sem linha em branco** entre si, strings
quebradas em linhas de continuação (`"..."`) e entradas obsoletas do gettext
(`#~`, ignoradas). Comentário do tradutor (`# `) e flags (`#,`) são ignorados.
Keyword sem string entre aspas na mesma linha gera
`po: %s sem valor na linha %d`. Os valores são lidos continuando as linhas
seguintes que começam com aspas.

`POFormatter.UnmarshalOptions` usa a versão declarada no cabeçalho
(`declaredVersion`) para validar a chave da row:

- **v4** (`X-Format-Version: 4`) — `key` presente precisa ser `gtk1`
  (`po: chave da row %s[%d] não é gtk1 (v4): %w`); ausente é tolerado (row cai
  no posicional);
- **v3** — `key` é a `SourceKey` legada, sem validação `gtk1`;
- **v2** — sem `key`;
- **v1** — sem `X-Format-Version` no cabeçalho; o `key` também não é validado
  como `gtk1`.

### Reconstrução da row (`toRow`)

1. Lê `#. import:` quando existe. JSON inválido gera log
   `po: metadados inválidos (%v) — usando msgctxt/referência` e o parser cai
   nos canais legíveis.
2. **`msgctxt`** fornece `id` e `index` (e `field`, juntando os segmentos após
   `|` com `|`). **`#:`** fornece `file` e `index` (o último `:` separa o
   índice). `file` = `meta.file` → `refFile`; `id` = `meta.name` → `ctxID` →
   `stemOf(file)`; `index` = `meta.index` → `ctxIndex` → `refIndex` → `0`;
   `field` = `meta.field` → `ctxField`.
3. Sem `file`/id identificável a entrada é ignorada com log
   `po: entrada sem arquivo/identificação — ignorada (msgctxt %q)`.
4. `row.Key` = `meta.key`; `Source` = `msgid`; `Target` = `msgstr`; `Text[us]`
   = `Source` quando não vazio; `Hash[us]` = `meta.hash` sem o `$`; as
   referências (`#. ref[<lang>]`) viram `Text[lang]` (exceto `us` e vazios).
   A linha física do `msgstr` é registrada (`SetArtifactLine`).
5. **Integridade** — se o hash gravado não bate com `Sum64Hex(Source)`, gera
   somente log de aviso:
   `po: msgid alterado no artefato (%s: hash %s != %s)` (o texto vence).
6. Entradas se agrupam por `id` em `dto.Collection` (metadata `Key`/`ID`);
   as rows são ordenadas pela identidade e `metadata.row_count` é
   normalizado com `WithRowCount(len(rows))`.

`POFormatter.UnmarshalOptionsInfo` devolve, além da Collection, o
`DocumentInfo` do cabeçalho: `FormatVersion` (de `X-Format-Version`),
`SourceLang`, `TargetLang` e `Declared: true` quando o par é válido; caso
contrário, `DocumentInfo` zero.

## Limites

- **Sem plurais**: `msgid_plural`/`msgstr[n]` são reconhecidos e ignorados
  (a entrada sai do artefato; o resto do arquivo não cai). O jogo não usa
  plurais.
- **Sem dedup**: o `msgid` é sempre o texto literal — um `msgid` repetido em
  contextos diferentes é normal em PO e nunca vira referência `$hash`.
- **Só o hash do `us` viaja**: o `hash` de `#. import:` é o do texto-fonte do
  slot traduzível (usado no stale-check); os hashes de identidade dos outros
  idiomas não são carregados.
- **Outros idiomas apenas como referência**: os idiomas além do `us` não são
  um segundo par traduzível.
- O formato é escrito com a gramática atual (v4, `WriteVersion` default); as
  ferramentas avulsas (separar/unir, dedupe/resolver) podem gravar v2/v3 via
  `WriteVersion`. Não há variante `po-no-dedup` no registry.

## Importação

O `.po` vira a mesma `dto.Collection` dos outros formatos e entra no pipeline
comum (`internal/families/ffx/service/import.service.go`):

1. o kind e a versão saem da `metadata.key` (`#. import: file`; sem ele, da
   `#:`);
2. o casamento é pela coordenada do binário `(Index, Name)` — a posição é
   estável entre `data/` e `mods/`; nas rows v4 com `gtk1`, a identidade
   portátil (XXH64 do texto-fonte + `Name`, com `Order` de desempate) reconcilia
   a row na plataforma ativa;
3. o **stale-check** compara o hash do original de `data/` com o `hash` do
   artefato; original alterado ⇒ a row é pulada;
4. as **tags de controle** do original e da tradução são comparadas: tag
   divergente ⇒ row pulada (a linha inteira não entra);
5. `msgstr` vazio = não traduzido: a row não pede alteração nenhuma;
6. só o `us` é gravado no binário (em `mods/`), como em todos os formatos. O
   apply reconstrói o binário e grava em `mods/<plataforma>/…`; a árvore
   original nunca é tocada.

O import sempre mostra a prévia antes de aplicar; problema de uma entrada é
aviso (a entrada é ignorada, o resto importa) e nada é salvo sem confirmar.
Round-trip: exportar → importar um `.po` com os mesmos `msgstr` não altera o
binário (`changed = 0`).
