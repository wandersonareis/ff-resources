# Exportação JSON / Strings

Os formatos nativos de artefato de texto do Pulse: o **JSON** (estrutura
completa com metadados, rows e idiomas de referência) e o **.strings** (uma
linha por idioma, com o par fonte/alvo em linhas próprias). Ambos serializam
o mesmo DTO (`internal/shared/dto`) e gravam **v4** (`format_version=4`) com a
chave `gtk1` na row; a leitura aceita **v1 a v4**.

Pacotes:

- `internal/shared/artifact/json` — `JSONFormatter` (`json`) e
  `JSONNoDedupFormatter` (`json-no-dedup`); extensão `.json`;
- `internal/shared/artifact/strings` — `StringsFormatter` (`strings`) e
  `StringsNoDedupFormatter` (`strings-no-dedup`); extensão `.strings`;
- `internal/shared/artifact` — registry de formatters, `Options`,
  `KeyForRow`/`RowKey`, convenção de nomes (`ArtifactNameSpec`);
- `internal/shared/textkey` — gramática, parse e comparação da chave `gtk1`.

O perfil do FF13 (`export.ArtifactOptions` e `text.TextArtifactOptions`):

- `SourceLang` = `defaultLanguage` da config (default `us`);
- `TargetLang` = `targetLanguage` da config (default `br`; nome humano
  `pt-BR` quando `br`, senão o próprio código);
- identidade **por chave** (`IdentityKey`), sem ordenação posicional
  (`Ordered: false`);
- `StrictSource: true` no perfil de import/ferramentas (rejeita artefato que
  declara outro `source_lang`);
- `Platform` = plataforma ativa normalizada (`win32` → `steam`, `ps3`,
  `x360`; no export multi pode ser `multi`);
- `RowKey = FF13RowKeyHook(env)` (ou `FF13RowKeyHookFor(env, plataforma)` no
  export multi).

## A chave `gtk1`

A partir da v4 a identidade lógica de uma linha de texto é a chave `gtk1`
(`internal/shared/textkey`): independente do índice posicional no arquivo,
carrega o escopo de origem, a ordem, o XXH64 do conteúdo e, quando for o
caso, o par de idiomas.

Forma canônica (campos separados por `|`):

```
gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>
gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>|src=<src>|dst=<dst>
```

- **11 campos** na forma base ou **13** com o par `src`/`dst`, sempre por
  último e nessa ordem. O campo vazio é preservado (`||`);
- `order`: decimal não negativo com exatamente **12 dígitos** (o índice da
  linha no `.ztr`);
- `xxh64`: exatamente **16 hex minúsculos**, o hash de conteúdo
  (`textkey.ContentHash`);
- campos dinâmicos (`title`, `version`, `platform`, `part`, `locale`, `path`,
  `variant`, `raw`, `src`, `dst`) usam percent-encoding mínimo e canônico
  (`%` → `%25`, `|` → `%7C`, controles C0/DEL/C1 → `%XX`; espaço, unicode
  imprimível e `/` ficam legíveis);
- `locale` é canônico (`CanonicalLocale`: trim, minúsculas, `_` → `-` e
  aliases `en→us`, `ja→jp`, `fra→fr`, `de→gr`, `ita→it`, `es→sp`,
  `zh→ch`, `ko→kr`, `pt-br→br`);
- o par `src`/`dst` vem junto (ou nenhum), com `src != dst`, e o `locale`
  precisa ser um dos dois quando o par existe.

`Parse` é estrito e `Validate` confere os invariantes (`ErrPrefix`,
`ErrFieldCount`, `ErrField`, `ErrOrder`, `ErrHash`, `ErrLocale`, `ErrPair`).
`Compare` é ordem total determinística (`title`, `version`, `platform`,
`part`, `locale`, `path`, `variant`, `order` numérico, `xxh64`, `raw`, par).

### Como o FF13 gera a chave (`service/text/textkey.go`)

| Campo | Valor no FF13 |
|---|---|
| `title` | `ff13` (`TextKeyTitle`) |
| `version` | `hd` (`TextKeyVersion`) |
| `platform` | plataforma do artefato: `steam`, `ps3` ou `x360`; no export multi, a plataforma real da origem da row ou `common` (dedupe de plataforma) |
| `part` | `part1`, `part2` ou `part3` (do prefixo da `Metadata.Key`) |
| `locale` | idioma da linha, canonizado (`us`, `br`, `jp`, ...) |
| `path` | caminho interno real da **unidade**: `metadata.id` (ou a chave sem a part), sem sufixo de idioma e sem a extensão (ex.: `txtres/resident/book/txtres`; no scenario, `db/ai/npc/pack/auto_c01`) |
| `variant` | sigla de áudio do prefixo da `Metadata.Key` (`part1_u/...` → `u`, `part3_a/...` → `a`); vazia quando a fonte é neutra/legada |
| `order` | `row.index` (índice da linha no `.ztr`; negativo vira 0) |
| `xxh64` | hash do texto-fonte no lado source e no target (a mesma chave com o locale trocado); hash do próprio texto nas referências |
| `raw` | ID bruto do `.ztr` (o campo `raw` quando a row já é `gtk1`, senão `row.Name`) |
| `src`/`dst` | `src=<source>` e `dst=<target>` só nas linhas dos lados source/target quando `source != target` e a row tem texto source ou target |

Regras do par e do hash:

- o par só é declarado quando `source != target` e o locale é source ou
  target e a row tem source ou target; referência perde o par e usa o
  conteúdo dela;
- as linhas do source e do target compartilham o **mesmo `xxh64`** (o do
  texto-fonte); o target é a mesma chave com o locale trocado;
- target sem texto-fonte ainda mantém o par e usa o hash do próprio target.

`KeyForRow(entry, row, locale, opts)` escolhe a chave nesta ordem:

1. `row.Key`, se já for `gtk1` válida — reusa e só ajusta o locale
   (`keyForLocale`: target herda o hash do source; referência perde o par);
2. `Options.RowKey` — no FF13, o hook `FF13RowKeyHook`;
3. `DefaultRowKey` — upgrade determinístico de origens legadas (`title =
   Options.App`, `version = Options.Version`, `platform = Options.Platform`,
   `part` só se o primeiro segmento for `partN`, `path` sem variante, `raw =
   row.Name`, mesmo critério de par).

`RowAnchorLocale(row, opts)` (usado no JSON e no PO) ancora a chave única da
row: source quando há texto source, senão target, senão o primeiro idioma de
`text` em ordem alfabética, senão source. O `.strings` e os formatos
tabulares geram uma chave por linha de idioma.

## JSON

### Escrita (v4)

O documento é um objeto JSON cuja chave raiz é o ID da entrada na Collection
(no FF13, o ID da unidade — `txtres/resident/book/txtres`). Cada entrada tem
`metadata` e `rows`.

`metadata` acrescenta ao `dto.Metadata` (`key`, `row_count`, `id`,
`is_dir`, `files`):

| Campo | Conteúdo |
|---|---|
| `format_version` | `4` |
| `source_lang` | idioma fonte (`us` por padrão) |
| `target_lang` | código do slot alvo (`br` por padrão) |
| `platform` | plataforma de origem (`steam`, `ps3`, `x360`; no export multi com mais de uma plataforma, `multi`); omitido quando vazio |

Rows sem texto no idioma fonte configurado (`defaultLanguage`, `us` por
padrão) não são exportadas: as referências de outros idiomas não são
promovidas a fonte nem populadas, e `row_count` só conta as rows exportadas.
Uma row sem fonte mas com `target` emite apenas a linha/row do alvo.

`rows` é uma lista de objetos na ordem de `SortedRows` — no FF13, por
identidade/chave (índice do `.ztr`):

| Campo | Conteúdo |
|---|---|
| `key` | chave `gtk1` da row (`RowAnchorLocale`); `omitempty` |
| `name` | `row.Name` — no FF13, o ID bruto do `.ztr`; `omitempty` |
| `index` | posição da row no ZTR (`omitempty`: índice 0 é omitido) |
| `source` | texto-fonte literal (`row.Source`; fallback `Text[source_lang]`); **sempre presente** |
| `target` | tradução (`row.Target`; fallback `Text[target_lang]`); `omitempty` |
| `text` | mapa só dos idiomas de **referência** (exclui source/target, vazios e filtrados por `Languages`); `omitempty` |
| `character` / `kind` | metadados de exibição; `omitempty` |

Não há campo `hash` no JSON v4 (o hash vive na `gtk1`); `row_count` é
normalizado por `WithRowCount(len(rows))`. A saída é determinística: entradas
em ordem de chave, rows na ordem de `opts.SortedRows`. Indentação de 2 espaços,
sem escape de HTML.

Exemplo (v4; hashes ilustrativos):

```json
{
  "txtres/resident/book/txtres": {
    "metadata": {
      "key": "part1_u/txtres/resident/book/txtres",
      "row_count": 2,
      "id": "txtres/resident/book/txtres",
      "format_version": 4,
      "source_lang": "us",
      "target_lang": "br",
      "platform": "steam"
    },
    "rows": [
      {
        "key": "gtk1|ff13|hd|steam|part1|us|txtres/resident/book/txtres|u|000000000000|9f3c1a7b5d2e8046|book_menu_000|src=us|dst=br",
        "name": "book_menu_000",
        "source": "Menu de teste",
        "target": "Menu traduzido"
      },
      {
        "key": "gtk1|ff13|hd|steam|part1|jp|txtres/resident/book/txtres|u|000000000001|2e8b6f1c4a9d7035|book_menu_001",
        "name": "book_menu_001",
        "index": 1,
        "source": "Outra linha",
        "target": "Outra tradução",
        "text": {
          "jp": "別の行"
        }
      }
    ]
  }
}
```

### Leitura (v1 a v4)

`JSONFormatter.UnmarshalOptions` escolhe a gramática por
`metadata.format_version` de cada entrada (`detectVersion`):

- sem `format_version` → **v1**;
- `2`, `3` ou `4` → exige `source_lang` e `target_lang` não vazios e iguais
  entre todas as entradas; versões misturadas no mesmo arquivo são erro;
- `source_lang == target_lang` é erro; com `StrictSource`, divergência entre
  o declarado e o `source` da config vira erro pedindo re-exportação (aliases
  `en/us`, `ja/jp`, `fra/fr`, `de/gr`, `ita/it`, `es/sp`, `zh/ch`, `ko/kr`,
  `pt-br/br`).

Resumo por versão:

- **v4** — mesmo shape portátil da v3, com `key` contendo `gtk1`; toda `key`
  presente é validada como `gtk1` (`json: chave da row ... não é gtk1 (v4)`).
  Row sem `key` continua tolerada e cai no casamento posicional/legado;
- **v3** — `unmarshalPortable` sem validação `gtk1` (a `key` legada volta
  intacta no DTO);
- **v2** — `metadata` + `rows` (DTO com `hash` e `text` por idioma) + `refs`
  opcional; remove `$` dos hashes, move `text[target_lang]` para `Target`,
  resolve refs `$hash` pela tabela do arquivo, marca `Divergent` em literais
  divergentes sob o mesmo hash e mantém ref órfã com log
  `json: orphan dedup reference ... kept as-is`;
- **v1** — `dto.Collection` antigo (sem declaração de par; `text`/`hash` por
  idioma, `source`/`target` na row); normaliza hashes, resolve refs e loga
  ref órfã.

No modo portátil (v3/v4), `unmarshalPortable` preserva `Index`, `Key`, `Name`,
`Character`, `Kind`, `Source` e `Target`; monta `Text[sourceLang]` e
referências; recalcula `Hash` (`Sum64Hex` de cada texto); normaliza
`row_count` e ordena as rows pela identidade (`KeyForRow`/`Key`). `Source`
vira `Text[sourceLang] + Source + Hash[sourceLang]`; `Target` é o único texto
aplicado no import.

`UnmarshalOptionsInfo` devolve `DocumentInfo`: v1 → `{FormatVersion: 1}`
(`Declared: false`); v2/v3/v4 → `FormatVersion`, `SourceLang`, `TargetLang`,
`Platform`, `Declared: true`.

`JSONNoDedupFormatter` compartilha o parser; na escrita v4 o resultado é igual
porque a v4 já é literal (sem refs `$hash`).

## Strings

### Escrita (v4)

Um bloco por entrada, com cabeçalho e uma linha por `(row, idioma)`:

```
/*key=<metadata.Key> row_count=<n> version=4 source=us target=br*/
<id>[:<name>][:k=<gtk1>]:<index>:<lang>⧦$<hash> = <valor>
```

- **cabeçalho** — `key` é a `metadata.key` (no FF13, `part1_u/<unidade>`);
  `row_count` é o número de rows; `version` é a versão da gramática (4);
  `source`/`target` são os idiomas do par;
- **linha** — `id` = `metadata.id` (fallback chave da Collection); `name` =
  `row.Name` (no FF13, o ID bruto do ZTR, então normalmente presente); `k=` =
  a chave `gtk1` **daquela linha de idioma** (`KeyForRow(entry,row,lang,opts)`),
  obrigatória na v4; seguem `:<index>:<lang>`;
- `⧦` (U+2566) liga a chave ao `$<hash>` de identidade; ` = ` (espaço,
  igual, espaço) liga o hash ao valor; o parser separa no primeiro `=` após
  `⧦`;
- nas linhas de jogo, `$<hash>` usa `row.Hash[lang]` (fallback hash do texto);
  na linha **target**, `$hash` é sempre o hash do texto do target
  (`Sum64Hex(row.Target)`), embora o `k=` do target carregue o hash do
  source;
- o valor é literal ou ref `$<hash>` (só a linha source colapsa, pelo dedup
  de conteúdo); literais escapam `\\`, `\r`, `\n` e `\⧦`; o parser é leniente.

**Ordem das linhas de uma row** — rows sem texto no idioma-fonte não são
exportadas (as referências extras não são promovidas nem populadas; com
`Target` presente e source vazio sai só a linha do alvo). Com source presente,
idiomas de jogo (referências com texto exceto source/target, filtrados por
`Languages`) em ordem alfabética, com o source incluído na posição alfabética
dele; a linha do target sai sempre por último quando `row.Target != ""`
(sempre literal, nunca ref, mesmo com filtro que exclua o source). Linha
source/referência sem texto não existe.

Exemplo:

```
/*key=part1_u/txtres/resident/book/txtres row_count=2 version=4 source=us target=br*/
txtres/resident/book/txtres:book_menu_000:k=gtk1|ff13|hd|steam|part1|us|txtres/resident/book/txtres|u|000000000000|9f3c1a7b5d2e8046|book_menu_000|src=us|dst=br:0:us⧦$9f3c1a7b5d2e8046 = Menu de teste
txtres/resident/book/txtres:book_menu_000:k=gtk1|ff13|hd|steam|part1|br|txtres/resident/book/txtres|u|000000000000|9f3c1a7b5d2e8046|book_menu_000|src=us|dst=br:0:br⧦$4d7a9e2c6b1f8053 = Menu traduzido
txtres/resident/book/txtres:book_menu_001:k=gtk1|ff13|hd|steam|part1|jp|txtres/resident/book/txtres|u|000000000001|2e8b6f1c4a9d7035|book_menu_001:1:jp⧦$2e8b6f1c4a9d7035 = 別の行
txtres/resident/book/txtres:book_menu_001:k=gtk1|ff13|hd|steam|part1|us|txtres/resident/book/txtres|u|000000000001|7c41e2b9a0d63f58|book_menu_001|src=us|dst=br:1:us⧦$7c41e2b9a0d63f58 = Outra linha
txtres/resident/book/txtres:book_menu_001:k=gtk1|ff13|hd|steam|part1|br|txtres/resident/book/txtres|u|000000000001|7c41e2b9a0d63f58|book_menu_001|src=us|dst=br:1:br⧦$0a5c3e7f9b2d4168 = Outra tradução
```

### Leitura (v1 a v4)

O parser lê o header de cada bloco (`/*key=.*/`) e escolhe a gramática pela
`version`: sem `version` (ou `version=1`) → v1 (par `source`/`target` no fim
da linha do idioma default); `version=2` em diante → linhas próprias de
source/target (source vira `Text`/`Source`; target vira `Target`, único texto
aplicado); `version=3` acrescenta `k=` opcional (SourceKey legada); `version=4`
exige `k=<gtk1>` em toda linha de conteúdo e valida com `textkey.Parse`.

- cabeçalhos com par inconsistente entre blocos ou `source == target` são
  erro; campos futuros no header são ignorados; linhas em branco são puladas
  e CRLF é tolerado;
- erros de linha são prefixados com `strings line <n>:` (faltou `⧦`/`=`,
  `$hash` inválido, chave mal formada, `k=` vazio/não-`gtk1` na v4, id vazio);
- as linhas são agrupadas por entrada (`id`) e identidade da row; `row.Key`
  na v4 vem da linha source (ou target, ou qualquer `gtk1` válida);
- literal com hash divergente loga `strings hash mismatch...` (o texto vence);
  literal diferente sob o mesmo hash na linha do par marca `Divergent`; refs
  `$hash` são resolvidas numa segunda passada, ref órfã fica e loga
  `strings orphan dedup reference $... kept as-is`;
- `row_count` divergente loga aviso e a metadata sai normalizada;
- `StrictSource`: bloco v2/v3/v4 com `source` diferente do config falha; bloco
  v1 sem source declarado falha se o source configurado não for `us`.

`UnmarshalOptionsInfo` devolve `DocumentInfo` com `FormatVersion`,
`SourceLang`, `TargetLang` e `Declared` (v1 sem `Declared`; o par precisa ser
o mesmo em todos os blocos). `StringsNoDedupFormatter` desliga só o colapso
`$hash` do texto-fonte; o hash de identidade continua.

## Dedup `$hash`

O colapso de texto repetido em ref `$hash` é por arquivo de saída e só ocorre
no idioma fonte, para rows não divergentes e com texto elegível:

- `hash.IsDedupEligible(text)` exige que o miolo visível tenha mais de
  `MinDedupRunes` (10) runes, ignorando espaços/quebras nas bordas e tags
  `{...}` completas; textos curtos embrulhados em tags nunca viram ref;
- a primeira ocorrência do hash sai literal e as seguintes viram `$hash`;
- no `.strings`, só a linha do idioma fonte colapsa; o alvo é sempre literal;
- no JSON v4, CSV/XLSX v4 e PO não há refs (artefato autocontido); refs
  `$hash` só existem em artefatos antigos v1/v2 (JSON) e v1-v3 (CSV/XLSX),
  resolvidas pela tabela do arquivo;
- as variantes `json-no-dedup`/`strings-no-dedup` e as ferramentas
  **Dedupe**/**Resolver hashes** controlam o colapso; o export multi tem o
  toggle "Dedupe de conteúdo" (ligado por padrão) que usa `DisableDedupe`.

## Nomes, caminhos e escopos

O nome canônico é montado por `ArtifactNameSpec`:

```
<base>[_<id>|_sel_<n>_<id1>]_all_localizations_<SRC>_<DST>[_<part>[_<variante>]]_<plataforma>.<ext>
```

- `base` = kind da família de texto (`ac`, `resident`, `zone`, `event`,
  `scenario`); o kind legado `ztr`/vazio usa `text` (nome dos artefatos
  antigos);
- IDs de unidade trocam `/` por `_` (`txtres_resident_book_txtres`);
- `part` = `part1|part2|part3`; se todas as unidades do artefato têm a mesma
  variante de áudio, o qualificador vira `partN_<sigla>` (ex.: `part1_u`);
- `plataforma` = `steam` (`win32` normaliza), `ps3` ou `x360`, sempre por
  último;
- o export de contexto (nó/ menu) com uma unidade gera `_<id>`; com N gera
  `_sel_<n>_<primeiro_id>`;
- o export do header seleciona os kinds (escopo por tipo) e a variante
  explícita (`Automática (da fonte)`, `u/c` ou `a/v`); a variante escolhida
  é carimbada em todas as entradas (`restampVariant`).

Exemplos:

```
<mods>/exports/resident_all_localizations_US_BR_part1_steam.json
<mods>/exports/resident_all_localizations_US_BR_part1_u_steam.strings
<mods>/exports/event_ev_comn_000_all_localizations_US_BR_part3_a_steam.csv
<mods>/exports/scenario_all_localizations_US_BR_part3_x360.po
<mods>/exports/text_all_localizations_US_BR_part1_steam.json
```

Todos os artefatos de texto vão para a **pasta única** `mods/exports/` (o
`ExportsRoot`; a plataforma entra no nome). A exportação **apontada**
(`/w/#text-export`) grava cada artefato **ao lado do binário de origem**, com
o nome do binário e a extensão do formato escolhido (sem o sufixo canônico).

## Export multi-escopo

`ExportMultiText` lê a mesma árvore de texto em várias versões (parts),
plataformas e idiomas de áudio e grava **um artefato por kind**, reunindo toda
a seleção:

- erros específicos de validação/leitura (pasta do jogo inválida, filelist/
  white bin/ZTR ilegível, unidade de `data/` corrompida) aparecem no erro do
  escopo e na mensagem final em vez de “0 itens”; os itens de menu
  Exportar/Importar multi-escopo e os chips da janela só ficam disponíveis com
  fonte validada (pasta do jogo ou `data/` com unidades de texto legíveis);

- plataformas selecionadas são sempre fundidas via `PlatformDedupe` (modo
  `common`): linhas portáteis entre plataformas viram UMA row com
  `platform=common` na `gtk1`; específicas, `ContentOnly` e divergências
  mantêm a plataforma real (`steam`/`ps3`/`x360`);
- o dedupe de **conteúdo** (v2) é opcional e vem **marcado por padrão**
  (`disable_dedupe` desliga o passe e o colapso `$hash` dos formatters);
- rows sem texto no idioma-fonte (`defaultLanguage`) são descartadas na leitura
  (`pristineEntryRows`/`ExportEntryRows`), antes do dedupe: as referências de
  outros idiomas não entram no artefato nem aparecem como fonte;
- o áudio é selecionado semanticamente (`en`/`ja`; vazio = todos os áudios de
  cada part/plataforma) e resolvido para a sigla real (part1/2 `u/c`; part3
  Steam `a/v`, PS3 e Xbox 360 `u`);
- o nome leva as parts selecionadas unidas por `-`, o sufixo de áudio
  (`_en`, `_en-ja`, ...) quando selecionado, e as plataformas unidas por `-`;

```
resident_all_localizations_US_BR_part1_en_steam-ps3.json
event_all_localizations_US_BR_part1-part2-part3_en-ja_steam-ps3-x360.json
```

- o `metadata.platform` é a plataforma quando há uma só, ou `multi`; a
  `gtk1` de cada row tem a plataforma real (ou `common`);
- a leitura é plataforma-major, sem misturar tradução de outra plataforma no
  conteúdo (o multi lê pristine); `whitebin.ReaderCache` mantém os bins
  abertos; o filtro de idiomas corta a leitura das referências;
- o resultado traz contagens (`files`, `rows`, `common`, `specific`,
  `content_only`, `divergences`, `skipped`), lista de arquivos e escopos
  (`part`, `platform`, `variant`, `rows`, `reason`, `error`);
- a janela desativa plataformas sem dados (`MultiExportPlatformAvailability`)
  usando a validação real da fonte (pasta do jogo com par filelist/white bin
  legível ou unidade de texto em `data/`), com o motivo específico no tooltip;
  os itens de menu Exportar/Importar multi-escopo só ficam habilitados com
  fonte válida na plataforma ativa; falhas de leitura de binários/containers
  aparecem no escopo e na mensagem final em vez do genérico “0 itens”;
  e a exportação grava ainda o log de ação separado
  (`logs/ff13-export-multi-<timestamp>.log`).

## Importação

O import lê JSON, Strings, CSV, XLSX e PO pelo mesmo pipeline
(`internal/families/white/service/text`):

1. o formato é escolhido pela extensão; `UnmarshalOptionsInfo` devolve a
   `Collection` e `DocumentInfo` (versão, par, plataforma, `Declared`);
2. `StrictSource` no parser rejeita artefato que declara `source_lang`
   divergente do config (com os aliases); um par diferente do config é
   avisado no import avulso e faz o lote ignorar o artefato
   (`textArtifactMatchesConfig`);
3. um artefato v4 é reconciliado pela `gtk1`: o `path` identifica a unidade e
   o `raw` é o ID bruto gravado no `.ztr`; a linha só aplica se a plataforma
   for a **ativa** ou `common` (outra plataforma é contada como `skipped` e
   nunca escolhida por ausência). `common` só aplica quando a identidade
   existe no pristine da plataforma ativa com o mesmo `xxh64` (senão skipped
   com motivo `common: identidade ausente...` / `common: xxh64 diferente...`);
   se o artefato não tiver linha da plataforma ativa nem `common` aplicável,
   o import falha listando as plataformas presentes; escopos de parts
   misturados no mesmo artefato são erro (`escopos incompatíveis`);
4. v1-v3 (e rows sem `key`) caem no casamento posicional/legado por
   `(Index, Name)`; artefatos com chaves legadas usam `SourceKey` quando
   aplicável;
5. o **target** é o único texto aplicado; row sem target é ignorada; rows
   fora do destino/inexistentes viram `skipped` com motivo; o **stale-check**
   compara o `source` do artefato com o pristine e registra "origem
   divergente - revisar" (aviso, não bloqueio);
6. `skip_identical` (opcional, ligado nas Configurações ou no modal) pula
   values iguais ao texto atual do ZTR ou ao original; a comparação normaliza
   `{RAW:81:40}`/`{TEXT_U3000}`;
7. o **lint de tags** (`textlint` + bytes do destino) bloqueia a row em caso
   de erro estrutural e registra avisos no resumo;
8. a variante de áudio carimbada no artefato (`part1_u/...`) decide o alvo:
   no lote, artefato de variante divergente é ignorado; no import avulso,
   avisa e aplica; o neutro (legado) vale para os alvos da part;
9. o aplicativo grava só o binário primário da unidade (`_us` do idioma
   fonte) em `mods/<plataforma>/partN_<sigla>/...` (**Converter**) e/ou
   insere no filelist (**Inserir**); o destino é escolhido no resumo, o
   arquivo nunca vai para `data/`.

O import sempre mostra prévia/resumo antes de aplicar. Entrada com problema
é ignorada/avisada e o resto importa; nada é gravado sem confirmar. Round-trip:
reimportar um artefato com os mesmos targets não altera o binário
(`changed = 0`). A lista de fontes do lote (`mods/translated/text/<part>[...]`)
e o detalhamento do resumo ficam em
[../frontend/interface.md](../frontend/interface.md).
