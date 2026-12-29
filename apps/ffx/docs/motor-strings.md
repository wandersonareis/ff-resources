# Motor de string table (`codecs/strings`)

O cálculo de ponteiros de string table é **um motor só**, em
`internal/families/ffx/codecs/strings`, compartilhado por todos os formatos
de objetos textuais ([objetos de sistema e w_name](formatos/textos-objetos.md),
[ajuda](formatos/ajuda-sps2.md), eventos, tabelas e macros). A lógica é
idêntica entre eles: **um bloco de texto e o comprimento do texto geram o
valor dos ponteiros**.

## Contrato `TableRef`

Qualquer objeto `datastore.IGlobalKeyedString` participa do motor: offset
(`u16`), key (`u8`), bytes armazenados, charset e status do ponteiro. Os
tipos que implementam o contrato (`TableRef`) incluem `*strings.KeyedString`,
`*chunkmap.TextContent` e `*helpfile.HelpKeyedStringFile`. O chunkmap e o
helpfile criam `KeyedString`s que participam do rebuild e da classificação
de ponteiros.

Criação:

```go
NewKeyedString(env *common.Env, charset string, segment models.Segment, data []byte, version common.GameVersion) datastore.IGlobalKeyedString
```

O `env`, o `charset`, o segmento, os bytes do bloco e a versão classificam
o ponteiro já na criação.

## Status de ponteiro (`PointerStatus`)

Um ponteiro `u16 offset` contra a string table pode estar em 5 estados:

| Estado | Significado |
|---|---|
| `OK` (`ok`) | aponta para texto válido (terminador 0x00 encontrado) |
| `Created` (`created`) | campo criado na edição (não existia no original) |
| `Empty` (`empty`) | aponta para a cauda da tabela = sem texto |
| `Mid` (`mid`) | aponta para o MEIO de um texto (quebrado) |
| `OOB` (`oob`) | offset fora da tabela (quebrado) |

- `PointerStatusAt(table, offset)` — classifica um offset contra a tabela.
- `PointerStatus.IsBroken()` — `Mid`/`OOB` (o jogo leria texto inválido).
- `PointerStatusAt` é a base dos testes de medição de `event` e `macrodic`
  e do guard do chunkmap.
- `PointerReport`/`ReportKeyedStrings(list)` resume os status da lista
  (contagem de quebrados, vazios, criados etc.) para os testes e guards.

## Rebuild (`RebuildKeyedStrings`)

```
RebuildKeyedStrings(list, charset, version, base) []byte
```

Reconstrói a string table a partir da lista editada de keyed strings:

1. **Splice-on-base**: quando possível, os textos editados são inseridos
   NO bloco de texto original (`base`), preservando os bytes ao redor — os
   offsets dos textos não editados não mudam.
2. **Cauda**: textos vazios apontam para a cauda da tabela (após o último
   terminador).
3. **Dedup**: textos idênticos compartilham offset (mapa texto→offset).
4. Fallback: se o splice não é utilizável, a tabela é reconstruída do
   zero (`rebuildStringTableFromScratch`) e todos os offsets recalculados.

Ponteiros quebrados (`MID`/`OOB`) **recebem** o deslocamento global sem
causá-lo, e nunca viram ponteiros válidos no save.

- `UsableStringTableBase(list, candidate)` — decide se o `base` original
  ainda serve como base de splice.
- `safeTailPadding`, `blockStarts`, `originalBlockLen` — utilidades
  internas do splice/cauda.

## `KeyedString`

- `NewKeyedString(env, charset, segment, data, version)` — cria a partir de
  um segmento e da tabela; classifica o status na criação.
- `SetString(str, charset)` — edita o texto (recodifica no charset).
- `GetString` / `StoredBytes` / `Edited` / `PointerStatus` — acesso ao
  estado.
- `PointerStatusAt(offset)` — status do ponteiro no estado atual.

## Garantias (testes)

- **Identidade**: sem edição, o rebuild reproduz a string table byte a
  byte (roundtrips de todos os formatos; `TestKeyedString_*`).
- **Status**: `TestPointerStatus*` cobre os cinco estados e
  `TestReportKeyedStrings` o resumo; `TestRebuildKeyedStrings_*` cobre
  splice, cauda, dedup, fallback e ponteiros quebrados.
- **Registro**: `TestRegisterOnce` garante registro único dos tipos.
- **+1 caractere em um texto**: todos os ponteiros posteriores andam +1;
  os anteriores ficam parados
  (`TestEditingOneCharacterMovesFollowingTextPointersByOne`).
- **Deslocamento global**: editar um campo move todos os segmentos
  posteriores pelo mesmo delta, e os quebrados continuam quebrados
  (`checkSaveKeepsSegments` — arquivos reais de todas as versões).
