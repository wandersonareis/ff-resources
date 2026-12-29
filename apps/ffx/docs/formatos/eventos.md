# Eventos (`event/obj_ps3/*.bin`)

Pacote: `internal/families/ffx/codecs/event`

## Layout do arquivo

Cada arquivo de evento contém **um bloco de ponteiros para os textos e um
bloco de texto no mesmo arquivo**, sem header global:

```
+-----------------------------+ offset 0
| Tabela de ponteiros         |  N entradas de 8 bytes
|  (8 bytes por FieldString)  |
+-----------------------------+ offset N*8 (= início do bloco de texto)
| Bloco de texto              |  textos encodados no charset do jogo,
|  (strings com terminador 0) |  comprimidos por dedup
+-----------------------------+
```

Cada entrada de 8 bytes (`FieldString`) tem **dois ponteiros** — o texto
normal e a variante simplificada (ideogramas):

```
u16 regularOffset   -- offset do texto no bloco de texto (relativo ao
                     início do ARQUIVO, não da tabela)
u8  regularFlags
u8  regularChoices  -- nº de escolhas de menu embutidas no texto
u16 simplifiedOffset
u8  simplifiedFlags
u8  simplifiedChoices
```

- `regularOffset == simplifiedOffset` significa que não há variante
  simplificada distinta.
- O primeiro `u16` do arquivo é sempre `N*8` — o leitor usa isso para
  contar as entradas (`first % 8 == 0` valida o arquivo).
- Offsets iguais a `N*8` = texto vazio.

O texto é encodado no charset do jogo (por idioma) com terminador `0x00`.
Textos idênticos compartilham o mesmo offset (dedup natural da tabela).

## Funções principais

### Leitura (`field_string.go`, `events_strings_binary_reader.go`)

- `NewFieldString(...)` — monta um `FieldString` a partir dos 8 bytes de
  header + o bloco de texto; resolve os bytes do texto pelo offset.
- `NewEmptyFieldString(env, charset, version)` — placeholder vazio para
  localizações ausentes.
- `ReadLocalizedStringFiles` / `ReadLocalizedStringFilesFrom` — leitura por
  idioma a partir da árvore do jogo ou de uma `FileSource`.
- `ReadLocalizedEventStringsFrom(env, eventID, version, src, langs...)` —
  strings localizadas de um evento.
- `ReadAllEventFiles(env, eventsFolder, version)` /
  `ReadCompleteEventFile(env, info)` — descoberta e leitura dos arquivos de
  evento; `DiscoverEventIDsFromData(env, version)` descobre os ids presentes
  em `data/` (distinto do universo de conteúdo do mods).
- `EventRelPath(eventID)` — caminho relativo canônico; `ErrEventsTreeMissing`
  sinaliza árvore de eventos ausente.
- `EventFile`, `EventKeyedStringFile`
  (`NewEventKeyedStringFile(env, info, strings)`), `LocalizedFieldStringObject`
  e `EventSkip` — objetos de leitura/edição; `EventKeyedStringFile.ToBytes(lang)`
  serializa uma localização.

### Escrita / rebuild

- `RebuildFieldStrings(strings, charset, version)` — reconstrói o bloco de
  texto: os ponteiros são recalculados a partir do comprimento dos textos
  (`contentOffset = N*8`; cada texto novo empurra o seguinte). Deduplicação
  por mapa de offset.
- `EncodeLocalizedStrings(env, localizedStrings, languageCode, version)` —
  codec compartilhado com os formatos da mesma tabela (ver
  [tabelas-evento.md](tabelas-evento.md)): header de 8 bytes por entrada +
  `RebuildFieldStrings`.
- `ExportEventStringsToLocalizations(env, version, eventID)` /
  `ExportLocalizedStringsToLocalizations(...)` /
  `ExportAllEventsForLocalizations(env, version)` — gravam o binário no
  store de mods para todas as localizações (layout por plataforma via
  `env.ModsPathFor`, nunca `data/`).
- `AlignModsLocalizations(env, version, eventID, ...)` — alinha cópias
  existentes no mods quando a contagem de localizações muda.

### Ciclo de vida e store (`events_binary_file.go`, `events_store.go`)

- `EventsBinaryFile` (`NewEventsBinaryFile(env, version)`) —
  carrega/salva eventos de todas as localizações; cada evento tem um
  arquivo por idioma. `Discover()`, `LoadDiscovered()`, `LoadFromBinary()`,
  `SaveToBinary(eventID)`.
- `SetEvent(env, version, eventID, file)`, `GetEvent`, `GetAllEventIDs`,
  `ClearEvents`, `ClearAllEvents`.
- `EnsureEventFresh` / `EnsureAllEventsFresh`, `StampEvent`,
  `ClearEventStamps`, `ClearAllEventStamps`, `StoreGeneration` — cache e
  invalidação por stamps.
- `SortedSupportedLocalizations()` — ordem canônica das localizações.

## Relação com os outros formatos

- A estrutura de 8 bytes/entrada e o rebuild são **os mesmos** dos
  binários FFX-2 de batalha/cloudsave/tutorial — ver
  [tabelas-evento.md](tabelas-evento.md).
- Os textos de sistema (`battle/kernel/*.bin`) usam layout DIFERENTE —
  header + chunks + string table — ver
  [textos-objetos.md](textos-objetos.md).
