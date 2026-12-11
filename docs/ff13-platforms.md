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






---

# Plano de correção: pareamento filelist <-> white bin

Diagnóstico e plano. **Nada implementado ainda.**

## A. Diagnóstico (fat medidos, não suposição)

Varredura das três plataformas, apontando para as instalações/dumps reais:

| | win32 (Steam) | ps3 | x360 |
|---|---|---|---|
| part1 globais | `white_data/sys/` ×4 | `white_data/sys/` ×2 (+`sys2/` ×2) | `white_data/sys/` ×2 |
| part1 bins de zona | `white_data/zone/` 122 | `zone/` 22 | `zone/` 11 (**só disco 1**) |
| part2 globais | `alba_data/sys/` ×4 (+`udp/` ×4) | n/d | `alba_data/sys/` ×2 |
| part2 bins de zona | 176 | n/d | 36 |
| part3 globais | `weiss_data/sys/` ×6 (+`dlc/*` ×16) | n/d | n/d |

Achado central: **nenhum caminho de entrada dos filelists globais contém a
string `filelist`**. Ou seja, a descoberta por índice embutido
(`DiscoverFilelistsWith`, que filtra `IsFilelistName` nas entradas) não acha
NDA a partir da instalação do jogo. As zonas que a UI mostravam vinham da
**cópia pré-extraída em `data/partN/filelist/zone/`**, não do jogo.

Consequência — é exatamente o erro `white bin sem par`:

- `ScanPartFiles` varre a `DataDir` INTEIRA, então os 122 bins de
  `white_data/zone/` entram no mapa de bins;
- os filelists irmãos deles não estão em disco (a `FilelistDirs` do part1 é
  só `["sys"]`) e não são descobertos como embutidos;
- `CheckFilelistPairs` acusa os 30 bins que **só têm variante `u`**
  (z001, z005, z007, z009, z025, z028, z031–35, z100–04, z107, z111,
  z200–10, z255) — os 23 que têm `u` e `c` fecham par porque o `c` vem do
  outro global.

Ocorre **no Steam também** (medido em `d:\steam\...` com a cópia em `data/`
desligada) e foi reproduzido no `main` com as mudanças desta branch em
`stash`: é anterior e independente de plataforma. part2/part3 acusam zero.

## B. Por que a solução é um layout injetado, não outro `if part`

O pareamento hoje é heurístico: `WalkDir` na `DataDir` + `PairKey` por nome.
Isso não sabe responder "qual índice hospeda os embutidos" e "onde estão os
bins que formam par" — que é justamente o que muda por plataforma. A
informação correta é **conhecida por plataforma**, então deve ser dado, não
deduzido.

## C. Proposta

### C.1 Interface (DI)

Em `internal/families/white/profile/parts`, ao lado do `Part`:

```go
// PairLayout descreve, para UMA plataforma, onde os pares vivem.
type PairLayout interface {
    // EmbeddingHosts: quais filelists em disco carregam filelists embutidos
    // (os de zona), e em que subpasta da DataDir eles moram.
    EmbeddingHosts() []EmbeddingHost
    // PairBinDirs: subpastas da DataDir onde ficam os white bins que
    // completam os pares (zone/, sys/, udp/, dlc/N/).
    PairBinDirs() []string
}

type EmbeddingHost struct {
    // Subpasta da DataDir ("sys", "udp", ...).
    Dir string
    // Nome do filelist hospedeiro.
    Name string
    // Subpasta relativa das entradas embutidas ("zone"), para o Virtual.
    VirtualDir string
}
```

### C.2 Injeção por plataforma

Cada plataforma registra o seu layout:

| plataforma | EmbeddingHosts | PairBinDirs |
|---|---|---|
| win32 part1 | `sys/filelistu`, `sys/filelistc` | `sys`, `zone` |
| win32 part2 | `sys/filelistu`, `sys/filelistc`, `udp/filelist_patch_*` | `sys`, `udp`, `zone` |
| win32 part3 | `sys/filelist*`, `dlc/N/filelist_p*` | `sys`, `dlc/*`, `zone` |
| ps3 part1 | `sys/filelistu.ps3`, `sys/filelist_scru.ps3` | `sys`, `zone` (**`sys2` espelhado: ignorar**) |
| x360 part1 | `sys/filelistu.x360`, `sys/filelist_scru.x360` | `sys`, `zone` (**multi-disco**) |
| x360 part2 | `sys/fileliste`, `sys/filelist_scre` | `sys`, `udp`, `zone` |

`Part.PairLayout(platform)` devolve o layout; `parts` já conhece a parte e
`common.CurrentPlatform()` a plataforma — nenhum `if` no serviço.

### C.3 Ordem do carregamento (o que você pediu: pares primeiro)

1. `PairLayout` resolve os **caminhos**: hospedeiros + diretórios de bins.
2. Carrega os hospedeiros **em memória** (parse do filelist).
3. Para cada hospedeiro, lê as entradas e extrai os embutidos do white bin
   par — é a fonte da verdade dos pares.
4. Só então `ScanPartFiles`/`CheckFilelistPairs`, agora com os embutidos já
   conhecidos, para os bins de zona serem cobertos.
5. `DiscoverFilelistsWith` consumindo o mesmo resultado (sem BFS às cegas).

### C.4 Multi-disco (X360): dados e mods passam a ter `discN`

Medido no dump: part1 X360 tem **3 discos complementares** —
`Disc 1` (5 bins de zona), `Disc 2` (5), `Disc 3` (12), sem sobreposição.
Cada disco tem o marcador `white_data/sys/filelistu.x360.bin`. part2 X360
tem **1** pasta só (não é multi-disco).

Quem tem mais de um disco conhecido hoje: **só part1 x360**. Steam (win32),
PS3 e as demais parts continuam com um único conjunto.

#### C.4.1 Um diretório por part/plataforma, discos descobertos pelo app

A chave do config aponta para a pasta que **contém** os discos. O layout
descobre os discos pelo marcador e um disco solto continua válido (a própria
raiz satisfaz o marcador).

#### C.4.2 O layout em disco ganha a dimensão `discN`

```
data/<plataforma>/<discN>/partN/        (só onde há >1 disco)
mods/<plataforma>/<discN>/partN/        (divisão igual, espelhando data)
```

Exemplo real do part1 x360:

```
data/x360/disc1/part1/zone/z000u/…      (original do disco 1)
data/x360/disc2/part1/zone/z100u/…      (original do disco 2)
data/x360/disc3/part1/zone/z200u/…      (original do disco 3)

mods/x360/disc1/part1/zone/z000u/…      (tradução do disco 1)
mods/x360/disc2/part1/zone/z100u/…      (tradução do disco 2)
mods/x360/disc3/part1/zone/z200u/…      (tradução do disco 3)
```

E o que **não** muda:

| | antes | depois |
|---|---|---|
| part1/2/3 em win32 | `data/partN` | `data/partN` (igual) |
| part1/2/3 em ps3 | `data/ps3/partN` | `data/ps3/partN` (igual) |
| part2 em x360 | `data/x360/part2` | `data/x360/part2` (disco único) |
| part1 em x360 | `data/x360/part1` | `data/x360/disc{1,2,3}/part1` |

Consequência: `mods/x360/disc1/part1/filelist-inserts.dat` e os binários
traduzidos passam a ser por disco — coerente, porque o white bin que recebe
o insert pertence a um disco específico.

#### C.4.3 Onde o disco aparece para o usuário

**Na árvore dos filelists** (o sidebar que hoje lista `filelistu (inglês)`,
`Zone`, …), o disco vira um nível de agrupamento:

```
filelist_scre (inglês)
├── Disc 1 › z000u, z002u, z004u
├── Disc 2 › z100u, z101u
└── Disc 3 › z200u, z201u
```

E o mesmo agrupamento na árvore de **data** (a cópia extraída), espelhando
o caminho em disco — assim o que a UI mostra é literalmente o que existe em
`data/x360/discN/partN`.

**Fora do chip, fora da lista de zonas**: nenhum contador de disco no header
(ele continua mostrando só a plataforma, como já implementado).

## D. Testes

- fixture sintética por layout (2 disco => 3 discos, `sys2` duplicado,
  `udp` vazio) — nada de dado de jogo no git;
- part1 x360 com os 3 discos: 22 bins de zona, **todos com par**;
- regressão: part1 com Steam real deve acusar **0** bins sem par (hoje: 30);
- paridade: as zonas do part1 continuam aparecendo, agora lidas do jogo e
  não da cópia em `data/`;
- round-trip do caminho: `config.PartRoot("data", "part1")` em x360 devolve
  `data/x360/discN/part1` e o `script/ff13import` grava no disco certo.

## E. Fora de escopo

- Corrigir o diagnóstico em si é o objetivo; reestruturar a árvore da UI
  além do agrupamento por disco, não.
- Contador de discos no chip/header.
- Novas plataformas além de win32/ps3/x360.
- Tratar part2/part3 X360 como multi-disco (não são: 1 pasta só).## E. Fora de escopo

- Corrigir o diagnóstico em si é o objetivo; reestruturar a árvore da UI não.
- Novas plataformas além de win32/ps3/x360.