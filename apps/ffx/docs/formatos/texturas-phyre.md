# Texturas PhyreEngine (`.dds.phyre`)

Pacote: `internal/families/ffx/codecs/ddsphyre` (PS3 via
`internal/families/ffx/codecs/gcm`)

Texturas do FFX/FFX-2 HD Remaster nos quatro containers suportados:
**DX11** (Steam/PC), **GCM** (PS3), **GNM** (PS4) e **NVN** (Nintendo
Switch). O app extrai para DDS/PNG, reempacota e agrupa cópias idênticas.

## Containers

### DX11 (Steam/PC) — header 84 bytes little-endian

O container é **auto-descritivo**: o bloco *namespace* declara classes,
membros e a tabela de strings, de onde saem os offsets de
width/height/mips — nada é hardcoded. O payload a partir de `dataOffset`
já é um arquivo DDS:

```
0x00 u32 magic 0x50485952   -- little-endian ("RYHP" no disco;
                             arquivo big-endian "PHYR" é rejeitado)
0x04 u32 size == 84          -- 21 campos u32
0x08 u32 namespaceSize       -- deve caber no arquivo
0x0C u32 platformId 0x44583131 -- "DX11"
⟨namespace: classes, membros, tabela de strings⟩
⟨payload DDS (a partir de dataOffset)⟩
```

### GCM (PS3) — header 88 bytes big-endian

- magic `"PHYR"`; `platformId 0x47434D00` (`"GCM\0"`).
- `CellGcmTexture` (formato, mips, largura, altura) dentro do bloco
  `PTexture2D`.
- O payload é dado nativo do RSX, não um DDS: DXT é linear; formatos não
  comprimidos vêm em ordem Morton (swizzle) salvo o bit `0x20` ("linear")
  do byte de formato.
- Formatos: `DXT1`, `DXT3`, `DXT5`, `ARGB8`, `L8`, `ARGB1555`, `ARGB4444`,
  `LA88`. Swizzle/parse em `codecs/gcm` (`IsGCM`, `MortonIndex`,
  `MortonSwizzle`, `MortonUnswizzle`, `PackDDS`, `Texture`, `Magic`).

### GNM (PS4) — header 88 bytes little-endian

- `platformId 0x474E4D02` (`"GNM"` + versão 2).
- Layout em tiles **8×8 de elementos** (bloco DXT 4×4 ou pixel em formatos
  não comprimidos); tiles em row-major e elementos do tile em ordem Morton
  (Z-order). Formato/dimensões vêm do namespace, como no DX11.
- `ddsphyre.IsGNM(data)` detecta o container.

### NVN (Nintendo Switch) — header 88 bytes little-endian

- `platformId 0x4E564E00` (`"NVN"`).
- Payload em **block-linear** do Tegra (GOBs de 512 bytes hospedando
  `8×blockHeight` linhas), não nos tiles 8×8 + Morton do PS4. O dump guarda
  a textura já paddeada; o codec desfaz o endereçamento GOB ao extrair e o
  refaz ao reempacotar.
- `ddsphyre.IsNVN(data)` detecta o container.

## Extração e reempacotamento

- **Formatos DDS suportados**: `FormatDXT1`, `FormatDXT3`, `FormatDXT5`,
  `FormatBC5` (BC5U/ATI2), `FormatARGB8`, `FormatA8`, `FormatL8` (GCM
  também aceita `ARGB1555`/`ARGB4444`/`LA88`). `gcm` converte o payload RSX
  para DDS linear (`PackDDS`); `ddsphyre.PackDDS(original, dds)` reempacota
  o payload DDS no container original (DX11/GNM/NVN ou delega ao GCM).
- **Deteção**: `IsPhyre`, `IsGNM`, `IsNVN` (e `gcm.IsGCM`); `PhyreMagic`.
- **Extração**: `Extract(env, version, id)` grava `.dds` e `.png` em
  `<mods>/images/<ffx_data|ffx-2_data>/<id>` (`ExportPaths` devolve os dois
  caminhos; imagens são compartilhadas entre plataformas — o DDS não leva
  plataforma no nome). `ExtractEffective` força o container efetivo
  (mods-first, imune ao toggle de mods) para refreshes pós-gravação.
- **Importação**: `Import(env, version, id, ddsPath)` lê um DDS e grava o
  `.dds.phyre` no store de mods da plataforma ativa (via `env.ModsPathFor` e
  layout por plataforma); `ImportContainer` importa o container pronto;
  `ImportPayload`/`ImportPayloadFrom` reempacotam o payload. `Save` grava
  DDS ou PNG extraído no destino escolhido; `DDSToPNG` converte DDS→PNG
  (com flip de orientação quando aplicável).
- **Store/pristine**: `Exists`, `Delete(env, version, id, scope)` (com
  `DeleteData` = `"data"` etc.), `TwinIDs` (o mesmo id nas pastas
  `d3d11`/`gcm`/`gnm`/`nvn` — o DDS portátil pode ser reaproveitado entre
  plataformas), `ValidID` (id relativo, dentro de `gamedata/ps3data/`, sem
  traversal nem sufixo embutido).

## Paths / descoberta

- `Scan(env, version)` — inventaria ids da árvore pristine e
  somente-mods, com flag de fallback quando `data/` não tem nenhum
  `.dds.phyre` (árvore não extraída do `.vbf`).
- `RootForVersion(version)` (`ffx_data/` para FFX; `ffx-2_data/` para FFX-2
  e Last Mission), `RelPath(version, id)`, `ExportPaths`, `ValidID`,
  `Exists`.
- `Resolve` / `ResolveFrom` — escolhe a imagem para exibição
  (`.dds` em disco → `.png` em disco → decode do `.dds.phyre`), mods-first
  conforme o toggle; `Resolved` e `Texture` carregam o resultado.
- `DDSProbe` (`ProbeDDS`) — formato/dimensões/mips contra o container.
- `PayloadHash(raw)` — SHA-256 do **payload de imagem** (não do container),
  usado para agrupar cópias.

## Dedupe / índice

- `BuildIndex(env, version)` / `IndexFor(env, version)` — índice de cópias
  por payload (memoizado por versão).
- `Index.Copies(id)` / `Index.OriginalGroup(id)` — grupos de texturas com
  payload idêntico (o jogo reutiliza texturas).
- `InvalidateIndex(env, version)` / `InvalidateIndexes(env)` — invalidação
  de cache após edição.

## Uso na app

O serviço de imagens (`internal/families/ffx/service/image.service.go` e
`image_translated.go`) usa esses codecs para extração/importação por
entrada, por grupo de cópias e em lote. A pasta de trabalho é sempre
`<mods>/images/<ffx_data|ffx-2_data>/<id>` (compartilhada entre
plataformas; é de lá que `Resolve` lê o `.dds`/`.png` editado), e os
containers importados vão para `<mods>/<plataforma>/...`. A tela de imagens
do editor mostra a árvore por versão e os diálogos do app tratam colisões,
duplicatas e importação apontada.
