# Tabelas de evento (`battletext`, `cloud`, `tutorial`, `menumain`)

Pacote: `internal/families/ffx/codecs/eventtable` (codec:
[`codecs/event`](eventos.md))

## Layout do arquivo

Estes binários usam a **MESMA tabela de strings dos eventos** (stride 8 por
entrada: `regOff u16 + flags u8 + choices u8`, `simpOff u16 + flags u8 +
choices u8`; o primeiro `u16` do arquivo é o tamanho da tabela; offsets
relativos ao início do arquivo). Ou seja: um bloco de ponteiros no início e
o bloco de texto logo depois — ver [eventos.md](eventos.md) para o layout
detalhado.

Famílias cobertas (todas com um binário por localização):

| Família | Kind | Ids / arquivos |
|---|---|---|
| Textos de batalha | `battletext` | `battle/btl/<id>/<id>.bin` (descoberta dinâmica; exclui `tuto0000`/`menumain`) |
| Cloudsave | `cloud` | `cloudsave/cloud.bin` (`cloud`/`cloudsave`), `cloudsave/cloudv.bin` (`cloudv`) |
| Tutorial | `tutorial` | `menu/tutorial.msb` (`tutorial`), `battle/btl/tuto0000/tuto0000.bin` (`tuto0000`/`tuto`, com o gêmeo `tutorial.msb` em `battle/btl/tuto0000/`) |
| Menu principal (FFX) | `menumain` | `menu/menumain.bin` (`menumain`), `battle/btl/menumain/menumain.bin` (`menumain_btl`) |

Constantes de kind: `KindBattleText`, `KindCloud`, `KindTutorial`,
`KindMenuMain`.

## Funções principais

- `RelPath(kind, id)` / `RelPathLoc(version, loc, kind, id)` — resolvem o
  caminho do binário relativo à raiz de localização da versão.
- `RelPaths(kind, id)` — todos os bins físicos de um artefato (ex.: o par
  `tuto0000`/`tutorial.msb` do tutorial).
- `Key(version, kind, id)` — chave canônica da metadata
  (`<version>/<pattern>`); `IDs(env, kind, version)` e
  `List(env, kind, version)` — ids/listagem da família.
- `Load(env, kind, version, id)` — carrega o binário em `FieldString`s
  (codec de `event`); `(File).Save()` grava em mods (`RelPaths` cobre os
  gêmeos).
- `ReadLocalizedStringsFrom(env, kind, id, version, src, langs...)` — lê as
  strings localizadas de uma fonte.
- `event.EncodeLocalizedStrings(...)` — o codec compartilhado (header de 8
  bytes por entrada + `RebuildFieldStrings`).
- `AlignModsLocalizations(env, kind, version, id, kept)` — alinha cópias
  existentes no mods.
- Store: `LoadFromStore`, `Get`, `List`, `Validate`, `ClearStore` — cache em
  memória dos binários carregados; `Validate(kind)` valida o kind.
- `BinSpec` descreve cada binário físico de um artefato (faixa de strings
  em `File.Strings`); `File` é o handle carregado.

O DTO é montado pelos builders (`internal/families/ffx/builders`); este
pacote desconhece JSON/.strings.
