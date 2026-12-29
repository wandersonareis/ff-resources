# YKD — telas de UI do FF13 (preview e edição de textos)

Documento do app FF13 (`apps/ff13`). O `ykd` não é uma imagem nem um script:
é a **definição 2D de uma tela de menu/HUD** — um grafo de blocos com
transformação, animações nomeadas e uma tabela de sprites.

O caso de uso principal no editor é **aumentar a largura das caixas de texto**
para a tradução caber. A interface do jogo não é refeita: só o campo de largura
da caixa é alterado.

## Como usar no app

1. Abra o app (`apps/ff13/bin/pulse.exe`).
2. Aba `FFXIII`: no grupo `Data`, em `Imagens`, abra `gui/resident` e selecione
   `system.win32.xgr` (ou `title0`, `review/…`).
3. Selecione um `.ykd` (ex.: `gr_btlpanel01.ykd`, `gr_mainmenu.ykd`).
4. O painel **Telas (YKD)** abre com o seletor de telas do mesmo container no
   topo (as 38 do `system`), o canvas 1280×720 e a lista de blocos.
5. As **caixas de texto** aparecem como retângulos tracejados com
   `largura×altura · fonte`. Clique em uma.
6. No card **Caixa de texto**, ajuste **Largura**, **Altura (0=auto)** e, em
   blocos tipo 5, **Fonte px**; clique **Aplicar**.
7. O container é gravado em
   `mods/<plataforma>/partN_<sigla>/<caminho do container>` (ex.:
   `mods/steam/part1_u/gui/resident/system.win32.xgr`; a sigla é a variante de
   áudio da imagem). O `data/` original não é alterado. O preview recarrega já
   com a largura nova.

O checkbox **wireframe** desenha os sprites só como contornos — útil para ver
o layout sem as texturas. O checkbox **pivô** alterna o uso do pivô no
posicionamento dos sprites (as caixas de texto sempre usam o pivô como
alinhamento).

A aba **Atlas** (ao lado de **Tela**) mostra cada atlas resolvido (agrupado por
textura) com todos os recortes editáveis `Fragment`/`Extra` desenhados nas
coordenadas reais, uma lista ordenada por Y→X e o editor do retângulo
selecionado (arrastar/alças/campos X/Y/L/A com clamp dentro da textura, zoom
até 500%). Aplicar em lote grava cada recurso alterado em `mods/` via
`ApplyYkdResourceSource` e recarrega. A área do retângulo é o recorte da área
útil do fragmento na textura; alterar X/Y/L/A não altera o tamanho/posição
exibidos.

O card **Caixa de texto** edita Largura, Altura (0 = automática) e, em blocos
tipo 5, o Tamanho da fonte em px (tipo 6 guarda um ID/estilo nesse campo, que
fica fixo). Tudo in-place no mesmo endpoint `ApplyYkdText`.

### Aba Animações

Ao lado de **Tela** e **Atlas**, a aba **Animações** lista os clipes lidos dos
blocos (`in`, `loop`, `loop_seek`, `out`, etc.) com os blocos que participam de
cada um. A edição segura mostra, por atlas, os **N recortes existentes** e as
**M ocorrências** de sprite, com as repetições (`#24 ×2`, `#25 ×2`, `#40 ×3`),
e permite trocar o `ResourceIndex` de uma ocorrência apenas para outro recurso
já existente da mesma atlas (`ApplyYkdResourceRef`, in-place). Não há criação
nem remoção de recursos; a reprodução dos keyframes ainda não é feita aqui.

### Tela Now Loading (part1/part2)

O `gr_now_loading.ykd` conhecido das parts 1 e 2 (`gui/resident/system*.win32.xgr`)
abre direto na aba **Now Loading**. A detecção é barata: primeiro confere
**caminho + nome do registro**; só então valida a assinatura estrutural
(58 blocos/33 recursos, duas camadas `btl_number02` com refs em `#24–#32/#40` e
`#52–#60`, recursos `nlfont` `#33–#38`). A versão do part3 (55/30, com blocos
de texto tipo 6 e sprites `loading`) não casa com a assinatura e continua no
editor genérico.

A tela dedicada aplica uma palavra às duas camadas de uma vez
(`ApplyYkdNowLoading`), usando os 9 recortes e as 13 posições existentes por
camada, recalcula X/Y dos blocos para o novo espaçamento (espaços não consomem
bloco), aceita somente glifos presentes na `btl_number02` (`A-Z 0-9 . % ! ? +`)
e recusa texto acima de 13 glifos ou que precise de mais recortes do que os 9
existentes (contando 1 transparente quando sobram posições). As camadas
pré-renderizadas em `nlfont` podem ser ocultadas/reexibidas pelo checkbox. Tudo
continua in-place, sem mudar offsets/tamanho do WPD, gravando só em `mods/`
(o `.xgr` editado e o `.imgb` pareado, copiado se ainda não existir em mods).

A sidebar de blocos é uma árvore agrupada pela cadeia `parent`, com rótulo
derivado dos dados (nome da textura + retângulo + dimensões, e a posição na
tela) — o `.ykd` não traz nomes semânticos nem o conteúdo dos textos. Os
checkboxes por item são a visibilidade (marcado exibe, desmarcado some) e o
checkbox **isolar** (3 estados) esconde tudo fora da subárvore da seleção,
depois tudo menos a seleção: o preview estático desenha todos os estados do
mesmo elemento (ativo/inativo/sombra) ao mesmo tempo.

### Recorte de sprites

Para sprites selecionados o card **Recorte do sprite** edita o retângulo
(`SourceX/Y/W/H`) que o jogo recorta da atlas — o equivalente 2D dos quads UV
de XFV/vanm, e a alavanca para texto traduzido que extrapola a célula
(original). O retângulo é validado contra a dimensão da textura resolvida e a
edição é in-place (campos de tamanho fixo).

### Limites da edição segura (in-place)

A edição segura do `.ykd` altera só bytes de tamanho fixo; não cria nem apaga
recursos e não muda o tamanho do registro no WPD (o `.xgr` alinha os registros
de 128 em 128 bytes):

- **retângulo**: `SourceX/Y/W/H` de um recurso `Fragment`/`Extra` existente;
- **vínculo**: `ResourceRef.ResourceIndex` de um bloco (4 bytes na cauda), que
  pode apontar para outro recurso **já existente** do arquivo — é o que
  permite redistribuir/“reordenar” os IDs entre posições que repetem letra.

O que a UI deve deixar explícito ao editar sprites/letras:

- **N recortes**: só existem N recursos editáveis na atlas/camada. Em
  `gr_now_loading.ykd` do part2, a `btl_number02` tem 18 = 2 camadas × 9
  recortes (8 letras + ponto);
- **M posições**: os blocos podem ter M ocorrências apontando para esses N
  recursos (no exemplo, 26 = 2 camadas × 13 posições);
- **repetições**: cada recurso aparece `×k` vezes conforme quantos blocos o
  referenciam (no exemplo, por camada: `#24 ×2`, `#25 ×2`, `#40 ×3`; na outra
  camada `#52 ×2`, `#53 ×2`, `#60 ×3`). Realocar `ResourceIndex` redistribui
  essas contagens entre as M posições, mas não cria um N+1º recorte: o total
  de recortes distintos continua limitado a N e a soma das ocorrências é M;
- **camadas**: `gr_now_loading` usa duas camadas da mesma palavra em
  `btl_number02` (blocos 23–35 e 37–49) e mais duas pré-renderizadas em
  `nlfont` (blocos 50–57, recursos `#33–#38` + fundo `#13`); as camadas
  precisam ser editadas em conjunto ou os recortes de `nlfont` levados para
  uma área transparente.

Criar/duplicar recursos (para ter retângulos independentes por ocorrência)
exigiria reescrever a cauda do YKD e reconstruir o container WPD com o
alinhamento de 128 bytes; fica fora do modo seguro in-place.

## Formato (o que o parser lê)

Tudo no `ykd` é **little endian** (o WPD que o contém é big endian).

```
header (16)
bloco de fundo (0x10)
tabela de blocos -> blocos
tabela de recursos -> recursos
```

### Header

| Offset | Campo |
|---|---|
| 0x00 | magic `"YKD_"` (`0x5F444B59`) |
| 0x04 | `Unknown1` (3 na maioria; 1 na UI de batalha) |
| 0x08 | 4 bytes desconhecidos (constantes por arquivo) |
| 0x0C | dummy (0) |

### Bloco

`Type`, `Index`, `AssociatedIndex` (= nó pai; `0xFFFFFFFF` = raiz),
`Unknown` (0), e **5 × Vector4** float32:

| Vetor | Uso |
|---|---|
| Scale | multiplica o tamanho do recurso |
| Rotation | radianos (X, Y, Z); π nos eixos X/Y vira flip |
| Position | posição em pixels (pai-relativa) |
| Pivot | ponto de rotação/escala/alinhamento |
| Extra | desconhecido (às vezes igual ao pivô) |

Tipos: `0` sprite (1 recurso), `1` grupo, `4` N sprites, `5/6` texto,
`2000/2001` tela/raiz. A cauda do tipo `0`/`4` liga o bloco aos recursos
(`word0` = `Resource.Index`).

### Texto (types 5/6)

A cauda de 48 bytes é:

```
(0,0,0,0)
(largura, altura, fonte, flags)
(cor1, cor2, cor3, modo)
```

- **largura** é o limite de caracteres da caixa — editável (com teto seguro);
- **altura** 0/negativa significa "calculada pela fonte" — editável em 0..720;
- **fonte** é o tamanho (type 5, editável em 4..128 px) ou um id/estilo
  (type 6, fixo);
- **flags** ∈ {0,1,4,5}: modo de exibição/alinhamento (não decodificado bit a
  bit; uma eventual rolagem automática estaria aqui);
- **posição** vem do bloco (`Position` + `Pivot`), não da cauda.

### Recurso (sprite)

`Type`, `Index`, `Dummy2`, `Dummy3`, `Name[16]`, viewport:

- `Fragment` (0): `srcX, srcY, srcW, srcH, viewW, viewH, flags, unk5, 4 cores`;
- `Empty` (1): placeholder;
- `Full` (3): 4 floats, view, 4 cores, 2 ints;
- `Extra` (5): Fragment + 16 bytes.

O tamanho final é `view × Scale`. `Name` casa com uma textura `txbh/vtex` do
mesmo container; quando não existe, o backend procura no índice global de
`gui/**/*.win32.xgr` da part.

## Limite de largura (segurança)

O teto é calculado a partir da largura **original em `data/`** (não do mod já
salvo):

```
máx = min( max(original × 2, original + 64), 1280 − posição_esquerda_na_tela )
```

- `original × 2` = até dobrar; `original + 64` cobre caixas pequenas;
- `1280 − esquerda` impede a caixa de passar da borda direita;
- salvar de novo **não aumenta** o teto (a base é sempre o pristine);
- a UI mostra `original`, `atual` e `máx.`; o backend recusa valores fora do
  intervalo.

Isso limita o crescimento, mas **não conhece a moldura do painel**: se a caixa
crescer além do painel do menu, o texto pode desenhar fora dele. O preview
mostra o retângulo e o painel, então dá para conferir antes de injetar.

## Gravação e integridade

- Os campos de texto (**largura**, **altura** e **fonte** em blocos tipo 5) e o
  **retângulo de corte** (sprite) e o **vínculo de ref** (bloco sprite) são
  alterados in-place — campos de tamanho fixo (4 bytes cada).
- Offsets e tamanhos do WPD **não mudam**; o container inteiro é regravado em
  `mods/<plataforma>/partN_<sigla>/<caminho>` (a variante de áudio da imagem;
  o neutro é somente leitura de legado) e o registro é reparseado antes da
  gravação.
- O `data/` original permanece intacto. Ao salvar o `.xgr` editado em `mods/`,
  o `.imgb` pareado também é copiado para `mods/` no mesmo caminho, mesmo sem
  alteração de pixels: o jogo lê o container pela dupla `xgr+imgb` e precisa
  do par presente. Se já existir um `.imgb` em `mods/` (ex.: textura editada
  pelo usuário), ele é preservado.
- O formato não permite **apagar** recursos do `.ykd`: a tabela de recursos usa
  offsets absolutos e os blocos referenciam por `Index`; só edição in-place é
  segura.
- Reverter: use **descartar**/**restaurar original** + **Aplicar** na caixa de
  texto (ou `restaurar` no recorte/atlas) para voltar aos valores pristine, ou
  apague o container em `mods/<plataforma>/partN_<sigla>/...`.

## Limitações atuais

- O **conteúdo** dos textos e a **rolagem automática** não estão no `.ykd`; o
  texto em si vem do sistema de mensagens do jogo. O painel desenha
  placeholders.
- Para texto, são editáveis **largura** (com teto seguro), **altura** (0 =
  automática, até 720) e, em blocos tipo 5, **fonte** (4..128 px); flags,
  cores, posição e pivô ficam como no arquivo. Em blocos tipo 6 o campo de
  fonte é ID/estilo e não é editável. Para sprite, o retângulo de corte e o
  vínculo de ref (aba Animações) são editáveis.
- As animações `in/loop/out` são lidas pelo parser; a aba Animações lista os
  clipes e permite edição segura de ocorrências, mas o preview ainda é estático
  (transform base, sem reproduzir keyframes).
- O fundo 3D/cena externo ao YKD não é renderizado; só a camada 2D.
- O preview foca no conjunto `.win32.xgr` + texturas `txbh/vtex`. `.grs`/DDS
  ainda não entram no pipeline de imagem do YKD.
- A primeira abertura de um YKD por part monta o índice de texturas de GUI
  (alguns segundos); depois fica em cache.

## Onde está no código

| Camada | Arquivo |
|---|---|
| Parser | `internal/families/white/codecs/ykd/ykd.go` |
| DTO | `internal/families/white/profile/common/ykd.go` |
| Serviço (preview, texturas, edição, teto) | `internal/families/white/service/images/ykd.go` |
| Marcação do registro na árvore | `internal/families/white/service/core/image_core.go` |
| Painel | `apps/ff13/frontend/src/components/entry-view/ykd-panel/index.tsx` |
| Aba Atlas | `apps/ff13/frontend/src/components/entry-view/ykd-panel/atlas/` |
| Aba Animações | `apps/ff13/frontend/src/components/entry-view/ykd-panel/ykd-animations-view.tsx` |
| Tela Now Loading | `apps/ff13/frontend/src/components/entry-view/ykd-panel/now-loading-panel.tsx` |
| Store/kind/tree | `apps/ff13/frontend/src/components/entry-view/entry-view-store.ts` |
| Contrato compartilhado | `frontend/shared/src/dto.ts`, `api/GameApi.ts`, `app/tree-data.ts` |

Testes: `go test ./internal/families/white/...` e, no frontend do app,
`bun run test` (dentro de `apps/ff13/frontend`).
