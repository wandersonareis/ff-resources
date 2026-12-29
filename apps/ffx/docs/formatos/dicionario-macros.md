# Dicionário de macros (`macrodic.dcp`)

Pacote: `internal/families/ffx/codecs/macrodic`

Arquivo: `menu/macrodic.dcp` — uma variante por localização. O dicionário
agrega TODAS as localizações como um único dicionário lógico no datastore
(chave de macro = `chunk*0x100 + índice`). Constantes do formato:
`MacroDictionaryPatternPath = "menu/macrodic.dcp"` e
`MacroDictionaryChunkCount = 16`; `MacroRelPath()` devolve o caminho
relativo canônico.

## Layout do arquivo

```
+------------------------------------+ 0x00
| Tabela de offsets de chunks        |  16 x u32 (64 bytes)
|  (terminador 0xFFFFFFFF opcional)  |  cada offset aponta para o
|                                    |  início de um chunk
+------------------------------------+ @chunkOffset[i]
| Chunks                             |  sequências de segmentos de
|                                    |  texto (macros), encodadas no
|                                    |  charset do idioma
+------------------------------------+ EOF
```

- O header é a tabela de 16 offsets (`u32` cada), um por chunk.
- Cada chunk segue a MESMA estrutura das tabelas de evento, em miniatura:
  um bloco de ponteiros no início (pares `u16 nameOffset + u16
  simplifiedOffset`, 4 bytes por macro; a contagem vem de
  `firstOffset / 4`) seguido do bloco de texto do chunk. Offsets iguais =
  não há variante simplificada distinta.
- Macros são textos curtos com placeholders de escolha referenciados pelos
  textos de eventos/objetos como `{MCR:...}`.

## Funções principais

### Leitura

- `NewMacroDictionaryBinaryFile(env, localization, version)` — handle de
  uma localização; `LoadFromBinary()` popula do disco.
- `NewMacroDictionaryBinaryFileFromBytes(env, data, localization, version)`
  — handle a partir de bytes já carregados.
- `MapStrings(chunkIndex)` / `MapAllStrings()` — mapeiam chunks em
  `[]*MacroString`; `MacroString` distingue texto regular, simplificado e
  `HasDistinctSimplified`.
- `ReadMacroDictionaryContainers(env, version)` /
  `ReadMacroDictionaryContainersFrom(env, version, src, langs...)` — lê
  todas as localizações de uma vez (ou de uma fonte).
- `NewMacroDictionaryTextFile(env, data, charset, version)` — lê o texto de
  uma localização preservando charset.

### Escrita / rebuild

- `RebuildChunkData(segments []*MacroDictionaryTextSegment)` — reconstrói
  os bytes de um chunk a partir das macros editadas (recalcula offsets
  internos).
- `BuildContainerBinary(files []*MacroDictionaryTextFile)` — re-serializa o
  arquivo completo (tabela de offsets + chunks).
- `SaveMacroDictionaryBinaries(env, containers)` — grava em
  `<mods>/<plataforma>/.../menu/macrodic.dcp` (via `env.ModsPathFor`); o
  handle também expõe `SaveToBinary(filePath)`.
- `ImportFromJson(env, data, version)` — importa o JSON de macros
  (`MacroDictionaryJsonImport`, `MacroChunkJsonImport`,
  `MacroStringJsonImport`) e devolve os containers binários por localização.
- `MaxIndex(chunkData)` — maior índice de macro de um chunk.

### Publicação no datastore

- `PublishStrings()` (no container) — mescla os chunks de uma localização no
  datastore versionado; objetos são compartilhados por ID entre
  localizações: a default publica primeiro e as demais acrescentam conteúdo
  localizado.
- `DefaultFirstLocalizations()`, `MacroRelPath()` — ordem default-primeiro
  e caminho canônico.
- `EnsureMacrosFresh(env, version)` / `StampMacros(env, version, loc)` —
  cache/freshness dos binários de macro.

### Texto

- `LocalizedMacroStringObject` (`NewLocalizedMacroStringObject()`) e
  `MacroDictionaryTextFile` — ciclo de texto (export/import JSON) de uma
  localização; `MacroDictionaryBinaryFile.Files()`/`FileAt(chunkIndex)`
  expõem os arquivos de texto dos chunks.

## Relação com outros formatos

As macros são consumidas pelo jogo dentro dos textos de
[eventos](eventos.md), [objetos](textos-objetos.md) e
[ajuda](ajuda-sps2.md) via lookup `{MCR:...}` no datastore
(`datastore.GetMacro(gameVersion, id)`). O app também as usa no
[encoding](../encoding.md) ao decodificar/recodificar `{MCR:...}`.
