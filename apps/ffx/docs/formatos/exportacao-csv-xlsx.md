# Exportação CSV / XLSX

Os formatos tabulares de tradução externa: a MESMA tabela em `.csv` (texto
puro) e `.xlsx` (planilha estilizada, com as colunas de metadata protegidas
contra edição acidental). Servem para o trabalho em planilha (Excel,
LibreOffice, Google Sheets) e para o round-trip: o tradutor edita a coluna de
texto e devolve o arquivo pelo import.

Pacotes:

- `internal/shared/artifact/csv` — `CSVFormatter` (`csv`) e
  `CSVFormatterNoDedup` (`csv-no-dedup`); extensão `.csv`.
- `internal/shared/artifact/xlsx` — `XLSXFormatter` (`xlsx`) e
  `XLSXFormatterNoDedup` (`xlsx-no-dedup`); extensão `.xlsx`.
- `internal/shared/artifact/tabular` — a **gramática** compartilhada pelos
  dois: headers, `Detect`, `BuildV1`/`BuildV2`/`BuildV3`/`BuildV4` e
  `ParseV1`/`ParseV2`/`ParseV3`/`ParseV4` (mais as variantes `*Info` que
  devolvem `DocumentInfo`).

Os codecs cuidam só do transporte (texto CSV ou células XLSX); nenhum dos dois
repete a gramática. A escrita padrão da exportação é **v4**
(`key`, `text`, `divergent`); a leitura aceita **v1, v2, v3 e v4**, detectadas
pelo header. `MarshalOptions` das ferramentas avulsas ainda aceita
`WriteVersion = Version2/Version3` para manter a gramática de origem
(separar/unir e dedupe/resolver); `Version1` não tem gravador e sobe para v4.
O perfil FFX é o mesmo dos outros artefatos: `us` → `br`, identidade `Index`,
`Ordered: true`, `StrictSource: true`.

## Headers e colunas

| Versão | Header exato |
|---|---|
| v1 | `key,id,name,index,lang,hash,text,source,target,divergent` |
| v2 | `key,id,name,index,lang,hash,text,divergent,source,target` |
| v3 | `key,id,name,index,lang,hash,text,divergent,source,target,row_key` |
| v4 | `key,text,divergent` |

A coluna `key` das gramáticas v1–v3 é a **`metadata.key` completa** (versão +
caminho do arquivo, ex.: `ffx/event/obj_ps3/az/azit0000/azit0000.bin`); o `id`
é a chave da entrada na Collection; `name` é o qualificador da row (`row.Name`;
vazio em events); `index` é a posição no binário; `lang` é o idioma da linha;
`hash` é `$` + 16 hex (hash do texto de referência / dedup). A v4 dispensa
todas essas colunas porque a chave `gtk1` já carrega `title`, `version`,
`platform`, `part`, `locale`, `path`, `variant`, `order`, `xxh64`, `raw` e o
par `src`/`dst`; `text` é o texto literal daquele idioma/linha e `divergent` é
`true` quando a row diverge das cópias do mesmo hash.

## Projeção `source`/`target`

Independente do toggle **Preferir binários traduzidos (mods)**, o export lê
`text`/`source` de `data/` (ou do `.vbf`) e `target` de `mods/` — o `target` é
a tradução e o **único texto que o import aplica** de volta no binário.

- Na **v1** (legada, só leitura), `source` e `target` eram colunas de TEXTO
  preenchidas na linha do idioma fonte (colunas 8 e 9, depois de
  `key..text`), com `divergent` no fim.
- Na **v2/v3**, `source` e `target` são **booleanos** que apenas declaram os
  idiomas: no máximo uma linha do arquivo tem `source=true` (o idioma fonte) e
  no máximo uma tem `target=true` (o idioma alvo). A tradução é a linha do
  idioma alvo (`target=true`), com o texto em `text`; ela é a única linha que
  o import usa para `Target`.
- Na **v4**, cada linha é um `(row, idioma)` com a chave `gtk1` **daquele
  idioma** e o texto literal: a linha do `src` do par é a referência fonte, a
  linha do `dst` é a tradução (`Target` na leitura) e as linhas de outras
  línguas são referências. Não há dedup `$hash` nem colunas de par: a própria
  chave carrega par, hash e locale.

## Escrita v4 (`BuildV4`)

`marshalV4` confere `opts.Source() != opts.Target()` (erro
`csv: source e target são o mesmo idioma (%q)` / `xlsx: …`) e delega a
`tabular.BuildV4`, que devolve as linhas para o header `key,text,divergent`:

- uma linha por `(row, idioma)` com texto não vazio;
- idiomas de referência (texto de `Text`, exceto source/target, não vazios e
  filtrados por `Languages`) em ordem alfabética, com o idioma **source**
  incluído na posição alfabética se houver texto-fonte (`Text[source]` ou
  `Row.Source`); a linha do **target** sai por último quando
  `row.Target != ""` e `Target != Source`, sempre literal;
- `text` é o texto literal (sem `$hash`); `divergent` é `true`/`false` em todas
  as linhas (a row é divergente por inteiro);
- a chave de cada linha é `KeyForRow(entry, row, lang, opts)` — no FFX, o hook
  `RowKey` gera a `gtk1` daquele idioma (ver
  [JSON / Strings](exportacao-json-strings.md));
- a saída é determinística: entradas pela chave da Collection, rows por
  `Index` (`opts.SortedRows`).

Exemplo de CSV v4 (hashes ilustrativos; o CSV usa vírgula e aspas RFC 4180):

```csv
key,text,divergent
gtk1|ffx|ffx|ps3||us|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000000|9f3c1a7b5d2e8046||src=us|dst=br,Frase de teste comum ao arquivo,false
gtk1|ffx|ffx|ps3||br|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000000|9f3c1a7b5d2e8046||src=us|dst=br,Frase traduzida comum ao arquivo,false
gtk1|ffx|ffx|ps3||jp|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000001|2e8b6f1c4a9d7035|name_simplified,テスト,false
gtk1|ffx|ffx|ps3||us|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000001|7c41e2b9a0d63f58|name_simplified,你好世界，这是一段很长的文字用来测试,false
gtk1|ffx|ffx|ps3||br|ffx/event/obj_ps3/az/azit0000/azit0000.bin||000000000001|7c41e2b9a0d63f58|name_simplified,"Olá mundo, este é um texto longo para teste",false
```

## Leitura v4 (`ParseV4Info`)

O parser v4 reconstrói a Collection agrupando as linhas pela chave sem
`locale`, `xxh64` e par (`v4Coord`: `title`, `version`, `platform`, `part`,
`path`, `variant`, `raw`, `order`):

- linha sem campos é ignorada; com menos de 2 colunas:
  `linha %d: v4 exige as colunas key,text`;
- `key` vazia: `linha %d: v4 sem a chave gtk1`; chave inválida:
  `linha %d: chave v4 não é gtk1: %w`;
- linha com par precisa concordar com o par já visto no arquivo:
  `linha %d: par src/dst inconsistente (%s→%s e %s→%s)`;
- a primeira plataforma lida vai para `DocumentInfo.Platform` (informativo);
  `divergent` é lido da 3ª coluna (quando presente) e é `true` só se for
  exatamente `true`;
- para cada grupo, `order > maxInt` gera `order %d da chave gtk1 não cabe em
  int`; `Index = int(order)` e `Name = raw`; locale repetido no grupo gera
  `linha %d: lang %q repetido na row %q[%d]`;
- a linha do lado `src` do par preenche `Text[src]`, `Source` e `Hash[src]`; a
  do lado `dst` preenche `Target` (nunca `Text`) e `Hash[dst]`, e marca a linha
  física do artefato; as demais preenchem `Text[locale]` e `Hash[locale]`. O
  hash vem da própria chave (`XXH64`);
- `row.Key` fica com a chave do lado source; sem source, a do target; senão a
  primeira chave vista;
- a entrada é identificada pelo `path` da chave (`Metadata.Key = path`); o
  `id` é o basename sem extensão desse path (`artifact` se vazio); dois paths
  com o mesmo basename não se fundem — o segundo vira chave completa do path
  na Collection. `Metadata.RowCount` é normalizado e as rows ordenadas pela
  identidade;
- `DocumentInfo`: `FormatVersion = 4`, `Platform` da primeira chave,
  `SourceLang`/`TargetLang` vindos do par (quando houver) e `Declared = true`
  só quando o par foi declarado.

## Leitura v1–v3

`tabular.Detect` escolhe a gramática **pelo header** (nomes e ordem), nunca
pelo valor das células (v1 e v2 têm `source`/`target` como texto ou booleano).
Colunas extras depois das conhecidas são toleradas: um arquivo v3 é lido pelo
parser v2 ignorando `row_key`, e a v4 aceita colunas extras depois de
`key,text[,divergent]`.

Erros de header:

- v4 com terceira coluna diferente de `divergent`:
  `invalid header: v4 espera as colunas %v`;
- header com menos de 10 colunas:
  `invalid header: expected at least %d columns, got %d`;
- header fora de v1/v2/v3:
  `invalid header: expected the v1, v2, v3 or v4 columns`.

### v1 (`ParseV1`)

- Linhas com menos de 10 campos são ignoradas. A primeira passada guarda as
  definições canônicas do idioma fonte (linhas `lang == source`,
  `divergent != true`, `text` não vazio e não-referência);
- na segunda passada: `key` vazia →
  `linha sem metadata.key (re-exporte o arquivo no formato atual)`; `hash`
  preenchido sem `$` →
  `hash %q sem prefixo $ (re-exporte o arquivo no formato atual)`; refs
  `$hash` são resolvidas pela tabela (ref órfã fica como está); linhas sem
  texto/source/target são puladas;
- `Source`/`Target` vêm das colunas `source`/`target` (texto), `Divergent` da
  coluna `divergent`; a row mescla idiomas pela identidade (`Index+Name`, ou
  `Key` = `name` no modo por chave). `DocumentInfo`:
  `FormatVersion = 1` (sem `Declared`).

### v2 / v3 (`ParseV2Info` / `ParseV3Info`)

- Os booleanos `source=true`/`target=true` declaram os idiomas; mais de uma
  linha com `true` é erro:
  `mais de uma linha source=true; corrija manualmente` /
  `mais de uma linha target=true; corrija manualmente`. Com os dois idiomas
  iguais: `source e target são o mesmo idioma (%q)`; com `StrictSource` e
  source declarado incompatível:
  `artefato declara source=%q, incompatível com source=%q da config (re-exporte)`;
- como na v1: `key` obrigatória, `hash` não vazio exige `$`, refs resolvidas
  pela tabela, linhas com `< 10` campos ignoradas, `lang` repetido na mesma
  row gera `lang %q repetido na row %s[%d] (corrija manualmente)`;
- a linha do idioma `source` preenche `Text[source]`, `Source`, `Hash` e o
  `Divergent` da coluna `divergent`; a do `target` preenche `Target` e `Hash`
  (nunca `Text`); as demais preenchem `Text[lang]`/`Hash`; a linha física é
  registrada;
- na v3 a coluna `row_key` (11ª) vira `row.Key` (no modo posicional, é a
  `SourceKey` legada; no modo por chave, é a chave da row);
- `DocumentInfo`: `FormatVersion` 2 ou 3, `SourceLang`/`TargetLang` e
  `Declared = true` só quando os dois booleanos apareceram.

Na escrita das gramáticas antigas (ferramentas): v2/v3 emitem as linhas de
referência em ordem alfabética, o fonte na posição alfabética dele (na v2 só
se o fonte estiver no filtro de idiomas; na v3 sempre inclui o fonte e a linha
do alvo o acompanha), o alvo por último; o primeiro fonte emite `source=true`
e o primeiro alvo `target=true` (os demais `false`); o dedup `$hash` do
texto-fonte usa a regra geral (abaixo); o alvo é sempre literal com hash `$` +
`Sum64Hex(target)`; a v3 anexa `row_key = row.Key`.

## Dedup `$hash`

A regra é a mesma dos demais formatos (`internal/shared/hash`): o texto
repetido no **idioma fonte**, dentro do mesmo arquivo, sai como `$<hash>`
depois da primeira ocorrência literal. A elegibilidade é
`hash.IsDedupEligible(text)`: o miolo visível (sem tags `{...}` completas e
sem espaços/quebras nas bordas) precisa ter **mais de** `MinDedupRunes` (10)
runes; rows divergentes nunca colapsam. Na v4 todo texto é literal — o hash
de conteúdo vive na chave `gtk1` — e as versões v1/v2/v3 ainda têm refs
`$hash` resolvidas pela tabela do arquivo na leitura. As variantes
`csv-no-dedup` e `xlsx-no-dedup` desligam o colapso (`DisableDedup = true`),
mantendo o hash de identidade; nas versões antigas o efeito é sair tudo
literal.

## CSV

- RFC 4180 (`encoding/csv`): vírgula como separador, aspas onde precisa,
  quebra de linha **LF** (`UseCRLF = false`; planilhas leem LF e CRLF).
- Leitura tolerante: `LazyQuotes = true` e `TrimLeadingSpace = true`. O
  primeiro registro é o header; os dados vêm das linhas seguintes, com o número
  da linha física preservado para o diagnóstico. Erro de sintaxe:
  `failed to parse CSV: %w`. Arquivo vazio devolve Collection vazia.

## XLSX

Produzido com `github.com/xuri/excelize/v2`:

- **Layout** — aba `Sheet1`, header na linha 1 (negrito, fundo cinza
  `#E0E0E0`, centralizado e com bordas), dados a partir da linha 2. A coluna
  `index` (v1–v3), quando numérica, é escrita como número; o resto como texto.
- **Larguras** — todas as colunas começam em 10 caracteres (runes, para CJK/PUA
  contarem certo) e crescem até o maior texto observado, com teto de 80. A
  coluna `text` tem `WrapText` (e alinhamento no topo), então a linha cresce
  sozinha ao abrir.
- **AutoFilter e congelamento** — `A1:<última célula>` e congelamento da linha
  1 (`YSplit = 1`, `TopLeftCell = A2`), quando há linhas de dados.
- **Proteção** — a planilha sai protegida **sem senha** (`ProtectSheet`), com
  seleção de células travadas/destravadas, AutoFilter e ordenação permitidos.
  As células editáveis (destravadas) são resolvidas **pelo nome do header**:
  `text`, `divergent`, `source` e `target`. Na v4 só `text` e `divergent` são
  destravadas — `key` (coluna A) e o header ficam travados. Na v1–v3 ficam
  travadas `key`..`hash` (A–F) e livres `text`..`divergent` (G–J).
- **Aviso de edição em metadata** — uma validação de dados customizada
  (fórmula `FALSE`, estilo de erro Stop) cobre da coluna A até a última coluna
  travada (na v4, `A`; na v1–v3, `A:F`), com título `Edição não permitida` e
  mensagem `Não altere os valores desta coluna.`. Ela aparece quando alguém
  tenta digitar em metadata com a planilha desprotegida — é proteção contra
  acidente, não segurança: desproteger é um clique e colar (Ctrl+V) não passa
  pela validação.
- **Leitura** — `decode` abre o workbook com `OpenReader` (erro
  `failed to open XLSX: %w`), usa a primeira aba (`GetSheetList()[0]`) e lê
  `GetRows` (erro `failed to read rows: %w`). O header é a linha 1 e os dados
  vêm das linhas seguintes; o import lê apenas os **valores** — proteção e
  estilos não interferem.

## Caminhos e idiomas

Os nomes canônicos são os mesmos do JSON/Strings com a extensão trocada
(`<mods>/exports`; ver [Nomes e caminhos](exportacao-json-strings.md)):

- `events_all_localizations_US_BR_<versão>_<plataforma>.csv`/`.xlsx` — e as
  variantes `event_<id>_…` e `events_sel_<n>_<id1>_…`;
- bulk de tabelas: `battletext_`, `cloudsave_`, `mainmenu_`, `tuto_`;
- `objects_all_localizations_US_BR_…`, `help_all_localizations_US_BR_…` e
  `macrodic/macro_dictionary_all_localizations_US_BR_…`.

O filtro de idiomas (`Languages`, seletor **Idiomas** do header) corta as
linhas de referência: na v4 o `BuildV4` só emite referências incluídas (o
source, se tem texto, e o target, se tem tradução, continuam saindo); na v2 o
fonte e a linha do alvo só saem se o source estiver incluído no filtro; na v3
o fonte é sempre incluído para carregar a chave/par (e o alvo acompanha).

## Importação (round-trip)

O import lê `.csv` e `.xlsx` pelo mesmo pipeline dos demais artefatos
(`Importar de…` ou o menu nativo `Texto ▸ Importar ▸ <tipo> ▸ Importar
CSV`/`Importar XLSX`):

- a extensão escolhe o formatter (`csv`/`xlsx`); `UnmarshalOptionsInfo` devolve
  a Collection e o `DocumentInfo` (versão 1–4, par declarado) usado no resumo
  (`ImportVersionNotice` distingue o caminho `gtk1`/v4 do legado);
- **`target` é o texto importado**: só a linha do alvo pede alteração; a v4
  usa a linha `dst` do par, a v2/v3 a linha `target=true` e a v1 a coluna
  `target`; `msgstr`/target vazio ou em branco não altera nada;
- o casamento é pela coordenada `(Index, Name)` no pristine/store; em v4 as
  rows com `gtk1` também reconciliam a identidade entre plataformas
  (`XXH64` do texto-fonte + `Name`, desempate pela `Order`) e respeitam a
  plataforma ativa + `common`;
- o hash da referência (`$hash` nas versões antigas; `XXH64` da chave na v4)
  faz o stale-check contra `data/`: origem divergente pula a row; tag de
  controle divergente também pula; a entrada problemática é ignorada com
  aviso e o resto importa;
- o import sempre mostra prévia antes de aplicar; nada é salvo no binário sem
  o "Salvar" explícito. Round-trip: reimportar um artefato com os mesmos
  targets não altera o binário (`changed = 0`).
