# Exportação CSV / XLSX

Os formatos tabulares de tradução externa: a **mesma tabela** em `.csv`
(texto puro) e `.xlsx` (planilha estilizada, com as colunas de metadata
protegidas contra edição acidental). Servem para o trabalho em planilha
(Excel, LibreOffice, Google Sheets) e para o round-trip: o tradutor edita a
coluna de texto e devolve o arquivo pelo import.

Pacotes:

- `internal/shared/artifact/csv` — `CSVFormatter` (`csv`) e
  `CSVFormatterNoDedup` (`csv-no-dedup`); extensão `.csv`;
- `internal/shared/artifact/xlsx` — `XLSXFormatter` (`xlsx`) e
  `XLSXFormatterNoDedup` (`xlsx-no-dedup`); extensão `.xlsx`;
- `internal/shared/artifact/tabular` — a **gramática** compartilhada: headers,
  `Detect`, `BuildV1..V4`/`ParseV1..V4` (e variantes `*Info` com
  `DocumentInfo`).

Os codecs cuidam só do transporte (texto CSV ou células XLSX); a gramática é
a mesma. A escrita padrão da exportação é **v4** (`key,text,divergent`); a
leitura aceita **v1 a v4**, detectadas pelo header. `MarshalOptions` das
ferramentas avulsas ainda aceita `WriteVersion = Version2/Version3` para
manter a gramática de origem (separar/unir e dedupe/resolver); `Version1` não
tem gravador e sobe para a atual.

O perfil do FF13 é o mesmo dos outros artefatos: `source = defaultLanguage`
(default `us`), `target = targetLanguage` (default `br`, nome `pt-BR` quando
`br`), identidade **por chave** (`IdentityKey`), `Ordered: false`,
`StrictSource: true` e `RowKey = FF13RowKeyHook`.

## Headers e colunas

| Versão | Header exato |
|---|---|
| v1 | `key,id,name,index,lang,hash,text,source,target,divergent` |
| v2 | `key,id,name,index,lang,hash,text,divergent,source,target` |
| v3 | `key,id,name,index,lang,hash,text,divergent,source,target,row_key` |
| v4 | `key,text,divergent` |

A coluna `key` das gramáticas v1-v3 é a **`metadata.key` completa** (no FF13,
o prefixo da part/variante + unidade, ex.:
`part1_u/txtres/resident/book/txtres`); `id` é a chave da entrada na
Collection; `name` é o qualificador da row (no FF13, o ID bruto do ZTR); `index`
é a posição no ZTR; `lang` é o idioma da linha; `hash` é `$` + 16 hex (hash do
texto de referência/dedup). A v4 dispensa todas essas colunas porque a chave
`gtk1` já carrega `title`, `version`, `platform`, `part`, `locale`, `path`,
`variant`, `order`, `xxh64`, `raw` e o par `src`/`dst`; `text` é o texto
literal daquele idioma/linha e `divergent` é `true` quando a row diverge das
cópias do mesmo hash.

## Projeção `source`/`target`

Independente do toggle **Preferir binários traduzidos (mods)**, o export lê o
pristine de `data/` como `source` e a tradução de `mods/` como `target` — o
`target` é o único texto que o import aplica de volta no binário.

- **v1** (legada, só leitura): `source`/`target` eram colunas de texto na
  linha do idioma fonte (colunas 8 e 9);
- **v2/v3**: `source`/`target` são booleanos de declaração (no máximo uma
  linha `source=true` e uma `target=true` por arquivo; mais de uma é erro);
  a tradução é a linha do alvo;
- **v4**: cada linha é um `(row, idioma)` com a chave `gtk1` **daquele
  idioma** e o texto literal; a linha do `src` do par é a referência fonte, a
  do `dst` é a tradução (`Target` na leitura) e as outras são referências. Não
  há dedup `$hash` nem colunas de par: a chave carrega par, hash e locale.

## Escrita v4 (`BuildV4`)

`marshalV4` confere `source != target` e delega a `tabular.BuildV4`:

- uma linha por `(row, idioma)` com texto não vazio;
- idiomas de referência (de `Text`, exceto source/target, não vazios e
  filtrados por `Languages`) em ordem alfabética, com o **source** incluído na
  posição alfabética se houver texto-fonte (`Text[source]` ou `Row.Source`); a
  linha do **target** sai por último quando `row.Target != ""` e
  `target != source`, sempre literal;
- `text` é o literal (sem `$hash`); `divergent` é `true`/`false` em todas as
  linhas (a row é divergente por inteiro);
- a chave de cada linha é `KeyForRow(entry,row,lang,opts)` — no FF13, a
  `gtk1` daquele idioma (source/target com par e mesmo `xxh64` do source;
  referência sem par e com o hash do próprio texto);
- saída determinística: entradas pela chave da Collection, rows por
  identidade/ordem (`opts.SortedRows`).

Exemplo de CSV v4 (hashes ilustrativos; o CSV usa vírgula e aspas RFC 4180):

```csv
key,text,divergent
gtk1|ff13|hd|steam|part1|us|txtres/resident/book/txtres|u|000000000000|9f3c1a7b5d2e8046|book_menu_000|src=us|dst=br,Menu de teste,false
gtk1|ff13|hd|steam|part1|br|txtres/resident/book/txtres|u|000000000000|9f3c1a7b5d2e8046|book_menu_000|src=us|dst=br,Menu traduzido,false
gtk1|ff13|hd|steam|part1|jp|txtres/resident/book/txtres|u|000000000001|2e8b6f1c4a9d7035|book_menu_001,別の行,false
gtk1|ff13|hd|steam|part1|us|txtres/resident/book/txtres|u|000000000001|7c41e2b9a0d63f58|book_menu_001|src=us|dst=br,Outra linha,false
gtk1|ff13|hd|steam|part1|br|txtres/resident/book/txtres|u|000000000001|7c41e2b9a0d63f58|book_menu_001|src=us|dst=br,"Outra tradução",false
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
  `linha %d: par src/dst inconsistente (...)`;
- a primeira plataforma lida vai para `DocumentInfo.Platform` (informativo);
  `divergent` é lido da 3ª coluna e só é `true` se for exatamente `true`;
- para cada grupo, `order` acima de `maxInt` é erro; `Index = int(order)` e
  `Name = raw`; locale repetido no grupo é erro (`lang %q repetido na row`);
- a linha do lado `src` preenche `Text[src]`, `Source` e `Hash[src]`; a do
  lado `dst` preenche `Target` (nunca `Text`) e `Hash[dst]`; as demais
  preenchem `Text[locale]` e `Hash[locale]`. O hash vem da chave (`XXH64`);
- `row.Key` fica com a chave do lado source (sem source, target; senão a
  primeira vista);
- a entrada é identificada pelo `path` da chave (`Metadata.Key = path`); o
  `id` é o basename sem extensão do path; dois paths com o mesmo basename não
  se fundem (o segundo usa a chave completa do path); `RowCount` é
  normalizado e as rows são ordenadas pela identidade;
- `DocumentInfo`: `FormatVersion = 4`, `Platform` da primeira chave,
  `SourceLang`/`TargetLang` do par (quando houver) e `Declared = true` só
  quando o par foi declarado.

No FF13, a leitura v4 usa o `path` para localizar a unidade e o `raw` como ID
bruto da linha; a plataforma da linha filtra o import pela plataforma ativa +
`common` (ver [exportacao-json-strings.md](exportacao-json-strings.md#importação)).

## Leitura v1-v3

`tabular.Detect` escolhe a gramática pelo **header** (nomes e ordem), nunca
pelo valor das células. Colunas extras depois das conhecidas são toleradas
(um arquivo v3 é lido pelo parser v2 ignorando `row_key`; a v4 aceita extras
após `key,text[,divergent]`).

Erros de header:

- v4 com 3ª coluna diferente de `divergent`: `invalid header: v4 espera as colunas ...`;
- header com menos de 10 colunas: `invalid header: expected at least 10 columns, got %d`;
- header fora de v1/v2/v3/v4: `invalid header: expected the v1, v2, v3 or v4 columns`.

- **v1** (`ParseV1`): linhas com < 10 campos ignoradas; primeira passada
  guarda definições canônicas do idioma fonte; segunda passada resolve refs
  `$hash` pela tabela (ref órfã fica como está) e preenche `Source`/`Target`
  das colunas de texto; `key` vazia ou `hash` sem `$` gera erro pedindo
  re-exportação;
- **v2/v3** (`ParseV2Info`/`ParseV3Info`): `source=true`/`target=true`
  declaram os idiomas (mais de uma linha `true`, ou source == target, é
  erro; `StrictSource` valida o source declarado); `key` obrigatória, `hash`
  não vazio exige `$`, refs resolvidas pela tabela, `lang` repetido na mesma
  row é erro; a linha do source preenche `Text`/`Source`/`Hash`/`Divergent`;
  a do target preenche `Target`/`Hash` (nunca `Text`); a coluna `row_key`
  (11ª) vira `row.Key` na v3; `DocumentInfo` recebe versão e par quando os
  booleanos aparecerem.

Na escrita das gramáticas antigas (ferramentas avulsas): v2/v3 emitem
referências em ordem alfabética, source na posição alfabética, target por
último; o primeiro source emite `source=true` e o primeiro target
`target=true`; dedup `$hash` do texto-fonte conforme a regra geral; target
sempre literal com hash `$` + `Sum64Hex(target)`; a v3 anexa `row_key =
row.Key`.

## Dedup `$hash`

A regra é a mesma dos demais formatos (`internal/shared/hash`): texto
repetido no idioma fonte dentro do mesmo arquivo sai como `$<hash>` depois da
primeira ocorrência literal; a elegibilidade é `hash.IsDedupEligible(text)`
(miolo visível sem tags `{...}` completas e sem espaços/quebras nas bordas com
mais de `MinDedupRunes` = 10 runes); rows divergentes nunca colapsam. Na v4
todo texto é literal — o hash vive na `gtk1` — e só as versões v1-v3 têm refs
resolvidas na leitura. As variantes `csv-no-dedup`/`xlsx-no-dedup` desligam o
colapso (`DisableDedup = true`), mantendo o hash de identidade.

## CSV

- RFC 4180 (`encoding/csv`): vírgula como separador, aspas onde precisa,
  quebra de linha **LF** (`UseCRLF = false`);
- leitura tolerante: `LazyQuotes = true` e `TrimLeadingSpace = true`; o
  primeiro registro é o header e o número da linha física é preservado no
  diagnóstico; erro de sintaxe: `failed to parse CSV: %w`; arquivo vazio
  devolve Collection vazia.

## XLSX

Produzido com `github.com/xuri/excelize/v2`:

- **layout** — aba `Sheet1`, header na linha 1 (negrito, fundo cinza
  `#E0E0E0`, centralizado, bordas), dados a partir da linha 2; a coluna
  `index` (v1-v3), quando numérica, é escrita como número e o resto como
  texto;
- **larguras** — todas as colunas começam em 10 caracteres (runes, para
  CJK/PUA contarem certo) e crescem até o maior texto observado, com teto de
  80; a coluna `text` tem `WrapText` e alinhamento no topo;
- **AutoFilter e congelamento** — `A1:<última célula>` e congelamento da
  linha 1 (`YSplit = 1`, `TopLeftCell = A2`) quando há dados;
- **proteção** — planilha protegida sem senha (`ProtectSheet`), com seleção
  travada/destravada, AutoFilter e ordenação permitidos. As células
  editáveis (destravadas) são resolvidas pelo nome do header: `text`,
  `divergent`, `source` e `target`. Na v4 só `text` e `divergent` são
  editáveis — `key` (coluna A) e o header ficam travados; na v1-v3 ficam
  travadas `key..hash` (A-F) e livres `text..divergent` (G-J);
- **aviso de edição em metadata** — validação de dados customizada (fórmula
  `FALSE`, erro Stop) cobre da coluna A até a última coluna travada, com
  título `Edição não permitida` e mensagem `Não altere os valores desta
  coluna.` — proteção contra acidente, não segurança (desproteger é um clique
  e colar Ctrl+V não passa pela validação);
- **leitura** — `OpenReader` (`failed to open XLSX: %w`), primeira aba
  (`GetSheetList()[0]`) e `GetRows` (`failed to read rows: %w`); o import lê
  apenas os valores — proteção e estilos não interferem.

## Caminhos, nomes e idiomas

Os nomes canônicos são os mesmos do JSON/Strings com a extensão trocada
(`<mods>/exports`, pasta única; plataforma no nome):

- `ac_all_localizations_US_BR_part1_steam.csv`/`.xlsx`
- `resident_all_localizations_US_BR_part1_u_steam.csv`/`.xlsx` (variante de
  áudio uniforme entra no qualificador)
- `event_ev_comn_000_all_localizations_US_BR_part3_a_steam.csv`/`.xlsx`
- `scenario_all_localizations_US_BR_part3_ps3.csv`/`.xlsx`
- `resident_sel_2_a_one_all_localizations_US_BR_part1_steam.csv`/`.xlsx`

O filtro de idiomas (`Languages`, seletor **Idiomas** do header) corta as
linhas de referência: na v4 o `BuildV4` só emite referências incluídas (o
source, se tem texto, e o target, se tem tradução, continuam saindo); na v2 o
fonte e a linha do alvo só saem se o source estiver incluído no filtro; na v3
o fonte é sempre incluído para carregar a chave/par (e o alvo acompanha).

## Importação (round-trip)

O import lê `.csv` e `.xlsx` pelo mesmo pipeline dos demais artefatos:

- a extensão escolhe o formatter (`csv`/`xlsx`); `UnmarshalOptionsInfo`
  devolve a Collection e o `DocumentInfo` (versão 1-4, par declarado e
  plataforma) usados no resumo (`ImportVersionNotice` distingue o caminho
  `gtk1`/v4 do legado);
- **`target` é o texto importado**: só a linha do alvo pede alteração; a v4
  usa a linha `dst` do par, a v2/v3 a linha `target=true` e a v1 a coluna
  `target`; target vazio ou em branco não altera nada;
- o casamento é pela chave `gtk1` na v4 (path da unidade + raw; plataforma
  ativa + `common`; `common` exige identidade e xxh64 iguais no pristine da
  plataforma ativa) e por `(Index, Name)` nas versões legadas;
- o hash de referência faz o stale-check contra `data/`; origem divergente
  gera aviso ("revisar"), tag inválida bloqueia a row (lint FF13); entrada
  problemática é ignorada com aviso e o resto importa;
- o import sempre mostra a prévia/resumo antes de aplicar; nada é salvo no
  binário sem confirmação. Round-trip: reimportar um artefato com os mesmos
  targets não altera o binário (`changed = 0`).
