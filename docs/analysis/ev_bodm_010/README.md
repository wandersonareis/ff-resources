# Mapeamento dos retângulos — `ev_bodm_010` ("The Seaside City of Bodhum")

Analisado a partir de:

- `.xfv` cru: `apps/ff13/bin/data/mods/part1/vfx/event/ev_bodm_010/veffs.us.win32.xfv` (43.776 B)
- textura editada: `apps/ff13/bin/data/mods/edits/images/part1/vfx/event/ev_bodm_010/veffs.uk.win32.xfv/v8528d8b3cc5230.vtex.png` (512×256)

Tudo foi lido do binário, não digitado à mão. Rode `python scripts/map_quads.py` para regenerar `map.json` e os recortes.

## Resposta direta

São **5 retângulos**, não 4. O `.xfv` tem 4 registros `vanm`, mas **`locname_us` contém 2 quads** dentro do mesmo modelo. É exatamente a costura entre esses dois quads que cortou o "C" de "City" e deixou o "ity" (com a sombra) na linha de baixo.

| # | registro / quad | conteúdo | retângulo em pixels (512×256) |
|---|-----------------|----------|-------------------------------|
| Q1 | `v53948a4fc57264` q0 (`line01_us`) | objeto decorativo do topo | x 1–335, y 1–47 |
| Q2 | `ve1de7ee8da7e65` q1 (`locname_us`) | **"The Seaside C"** | x 1–395, y 48–110 |
| Q3 | `ve1de7ee8da7e65` q0 (`locname_us`) | **"ity of Bodhum"** | x 1–395, y 111–173 |
| Q4 | `v1cbc0b0bd6371c` q0 (`day02_us`) | **"11"** | x 396–511, y 1–75 |
| Q5 | `vc65ceb1de49d9b` q0 (`day01_us`) | **"Day"** | x 302–511, y 196–254 |

Os recortes pixel-exatos estão em `crops/`. `crops/00_overlay_todos_os_quads.png` mostra os 5 sobre a textura e `crops/00_folha_de_contato.png` os mostra empilhados.

## Como o retângulo é formado

O `.xfv` é um **WPD**: header de 16 bytes + 6 registros de 32 bytes (nome 16B / offset 4B / tamanho 4B / extensão 8B), big-endian. Os registros são 1 `vtex` (textura), 4 `vanm` (modelos) e 1 `veff` (animação).

Cada `vanm` é um `SEDB vmdl`. Um quad são **4 vértices de 28 bytes**:

```
+0   pos.xy  float16 LE   -> tamanho/posição do quad na cena
+4   cor RGBA (constante)
+8   cor RGBA (constante)
+12  uv.xy   float16 LE   -> RETÂNGULO na textura
+16  cor RGBA (constante)
+20  pos.xy  (cópia de +0)
+24  uv.xy   (cópia de +12)
```

Os quatro pares UV são os cantos: `(u0,v0)`, `(u1,v0)`, `(u0,v1)`, `(u1,v1)`. O retângulo em pixels é `u * 512` e `v * 256` (V=0 no topo da PNG exportada). Os valores vieram alinhados a 1/512 e 1/256 — precisão de ~0,25 px em U e ~0,03 px em V, mais que suficiente.

Offsets absolutos no `.xfv` dos 8 words de UV de cada quad (cada word = 2 float16; **as cópias em +20/+24 devem ser alteradas junto**):

| quad | offset dos 4 UV no xfv | offset dos 4 pos no xfv |
|------|------------------------|-------------------------|
| Q1 `line01` | 0x05F0, 0x05FC, 0x060C, 0x0618, 0x0628, 0x0634, 0x0644, 0x0650 | 0x05E4, 0x05F8, 0x0600, 0x0614, 0x061C, 0x0630, 0x0638, 0x064C |
| Q2 `locname` q0 | 0x3010, 0x301C, 0x302C, 0x3038, 0x3048, 0x3054, 0x3064, 0x3070 | 0x3004, 0x3018, 0x3020, 0x3034, 0x303C, 0x3050, 0x3058, 0x306C |
| Q3 `locname` q1 | 0x30E0, 0x30EC, 0x30FC, 0x3108, 0x3118, 0x3124, 0x3134, 0x3140 | 0x30D4, 0x30E8, 0x30F0, 0x3104, 0x310C, 0x3120, 0x3128, 0x313C |
| Q4 `day02` | 0x4670, 0x467C, 0x468C, 0x4698, 0x46A8, 0x46B4, 0x46C4, 0x46D0 | 0x4664, 0x4678, 0x4680, 0x4694, 0x469C, 0x46B0, 0x46B8, 0x46CC |
| Q5 `day01` | 0x1AF0, 0x1AFC, 0x1B0C, 0x1B18, 0x1B28, 0x1B34, 0x1B44, 0x1B50 | 0x1AE4, 0x1AF8, 0x1B00, 0x1B14, 0x1B1C, 0x1B30, 0x1B38, 0x1B4C |

## Como os retângulos se distanciam

O canto superior esquerdo da textura é um mosaico quase perfeito, com costuras de **1 pixel**:

```
y 1–47    Q1  objeto do topo        x 1–335
y 48–110  Q2  "The Seaside C"       x 1–395   <- começa 1px abaixo de Q1
y 111–173 Q3  "ity of Bodhum"       x 1–395   <- começa 1px abaixo de Q2
```

- Q2 termina em `v=0,42969` (y=110) e Q3 começa em `v=0,43359` (y=111): **encostados, sem sobreposição**. A palavra "City" atravessa essa costura — daí o "C" em cima e o "ity" com a sombra embaixo.
- Q1 termina em y=47 e Q2 começa em y=48: mesma coisa.
- Q4 ("11") fica à direita: x 396–511, com 60 px de folga horizontal em relação a Q1 (x 335 → 396), e sobrepõe verticalmente Q1/Q2.
- Q5 ("Day") fica no canto inferior direito, com 22 px de folga vertical abaixo de Q3 (y 173 → 196).

Na cena, os dois quads de `locname` são **espelhados**: Q3 tem `pos.x ∈ [0, 3,94]` e Q2 tem `pos.x ∈ [-3,94, 0]`. É por isso que as duas linhas aparecem deslocadas uma para a direita e outra para a esquerda na tela. Ambos têm `pos.y ∈ [-0,31, +0,31]`.

## O que dá para mudar

**Tamanho do retângulo:** sim, livre. É só recalcular os 4 pares `uv.xy` (largura = `u1-u0`, altura = `v1-v0`) e reescrever as cópias. Se quiser mudar também o tamanho na tela, altere os pares `pos.xy` correspondentes mantendo a proporção `largura_px / altura_px` igual à de `pos` (senão o texto fica distorcido).

**Ordem:** a ordem na tabela WPD e a ordem dos quads dentro do `vmdl` não definem a ordem de desenho. Quem decide é o **`veff`**, que tem 9 nós `DrawResource` referenciando os modelos pelo nome de 16 bytes (offsets **dentro do registro `veff`**, que começa em 0x5780 no `.xfv`):

```
0x49D0 line01 | 0x4AF0 line01 | 0x4C00 day01 | 0x4D10 day02 | 0x4E20 locname
0x4F30 day02  | 0x5040 line01 | 0x5150 line01 | 0x5260 day02
```

`line01` (o objeto do topo) aparece 4 vezes e `day02` 3 vezes — são estados/transformações diferentes da animação, confirmando o que você percebeu. Para reordenar a exibição é preciso mexer nesses nós do `veff`; para apenas reposicionar/recortar texto, não.

**Aumentar para mais de 4 (ou 5):** já são 5 quads, então "4+" existe. Adicionar um **6º** é possível, mas não é só copiar 112 bytes:

1. o `vmdl` tem uma tabela de seções (em `0xCC`–`0xF0`) com offsets/tamanhos que precisam ser recalculados;
2. o buffer de índices e a contagem de vértices precisam ser estendidos;
3. o tamanho do registro `vanm` na tabela WPD precisa mudar;
4. é preciso criar um novo nó `DrawResource` no `veff` apontando para o novo nome/hash.

Comparando `locname` (2 quads, 5.732 B) com os outros (1 quad, 5.304 B), o incremento foi de 428 B: 356 B na seção de geometria e 72 B na seção seguinte. O limite prático é o espaço na textura 512×256 — há área livre, por exemplo, entre x 345–395 / y 100–120 e nas faixas inferiores direitas.

## Validadores / hash

Não encontrei integridade que impeça a edição:

- **WPD**: só magic (`WPD\0`), contagem de registros e offsets/tamanhos explícitos. **Sem CRC/checksum**.
- **SEDB/vmdl/veff**: sem checksum. O campo de 8 bytes `00 10 6E 88 F1 FF FF FF` presente no header das seções é **constante em arquivos diferentes** (`ev_bodm_010`, `ev_bodm_210`), ou seja, é um valor fixo de formato, não hash de conteúdo.
- Os nomes `v53948a4fc57264` etc. são **chaves de lookup** usadas pelo `veff` para referenciar os modelos e pelo `.imgb` para localizar os pixels da textura (`v8528d8b3cc5230`). Não são hashes de integridade do conteúdo: os 4 `vanm` apontam para o mesmo `.dds` de origem e têm nomes diferentes. **Mantenha os nomes iguais** e a referência continua válida.
- O `veff` controla animação/transformação/cor, mas **não contém UV**. Alterar os retângulos nos `vanm` não quebra a animação.

## Integração no app ff13

O visualizador standalone serviu para validar o formato; a ferramenta de uso
está integrada ao app:

- **Ponto de entrada:** botão **Quads** em `apps/ff13/frontend/src/components/
  entry-view/image-panel/toolbar.tsx`, que abre
  `image-panel/quads/quads-dialog.tsx` a partir de `image-panel/index.tsx` (o
  painel da textura já tem o PNG e o `ref`).
- **Leitura/escrita:** `internal/families/white/service/images/imagequads.go`
  (`ImageQuads` / `ImageQuadsApply`). A gravação vai **sempre** para
  `mods/<part>/<rel>` — nunca altera `data/` nem o white bin.
- **Parser/patcher:** `internal/families/white/codecs/imgb/core/vanm.go`
  (junto com GTEX/SEDB, onde o restante do core de imagem já vive).
- **Bindings:** regenerados por `task run:server` (`wails3 generate bindings`);
  os adaptadores ficam em `src/adapters/ffxresources/imageservice.ts`.

### O que a ferramenta faz

- **Arrastar** o corpo do retângulo move o quad (UV).
- **Alças brancas** nas bordas/cantos mudam largura (`u0`/`u1`) e **altura**
  (`v0`/`v1`) — sim, a altura é alterável.
- Os rótulos **Q1..Qn seguem a ordem de exibição** (topo → base, esquerda →
  direita), não a ordem dos registros na WPD: neste exemplo Q1 = ornamento,
  Q2 = "11", Q3 = "The Seaside C", Q4 = "ity of Bodhum", Q5 = "Day". O índice
  do backend continua intacto para gravar os edits.
- **Bordas:** o retângulo é travado em `0..1`; propostas que saem da textura
  ou colidem com outro quad são recusadas, com aviso e o botão Aplicar
  desabilitado até resolver.
- A caixa `pos.xy` é reescalada na mesma proporção da mudança UV para não
  distorcer o glifo (o centro é preservado). O segundo canvas mostra essas
  caixas e a distância entre os pedaços.

### Container com várias texturas

Alguns `.xfv` têm mais de um registro `vtex` com dimensões diferentes. O
`ac_eark_011`, por exemplo, tem 10 registros: `vee767e3abaeba6` (512×256),
`v6cbdfa7079be8b` (512×512), 6 `vanm` (10 quads) e 1 `veff`. Cada `vanm`
carrega, no offset relativo `0xFC`, o hash do `vtex` que ele amostra (seguido
de `vtex` em `0x10C`) — foi assim que os 10 quads ficaram separados em 7 para
a textura 512×512 e 3 para a 512×256.

O parser e o diálogo tratam isso agora:

- `VanmQuad.TextureName` guarda o hash lido de cada `vanm`;
- `ImageQuads` devolve `textures[]`, um grupo por `vtex`, com dimensões, PNG e
  os índices dos quads daquele grupo;
- a UI mostra um botão por textura (`hash · WxH · Nq`), abre já na textura do
  entry clicado e desenha/colisiona **apenas** os quads do grupo ativo.

Antes disso o serviço usava a primeira `vtex` para tudo — o que misturava UVs
de texturas diferentes e gerava colisões falsas. Texturas sem nenhum quad não
têm PNG decodificado pelo backend (evita payload enorme em containers com
dezenas de `vtex`).

### Limitação: não é possível adicionar um retângulo novo

**A ferramenta se limita a mover e redimensionar os quads existentes.**
Não há como acrescentar um 3º retângulo ao local, nem criar um 6º quad, e
**reaproveitar um quad de outro elemento não é uma solução**.

Por que não dá para criar:

- um quad novo dentro de um `vanm` existente exige reconstruir a malha
  `vmdl`: acrescentar 4 vértices (112 B), estender o buffer de índices,
  atualizar contadores de vértices/índices, recalcular os offsets/tamanhos da
  tabela de seções (em `0xCC`–`0xF0`) e o tamanho do registro na WPD;
- um `vanm` novo exige, além disso, um nó `DrawResource` no `veff` apontando
  para um hash novo;
- a comparação entre `line01_us` (1 quad, 5.304 B) e `locname_us` (2 quads,
  5.732 B) mostra +428 B distribuídos nessa estrutura — não é um patch de
  bytes, é uma reconstrução de modelo;
- não há como validar o resultado dentro do jogo aqui: uma reconstrução errada
  corrompe a malha.

Por que **reusar não serve**:

- cada `vanm` está ligado no `veff` a um nó de animação/transformação/cor
  próprio. Repontar os UVs de um quad de outro elemento não muda esse vínculo:
  a nova linha de texto herdaria a animação do elemento de origem e o
  resultado fica visualmente errado;
- é o caso do 6º quad da versão japonesa. Ele não é um quad do local: é o
  **segundo kanji do nome do dia**, com seu próprio modelo
  (`v184be5d868cc95`) e seu próprio nó no `veff` (confirmado em 0xC120).
  Buscar esse modelo para uma linha do local traria a animação do dia junto;
- o mesmo vale para o ornamento `line01_us`: embora apareça 4 vezes no
  `veff`, ele pertence ao objeto decorativo do topo, não ao texto do local.

### Onde o ganho de espaço vem

A única forma segura é **realocar os retângulos que já existem e aumentar
sua largura/altura** — exatamente o que o japonês fez ao mover o "Day" de
x 302–511 / y 196–254 para x 409–468 / y 76–135, liberando o canto inferior
direito. No editor:

1. arraste **“11”** e **“Day”** para abrir a faixa necessária;
2. aumente a largura/altura dos quads do `locname` dentro da área liberada;
3. a detecção de colisão impede que eles invadam uns aos outros.

Tudo isso é feito só com UV/`pos`, sem tocar na animação do `veff`.

**Se ainda não couber, a tradução precisa ser ajustada** (texto mais curto ou
outra redação). O arquivo não pode ser modificado além disso: não há quad
novo, nem modelo novo, nem troca de elemento — o conjunto de retângulos e suas
animações é fixo.

## Arquivos do projeto

```
docs/analysis/ev_bodm_010/
├── README.md                    este relatório
├── map.json                     dados completos (offsets, UV, pos, pixels)
├── survey.json                  levantamento dos 168 .xfv
├── scripts/map_quads.py         extrai os quads e gera os recortes
├── scripts/survey_xfv.py        varredura de compatibilidade
├── scripts/survey_summary.py    resumo compacto da varredura
├── viewer/                      visualizador/editador (abrir no navegador)
│   ├── index.html               ferramenta standalone, sem dependências
│   ├── example.xfv              exemplo ev_bodm_010
│   ├── map.json / overlay.png   dados do exemplo
│   └── README.md                modo de uso
└── crops/
    ├── 00_overlay_todos_os_quads.png
    ├── 00_folha_de_contato.png
    ├── 01_...line01...png
    ├── 02_...locname q0...png   "The Seaside C"
    ├── 03_...locname q1...png   "ity of Bodhum"
    ├── 04_...day02...png        "11"
    └── 05_...day01...png        "Day"
```
