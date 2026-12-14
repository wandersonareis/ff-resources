# FF13 — suporte a plataformas (Steam/PS3/Xbox 360)

Plano na branch `ff13-platforms`, seguindo o modelo já validado no FFX
(`internal/families/ffx/profile/common/platform.go`,
`file_accessor.go` e `interactions/ffx_app_config.go`).

## 1. Objetivo

Separar os dados do Pulse por **plataforma de origem** — `win32` (Steam),
`ps3` e `x360` — sem duplicar o app:

- árvore pristine por plataforma, UNIFORME para as trs: data/<plataforma>/partN;
- tradues por plataforma, igualmente: mods/<plataforma>/partN;
- dimenso `discN` s onde a verso tem mais de um disco conhecido:
  `data/<plataforma>/diskN/partN` e `mods/<plataforma>/diskN/partN`;
- raiz de instalao por part **e** plataforma no config;
- deteco da plataforma pela raiz (marcadores de filelist/white bin) e
  escolha explcita na UI;
- migrao nica do layout antigo: `data/partN` -> `data/steam/partN` e
  `mods/partN` -> `mods/steam/partN` (LayoutVersion, uma vez s).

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
> No FF13 a regra e UNIFORME: Steam tambem ganha data/steam/ e
> mods/steam/. A migracao ocorre uma vez (LayoutVersion) e o que fica em
> data/partN e movido, nao copiado - o app nao le mais o caminho antigo.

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
  `"part1|ps3"`, `"part1|x360"`); a chave `"part1"` deixou de ser lida;
- `RootFor`/`SetRootFor` centralizam a regra da chave;
- `LayoutVersion int` + migrao nica, uma vez s.

Migrao (`LayoutVersion` 1 do FF13, que ainda no tem o campo):

- `data/partN` -> `data/steam/partN`;
- `mods/partN` -> `mods/steam/partN`;
- `mods/translated` e os ledgers acompanham o disco/part de
  origem (ver C.4); `mods/exports` (ex-`mods/edits` por plataforma) virou
  pasta única no LayoutVersion 2 — plataforma no nome do texto, imagens
  em `exports/images/` com o rel preservado;
- aps migrar, o caminho antigo no lido de novo.

`profile/config`:

- `DataRoot(kind, platform)` devolve `data/<plataforma>` /
  `mods/<plataforma>` para as trs plataformas, sem exceo;
- `PartRoot(kind, part)` ganha a dimenso disco:
  `PartRoot(kind, part, disc)` devolve
  `data/<plataforma>/[diskN/]partN` (disco vazio = nico);
- `GameRoot(part, platform)` consulta a raiz da part na plataforma ativa;
- `SetPlatform` persiste a escolha e sincroniza `common.CurrentPlatform`;
- helpers de escrita (espelhando o FFX): `ModsPathFor`,
  `ModsPathForSource`, `ModsExportsDir`, `CheckWritablePath`.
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

### C.4 Multi-disco: dados e mods passam a ter `discN`

Medido no dump: part1 X360 tem **3 discos complementares** -
`Disc 1` (5 bins de zona), `Disc 2` (5), `Disc 3` (12), sem sobreposio.
Cada disco tem o marcador `white_data/sys/filelistu.x360.bin`. part2 X360
tem **1** pasta s (no multi-disco).

Quem tem mais de um disco conhecido hoje: **s part1 x360**.

#### C.4.1 Um diretrio por part/plataforma, discos descobertos pelo app

A chave do config aponta para a pasta que **contm** os discos. O layout
descobre os discos pelo marcador e um disco solto continua vlido (a prpria
raiz satisfaz o marcador).

#### C.4.2 O layout em disco ganha a dimenso `discN`

```
data/<plataforma>/<discN>/partN/        (s onde h >1 disco)
mods/<plataforma>/<discN>/partN/        (diviso igual, espelhando data)
```

Exemplo:

```
data/steam/part1/zone/z000u/.           (Steam, disco nico)
data/ps3/part1/zone/z000u/.             (PS3, disco nico)
data/x360/disc1/part1/zone/z000u/.      (X360, disco 1)
data/x360/disc2/part1/zone/z100u/.      (X360, disco 2)
data/x360/disc3/part1/zone/z200u/.      (X360, disco 3)

mods/steam/part1/.                      (traduo Steam)
mods/ps3/part1/.                        (traduo PS3)
mods/x360/disc1/part1/.                 (traduo do disco 1)
mods/x360/disc2/part1/.                 (traduo do disco 2)
mods/x360/disc3/part1/.                 (traduo do disco 3)
```

Tabela completa (antes -> depois):

| part | plataforma | antes | depois |
|---|---|---|---|
| 1,2,3 | win32 | `data/partN` | `data/steam/partN` |
| 1 | ps3 | `data/ps3/part1` | `data/ps3/part1` (disco nico) |
| 2 | ps3 | `data/ps3/part2` | `data/ps3/part2` |
| 1 | x360 | `data/x360/part1` | `data/x360/disc{1,2,3}/part1` |
| 2 | x360 | `data/x360/part2` | `data/x360/part2` (disco nico) |

Consequncia: `mods/x360/disc1/part1/filelist-inserts.dat` e os binrios
traduzidos passam a ser por disco - coerente, porque o white bin que recebe
o insert pertence a um disco especfico. A separao tambm deixa explcito para
o usurio **o que veio de que disco**, e portanto **o que j foi completado**
e o que ainda falta.

#### C.4.3 Onde o disco aparece para o usurio

**Na rvore dos filelists** (o sidebar que hoje lista `filelistu (ingls)`,
`Zone`, .), o disco vira um nvel de agrupamento:

```
filelist_scre (ingls)
 Disc 1 > z000u, z002u, z004u
 Disc 2 > z100u, z101u
 Disc 3 > z200u, z201u
```

E o mesmo agrupamento na rvore de **data** (a cpia extrada), espelhando o
caminho em disco - assim o que a UI mostra literalmente o que existe em
`data/x360/discN/partN`.

**Fora do chip**: nenhum contador de disco no header - ele continua
mostrando s a plataforma (como j implementado).

### C.5 Dedup: em sesso prpria, no bloqueia esta

O app j tem dedup por payload; a rodada de disco **no precisa** dele para
funcionar:

- **`data/` carregado completo**: o dedup pode rodar imediato (a extrao j
  traz o contedo inteiro, ento a comparao de payload  possvel sem clique);
- **filelist**: o dedup continua ocorrendo no que **carregado no clique** -
  a descoberta carrega os ndices, mas s extrai o binrio quando o usurio
  abre o n, e  a que o hash de payload existe.

Fica registrado como trabalho futuro, sem dependir desta correo.

### C.6 Zonas: sem tratamento especial

Zonas so mais um tipo de arquivo/registro: carregam como os demais, e a
falta de par vira **registro de log** (como j acontece hoje), no lista nem
contador na UI. Nenhuma seo de zona por plataforma.## D. Testes

- fixture sintética por layout (2 disco => 3 discos, `sys2` duplicado,
  `udp` vazio) — nada de dado de jogo no git;
- part1 x360 com os 3 discos: 22 bins de zona, **todos com par**;
- regressão: part1 com Steam real deve acusar **0** bins sem par (hoje: 30);
- paridade: as zonas do part1 continuam aparecendo, agora lidas do jogo e
  não da cópia em `data/`;
- round-trip do caminho: `config.PartRoot("data", "part1")` em x360 devolve
  `data/x360/discN/part1` e o `script/ff13import` grava no disco certo.

## E. Fora de escopo

- Corrigir o diagnstico  o objetivo; reestruturar a rvore da UI alm do
  agrupamento por disco, no.
- Contador de discos no chip/header (o chip mostra s a plataforma).
- Novas plataformas alm de win32/ps3/x360.
- Tratar part2/part3 X360 como multi-disco (no so: 1 pasta s).
- Rodada de dedup (ver C.5): trabalho futuro, sem dependncia desta
  correo.
- Contador/lista de zonas por plataforma (ver C.6).
---

# Etapa 3 (planejada): gravar filelists EMBUTIDOS alterados no insert

## O gap

Hoje o insert (`InsertBlobs`) faz duas coisas: appenda o blob novo no white
bin e reponta a entrada no filelist dono dela. O passo 5 de writer.go s
grava filelists que existem como ARQUIVO em disco (`plan.order`).

Um filelist de ZONA no existe em disco: ele  um blob DENTRO do white bin
global (`filelist_z000u` vive dentro de `white_imgu.win32.bin`, e o arquivo
em `white_data/zone/`  s o bin de contedo). Quando o usurio edita um .ztr
de zona:

1. o blob novo  appendado em `white_z000u_img.win32.bin` (ok);
2. a entrada dentro do `filelist_z000u` embutido precisa ser repontada — e
   no h arquivo para gravar. O repontamento  PERDIDO.

Resultado: a traduo entra no bin, mas o jogo (e o app) continuam lendo o
endereo antigo — a alterao no tem efeito, e o "reverter" no tem o que
desfazer.

## Modelo proposto: re-append em cadeia

O formato do FF13 j  uma cadeia de "endereo no pai": o comentrio do
writer.go descreve exatamente isso ("subindo a cadeia at o"). A etapa
estende a cadeia para os ndices EMBUTIDOS:

1. append do .ztr no bin da zona (`white_z000u_img`) -> pos/size novos;
2. extrair o `filelist_z000u` embutido do bin global para a memria,
   repontar a entrada nele;
3. caber no slot original (mesmo tamanho ou menor, com padding)?
   - sim -> gravar in-place no offset do ndice embutido;
   - no -> append o filelist repontado no FIM do bin global
     (`white_imgu`) e repontar a entrada do PAI que aponta para
     `zone/filelist_z000u`;
4. o pai pode ser disco (nvel 0) ou embutido (nvel 1) -> repetir 2-3 subindo
   at o nvel 0, que  arquivo e j  gravado hoje;
5. o ledger registra cada nvel: bin appendado + identidade do ndice
   (`bin#virtual`), para o restore saber o que desfazer.

## Decises que precisam de escolha

**A. In-place quando cabe vs. sempre append.**
In-place: dois caminhos de cdigo, mais testes, mas no cresce o bin a cada
insert. Sempre append: um caminho s, idempotente e simples, mas cada
alterao de zona grava uma nova cpia do filelist inteiro (o bin global
cresce; nas vrias edies isso vira dezenas de MB). A medio nos dumps vale
fazer antes: quantos % dos inserts cabem no slot (o filelist de zona s
muda o endereo de UMA entrada — o tamanho do registro  fixo, então o
tamanho do arquivo NO muda; ele s cresce se o nmero de entradas mudar, e o
insert no cria entradas). Se o tamanho  fixo, o in-place  sempre possvel e
a resposta  A-in-place.

**B. Onde guardar o backup do ndice embutido.**
Para o restore, o arquivo em branco precisa dos bytes originais do
`filelist_z000u` embutido. Proposta:
`mods/<plataforma>/[diskN/]partN/.filelist-backup/<bin>#zone/filelist_z000u`
(mesmo padro do backup de filelist de disco, com o `#` codificado).

**C. Restore.**
Dois casos, simtricos ao insert:
- append -> truncar o bin global no tamanho do snapshot (o
  `rollbackBins` j faz isso: ele tem o snapshot de comprimento);
- in-place -> regravar os bytes originais do ndice (do backup de B).

**D. Disco.**
O bin da zona e o bin global pertencem a um disco: o append tem de ir no
bin daquele disco (j coberto por `ResolveDiscos`). O ledger passa a ser por
disco tambm (`mods/<plataforma>/diskN/partN/filelist-inserts.dat`) — hoje
 o caminho  por part, e com disco ele precisa da dimenso.

**E. O que NO muda.**
O import de TEXTO no  afetado: ele grava em mods/ e o app serve por cima.
S o insert (que gruda no bin do jogo) passa pela corrente.

## Testes

- fixture sinttica: filelist embutido dentro de um bin (2 nveis), insert
  que caiba no slot e insert que no caiba;
- round-trip: insert -> restore devolve o bin e o ndice embutido ao estado
  pristine (comparao byte a byte);
- teste real opt-in com o dump (env `FF13_PS3_ROOT`/`FF13_X360_ROOT`);
- o critrio de aceite  o que motivou a etapa: editar um .ztr de zona,
  inserir, e o app passar a mostrar o texto novo (antes: continuava o
  antigo).

## Fora de escopo

- Otimizar o crescimento do bin (poltica de GC/merge de appends).
- Criar entradas novas em filelist (o formato no permite; s reponta).

---

## Correo (aps investigar o cdigo): o gap desta etapa NO existe

A etapa acima foi planejada sem ler o fluxo de insert completo. Lendo
`writer.go`, as duas peas que ela prope j esto implementadas:

**1. Write-back de filelist embutido — j existe** (`writer.go:546-571`).
A cadeia de ndices  reconstruda do mais profundo para o de disco; para cada
ndice: nvel 0 (ou sem `IndexBin`)  gravado em disco
(`plan.addWrite`), e o EMBUTIDO  appendado no bin pai
(`plan.appendBlob(idx.IndexBin, ...)`) com a entrada do pai repontada
(`parent.Coll.SetAddressByPathFold(idx.Virtual, ...)`). Ou seja: editar um
.ztr de zona já regrava o `filelist_z000u` dentro do `white_imgu`.

**2. Restore granular por entrada, persistido em gob — j existe** e com a
semntica pedida:

| Pedido | Onde est |
|---|---|
| ledger gob com backup do filelist | `insertManifest.Filelists` + `State[p].{Backup,LastWritten}SHA1` (`writer.go:1084`, `filelist-inserts.dat`) |
| caminhos internos originais do que o app mudou | `PatchRecord.EntryPath/Occurrence/OriginalFileInfo/NewFileInfo` + `IndexVirtual` (a cadeia at o ndice embutido) |
| achar o ndice embutido no restore | `findLiveIndex(disc, diskPath, patch.IndexVirtual)` (`writer.go:705`) |
| restaurar s o que o app mudou | `idx.Coll.SetFileInfoByPathFold(...)` — uma entrada, no o arquivo (`writer.go:728`) |
| filelist alterado externamente | `fileInfoMatchesNew` (`writer.go:718`): a linha que no  a que o app escreveu fica preservada, com aviso |
| restore do arquivo inteiro s quando compatvel | `LastWrittenSHA1`/`BackupSHA1` (`writer.go:870-874`): diferente disso, avisa "alterado fora do app - no revertido; rebaseie primeiro" |
| incompatvel + há linhas no ledger | delega a `restorePatches` (`writer.go:850-852`) — o caminho granular |

Concluso: no h o que implementar nesta etapa. O que falta  TESTE, no
cdigo: um teste que cubra o round-trip completo em ndice EMBUTIDO
(insert de .ztr de zona -> restore -> bytes do bin e do ndice de volta ao
pristine), que  o nico cenrio ainda no coberto pela suite.

---

## Correo: "0 bins sem par" era falso para o win32/part1

Medido depois do commit 0caf1ce (que afirmava 0 sem par nas trs plataformas):

| plataforma | part | filelists | bins | sem par |
|---|---|---|---|---|
| win32 | part1 | 4 | 80 | **30** |
| win32 | part2 | 8 | 96 | 0 |
| ps3 | part1 | 2 | 24 | 0 |
| ps3 | part2/3 | - | - | 0 |
| x360 | part1 | 2 | 25 | 0 |
| x360 | part2/3 | - | - | sem raiz configurada |

Os 30 do win32/part1 so RFAROS REAIS da instalao Steam: o filelist global
referencia 21 filelists de zona, mas `white_data/zone/` tem 122 arquivos (80
chaves depois de colapsar `_img`/`_img2`). A diferena no tem par em lugar
nenhum —  propriedade do dump, no bug do app. A mensagem de log
("white bin sem par") est, portanto, CORRETA nesse caso: informa um bin que
o jogo no referencia.

Os consoles (ps3/x360) tm 0 porque os dumps so mais enxutos (24 e 25 bins,
todos referenciados).

O que o commit 0caf1ce de fato consertou foi o falso-positivo que existia
ANTES: os bins de zona ficavam sem par porque o `CheckFilelistPairs` pulava
os ndices de nvel 0. Depois da correo, bin sem par agora quer dizer
"realmente no referenciado".

---

## Popular data por lista congelada (modelo FFX)

`filelist.PreviewPopulateData(part)` / `filelist.PopulateData(part)`
completam `data/<plataforma>/partN` por complemento a partir da **lista
congelada embutida** da (plataforma, part) — o mesmo modelo do populate do
FFX, sobre o motor compartilhado `internal/shared/populate`:

- **Lista por plataforma, não referência viva.** Cada combinação
  (steam/ps3/x360 × part1/part2/part3) tem seu artefato em
  `service/filelist/populate/lists/<plataforma>-<part>.bin.gz` (`go:embed`,
  fail-closed): caminhos **nativos** da plataforma (token real
  `.win32`/`.ps3`/`.x360`) com tamanho + xxh64 pristine **daquela**
  plataforma. A lista nasce dos caminhos de `data/steam/partN` (sem a pasta
  `filelist/`, que é cópia de índices) procurados na instalação da
  plataforma, gerada por `scripts/populate-list-ff13` /
  `task gen:populate-list-ff13 PLATFORM=… PART=… ROOT=…`. Isto **resolve**
  o alerta antigo desta seção: não existe mais a premissa de que os bytes
  são iguais entre plataformas — cada plataforma popula com os bytes dela,
  e instalação com tradução inserida entrega hash divergente e é recusada
  arquivo a arquivo (o filelist/whitebin não tem hash de conteúdo interno;
  a âncora é a lista embutida).
- **Casamento sem token.** O índice da part é montado uma vez num mapa cuja
  chave tira o token de plataforma (`title0.win32.imgb` ≡
  `title0.ps3.imgb`); a gravação usa o nome nativo da entrada. Instalação
  multi-disco (part1 x360, 3 discos complementares) é indexada **por
  disco** e fundida — a descoberta combinada perde discos pela colisão do
  mapa de pares.
- **Hash nas duas pontas.** Destino existente só é pulado com tamanho +
  hash corretos; tamanho/hash divergentes são reparados (corrompido ou
  árvore de outra plataforma); escrita atômica com conferência por
  releitura. Arquivos fora da lista nunca são removidos.

### Resultado medido da geração (dumps USA de referência)

| combinação | entradas na lista | só no steam (limitação da versão) |
|---|---|---|
| steam part1 | 4275 | 0 |
| steam part2 | 3274 | 0 |
| steam part3 | 4241 | 0 |
| ps3 part1 | 2182 | 2093 |
| ps3 part2 | 2625 | 649 |
| ps3 part3 | 1557 | 2684 |
| x360 part1 | 2182 | 2093 |
| x360 part2 | 2857 | 417 |
| x360 part3 | 1554 | 2687 |

Os arquivos só no steam **não são faltantes** da plataforma: são idiomas
e conteúdo que aquela edição nunca teve — dump US de console normalmente
não traz os idiomas CJK (jp/kr/ch/ck), e cada disco/edição tem suas
zonas. Por isso eles nem entram na lista da plataforma. Em runtime, o
contador "não encontrados" da tela mede outra coisa: itens da lista
**daquela** plataforma que a fonte configurada não tem (dump de outra
região/revisão). As contagens de ps3/part2 e x360/part2 conferem com a
medição anterior da lista viva (2625/2857 já em `data/`).

### Ressalvas de geração

- **Steam part1**: a instalação Steam local está com a tradução PT-BR
  inserida (566 arquivos divergem da árvore `data/steam/part1`, que é a
  pristine). A lista `steam-part1` foi gerada com `-source reference`
  (bytes da própria árvore de referência); o populate a partir da
  instalação traduzida recusará os divergentes em vez de sobrescrever a
  árvore pristine. Depois de reinstalar/verificar o jogo, regenere com a
  fonte padrão (`install`).
- **Steam part2/part3**: cross-check `data/steam` × instalação = 0
  divergentes (instalações pristine).
- **x360 part3**: gerada do dump USA de Xbox 360 (`weiss_data` na raiz,
  1554 entradas, 0 erros de leitura). Validação cruzada com a lista do
  ps3/part3 (1557): a única diferença é o texto do evento `ev_comn_400`
  (us/fr/sp), presente no dump PS3 e ausente no de x360 — diferença
  genuína entre as edições, não erro de geração.
- Rode o gerador **só contra instalações pristine**: instalação com
  tradução inserida congela hash traduzido na lista. O relatório
  (found/missing/erros + cross-check no steam) é a conferência antes de
  commitar o `.bin` novo.
