# FFX — Nintendo Switch (NSW): avaliação de compatibilidade

Avaliação do dump NSW contra o código atual do app FFX (`spira`).
Branch: `ffx-nsw` (criada a partir da `main`; as modificações não
relacionadas que estavam em working tree — FF13/`white` — foram deixadas
intactas).

Dump avaliado:

```
C:\Users\wande\AppData\Roaming\yuzu\dump\0100FE500D0CA000\romfs
```

- `Version.txt` → `Ver0.0.0.355_Asia_32GB_Final` (build Virtuos, branch
  `FFX_Switch/FFX` em `Version_config/*`).
- `data/` → `Common_Data.vbf` (2,14 GB), `FFX_Data.vbf` (4,98 GB),
  `FFX2_Data.vbf` (6,46 GB), `metamenu.vbf` (87 MB) + `FFX_sharedconfig.ini`
  / `FFX2_sharedconfig.ini`.
- `FFX_Data/`, `FFX-2_Data/` → **só vídeo** (`.mp4`/`.dat`) sob
  `GameData/PS3Data/Video`.
- `.nrr/` (1.432 arquivos), `nro/` (1.432 `.nro`), `MetaMenu/`,
  `pause_menu/`, `popup_message/` → shaders/UI, fora do escopo do app.

## 1. Resumo executivo

| Área | Situação | Veredito |
|---|---|---|
| Container `.vbf` (NSW) | mesmo formato "SRYK" do Steam, **cabeçalho diferente** (uma tabela extra de 16 B/arquivo) | 90 % pronto: falta a variante no `vbf.Open` |
| Estrutura interna | mesma árvore do PC/PS3: `ffx_ps2/...`, `ffx_data/...`, `ffx-2_data/...`, `new_uspc`… | compatível |
| Texto (`events`, `lockit`, `macrodic`, `battle`, `help`) | codecs do app leem os arquivos do NSW sem alteração | compatível |
| Imagens (`.dds.phyre`) | container NVN; algoritmo do Switch (Tegra/GOB) identificado e validado em 2.142 pares | **compatível**: falta portar `nvn.go` |
| Plataforma no app | só `steam`/`ps3`/`ps4`; NSW é detectado como Steam | falta plataforma `nsw` |
| Validação de instalação | exige `FFX.exe`/`FFX-2.exe` | não funciona (romfs não tem exe) |
| Navegador de `.vbf` | raízes só na plataforma Steam, a partir do exe | não enxerga o NSW |
| Popular dados (`data/nsw`) | `populate` só conhece VBF do Steam | falta extrair NSW (e `Common_Data`) |
| Aplicar edições | grava em `mods/<plataforma>` (NSW: `mods/nsw/<TITLE_ID>/romfs`); nenhuma plataforma tem escritor de container | paridade com o Steam: produz mods, não reescreve o jogo; no NSW o arquivo solto sob `<TITLE_ID>/romfs` é aplicado por cima do `.vbf` (§4.9) |

**Conclusão:** o trabalho de **texto** (o core do produto) é quase
direto — os binários são os mesmos formatos, com o mesmo layout de pastas.
O que trava hoje é (a) o leitor de `.vbf` não reconhecer o cabeçalho NSW,
(b) a plataforma NSW não existir, e (c) as imagens usarem um container NVN
cujo payload tem swizzle própria — para a qual **já existe algoritmo
validado** (§3, plugins do Noesis).

## 2. Formato do `.vbf` (reverso, medido no dump)

Layout comum (Steam × NSW), little-endian:

```
u32 magic "SRYK"          u32 headerLen          u64 numFiles
numFiles × 16 B           MD5 do caminho
numFiles × 48 B           entrada
[u32 nameTableLen + nomes NUL-terminados]
2 × nblocks               tamanho compactado de cada bloco (0 = 64 KiB cru)
payload…
últimos 16 B              MD5(header[0:headerLen])
```

Entrada (32 B), **idêntica nas duas plataformas**:

```
u32 startBlock   u32 constante(≈3,7–3,8 Mi)   u64 size
u64 dataOffset   u64 nameOffset
```

Diferença do NSW: há **uma segunda tabela de 16 B/arquivo** antes das
entradas (duplicado da tabela de MD5: em `FFX_Data.vbf` 34.180/34.667
posições iguais e 100 % dos valores presentes na primeira tabela).

| Container | `numFiles` | entradas começam em | `headerLen` | blocos |
|---|---|---|---|---|
| Steam `FFX_Data.vbf` | 71.979 | `16 + nf*16` | 9.861.832 | 518.705 |
| NSW `FFX_Data.vbf` | 34.667 | `16 + nf*32` | 5.016.710 | 189.472 |
| NSW `FFX2_Data.vbf` | 55.663 | `16 + nf*32` | 8.311.898 | — |
| NSW `Common_Data.vbf` | 26.118 | `16 + nf*32` | 3.827.664 | — |

O fechamento confirma o layout: `16 + nf*64 + nameTableLen + 2*nblocos ==
headerLen` nos quatro containers, e o MD5 do cabeçalho casa com os 16
últimos bytes. Um parser com esse layout decodificou **114.737 arquivos nos
4 containers sem um erro** (vídeos de 1 GB incluídos, via extração
bloco-a-bloco).

Hoje `vbf.Open` assume o layout do Steam e **entra em pânico**
(`makeslice: len out of range`, `vbf.go:238`) ao tentar abrir um `.vbf` do
NSW: lê a segunda tabela de hashes como se fossem entradas e aloca a lista
de blocos a partir dos campos lixosos. `ProbeFile` passa (valida só
`magic/headerLen/numFiles`), então a detecção de instalação "funciona" e o
stack só aparece ao abrir o container.

## 3. O que já foi validado contra o dump NSW

Comparação direta com o `.vbf` do Steam (`FFX_PC_ROOT`) e execução dos
codecs do app sobre arquivos extraídos do NSW:

| Verificação | Resultado |
|---|---|
| `ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp` | **byte-idêntico** ao do Steam (14.625 B) |
| `.../new_uspc/battle/btl/bika00_10/bika00_10.bin` | **byte-idêntico** |
| `event.ReadLocalizedEventStringsFrom("mihn0200", ffx)` sobre 8 localizações do NSW | **69 strings, 69 com conteúdo `us`** — decodificadas sem erro |
| `lockit.LoadFromBytes` de `ffx_loc_kit_ps3_us.bin` | **978 registros, 933 com texto** (o do jogo Steam tem 17470 B; o NSW 20137 B — mais registros, mesmo formato) |
| Amostra de 41 arquivos de texto (`new_uspc`) | 37 idênticos, 4 diferem 1–2 B |
| `cloudsave/cloud.bin` | difere muito (32 B × 1275 B) — a conferir |
| Lockit/loc kit | mesmos caminhos (`ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_<lang>.bin`), mesmos 8 idiomas + `cn` |
| Idiomas | `new_chpc/new_cnpc/new_depc/new_frpc/new_itpc/new_jppc/new_krpc/new_sppc/new_uspc` todos presentes |

Texturas: o container é `RYHP` LE, `size=88`, `platformId = 0x4E564E00`
("NVN"), em 50.726 arquivos. O header é o mesmo LE de 88 B do GNM (com o
`platformId` trocado, `parseLE` já extrai `Payload`/`Format`/dimensões),
mas o **payload tem swizzle própria**: o decoder GNM (tiles 8×8 + Morton,
`gnm.go`) entrega imagem errada — comparado com o par `d3d11` do PC, só
1.848/2.048 blocos batiam na mesma posição e o conteúdo legível ficava
espalhado.

O algoritmo está em
`C:\Users\wande\OneDrive\Hacks\noesis\plugins\python`:

- `tex_PhyreEngine_phyre.py` — plugin Noesis do **mesmo container Phyre**
  (reconhece `0x4E564E00` como `NVN`, "sempre swizzled", formata a string
  pelo `m_userFixupData[1]`, que é o mesmo fixup que o app lê);
- `inc_switchunswizzling.py` — `imageUnswizzleSwitch(buffer, width, height,
  bpb, block_height)`, adaptação do yuzu (Tegra K1 TRM p.1187-1188);
- `inc_ps4untiling.py` — a rotina do PS4, que **não** serve para o NVN
  (foi testada: volta o mesmo resultado errado do GNM).

**Validação da porta em Go** (spike descartável, 2.142 pares
`.../nvn/...` × `.../d3d11/...` com mesma dimensão e formato):

| Formato | Pares | 100 % idêntico ao nível 0 do PC |
|---|---|---|
| DXT5 | 1.551 | 1.546 (99,7 %) |
| DXT1 | 511 | 511 (100 %) |
| DXT3 | 4 | 4 |
| ARGB8 | 76 | 69 com `block_height = pow2(gh)/8`, 43 com `gh/8` |

Regra que fecha os casos: `block_height = min(16, pow2(gh)/8)` sobre a grade
de elementos (`gh` = altura em blocos 4×4 para BCn, em pixels para os
demais), com `bpb` = 8/16 (BC1/BC2,BC3,BC5) ou 4/1 (ARGB8/A8/L8) e
`gobsWide = pad16(gw) * bpb / 64`. A fórmula do plugin
(`min(max(gh/8,1),16)`) acerta os BCn mas erra os ARGB8 com altura fora de
potência de 2 — usar a variante `pow2`.

Exceções observadas (não batem com nenhum `block_height` 1–16): 5 DXT5 e 7
ARGB8, todas com conteúdo possivelmente diferente entre os builds (ex.:
`help_us/helpgra/nvn/help7.dds.phyre`, 512×1024). O decoder deve devolver
o melhor esforço/log, não travar a aba.

## 4. Lacunas por área (com o arquivo a mexer)

### 4.1 `internal/families/ffx/codecs/vbf` — leitor do container

- `Open`/`ProbeFile`: detectar a variante pelo fechamento do layout
  (tentar Steam: `16 + nf*48 + ntl + 2*nb == headerLen`; senão NSW:
  `16 + nf*64 + ntl + 2*nb == headerLen`) e só então alocar `blocks`.
- Sanidade antes do `make`: teto de blocos derivado de `headerLen` e rejeição
  com `ErrCorrupt` — hoje qualquer `.vbf` com esse cabeçalho **panica**.
- `Archive` precisa guardar o `entriesOff` variante (a busca por
  `Entry`/`List`/`FilesUnder` continua igual).
- Teste: fixture sintético com o layout NSW (espelhar `buildVBF` do
  `vbf_test.go`) + teste opt-in contra dump real via `FFX_NSW_ROOT`.

### 4.2 `internal/families/ffx/profile/common/platform.go`

- `PlatformNSW = "nsw"`, `String`, `ParsePlatform` (aliases
  `switch`/`nintendo switch`), `ConfigurablePlatforms`,
  `PlatformLocationKey` → `NSWGameFilesLocation`.
- `DetectPlatform`: marcadores do romfs — `data/FFX_Data.vbf` acompanhado de
  `FFX_Data/GameData/PS3Data/Video`, `.nrr/`, ou `GameSetting.ini` +
  `Version.txt` com `..._Asia_32GB_`. Tem de vir **antes** do default Steam
  (sem isso o dump é detectado como Steam).
- `sampleTexturePlatform`: reconhecer NVN (`RYHP`, `size=88`,
  `platformId & 0xFFFFFF00 == 0x4E564E00`).

### 4.3 Config / raiz de dados

- `profile/interactions/ffx_app_config.go`: location `NSWGameFilesLocation`
  na migração de defaults (`SetPlatform`/legacy).
- `apps/ffx/backend/service/config.go`: `SetGameLocation` não forçar
  `<app>/data/steam` no NSW; `EffectiveRoot` com o romfs; `DataPlatformDir`
  já sai do `platform.String()` (→ `data/nsw`).

### 4.4 Descoberta dos containers (`internal/families/ffx/service/vbf.service.go`)

- `vbfSearchDirs`/`discoverVbfRoots`/`vbfArchiveFor`: hoje retornam vazio
  quando a plataforma não é Steam e dependem de `GameExeLocation`. No NSW a
  raiz é `romfs/` e os `.vbf` moram em `romfs/data` — a busca precisa de
  `GameFilesRoot + /data`.
- `isContentVbf`: `Common_Data.vbf` tem conteúdo das **duas** árvores
  (`common_data/ffx_ps2/ffx` e `.../ffx2`) e `vbfVersionOf` não resolve —
  decidir se ele entra na sidebar (e como) ou fica fora.
- `gameExePath`: no NSW não existe exe; a UI precisa de um fluxo sem esse
  campo (ou o exe vira a própria pasta `romfs`).

### 4.5 Instalação / validação (`service/gameinstall.go`)

- `findFFXGameExe`/`isFFXGameExe` são Steam-only. NSW precisa de
  `validateNSWFile`: `data/FFX_Data.vbf` ou `FFX2_Data.vbf` com
  `ProbeFile` ok (+ aceitar `romfs` ou `romfs/data` como raiz).
- Mensagens/`expectedFFXContainer` já funcionam.

### 4.6 Popular dados (`internal/families/ffx/appcore/populate_data.go`,
`internal/families/ffx/populate/`)

**Resolvido**: o populate é por **listas congeladas independentes embutidas
no binário** (`populate/lists/<plataforma>.bin.gz`, `go:embed`), com caminho
nativo (twin `nvn`, sem o prefixo `common_data/`), size e xxh64 pristine
lidos do container/instalação da própria plataforma (a auditoria 2026-12
revalidou as listas contra o pristine, sem common persistido; o populate
calcula `data/common` em runtime — o macrodic do FFX `depc/frpc/itpc/jppc/
sppc/uspc` (idêntico nas 4 listas) fica em `data/common`, e a leitura combina
`data/nsw` + `data/common`; o save em mods grava no mesmo caminho do original
(`mods/nsw/<TITLE_ID>/romfs/…/menu/macrodic.dcp`) — e só textos novos úteis entram na lista, com
a seleção de imagens limitada às de `data/steam` por edição).
Em runtime nada depende de `data/steam` nem de arquivo em disco: app novo
e vazio popula qualquer plataforma (incluindo o próprio Steam) só a partir
dos containers configurados. O fluxo é a tela compartilhada `/w/#populate`
(o menu nativo só a abre): preview (análise antecipada) → confirmação →
populate por complemento, plataforma ativa, FFX+FFX-2 (o mesmo motor roda
por CLI em `scripts/populate-data` / `task diag:populate`); arquivo existente
só é pulado se tamanho **e** hash baterem (mesmo tamanho corrompido é
reparado), escrita é conferida por releitura, e hash da fonte ≠ lista
recusa a escrita (fonte não-pristine: PSARC recriado com tradução ou
`.vbf` appendado externamente — o app nunca modifica o container de
origem). Motor em `internal/shared/populate` (o mesmo do FF13).

A regra de formatos da lista (só servíveis pelo app + exceção `flash/*.swf`,
incluindo o limite de edição das fontes dos `.swf`, que vale em todas as
plataformas) está em `docs/architecture.md` — “Popular dados: lista
congelada por plataforma”.

Os idiomas de cada lista são os que o dump fonte tem:
dumps ocidentais de console não trazem CJK (o PS3 NTSC usado na geração tem
jp/kr/ch só no FFX e nada de `cn` no FFX-2; o PS4 MULTI não tem ch/kr) —
outra região de dump muda a lista: regenere com `scripts/populate-list`
(task `gen:populate-list`) e commite o `.bin` novo.

Limites conhecidos da lista NSW (7.761 entradas): as texturas de evento do
NSW são assets diferentes sob `obj_<lang>/…/font/nvn/…` (sem correspondente
1:1 com `tex_<lang>/d3d11/…`); a auditoria 2026-12 ignorou imagens novas
(a seleção depende do usuário e usa as imagens de `data/steam`, as que
necessitam de tradução por edição) e não encontrou texto novo útil. As
listas atuais são independentes por plataforma.

### 4.7 Imagens (`internal/families/ffx/codecs/ddsphyre`)

- `phyre.go`: `IsNVN` + constante `PlatformIDNVN = 0x4E564E00`; `Parse`
  aceitando NVN (o header é o mesmo LE de 88 B do GNM — `parseLE` serve) e
  `ExtractToDDS` desembaralhando por `nvnUnswizzle` quando `Platform ==
  "NVN"`.
- Novo `nvn.go` com o swizzle do Switch (Tegra/GOB), portando
  `inc_switchunswizzling.py` da pasta de plugins do Noesis:

  ```go
  // bpb: 8 (DXT1), 16 (DXT3/DXT5/BC5), 4 (ARGB8), 1 (A8/L8)
  // gw/gh: grade de elementos (÷4 nos BCn)
  // blockHeight = min(16, pow2(gh)/8)
  // gobsWide    = pad16(gw) * bpb / 64
  // endereço dentro do GOB:
  //   ((X*bpb)%64)/32*256 + (Y%8)/2*64 + ((X*bpb)%32)/16*32 + (Y%2)*16 + (X*bpb)%16
  ```
  com `X`/`Y` varrendo a grade **paddeada a 16** e crop para `gw×gh` no
  fim (o payload do dump vem paddeado: 97×97 → 112×112).
- Teste: `nvn_twin_real_test.go` no modelo do `gnm_twin_real_test.go`,
  comparando o payload desembaralhado com a gêmea `d3d11` do PC
  (`FFX_NSW_ROOT` + `FFX_PC_ROOT`); a régua é a mesma do GNM — 0 blocos
  fora de posição ( hoje: 2.142 pares, 99,7 % DXT5 / 100 % DXT1 ).
- `paths.go`: `TwinIDs` incluir `nvn` (hoje só `d3d11/gcm/gnm` — o id de
  textura NSW carrega `.../nvn/...`, então reaproveitar DDS de outra
  plataforma falharia sem isso).
- `service/metadata.service.go`: scan de imagens já é por sufixo; nada a
  fazer além do codec.

### 4.8 Frontend (`apps/ffx/frontend/src`)

- `components/dialogs/config-dialog.tsx`: 4º botão de plataforma, `nsw`
  nos `switch` (`gameFilesPlaceholder`, `gameFilesHint`,
  `platformNotice`, `consoleTextNotice` com codec NVN).
- `lib/ffx/config-store.ts`/`psarc-build.ts`: `isPsarcPlatform('nsw')` =
  false (não há repack de PSARC; o container é `.vbf`).
- Campo "executável do jogo" precisa ser oculto/repensado no NSW.

### 4.9 Escrita / aplicação

- Nenhuma plataforma escreve container (`CheckWritablePath` → `mods/`; docs
  de arquitetura: "não há inserção no VBF"). Para NSW o destino é
  **`mods/nsw/<TITLE_ID>/romfs/<caminho interno do .vbf>`** — o segmento de
  binário do `modslayout` é composto (`nsw/<TITLE_ID>/romfs`, resolvido por
  `common.ResolveNSWTitleSegment` da pasta do dump, com fallback constante
  `0100FE500D0CA000`); `exports/` é pasta única, sem prefixo nem subpasta
  (a plataforma vai no nome: `…_nsw.json` — LayoutVersion 5). LayoutVersion 4
  migra os binários salvos no formato antigo (`mods/nsw/<interno>`).
- **Resolvido (testado no jogo/emulador):** o motor lê arquivos soltos por
  cima do `.vbf` a partir de `<TITLE_ID>/romfs/<caminho interno>` — é o
  prefixo **obrigatório** para o overlay funcionar sem injetar no container.
  Plantar em `mods/nsw/<interno>` salva dentro do app, mas o jogo não vê.

## 5. Plano sugerido (ordem de valor)

1. **Leitor `.vbf` variante + testes** (4.1). Ganho imediato: o app para de
   panicar e passa a abrir o container para leitura — é o pré-requisito de
   tudo.
2. **Plataforma `nsw` + raiz/config** (4.2–4.4) + validação de instalação
   (4.5).
3. **Popular dados + navegador de `.vbf` do NSW** (4.6/4.4) e rodar a
   validação de leitura: catálogo de `events`/`lockit`/`help`/`macro` por
   idioma, com números iguais aos do PC onde o conteúdo for compartilhado.
4. **Codec NVN** (4.7): port do algoritmo do §3 + teste twin contra o PC.
   É porta, não pesquisa — só depois disso a aba de imagens faz sentido no
   NSW.
5. **Frontend** (4.8) e, por fim, a questão da aplicação (4.9).

## 6. Como repetir as medições

Sem dump, os passos acima não são reprodutíveis. Com o dump:

```powershell
$env:FFX_NSW_ROOT  = 'C:\Users\wande\AppData\Roaming\yuzu\dump\0100FE500D0CA000\romfs'
$env:FFX_PC_ROOT   = 'D:\Steam\steamapps\common\FINAL FANTASY FFX&FFX-2 HD Remaster\data'
go test ./internal/families/ffx/codecs/vbf -run Real -count=1 -v
```

Os testes usados nesta avaliação eram spikes descartáveis (parser do layout
NSW em `internal/families/ffx/codecs/vbf` e porta do unswizzle em
`internal/families/ffx/codecs/ddsphyre`); os números deste documento saem
deles — ambos foram removidos do branch. Depois do passo 1 do plano, o teste
opt-in deve usar o `vbf.Open` do próprio app (sem parser paralelo), como
`TestOpenRealVBF` já faz para o Steam; e o de imagens, o `nvnUnswizzle`
novo no modelo do `gnm_twin_real_test.go`.

Origem do algoritmo de imagem (fora do repo):

```
C:\Users\wande\OneDrive\Hacks\noesis\plugins\python\tex_PhyreEngine_phyre.py
C:\Users\wande\OneDrive\Hacks\noesis\plugins\python\inc_switchunswizzling.py
```

O plugin trata exatamente este container (marcadores `RYHP`/`PHYR`,
`platformId` em `0x44583131/0x47434D00/0x47584D01/0x474E4D02/0x4E564E00`) e
a tabela de formatos dele (`DXT1/3/5`, `BC5`, `BC7`, `RGBA8`, `ARGB8`,
`L8`, `A8`, `LA88`, …) deve ser a referência do `nvnElement()` — inclusive
os formatos que o app ainda não cobre.