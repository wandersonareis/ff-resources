# FF13 — suporte a plataformas (Steam/PS3/Xbox 360)

Plano na branch `ff13-platforms`, seguindo o modelo já validado no FFX
(`internal/families/ffx/profile/common/platform.go`,
`file_accessor.go` e `interactions/ffx_app_config.go`).

## 1. Objetivo

Separar os dados do Pulse por **plataforma de origem** — `win32` (Steam),
`ps3` e `x360` — sem duplicar o app:

- árvore pristine por plataforma: Steam mantém `data/partN`; consoles usam
  `data/ps3/partN` e `data/x360/partN`;
- traduções por plataforma: Steam mantém `mods/partN`; consoles usam
  `mods/ps3/partN` e `mods/x360/partN`;
- raiz de instalação por part **e** plataforma no config;
- detecção da plataforma pela raiz (marcadores de filelist/white bin) e
  escolha explícita na UI;
- config antiga continua válida: o layout Steam não se move.

## 2. Estado atual e lacunas

| Área | Hoje | Lacuna para console |
|---|---|---|
| Dados | `data/partN` único | PS3/X360 sobrescrevem/confundem o pristine Steam |
| Mods | `mods/partN` único | tradução de PS3 pode vazar para Steam e vice-versa |
| Config | `roots` por part | só guarda uma instalação por jogo |
| Filelist | pareamento por nome | `white_scru.*.sdat`, `white_imgdat_*` e sufixos `e`/`u/2u` não são reconhecidos |
| Imagens | GTEX/PS3 | X360 tiled (export embaralhado; import não suportado) |
| Importador | `scripts/ff13import` assume u/c | não extrai texto de zona de PS3/X360 |

## 3. Modelo FFX a replicar

1. `common.Platform` (`string`) com `ParsePlatform`, `DetectPlatform`,
   `SetCurrentPlatform`/`CurrentPlatform` e `PlatformLocationKey`.
2. Config com `Platform` + uma location por plataforma
   (`Steam/PS3/X360GameFilesLocation`) e laços de config legada.
3. `LayoutVersion` + migração única do layout antigo para `data/steam/...`
   e `mods/steam/...`.
4. `ModsPathFor`, `ModsPathForSource`, `ModsExportsDir` e
   `CheckWritablePath`: a árvore do jogo é somente leitura; toda escrita vai
   para `mods/<plataforma>/...`.

> Adaptação no FF13: o Steam **não** ganha a subpasta `steam/` — o layout
> histórico (`data/partN`, `mods/partN`) é preservado para não mover dados de
> usuários nem quebrar fixtures. Consoles nascem em `data/ps3|data/x360`.

## 4. Arquitetura proposta (FF13)

### 4.1 Plataforma

`internal/families/white/profile/common/platform.go`:

- `PlatformWin32 = "win32"`, `PlatformPS3 = "ps3"`, `PlatformX360 = "x360"`.
- `ParsePlatform` aceita `steam`/`pc` como alias de `win32`.
- `DetectPlatform(root)`:
  1. `white_data/zone/*.x360.bin` ou `filelistu.x360.bin` → `x360`;
  2. `PS3_GAME`, `USRDIR` ou `*.ps3.bin` → `ps3`;
  3. `*.win32.bin` → `win32` (default histórico).
- `SetCurrentPlatform` no boot e ao trocar a plataforma no config.

### 4.2 Config e layout

`profile/appconfig` ganha:

- `Platform string`;
- `Roots map[string]string` com chave `"<part>|<platform>"` (ex.:
  `"part1|ps3"`), mantendo `"part1"` como chave do Steam;
- `RootFor`/`SetRootFor` centralizam a regra da chave.

Não há migração de diretórios: o layout Steam é o histórico e as pastas de
console são novas. O `LayoutVersion` fica de fora desta rodada justamente
porque nada precisa ser movido; raízes antigas continuam valendo para
`win32`.

`profile/config`:

- `DataRoot(kind)` devolve `data`/`mods` no Steam e `data/ps3`,
  `data/mods/ps3` (idem `x360`) nos consoles;
- `PartRoot(kind, part)` usa a plataforma ativa;
- `GameRoot(part)` consulta a raiz da part **na plataforma ativa**;
- `SetPlatform` persiste a escolha e sincroniza `common.CurrentPlatform`.

### 4.3 Parts e filelists

`profile/parts.Part` ganha as regras por plataforma (via
`common.CurrentPlatform`):

- `PairKey`: remover o segmento `.ps3`/`.x360` (o `stemName` já cuidava do
  `.win32`) e aceitar `.sdat` como container;
- reconhecer `white_scru.ps3.sdat` como white bin do `filelist_scru.ps3.bin`
  (o conteúdo é NPDRM; pareia para não poluir o diagnóstico, mas não é texto);
- reconhecer `white_imgdat_0/1.x360.bin` como bins auxiliares do XIII-2 X360
  (ficam fora da descoberta de filelist);
- mapear sufixos de áudio/idioma por plataforma:
  - PS3 FF13/FF13-2: `u/c`;
  - X360 FF13-2: `e` (inglês) e `j` (japonês, se existir);
  - LR PS3: `u`/`2u`; LR PC continua `a/v`;
- `TextAssetFor(part, platform)` escolhe o par de TEXTO real da plataforma:
  - part2 PS3: `filelistu.ps3.bin` + `white_imgu.ps3.bin` (não o `scru`);
  - part2 X360: `filelist_scre.x360.bin` + `white_scre.x360.bin`;
  - part3 PS3: `filelist2u.ps3.bin` + `white_img2u.ps3.bin`;
- `LanguageOf`/`SiglaOf` devolvem a sigla canônica (`u/c/a/v`) mesmo com
  nome de console.

### 4.4 Imagens

- Manter PS3 como está (GTEX + Morton unswizzle + BGRA).
- **X360: implementado.** O layout tiled do Xenos é desfeito no export e
  refeito no import (`imgb/core/x360_tiling.go`):
  - porte do endereçamento `XGAddress2DTiled` (referência:
    `inc_xbox360_untile.py` do leeao/Noesis-Plugins, equivalente ao
    `GetTiledOffset2D` do Xenia);
  - swap de endian (2 bytes em DXT, 4 em sem compressão) nos dois sentidos;
  - unidade de tiling por formato: bloco 4x4 (8/16 bytes) em DXT1/DXT3/DXT5,
    texel de 4 bytes sem compressão;
  - a conversão **só ocorre quando a permutação é exata** sobre as dimensões
    (`CanTileX360`/`x360Convertible`); fora desse regime o export acusa erro e
    o import recusa, em vez de corromper o container;
  - `ImageEntry.Writable` no DTO informa a UI.
- `.imgb`/`.trb`/`.xgr` continuam acessíveis para metadados/inspeção.

### 4.5 Importador de dados

`scripts/ff13import` recebe `-platform` e usa as mesmas regras das parts:

- não descartar `_img2` incondicionalmente (LR usa `white_img2u`);
- resolver `z.primary` pela sigla canônica da plataforma, não por `"u"` fixo;
- extrair texto de zona nas três plataformas;
- destino `data/<platform>/<part>` e `mods/<platform>/<part>`.

## 5. UI e UX

- Seletor de plataforma (Steam/PS3/Xbox 360) ao lado do seletor de jogo, com
  o caminho da instalação da plataforma ativa.
- Ao trocar de plataforma, recarregar roots, filelists, texto e imagens e
  invalidar os caches (`filelistCache`, `imageFileIndexCache`, `InvalidateYkd`).
- Avisos:
  - “Imagens Xbox 360 não são editáveis nesta versão”;
  - “Faltam discos desta instalação do FFXIII” (X360 multi-disco).
- Diagnóstico mostrando plataforma detectada e raiz em uso.

## 6. Testes e critérios de aceite

- Unitários: `ParsePlatform`, `DetectPlatform`, migração de config/layout,
  `PairKey` por plataforma e `LanguageOf`/`SiglaOf` de console.
- Codecs: fixtures **sintéticos** de `.ps3`/`.x360`; testes reais opt-in por
  env (`FF13_PS3_ROOT`, `FF13_X360_ROOT`). Nunca commitar dado de jogo.
- E2E manual com `D:\Mestre\Compressed`:
  1. FFXIII PS3 e X360 (Discos 1–3): navegar, texto e imagem (PS3 OK,
     X360 bloqueada);
  2. FFXIII-2 PS3 e X360: idem, incluindo filelists criptografados;
  3. LR PS3: texto/imagem; LR X360 quando o dump existir.
- Gate: `task check:ff13`, `task test:ff13`, `task build:ff13` e teste visual
  em `task run:server:ff13` depois da última alteração.

## 7. Fases

1. **Config e layout** (sem mudança funcional): `Platform`, chave
   `"<part>|<platform>"` e helpers de caminho. Steam fica no layout atual;
   consoles ganham `data/ps3|data/x360`. Testes + `task compile`.
2. **Descoberta por plataforma**: `PairKey`/`LanguageOf`/`SiglaOf` console,
   `sdat`/`imgdat`, cache por plataforma. Rodar o inventário de texto e
   comparar PS3 × X360 (critério: PS3 ⊆ X360 no XIII-2; igualdade no XIII).
3. **UI**: seletor de plataforma e avisos; teste no navegador.
4. **Imagens**: gate `ImageWritable=false` para X360; testes de export/import
   por plataforma.
5. **Importador `-platform`** e extração de zonas; atualizar README/docs.
6. **LR**: receber o dump X360, inventariar e fechar a comparação.

## 8. Fora de escopo desta branch

- Suporte a PS4 (a trilogia não tem versão PS4 no escopo).
- Reescrever os codecs: eles já leem os três formatos; o trabalho é de
  orquestração, nomenclatura e UX.
- Ampliar o regime de tiling X360 para dimensões em que a permutação não
  fecha (ver `CanTileX360`) — hoje essas texturas são recusadas com clareza.
- Mipmap packing ("Packed Mipmap Tails", `GetPackedMipOffset` do Xenia):
  somente quando uma textura real exigir.





