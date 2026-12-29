# Loc kit (`ffx_loc_kit_*.bin`)

Pacote: `internal/families/ffx/codecs/lockit`

Arquivos: `ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_<lang>.bin`
(FFX) e o equivalente em `ffx-2_data/gamedata/ps3data/lockit/...` (FFX-2) —
uma variante por idioma. `Layout` declara diretório/stem por versão; apenas
FFX e FFX-2 têm lockit próprio (Last Mission divide a árvore do FFX-2, mas
não tem lockit próprio).

## Layout do arquivo

É um conjunto de registros de texto separados por **CRLF**, que mistura
**duas codificações no MESMO arquivo**:

- `game`: bytes no charset customizado do jogo
  (`internal/families/ffx/codecs/encoding`), cuja tabela depende do idioma
  (`us`/`default`/`jp`/`kr`/`ch`);
- `utf8`: texto UTF-8 puro (PC/ferramentas externas).

```
+--------------------------------+
| registro 1 (bytes) \r\n        |  kind fixo por posição:
| registro 2 (bytes) \r\n        |  a estrutura (qual registro é game
| ...                            |  e qual é utf8) é IDÊNTICA entre
| registro N (bytes) \r\n?       |  idiomas — detectada por votação
+--------------------------------+
```

- A estrutura de kinds é fixa por versão: o mesmo registro é `game` em
  todos os idiomas (detectado comparando os arquivos de todos os idiomas).
- `terminated` = se o arquivo termina com CRLF (preservado no rebuild).

## Funções principais

### Layout / paths

- `Layout` (`PatternPath()`, `Key()`, `ID()`, `FileName()`, `RelPath(lang)`)
  — resolve os caminhos do arquivo por idioma: `PatternPath()` é
  `gamedata/ps3data/lockit/<stem>.bin` (chave lógica), e `RelPath(lang)`
  devolve o caminho físico `<Dir>/<Stem>_<lang>.bin` (o `Dir` já inclui
  `ffx_data`/`ffx-2_data`).
- `AllLayouts()`, `LayoutsForVersion(version)`,
  `LayoutForID(version, id)` — registro declarativo dos layouts.
- `Kind` (`String()`, `KindFromName()`) — rótulos `game`/`utf8` do DTO;
  `LanguageCharset(lang)` resolve o charset do idioma.
- `IsLockitKey(key)` e `SortedIDs(version)` — reconhecimento de chave e ids
  ordenados.

### Leitura

- `Load(env, l)` / `LoadFrom(env, l, src, langs...)` — lê TODOS os idiomas
  de uma vez e devolve o `LockitFile` lógico único: registros com texto por
  idioma. `LoadFromBytes(env, l, lang, data)` lê um arquivo físico isolado.
- `detectKinds(rawByLang, n)` — votação entre idiomas para decidir o kind
  de cada registro.
- `decodeRecord(env, raw, kind, lang, version)` — decodifica um registro
  (charset do jogo ou UTF-8).
- `Record` (`Kind()`, `Text(lang)`, `SetText(lang, s)`, `TextMap()`);
  `LockitFile` (`Layout()`, `Records()`, `Len()`, `Languages()`,
  `HasLanguage()`, `Terminated()`, `IndexesByKind()`).

### Escrita

- `Record.SetText(lang, s)` — edita o texto de um idioma (bytes originais
  preservados por idioma: o encode do jogo tem representações alternativas).
- `f.Bytes()` / `f.Save()` / `f.SaveLanguages(langs...)` — re-serializa e
  grava em mods (um arquivo por idioma editado). O destino usa
  `env.ModsPathForSource` com o nome/caixa reais da fonte (PS3 solto
  `FFX_Data/GameData/PS3Data/LocKit/…` ou `Entry.Name` do PSARC); sem fonte,
  nada é gravado.
- `encodeRecord(text, kind, lang, version)` — recodifica um registro.
- `f.IndexesByKind()` — índices dos registros game e utf8.

### Store

- `FileStore` (`NewFileStore()`, `Register`, `Get`, `GetByLayout`, `Clear`)
  e `StoreFor(env)`; `LoadFromStore(env, l)` / `LoadAllFromStore(env,
  version)` com detecção de mudança externa por stamps.

## Detalhe importante

Como cada idioma é um arquivo separado mas a estrutura de kinds é
compartilhada, a extração agrupa tudo em **um único arquivo lógico** no
DTO, com todos os idiomas por row — e o save só reescreve os idiomas que
mudaram. O formato é somente leitura na árvore original; edições vão para o
store de mods no layout da plataforma ativa.
