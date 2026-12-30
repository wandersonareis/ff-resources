# Exportação JSON / Strings

Os formatos nativos de artefato de texto: o **JSON** (estrutura completa com
metadados, rows e idiomas de referência) e o **.strings** (uma linha por linha
de idioma, com o par fonte/alvo em linhas próprias). Ambos serializam o mesmo
DTO (`internal/shared/dto`) e gravam **v4** (`format_version=4`) com a chave
`gtk1` na row; a leitura aceita **v1 a v4**.

Pacotes:

- `internal/shared/artifact/json` — `JSONFormatter` (`json`) e
  `JSONNoDedupFormatter` (`json-no-dedup`); extensão `.json`.
- `internal/shared/artifact/strings` — `StringsFormatter` (`strings`) e
  `StringsNoDedupFormatter` (`strings-no-dedup`); extensão `.strings`.
- `internal/shared/artifact` — registry de formatters, `Options`,
  `KeyForRow`/`DefaultRowKey`/`RowAnchorLocale` e a convenção de nomes
  (`ArtifactNameSpec`).
- `internal/shared/textkey` — gramática, parse e comparação da chave `gtk1`.

O perfil do FFX (`internal/families/ffx/profile/common/artifact_options.go`):
`SourceLang = us`, `TargetLang = br` (nome `pt-BR` em metadados), identidade
posicional (`Index+Name`), `Ordered: true`, `StrictSource: true`, `Platform`
igual à plataforma ativa (`steam`, `ps3`, `ps4` ou `nsw`) e prefixos
reservados `ffx`, `ffx2`, `lastmiss`, `eternalcalm`. A exportação passa também
`RowKey = TextRowKey(version)` (o hook `gtk1` do FFX, descrito abaixo).

## A chave `gtk1`

A partir da v4 a identidade lógica de uma linha de texto é a chave `gtk1`
(`internal/shared/textkey`): independente do índice posicional no arquivo,
carrega o escopo de origem, a ordem, o hash XXH64 do conteúdo e, quando for o
caso, o par de idiomas. O kind do texto não faz parte da chave (é inferido do
`path`).

Forma canônica (campos separados por `|`):

```
gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>
gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>|src=<src>|dst=<dst>
```

- **11 campos** na forma base ou **13** com o par `src`/`dst`, sempre por
  último e nessa ordem. O campo vazio é preservado (`||`).
- `order`: decimal não negativo com exatamente **12 dígitos** (máximo
  999999999999).
- `xxh64`: exatamente **16 hex minúsculos**, o hash de conteúdo
  (`textkey.ContentHash` = `hash.Sum64Hex`).
- Campos dinâmicos (`title`, `version`, `platform`, `part`, `locale`, `path`,
  `variant`, `raw`, `src`, `dst`) usam percent-encoding **mínimo e canônico**:
  `%` vira `%25`, `|` vira `%7C` e todo caractere de controle (C0, DEL e C1)
  vira `%XX` maiúsculo sobre os bytes UTF-8; espaço, unicode imprimível e `/`
  ficam legíveis.
- `locale` é sempre canônico (`CanonicalLocale`: trim, minúsculas, `_` → `-` e
  aliases documentados `en→us`, `ja→jp`, `fra→fr`, `de→gr`, `ita→it`, `es→sp`,
  `zh→ch`, `ko→kr`, `pt-br→br`; a canonização é idempotente).
- O par `src`/`dst` vem **junto** (ou nenhum dos dois), com `src != dst`, e o
  `locale` precisa ser um dos dois quando o par existe.
- `Parse` é estrito: valida prefixo `gtk1`, contagem de campos (11 ou 13),
  order com 12 dígitos, xxh64 de 16 hex minúsculos e par consistente, e
  canoniza o locale. `Validate` confere os invariantes do struct `Key` e
  devolve erros sentinela (`ErrPrefix`, `ErrFieldCount`, `ErrField`, `ErrOrder`,
  `ErrHash`, `ErrLocale`, `ErrPair`), por exemplo: `esperado 11 ou 13 campos,
  veio %d`, `src e dst devem vir juntos`, `src e dst iguais`, `locale %q não é
  src nem dst`, `order` excedendo 12 dígitos, locale não canônico.
- `Key.Side()` devolve o lado ocupado pelo locale (`none`, `source` ou
  `target`); `HasPair()` diz se a chave declara o par.
- `Compare` é uma ordem total e determinística: `title`, `version`,
  `platform`, `part`, `locale`, `path`, `variant`, `order` (numérico),
  `xxh64`, `raw` e, por último, o par (ausente < presente; depois `src` e
  `dst`).

### Como o FFX gera a chave

Na exportação FFX o hook é `TextRowKey` → `textRowKeyOf`
(`internal/families/ffx/profile/common/gtk1.go`):

| Campo | Valor no FFX |
|---|---|
| `title` | `TextKeyTitle(version)` → `ffx` (FFX e Eternal Calm) ou `ffx2` (FFX-2 e Last Mission) |
| `version` | `version.String()` → `ffx`, `eternalcalm`, `ffx2` ou `lastmiss` |
| `platform` | plataforma ativa (`steam`, `ps3`, `ps4`, `nsw`) |
| `part` | vazio (o FFX não usa `partN`; o primeiro segmento da metadata é a versão e fica no `path`) |
| `locale` | idioma da linha, canonizado |
| `path` | a `metadata.key` sem o segmento de variante; fallback `metadata.id`; em `chunk_NN` recebe `#<ID>` (ex.: `…/macrodic.dcp#chunk_03`) |
| `variant` | variante da `metadata.key` (`partN_u/c/a/v`), quando existe; vazia no FFX comum |
| `order` | `row.index` (negativo vira 0) |
| `xxh64` | hash do texto-fonte no par; hash do próprio texto numa referência |
| `raw` | `row.name` (qualificador da row, ex.: `name_simplified`; vazio em events) |
| `src`/`dst` | `src=us` e `dst=br` só quando a row tem source ou target |

Regras do par:

- O par só é declarado quando `sourceLocale != targetLocale` e a row tem
  `source` ou `target` (source = `row.Source` ou `row.Text["us"]`; target =
  `row.Target` ou, se vazio, `row.Text["br"]`).
- As linhas do **source** (`us`) e do **target** (`br`) compartilham o mesmo
  `xxh64`: o do texto-fonte. A linha do target é a mesma chave com o locale
  trocado — o hash do source não é recalculado.
- Uma linha de idioma de **referência** (ex.: `jp`) perde o par e usa o hash do
  próprio texto.
- Target sem texto-fonte ainda mantém o par e usa o hash do próprio target.

`KeyForRow(entry, row, locale, opts)` escolhe a chave nesta ordem:

1. `row.Key`, se já for uma `gtk1` válida — é reusada e só o locale muda
   (`keyForLocale`: o lado target herda o hash do source; o source e a
   referência recalculam o hash; referência perde o par);
2. `Options.RowKey` — no FFX, o hook `TextRowKey` descrito acima; um retorno
   inválido gera `artifact: RowKey inválida para %q[%d] locale %q: %w`;
3. `DefaultRowKey` — upgrade determinístico de origens legadas (conversões e
   ferramentas avulsas): `title = Options.App`, `version = Options.Version`,
   `platform = Options.Platform`, `part` só se o primeiro segmento da chave for
   `partN`, `path` = chave sem a variante (fallback ID), `variant` da chave,
   `order` = `row.index` (negativo vira 0), `raw = row.name` e o mesmo critério
   de par; falha vira `artifact: upgrade padrão de chave para %q[%d]: %w`.

`RowAnchorLocale(row, opts)` define o idioma que ancora a chave única de uma
row (usada no JSON e no PO): source quando há texto source, senão target,
senão o primeiro idioma de `text` em ordem alfabética, senão o source. O
`.strings` e os formatos tabulares geram, por outro lado, uma chave por linha
de idioma (cada uma com o seu locale).

## JSON

### Escrita (v4)

O documento é um objeto JSON cuja chave raiz é o id da entrada na Collection
(ex.: `azit0000`). Cada entrada tem `metadata` e `rows`.

`metadata` é a `dto.Metadata` (`key`, `row_count`, `id`, `is_dir`, `files`)
acrescida de:

| Campo | Conteúdo |
|---|---|
| `format_version` | `4` (sempre presente) |
| `source_lang` | código do idioma fonte (`us`) |
| `target_lang` | código do idioma alvo (`br`) |
| `platform` | plataforma de origem (`steam`, `ps3`, `ps4`, `nsw`; `multi` no export multi-escopo); omitido quando vazio |

Rows sem texto no idioma-fonte (`us`) não são exportadas: as referências de
outros idiomas não são promovidas a fonte nem populadas, e `row_count` só conta
as rows exportadas. Uma row sem fonte mas com `target` emite apenas a linha/row
do alvo.

`rows` é uma lista de objetos com os campos (na ordem em que saem):

| Campo | Conteúdo |
|---|---|
| `key` | chave `gtk1` da row no `RowAnchorLocale` (`KeyForRow`); `omitempty` |
| `name` | qualificador da row (`row.Name`); `omitempty` |
| `index` | posição da row no binário (`omitempty`: índice 0 é omitido) |
| `source` | texto-fonte literal (`row.Source`; fallback `row.Text[source_lang]`); **sempre presente** |
| `target` | tradução (`row.Target`; fallback `row.Text[target_lang]`); `omitempty` |
| `text` | mapa apenas dos idiomas de **referência**: exclui source/target, vazios e idiomas fora do filtro `Languages`; `omitempty` |
| `character` / `kind` | metadados de exibição (`row.Character`/`row.Kind`); `omitempty` |

Não existe campo `hash` no JSON v4: o hash é sempre derivado do texto (e o
`gtk1` carrega o XXH64 do texto-fonte). `marshalV4` normaliza
`metadata.row_count` com `WithRowCount(len(rows))` antes de serializar, então
o artefato nunca sai com contagem inconsistente.

A saída é determinística: entradas em ordem de chave e rows na ordem de
`opts.SortedRows` (por `Index` no FFX). O JSON usa indentação de 2 espaços,
**sem escape de HTML** (`&`, `<`, `>` saem literais).

A escrita padrão (exportação e conversor) é sempre v4. `MarshalOptions` aceita
`WriteVersion = Version2/Version3` para as ferramentas avulsas (separar/unir,
dedupe/resolver), mantendo a gramática de origem; `Version1` não tem gravador
e cai na escrita atual. O helper `MarshalV2` existe apenas para
testes/fixtures de compatibilidade.

Exemplo (v4; hashes ilustrativos):

```json
{
  "azit0000": {
    "metadata": {
      "key": "ffx/event/obj_ps3/az/azit0000/azit0000.bin",
      "row_count": 2,
      "id": "azit0000",
      "format_version": 4,
      "source_lang": "us",
      "target_lang": "br",
      "platform": "ps3"
    },
    "rows": [
      {
        "key": "gtk1|ffx|ffx|ps3||us|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000000|9f3c1a7b5d2e8046||src=us|dst=br",
        "source": "Frase de teste comum ao arquivo",
        "target": "Frase traduzida comum ao arquivo"
      },
      {
        "key": "gtk1|ffx|ffx|ps3||us|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000001|7c41e2b9a0d63f58|name_simplified|src=us|dst=br",
        "name": "name_simplified",
        "index": 1,
        "source": "你好世界，这是一段很长的文字用来测试",
        "target": "Olá mundo, este é um texto longo para teste",
        "text": {
          "jp": "テスト"
        }
      }
    ]
  }
}
```

### Leitura (v1 a v4)

`JSONFormatter.UnmarshalOptions` escolhe a gramática por
`metadata.format_version` de cada entrada (`detectVersion`):

- sem `format_version` → entrada **v1**;
- `2`, `3` ou `4` → exige `source_lang` e `target_lang` não vazios, iguais
  entre todas as entradas;
- versões diferentes no mesmo arquivo, ou v1 misturada com v2/v3/v4, são erro.

Erros de detecção:

- `json: versão de formato %d não suportada (máximo %d)`
- `json: bloco v%d sem source_lang/target_lang`
- `json: declaração source_lang/target_lang inconsistente entre entradas`
- `json: entradas v%d e v%d misturadas`
- `json: entradas v1 e v%d misturadas`
- `json: source_lang e target_lang são o mesmo idioma (%q)`

Com `StrictSource` (ligado no FFX), os formatos que declaram o idioma fonte
(v2/v3/v4) comparam o declarado com `Options.Source()` usando os aliases
(`us`/`en`, `jp`/`ja`, `fr`/`fra`, `gr`/`de`, `it`/`ita`, `sp`/`es`, `ch`/`zh`,
`kr`/`ko`); divergência vira
`json: artefato declara source_lang=%q, incompatível com source=%q da config (re-exporte)`.

Resumo por versão:

- **v4** — mesmo shape portátil da v3 (`key`/`name`/`index`/`source`/`target`/
  `text`/`character`/`kind`), com `key` contendo a `gtk1`. A leitura usa
  `unmarshalPortable` e depois valida que toda `key` presente é `gtk1`
  (`json: chave da row %s[%d] não é gtk1 (v4): %w`). Row **sem** `key` continua
  tolerada e cai no casamento posicional.
- **v3** — `unmarshalPortable` sem a validação `gtk1`: a `key` legada
  (`SourceKey`) volta intacta no DTO, sem reinterpretação.
- **v2** — entrada com `metadata` + `rows` (no shape do DTO, com `hash` e
  `text` por idioma) + `refs` opcional. `unmarshalV2` remove o `$` dos hashes,
  move `text[target_lang]` para `Target` (fora de `Text`), resolve as refs
  `$hash` pela tabela do próprio arquivo, marca `Divergent` quando um literal
  diverge sob o mesmo hash e preenche `Source` com `text[source_lang]`. Ref
  órfã é mantida e gera log `json: orphan dedup reference %q kept as-is`.
- **v1** — `dto.Collection` antigo (`metadata` sem declaração; `text`/`hash`
  por idioma, `source`/`target` na row). `unmarshalV1` normaliza os hashes,
  resolve refs pela tabela, marca `Divergent` e loga ref órfã
  (`orphan dedup reference %q kept as-is`).

No modo portátil (v3/v4), `unmarshalPortable` preserva `Index`, `Key`, `Name`,
`Character`, `Kind`, `Source` e `Target`; monta `text[sourceLang]` e
`text[lang]` dos idiomas extras; preenche `Hash` recalculando `Sum64Hex` de
cada texto (o arquivo não carrega hash); normaliza `row_count` e ordena as
rows pela identidade (`Index` no FFX). O `Source` vira `Text[sourceLang]` +
`Source` + `Hash[sourceLang]`; o `target` vira só `Target` (o único texto que o
import aplica).

### DocumentInfo

`UnmarshalOptionsInfo` devolve o `DocumentInfo` usado pelo import para
distinguir o caminho `gtk1` do legado:

- v1: `DocumentInfo{FormatVersion: 1}` (`Declared: false`);
- v2/v3/v4: `FormatVersion`, `SourceLang`, `TargetLang`, `Platform` e
  `Declared: true`.

`JSONNoDedupFormatter` (`json-no-dedup`) compartilha o mesmo parser; na escrita,
`MarshalNoDedup`/`MarshalNoDedupLangs` chamam `marshalV4` com
`DisableDedup = true`. Como a v4 já é toda literal (sem refs `$hash`), o
resultado é o mesmo — o contrato do registry é preservado.

## Strings

### Escrita (v4)

Um bloco por entrada, com cabeçalho e uma linha por `(row, idioma)`:

```
/*key=<metadata.Key> row_count=<n> version=4 source=us target=br*/
<id>[:<name>][:k=<gtk1>]:<index>:<lang>║$<hash> = <valor>
```

- **Cabeçalho** — `key` é a `metadata.key` da entrada; `row_count` é o número
  de **rows** (não de linhas) da entrada; `version` é a versão da gramática
  (`4` na escrita padrão); `source`/`target` são `us` e `br` no FFX.
- **Linha** — `id` é `metadata.id` (fallback: chave da Collection); `name` é
  `row.Name` (omitido quando vazio); `k=` é a chave `gtk1` **da linha**,
  calculada com `KeyForRow(entry, row, lang, opts)` (locale igual ao `lang` da
  linha) e obrigatória na v4; seguem `:<index>:<lang>`.
- `║` (U+2566) liga a chave ao `$<hash>` de identidade da linha; ` = ` (espaço,
  igual, espaço) liga o hash ao valor. O parser separa no primeiro `=` depois
  do `║`, então `=` dentro do texto passa intacto.
- Nas linhas de jogo o `$<hash>` usa `row.Hash[lang]` (fallback `Sum64Hex` do
  texto da linha): na linha **source** é o hash do texto-fonte. Na linha
  **target** o `$hash` é sempre `Sum64Hex(row.Target)` (o texto do target),
  mesmo que a chave `k=` do target carregue o hash do source (regra do par no
  `gtk1`).
- O **valor** é um literal ou uma ref `$<hash>` (só a linha source colapsa em
  ref pelo dedup). Literais são escapados: `\\`, `\r`, `\n` e `\║`; o parser é
  leniente (sequência desconhecida mantém a barra e o caractere).
- `WriteVersion` aceita `Version2`/`Version3` para as ferramentas avulsas
  (v2: cabeçalho `version=2` e sem `k=`; v3: `k=` opcional, só no modo
  posicional, com a `SourceKey` legada). Não há gravador v1.

**Ordem das linhas de uma row** — a row sem texto no idioma-fonte (`us`, o
source fixo do FFX) não é exportada: as referências extras não são promovidas
nem populadas (uma row só com tradução em `mods/` emite apenas a linha do
alvo). Com source presente, os idiomas de referência (com texto, exceto
source/target, filtrados por `Languages`) saem em ordem alfabética, com o
idioma **source** incluído na posição alfabética dele; a linha do idioma
**target** sai sempre por último quando `row.Target != ""` (literal, nunca
ref, mesmo com filtro de idiomas que exclua o source). Linha
source/referência sem texto não existe.

Exemplo (as mesmas duas rows do JSON; hashes ilustrativos):

```
/*key=ffx/event/obj_ps3/az/azit0000/azit0000.bin row_count=2 version=4 source=us target=br*/
azit0000:k=gtk1|ffx|ffx|ps3||us|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000000|9f3c1a7b5d2e8046||src=us|dst=br:0:us║$9f3c1a7b5d2e8046 = Frase de teste comum ao arquivo
azit0000:k=gtk1|ffx|ffx|ps3||br|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000000|9f3c1a7b5d2e8046||src=us|dst=br:0:br║$4d7a9e2c6b1f8053 = Frase traduzida comum ao arquivo
azit0000:name_simplified:k=gtk1|ffx|ffx|ps3||jp|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000001|2e8b6f1c4a9d7035|name_simplified:1:jp║$2e8b6f1c4a9d7035 = テスト
azit0000:name_simplified:k=gtk1|ffx|ffx|ps3||us|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000001|7c41e2b9a0d63f58|name_simplified|src=us|dst=br:1:us║$7c41e2b9a0d63f58 = 你好世界，这是一段很长的文字用来测试
azit0000:name_simplified:k=gtk1|ffx|ffx|ps3||br|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000001|7c41e2b9a0d63f58|name_simplified|src=us|dst=br:1:br║$0a5c3e7f9b2d4168 = Olá mundo, este é um texto longo para teste
```

### Leitura (v1 a v4)

O parser lê o cabeçalho de cada bloco (`/*key=…*/`) e escolhe a gramática pela
`version`:

- sem `version` (ou `version=1`) → **v1**, com o par `source`/`target` como
  campos no fim da linha do idioma default (`║source = …║target = …`);
- `version=2` em diante → par como **linhas próprias**: a linha do idioma
  `source` do mapa é o pristine (vira `Text`/`Source`) e a do `target` vira
  `Target` (o único texto que o import aplica, nunca entra em `Text`);
- `version=3` acrescenta o campo `k=` (SourceKey legada);
- `version=4` exige `k=<gtk1>` em toda linha de conteúdo e valida a chave com
  `textkey.Parse`.

Erros de cabeçalho:

- `strings: versão de formato %d não suportada (máximo %d)`
- `strings: bloco v%d sem o mapa source=/target= do par CAT`
- `strings: source e target do bloco são o mesmo idioma (%q)`
- headers com par `source`/`target` inconsistentes entre blocos:
  `strings: par source/target inconsistente entre blocos (%s→%s e %s→%s)`

Erros de linha são prefixados com `strings line %d: …` (`parseLine`):
faltou `║`, faltou `=`, `$hash` ausente ou com tamanho/hex inválidos, chave com
menos de `id:index:lang`, index inválido, `k=` vazio ou não-`gtk1` na v4
(`v%d sem o campo k=<gtk1> na chave %q`, `k= não é gtk1: %v`), prefixo de
versão onde deveria começar o id (`unexpected version prefix in key %q`),
id vazio. Campos futuros no cabeçalho são ignorados; linhas em branco são
puladas e o `\r` de fim de linha é tolerado (CRLF).

Montagem do DTO:

- As linhas são agrupadas por entrada (`id`) e por identidade da row
  (`Index+Name` no modo posicional; `Key` no modo por chave);
- cada idioma guarda `Hash[lang]`; `row.Key` na v4 vem da linha source, ou da
  linha target quando não há source, ou de qualquer `gtk1` válida;
- literal cujo `xxh64` não bate com o hash da chave gera log
  `strings hash mismatch for %s[%d] lang %s: file %s vs text %s` (o texto
  vence); literal diferente sob o mesmo hash na linha do par marca
  `Divergent`;
- refs `$hash` são resolvidas numa segunda passada pela tabela do próprio
  arquivo; ref órfã é mantida e loga
  `strings orphan dedup reference $%s kept as-is`;
- `row_count` diferente do total de rows montadas gera log
  `strings row_count mismatch for %s: header %d vs %d rows`; a metadata sai
  com `WithRowCount(len(rows))` e as rows ordenadas pela identidade.

Com `StrictSource` (FFX), um bloco v2/v3/v4 cujo `source` não é equivalente ao
source da config falha com
`strings: bloco %q declara source=%q, incompatível com source=%q da config`;
num bloco v1 (sem source declarado), se o source da config não for `us`, falha
com `strings: bloco %q sem source declarado (formato v1); re-exporte com source=%q`.

`DocumentInfo` (`UnmarshalOptionsInfo`): o primeiro cabeçalho v1 registra
`FormatVersion: 1` sem `Declared`; a partir de v2 registra `FormatVersion`,
`SourceLang`, `TargetLang` e `Declared: true`. O par precisa ser o mesmo em
todos os blocos.

`StringsNoDedupFormatter` (`strings-no-dedup`) compartilha o parse e escreve
com `DisableDedup = true`: o colapso do texto-fonte repetido em ref `$hash` é
desligado; o hash de identidade da linha continua presente.

## Dedup `$hash`

O colapso de texto repetido em referência `$hash` é **por arquivo de saída** e
só ocorre no idioma fonte, para rows não divergentes e com texto elegível:

- `hash.IsDedupEligible(text)` exige que o **miolo visível** tenha mais de
  `hash.MinDedupRunes` (10) runes. O miolo ignora, nas duas pontas e em loop,
  espaços/quebras (` `, `\n`, `\r`, `\t`) e tags `{...}` completas; tags no
  meio contam. Assim partículas curtas embrulhadas em tags
  (`{PC:00:TIDUS}{TEXT_NEWLINE}Whoa!`) nunca viram ref;
- a primeira ocorrência do hash sai literal e as seguintes viram `$hash`. No
  `.strings`, a linha do idioma fonte é a única que colapsa; a linha do alvo é
  sempre literal;
- na v4 JSON/CSV/XLSX o artefato é autocontido (sem dedup literal); as versões
  v1/v2 (JSON) e v1–v3 (CSV/XLSX) ainda têm refs `$hash` resolvidas pela
  tabela do arquivo;
- as variantes `-no-dedup` do registry (`json-no-dedup`, `strings-no-dedup`,
  `csv-no-dedup`, `xlsx-no-dedup`) e os atalhos **Dedupe**/**Resolver hashes**
  do menu trabalham com o mesmo motor: resolver/dupe expande refs em texto
  literal; substituir usa `$hash` onde for elegível.

## Nomes e caminhos

A convenção é do núcleo compartilhado (`ArtifactNameSpec`):

```
[<Prefix>]<Base>[_<id>|_sel_<n>_<id1>]_all_localizations<LangSuffix>[_<Qualifier>]…[_<Platform>].<ext>
```

No FFX:

- `LangSuffix` = `LanguagePairSuffix(us, br)` → `_US_BR` (códigos de 2 letras,
  `source != target`; erro `source e target são o mesmo idioma (%q)`);
- `Qualifiers` = a versão do jogo (`ffx`, `eternalcalm`, `ffx2`, `lastmiss`);
- `Platform` = plataforma ativa normalizada por `PlatformSegment` (minúsculas,
  `win32`/`pc` → `steam`, aceita `[a-z0-9-]`; vazia gera `plataforma vazia no
  nome do artefato`);
- escopo (`ScopeSegment`): vazio = bulk do kind; `_<id>` para uma entrada;
  `_sel_<n>_<primeiroId>` para subconjunto. `SanitizeArtifactID` troca `/` e
  `\` por `_` e faz trim;
- `Prefix` marca a origem (`tree_` no bulk gerado pela seleção completa de um
  kind na árvore; `macrodic/` é subpasta dos artefatos de macro).

Bases usadas no FFX (`internal/families/ffx/service/export_paths.go` e
`artifactpaths`):

| Kind / escopo | Base e escopo |
|---|---|
| events bulk | `events_all_localizations_US_BR_<versão>_<plataforma>` |
| um evento | `event_<id>_all_localizations_US_BR_<versão>_<plataforma>` |
| subconjunto de events | `events_sel_<n>_<id1>_all_localizations_US_BR_<versão>_<plataforma>` |
| objects/lockit/tabelas por entrada | `<id>_all_localizations_US_BR_<versão>_<plataforma>` |
| objects bulk | `objects_all_localizations_US_BR_<versão>_<plataforma>` |
| bulk de tabelas | `battletext`, `cloudsave`, `mainmenu`, `tuto` no lugar da base |
| help bulk | `help_all_localizations_US_BR_<versão>_<plataforma>` |
| macro bulk | `macrodic/macro_dictionary_all_localizations_US_BR_<versão>_<plataforma>` |
| um chunk de macro | `macrodic/macro_chunk_<NN>_all_localizations_US_BR_<versão>_<plataforma>` |
| subconjunto de chunks | `macrodic/macro_sel_<n>_<chunk1>_all_localizations_US_BR_<versão>_<plataforma>` |

Exemplos reais: `events_all_localizations_US_BR_ffx_ps3.json`,
`event_azit0000_all_localizations_US_BR_ffx_steam.strings`,
`battletext_all_localizations_US_BR_ffx2_ps4.csv`,
`macrodic/macro_dictionary_all_localizations_US_BR_ffx_nsw.xlsx`.

Todos os formatos de texto compartilham o mesmo nome canônico; só a extensão
muda (`SwapExt` no writer). A pasta é a única `<mods>/exports` (configurável em
**Artefatos de exportação (texto)**), sem subpasta de plataforma — a plataforma
vai no nome. O export multi-escopo grava em `<mods>/exports` com os
qualificadores das versões e o segmento das plataformas selecionadas no nome
(ex.: `events_all_localizations_US_BR_ffx_ffx2_steam-ps3.json`), e
`platform: "multi"` no metadata quando há mais de uma plataforma; as rows
comuns entre plataformas levam `common` na chave `gtk1`.

Na **leitura** (`artifactpaths.readCandidate`), quando o nome canônico não
existe, procura na cadeia de compatibilidade: nome plano sem a plataforma
(com e sem `_US_BR`) e pasta `<plataforma>/` (com e sem `_US_BR`), sempre
incluindo a subpasta `macrodic` quando for macro. O nome legado é
`<prefixo><base><escopo>_all_localizations<LangSuffix>[_<versão>].json`.

## Idiomas

`Options.Languages` filtra os idiomas de referência; vazio/nil = todos os
carregados. Pelo seletor **Idiomas** do header, o frontend envia
`[us, ...extras marcados]` — o default `us` sai sempre e os extras vêm de
`ListLanguages`; a escolha fica no `localStorage` (`ffx.export-langs`).

- **JSON**: o filtro corta só as chaves extras de `text`; o par `source`/
  `target` é sempre escrito na row.
- **Strings**: corta as linhas de referência; a linha source (se houver texto)
  e a linha target (se houver tradução) continuam saindo.
- **CSV/XLSX**: corta as linhas de referência (ver
  [CSV / XLSX](exportacao-csv-xlsx.md)).
- **PO**: corta os comentários `#. ref[<idioma>]` (ver
  [PO](exportacao-po.md)).

O export multi-escopo envia a mesma seleção no campo `languages`. A
disponibilidade de cada plataforma usa a fonte real (árvore `ffx_ps2/` não
vazia ou containers VBF/PSARC com headers legíveis, com a pasta do `FFX.exe`
detectado como fallback quando `data/steam` está vazia); erros de abertura/
leitura de container entram no motivo/erro do escopo e na mensagem final.

## Importação e round-trip

O import lê `.json`, `.strings`, `.csv`, `.xlsx` e `.po` pelo mesmo pipeline
(`internal/families/ffx/service/import.service.go`):

1. `formatters.UnmarshalInfo(f, raw, env.ArtifactOptions(nil))` escolhe o
   formatter pela extensão e devolve a Collection + `DocumentInfo`.
   `LegacyArtifactInfo` preenche `SourceLang = us` e `TargetLang = br` quando o
   arquivo não declara o par (v1/PO antigo), preservando a versão;
2. detecta kind e versão pela `metadata.key` (um artefato não pode misturar
   kinds nem escopos `title/version/part` diferentes);
3. exige que o artefato tenha projeção `source`/`target`
   (`artefato no formato antigo (sem source/target): re-exporte no formato atual`);
4. casa as rows pela coordenada do binário `(Index, Name)`; nas rows com
   chave `gtk1` (v4) a identidade portátil é `XXH64` do texto-fonte + `Name`
   (desempate pela `Order`), reconciliando a row para a coordenada e a
   referência do pristine da plataforma ativa;
5. aplica somente o `target` no slot `us` do binário em `mods/`; `source` e
   `text` são referência (o `hash` do `us` valida staleness contra `data/`).
   Tag de controle divergente ou origem não encontrada pula só a row; a
   prévia mostra o resumo antes de aplicar.

Para rows `gtk1` (v4) o import respeita a plataforma do artefato: só entram as
linhas da plataforma ativa e as de plataforma `common` — que só aplicam quando
a mesma identidade existe no pristine ativo com o mesmo `xxh64`. Nunca escolhe
outra plataforma por ausência de linhas; se não houver nenhuma linha aplicável
da ativa nem `common`, o import bloqueia com aviso. Artefatos v1/v2/v3 seguem
pelo caminho legado `SourceKey`.

O import sempre mostra prévia; problema de uma entrada é aviso (a entrada é
ignorada, o resto importa) e só um bloqueador global desabilita o botão. Nada
é salvo no binário sem o "Salvar" explícito. Round-trip: exportar → importar
um artefato com os mesmos targets não altera o binário (`changed = 0`); em
bytes, extrair → importar → exportar também é idempotente (ver
[encoding.md](../encoding.md)).
