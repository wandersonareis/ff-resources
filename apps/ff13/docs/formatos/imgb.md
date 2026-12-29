# Imagens IMGB/GTEX, containers e quads

Pacotes: `internal/families/white/codecs/imgb/core`,
`internal/families/white/codecs/imgb/fs`, `internal/families/white/imagery`
e `internal/families/white/service/images`

As imagens da trilogia não são DDS soltos no jogo: o **header da textura**
(GTEX) e a **tabela de mips** ficam dentro de um registro de container
(WPD, TRB, `xgr`, `xfv`, …) e os **pixels** ficam no arquivo `.imgb` pareado.
O app decodifica para DDS/PNG, valida e reempacota os mips no `.imgb` sem
mudar o container.

## Contêineres e seções

- **WPD** (`.wpd`, `.xgr`, `.xfv`, `.bin`, `.xwb`, `.xwp`, ...): header e
  tabela de registros em big-endian, descritos em [wpd.md](wpd.md). Cada
  registro de imagem (`txb`/`txbh`/`vtex`) contém uma **seção** com header
  `SEDB` (48 bytes) seguido do payload de metadados/GTEX.
- **TRB** (`SEDBRES`, extensão `.trb`): contêiner próprio, parseado por
  `ParseTRB` (`TRBHeader` com tabela de entradas; `SectionData` devolve a
  seção de uma entrada). `ContainerKind` detecta pelo magic
  (`WPD\0`, `SEDBRES `, `SEDB`) e usa a extensão como dica.
- **Arquivo direto** `.dds`/`.png` e **face residente do GUI**: `.imgb` sem
  tabela externa (DXT1 128×256 implícito) é tratado como imagem direta.

### Header de seção (`SEDB`, 48 bytes)

```
u32 magic = 0x42444553 ("SEDB")
u32 type  = "txb\0" | "txbh" | "vtex"
u32 version (BE)
u32 unknown (BE)
u32 sectionLength (BE)
[28] junk/reservado
```

### GTEX

`SectionGTEX` localiza o header GTEX pelo magic dentro da seção (para `vtex`,
o `VtexHeader` de 0x64 bytes traz `GtexOffset` relativo ao fim do header de
seção; `txbh` tem um `TextureHeader` de 16 bytes antes). Campos relevantes:

| Campo | Conteúdo |
|---|---|
| `ImageName` | nome da imagem |
| `Format` | `3` X8R8G8B8, `4` A8R8G8B8, `24` DXT1, `25` DXT3, `26` DXT5 |
| `MipCount` | número de mips por face |
| `Type` | `0` classic, `1` cubemap, `2` volumemap (console: `4` classic, `5` cubemap) |
| `Width`, `Height`, `Depth` | dimensões |
| `MipInfoTableOffset` | offset da tabela de mips (`{Offset u32, Size u32}`) |

O payload de cada mip fica no `.imgb` pareado, nos offsets/tamanhos da tabela
de mips da seção. **O pareamento** é por nome (`core.ImagePairPath`):
`title0.win32.xgr → title0.win32.imgb`, `veffs.us.win32.xfv →
veffs.us.win32.imgb`, `c001.win32.trb → c001.win32.imgb`,
`b00_us.white.win32.bin → b00.white.win32.imgb` (o `_us` de idioma sai).

## Extração (DDS e PNG)

- `imgbcore.BuildDDS(section, payloadReader, platform, allMips)` monta um
  DDS a partir do GTEX + tabela de mips + bytes do `.imgb`:
  - grava o header DDS clássico (128 bytes) com formato/dimensões/mips do
    GTEX e lê os mips do payload (todos ou só o mip 0 na prévia);
  - **PS3**: `ProcessPS3ImageData` desfaz o Morton swizzle dos formatos não
    comprimidos; para A8R8G8B8 classic-console o import não é suportado
    (textura swizzled);
  - **Xbox 360**: `ProcessX360ImageData` desfaz o layout tiled do Xenos por
    mip (ver abaixo).
- `imagery.DDSToPNG` decodifica o mip 0 do DDS para PNG usando
  `github.com/woozymasta/bcn` (DXT1/3/5, BC5, BGRA/X8, A8/R8). O conteúdo
  GTEX/IMGB é top-down; o `Flipped` do painel é só visual.
- `imageExportRelative` define o caminho portátil do export:
  - imagem direta → `<pasta>/<nome do arquivo>`;
  - registro de container → `<container-rel>/<registro>.<ext>` (nome do
    registro = `nome.ext` no WPD ou `N.tipo` no TRB).
  Os exports vão para `<mods>/exports/images/<part>[_<sigla>]/...` ou para a
  pasta escolhida em “Exportar para.”, sempre preservando esse caminho.
- Duplicatas: por payload de pixels (o namespace do arquivo inclui o nome e
  não serve para agrupar imagens). **Limitação atual do FF13:** o índice de
  duplicatas/replicação não é construído no backend
  (`RefreshImageDuplicates` é no-op e o adaptador devolve lista vazia); a UI
  de cópias existe, mas sempre mostra imagem única. No FFX o mesmo conceito
  usa `PayloadHash`.

## Importação (DDS → `.imgb`)

`prepareImageMips(target, dds)` valida o DDS contra o GTEX/tabela do alvo:

- formato DDS deve ser equivalente ao formato GTEX
  (`GTEXDDSFormat`: X8R8G8B8/A8R8G8B8/DXT1/DXT3/DXT5; header DX10 é recusado);
- mesmas dimensões (`Width` × `Height`);
- mesmo número de mipmaps (cubemap aceita `MipCount × 6` no header DDS);
- mesmo tipo 2D/cubemap (`Caps2 & 0x200`);
- payload com exatamente o tamanho da soma dos mips da tabela;
- PS3 swizzled (A8R8G8B8 classic-console) é recusado no import;
- X360 precisa passar em `x360Convertible` (todos os mips com permutação
  exata do tiling conhecido; ver abaixo) — fora desse regime o import recusa
  em vez de corromper.

Depois da validação, cada mip do DDS é levado ao layout do container
(involução PS3 BGRA quando aplicável; X360 refaz o tiling + swap de
endian) e `patchPayload` devolve uma cópia do `.imgb` com os mips do
registro sobrescritos nas posições da tabela, sem tocar no header GTEX, na
tabela de mips nem nos mips de outros registros. Vários registros do mesmo
`.imgb` no mesmo lote são acumulados no mesmo buffer (`imageImportBatch`).

Destinos:

- **Converter**: grava o `.imgb` remendado em
  `mods/<plataforma>/partN_<sigla>/...` e copia a **tabela** do container
  junto (o par completo fica autocontido em `mods/`, sem dedupe);
- **Inserir**: passa o par (tabela + `.imgb`) por `InsertBlobs`, que
  reanexa no white bin e reaponta o filelist (com dedupe por hash e ledger);
  sozinho insere sem gravar em `mods/`;
- os dois destinos podem ser marcados; binário “pronto” (par tabela +
  `.imgb`) só aceita Inserir (não há conversão).

### Tiling do Xbox 360

`imgb/core/x360_tiling.go` porta o endereçamento `XGAddress2DTiled` do
Xenos (equivalente a `GetTiledOffset2D` do Xenia / `inc_xbox360_untile.py`):

- unidade endereçável: bloco 4×4 (8 bytes em DXT1, 16 bytes em DXT3/DXT5) ou
  texel de 4 bytes em formatos sem compressão;
- macro tiles de 32×32 unidades e micro tiles 8×8 permutados; swap de endian
  (2 bytes em DXT, 4 em não comprimido) nos dois sentidos;
- `CanTileX360(gtex, w, h)` só aceita quando a permutação é **exata** sobre
  as dimensões do mip (`shuffleX360` confere cobertura sem repetição/sobra).
  Dimensões “quebradas” (ex.: 32×10) retornam `false` e o export/import
  falha com mensagem explícita em vez de corromper.

### Caminhos no app (`service/images`)

- `GetImageEntry(part, ref)` devolve `ImageEntry` com PNG em data URL,
  formato/dimensões/mipmaps, `Modded` (registro difere do pristine em `mods/`),
  `Writable` e (quando houver) duplicatas;
- `ImageRef` é a identidade opaca em base64url: `Source` (`data`/`filelist`),
  `Root`/`Path`/`Entry` (índice/white bin ou arquivo), `Payload`, `Variant`,
  `Platform`, `Disk` (arquivo apontado no fluxo do appmenu);
- a leitura de `data/` usa `data/<plataforma>/partN` + `data/common/partN`;
  a de `filelist` resolve pelo índice/white bin (com overlay `mods/` se
  `enableMods`); `mods/` é procurado por variante e depois pelo neutro legado;
- `DeleteImages` apaga tabela + `.imgb` (ou arquivo direto) em `data/`,
  `mods/` ou ambos; exclusão em `data/` não é reversível pelo app;
- o fluxo apontado do appmenu (`ListPointedImages`/`ExtractPointedImages`/
  `ImportPointedImages`) lê o container/imagem direto do disco apontado e o
  `.imgb` irmão, grava ao lado do arquivo e grava par em `imported/`;
- imagens diretas `.dds`/`.png` e faces residentes `.imgb` também têm prévia
  e import (DDS sobre `.dds`).

## Quads `vanm` de `.xfv` (`service/images/imagequads.go`)

Um `.xfv` (WPD) pode conter registros `vtex` (texturas) e `vanm` (retângulos
UV/pos de sprites de texto). `ImageQuads(part, ref)` devolve
`XfvDocument{Records, Quads, Textures}`:

- cada `vtex` vira um grupo com PNG, dimensões e os quads que o usam (um
  `.xfv` pode ter várias texturas; misturá-las gera UV errado);
- cada quad tem `U0/V0/U1/V1` (UV), `X0/Y0/X1/Y1` (caixa `pos`), textura de
  origem, offset no registro e flag `Outside`;
- `ImageQuadsApply(part, ref, edits)` valida os limites e grava o `.xfv`
  alterado em `mods/` (o alvo não muda a tabela; a gravação é o overlay do
  container inteiro);
- `ImageQuadCount` decide se o botão **Quads** aparece no painel.

## YKD

As telas `.ykd` também vivem em containers WPD, mas têm parser, preview e
edição próprios (`internal/families/white/codecs/ykd` e
`service/images/ykd.go`). Ver o documento dedicado em [ykd.md](ykd.md).

## Testes

- `imgb/core` cobre `ParseSectionHeader`, `ParseVtexHeader`, `ParseTRB`,
  `ParseVanmQuads`, `BuildDDS` (PS3/GCTX), `CanTileX360`/`shuffleX360` e
  round-trip de tiling com fixtures sintéticas/reais opt-in.
- `service/images` cobre validação, import/export, lote, variantes de áudio,
  quads e YKD;
- `imagery` cobre header DDS e DDS→PNG.
