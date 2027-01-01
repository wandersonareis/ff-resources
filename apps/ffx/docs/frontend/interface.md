# Interface (frontend)

Guia de uso da interface do Spira (app FFX): o que cada tela faz, onde as
ações vivem e como o trabalho flui do arquivo original até o binário em
`mods/`.

A UI é um frontend **React 19 + Vite + Tailwind 4** renderizado em WebView
nativo pelo Wails v3. Componentes, diálogos e telas comuns vivem no pacote
`@ff-resources/ui` (`frontend/shared`); a comunicação com o Go usa os bindings
gerados pelo Wails (`frontend/bindings`). As janelas filhas são abertas em
`/w/#<nome>` e montadas pelo host de janelas (`WindowHost`); a janela
principal é o editor.

As janelas filhas (título mostrado na barra da janela) são:

| Hash | Título | Conteúdo |
|---|---|---|
| `/w/#config` | `Configurações` | o formulário de configuração |
| `/w/#convert` | `Conversor de artefatos` | conversor em lote |
| `/w/#separate` | `Separar artefato` | separar `_all` |
| `/w/#join` | `Unir artefatos` | unir em `_all` |
| `/w/#populate` | `Popular dados` | popular a árvore pristine |
| `/w/#image-extract` | `Extrair imagens` | extração apontada de imagens |
| `/w/#image-import` | `Importar imagens` | importação apontada de `.dds` |
| `/w/#text-export` | `Exportar texto` | exportação apontada de texto |
| `/w/#text-import` | `Importar texto` | importação apontada de binário+texto ou pasta |
| `/w/#multi-export` | `Exportar multi-escopo` | exportação versões × plataformas |
| `/w/#multi-import` | `Importar multi-escopo` | importação multi-escopo |
| `/w/#logs` | `Logs` | painel de logs da sessão |

O corpo de cada janela é carregado sob demanda (lazy, com `Suspense` de
fallback vazio); um hash desconhecido ou ausente fecha a janela em vez de
deixar uma janela órfã.

## Visão geral da tela

```
+----------------------------------------------------------------------+
| Cabeçalho: título + plataforma | tema · configurações · formato ·    |
|            idiomas · Logs                                            |
+----------------------------------------------------------------------+
| Abas: FFX | FFX Eternal Calm | FFX-2 | FFX-2 Last Mission            |
|                          [Empacotar PSARC] [Exportar ▾] [Importar ▾] |
+-------------------+--------------------------------------------------+
| Conteúdo          |  Barra da tabela: tipo · arquivo, progresso,     |
| (árvore de        |  buscar no arquivo e Salvar                      |
| arquivos)         |  [Barra de busca no arquivo, Ctrl+F]             |
|                   |  Tabela de entradas OU painel de imagem          |
+-------------------+--------------------------------------------------+
| Rodapé: setas · progresso do arquivo · avisos                       |
+----------------------------------------------------------------------+
```

O layout é persistido entre sessões (largura da árvore e largura da coluna de
informações do painel de imagens). A visibilidade da coluna de informações da
imagem é uma preferência só da sessão.

## Cabeçalho e linha de abas

No topo, à esquerda, o título **FINAL FANTASY X and X-2 HD Remaster Resources
Editor** e o badge da plataforma ativa, com tooltip:

- `Steam` — `Plataforma Steam/PC (DX11/.vbf)`
- `PS3` — `Plataforma PS3 (GCM/PSARC)`
- `PS4` — `Plataforma PS4 (GNM/PSARC multi-parte)`
- `Switch` — `Plataforma Nintendo Switch (NVN/.vbf do romfs)`

À direita ficam:

- **Alternar tema** (claro/escuro; o tema inicial é escuro);
- **Configurações** (`Ctrl+,`) — abre o diálogo (ou a janela `/w/#config`);
- **Formato** — seletor do formato de exportação usado por todas as
  exportações: `JSON`, `Strings`, `CSV`, `XLSX (Excel)` e `PO (gettext)`.
  A escolha fica salva em `localStorage` (`ffx.export-format`); o padrão é
  JSON. `Ctrl+Alt+F` alterna rapidamente entre JSON e Strings;
- **Idiomas** — seletor dos idiomas de referência exportados: o default `us`
  sai sempre (sem checkbox) e os extras (`ch`, `de`, `fr`, `it`, `jp`, `kr`,
  `sp`) vêm de `ListLanguages`; a escolha fica em `localStorage`
  (`ffx.export-langs`). Sem preferência salva, todos os extras ficam marcados;
- **Logs** — checkbox com tooltip `Logs de operações`: liga/desliga a janela
  (desktop) ou o drawer lateral (modo web) de logs.

A linha seguinte traz as **abas de versão** e, à direita, **Empacotar PSARC**
(só em PS3/PS4) e os menus **Exportar** / **Importar** da aba ativa.

## Abas de versão

As quatro versões do jogo têm cada uma a sua árvore, tipos de texto e imagens:

| Aba | Tecla | Tipos de texto |
|---|---|---|
| `FFX` | `Ctrl+1` | Eventos, Sistema, Dicionário, Loc Kit, Painel de ajuda, Textos de batalha, Cloud, Texto menu principal |
| `FFX Eternal Calm` | `Ctrl+2` | Eventos |
| `FFX-2` | `Ctrl+3` | Eventos, Sistema, Dicionário, Loc Kit, Textos de batalha, Cloud, Tutorial |
| `FFX-2 Last Mission` | `Ctrl+4` | Eventos, Sistema |

O tipo **Imagens** existe nas abas FFX e FFX-2 e é carregado por demanda: a
lista de texturas só é montada quando a raiz de imagens é aberta. Trocar de
aba recarrega a árvore daquela versão (o carregamento das demais é
pré-aquecido em segundo plano). Eternal Calm divide a árvore do FFX e Last
Mission a do FFX-2; essas abas não têm container `.vbf` próprio.

## Árvore de conteúdo (esquerda)

O painel **Conteúdo** tem o botão de recarregar (recarga a frio: relê a árvore,
invalida resultados de busca e limpa as marcações da versão) e o gatilho da
busca (`Ctrl+K`). A árvore mostra até dois grupos:

1. **Containers** — `Containers .vbf` no Steam/Switch, ou
   `PSARC (<arquivo>[, N partes])` em PS3/PS4; é a árvore virtual lida do
   container aberto (diretórios e arquivos). Quando não há container
   configurado, aparece o aviso correspondente (`Nenhum container .vbf` /
   `Nenhum PSARC ativo`) com o botão **Abrir Configurações**; com caminho
   configurado mas sem arquivo, uma linha explica o que falta. Só o
   **container** é somente leitura: entradas de texto do `.vbf`/PSARC (os
   mesmos tipos de texto da árvore de `data/`) abrem no editor e o **Salvar
   grava em `mods/`** (nunca no container e sem inserção direta); o PSARC é
   reempacotado à parte em **Empacotar PSARC**.
2. **Arquivos de `data/<plataforma>`** — a árvore local extraída, por tipo
   (Eventos, Sistema, Dicionário, Loc Kit, Painel de ajuda, Textos de batalha,
   Cloud, Tutorial, Texto menu principal, Imagens), com grupos e arquivos.
   Só aparece quando existe conteúdo local.

Interações:

- **Selecionar** um nó de texto abre a tabela; um nó de imagem abre o painel
  de textura. Nós de imagem só carregam o inventário quando a raiz é aberta.
- **Checkbox** — na árvore de `data/`: folha marca uma entrada, grupo marca os
  filhos e a raiz do tipo marca o **tipo inteiro** (exportação bulk com prefixo
  `tree_`); os três estados são exibidos. No navegador de container, o checkbox
  marca caminhos para extração (binários e imagens). As marcações não persistem
  entre recargas.
- **Menu de contexto** (`EntryActionsMenu`, o mesmo na árvore e no painel de
  imagem):
  - nó de texto: **Exportar** (exporta os marcados da árvore, ou o nó clicado
    se nada estiver marcado) e **Abrir até o arquivo** (revela no Explorer);
  - nó de imagem: **Exportar**, **Abrir até o arquivo**, **Replicar para N
    cópia(s)** (quando há cópias idênticas), **Deletar** e, com várias imagens
    marcadas, **Deletar N imagens selecionadas**;
  - nó de container `.vbf`: **Extrair binário em data/**, **Extrair para…**,
    **Extrair imagens (.dds + .png)**, **Extrair imagens para…** e **Extrair
    texto (<formato ativo>)**; o PSARC é somente leitura e não oferece extração
    de binário.
- **Extrair binário** do `.vbf` abre a confirmação `Confirmar extração`, que
  mostra o destino e o total a extrair preservando os caminhos relativos do
  container; a extração vai para `data/` ou para a pasta escolhida.
- **Teclado**: `↑`/`↓` movem o foco entre os nós visíveis; `Enter` abre/alterna
  o nó (folha abre o arquivo; grupo/raiz expande ou recolhe); `→` numa folha
  abre o arquivo e leva o foco à tabela; `Delete` apaga as imagens marcadas (ou
  a imagem selecionada) com confirmação.

### Busca (`Ctrl+K`)

O modal de busca (estilo DocSearch, título acessível `Buscar nome ou texto` e
campo `Buscar nome de arquivo ou texto (us)…`) é o único lugar com busca de
conteúdo; a árvore não é filtrada.

- Digite a partir de **2 caracteres**; a consulta ao backend sai 600 ms depois
  da última tecla ou imediatamente com `Enter`/lupa.
- Os resultados vêm em hierarquia: o **arquivo** como cabeçalho e, tabulados
  abaixo, as **linhas com correspondência**. Clicar na linha abre o arquivo e
  foca exatamente aquela linha; clicar no cabeçalho abre o arquivo com a
  primeira ocorrência focada. Também há resultados por nome de arquivo.
- O status mostra `Buscando conteúdo…`, contagens (`N row(s) em M arquivo(s)`,
  aviso de truncamento `mostrando os primeiros K`), `N arquivo(s) por nome` ou
  `Nenhum resultado.`/`Digite para buscar (conteúdo a partir de 2 caracteres).`.
- Termo e resultados ficam guardados por versão: reabrir o modal (inclusive
  depois de trocar de aba) mostra o último estado. Salvar, importar ou
  recarregar invalida os resultados.

## Tabela de entradas (centro)

Acima da tabela, a **barra da tabela** mostra `{Tipo} · {arquivo}`, o badge de
progresso `N/M linhas traduzidas (P%)` (verde quando completo; oculto em telas
estreitas), o botão de busca no arquivo (`Ctrl+F`) e **Salvar** (`Ctrl+S`),
habilitado só quando há rascunho pendente; durante a gravação o texto vira
`Salvando…`.

As colunas são: `#` (índice técnico; no Loc Kit, a numeração própria por grupo
`game`/`utf8`), `Nome` (só em Sistema) ou `Tipo` (só em Loc Kit, com o rótulo
`Jogo`/`UTF-8`), `Original` e `Traduzido`. O Original vem do lado externo
(`data/` ou `.vbf`) e, num binário `.vbf` de idioma não-`us`, mostra o texto
daquele idioma. Acima da célula Traduzido, quando a row tem chave `gtk1` (v4),
aparece o badge `TextKeyBadge` com a forma curta e a chave completa no
tooltip.

### Marcadores e ações na tabela

| Marcador | Significado |
|---|---|
| Célula em **azul** | texto **repetido** (ref): o texto vive na def; ver [Refs em azul](#refs-em-azul-textos-repetidos) |
| Faixa visual de **editada** | linha com rascunho pendente de Salvar |
| **—** vermelho | linha inexistente no original ou na tradução (conforme a coluna) |
| Ícone de ramificação (`GitBranch`) | `Editar como divergência nesta cópia` numa ref |
| Ícone de reverter (`RotateCcw`) | volta a linha ao original (se for cópia, volta a convergir com a def) |
| Lixeira (`Trash2`) | exclui a linha órfã (existe só em `mods/`); aviso destrutivo |

- **Clicar na célula Traduzido** (ou `Enter` na linha) abre o
  [diálogo de tradução](#diálogo-de-tradução); a edição acontece no editor do
  diálogo, não há input inline na célula. Em célula de ref (azul), o clique/`Enter`
  abre o editor **na def**.
- **Reverter** aparece no hover quando a linha exibe algo diferente do
  original; a ação descarta o rascunho da linha (e, se a linha era cópia
  divergente, volta a convergir com a def).
- **Excluir linha órfã** abre o diálogo `Excluir linha órfã?` (índice, campo e
  texto completo; `Cancelar` / `Excluir linha`); confirmar marca a exclusão no
  rascunho e a linha some da tabela.
- **Setas** `↑`/`↓` navegam entre linhas; `←` devolve o foco para a árvore;
  `→` vindo da árvore foca a primeira linha.
- Arquivo em carga mostra o progresso da leitura; arquivo sem nenhuma linha
  traduzível mostra o aviso correspondente.

### Refs em azul (textos repetidos)

Muitos textos se repetem em pontos diferentes do jogo. O app deduplica: a
**definição** (def) fica em um ponto e as outras ocorrências viram
**referência** (ref). A célula da ref aparece em azul e mostra o texto atual da
def (inclusive rascunho não salvo):

- tooltip `Repetição de: {original}` (ou `Repetição (dedup): o texto vive na
  def de outro ponto` quando a def ainda não tem tradução);
- clicar/`Enter` abre o editor **na def** — a edição vale para o texto inteiro
  e é gravada na def; a propagação às cópias acontece no **Salvar** (o backend
  grava a tradução deduplicada em todos os pontos);
- a ref continua visível na tabela (nada é ocultado).

### Tradução divergente em cópia

Para dar um texto diferente a uma ocorrência específica, a cópia pode ser
**desvinculada** da def (divergência):

1. No hover da célula azul, clicar no ícone de ramificação (`GitBranch`,
   tooltip `Editar como divergência nesta cópia`) abre o diálogo já com a
   opção marcada; ou
2. abrir o editor pela célula azul e marcar manualmente o checkbox
   **Salvar como divergência nesta cópia** (`A edição fica só nesta cópia; as
   demais continuam ligadas à definição.`);
3. salvar.

A célula perde o azul e passa a se comportar como texto próprio; editar a def
não altera mais a cópia (e vice-versa). **Reverter** numa divergência
reconverge com a def. O checkbox só aparece quando a linha é cópia.

### Busca no arquivo (`Ctrl+F`)

O botão de busca na barra da tabela (ou `Ctrl+F`) abre uma barra de busca local
(estilo VSCode) logo abaixo da barra da tabela, só em arquivos de texto:

- campo `Buscar neste arquivo…`; digitar já destaca e salta para o primeiro
  match (todos os matches ganham destaque na tabela);
- contador `N/M` (ou `0/0`); botões `Aa` (diferenciar maiúsculas), palavra
  inteira, match anterior, próximo match e fechar (`Esc`);
- `Enter` = próximo match; `Shift+Enter` = anterior; `Esc` fecha e devolve o
  foco à linha destacada;
- o chevron abre a linha de substituição: `Substituir por…`, `Substituir` (troca
  o match ativo e segue) e `Substituir todos`.

## Barra de status (rodapé)

Três faixas:

- **Esquerda** — dicas das setas de navegação (`↑` `↓` `→` `←`), com tooltip
  do que cada uma faz na árvore/tabela;
- **Centro** — progresso do arquivo aberto:
  `{rótulo da entrada}: N/M linhas traduzidas (P%)`; clicar abre um alerta com
  o detalhe: `{Tipo} · {rótulo}`, `N de M linhas comparáveis traduzidas (P%).`
  e a explicação de que a contagem é fixa na abertura, linhas sem original de
  `data/` ficam fora e repetições linkadas (dedup) não contam (o texto vive na
  def). A contagem é fixa na abertura do arquivo;
- **Direita** — avisos do backend (`StatusWarning`). Com mais de um aviso, eles
  rotacionam a cada 3 segundos; clicar abre o alerta com o texto completo (e,
  quando houver, detalhe de linhas no binário atual × no original de `data/` e
  as rows `Só na tradução:` / `Só no original:`). O **X** do alerta (`Fechar e
  descartar aviso`) descarta o aviso pelo resto da sessão.

## Diálogo de tradução

Aberto por `Enter` na linha ou clique na célula Traduzido (o editor completo
está em [editor-de-texto.md](editor-de-texto.md)). O diálogo mostra:

- título `Linha #{índice}` + ` · {nome}` (quando há campo) e o badge da chave
  `gtk1` (`TextKeyBadge`); botões **Anterior** / **Próxima** (desabilitados nas
  pontas; a navegação percorre o arquivo aberto);
- descrição `Este editor salva apenas o rascunho; o botão Salvar do app grava no
  binário.`;
- checkbox **Salvar como divergência nesta cópia** quando a linha é cópia (ver
  acima);
- **Referências** — os textos da linha nos outros idiomas (nome e código, ex.:
  `Japonês (jp)`), com `—` quando ausente. No hover da área aparece o botão de
  copiar: `Copiar referências como texto (sem tags nem formatação)` — leva ao
  clipboard o texto puro com cabeçalho `Nome (código)` e quebras preservadas
  (toasts `Referências copiadas como texto.` / `Não foi possível copiar as
  referências.`);
- rótulo `Tradução (us) — rascunho até salvar em binário`, com os botões
  **Promover tradução** (no FFX fica desabilitado: `A fonte não é editável neste
  contexto`, pois o app edita um único slot `us`) e **Copiar source → target**
  (`Preenche a célula target com o texto source (não salva)`);
- o editor TipTap com a toolbar de formatação (ver editor-de-texto.md);
- o **gate de tags**: se a edição removeu uma tag protegida (`N tag(ns)
  protegida(s) removida(s)` + lista e `Restaurar`) ou deixou um `{` aberto
  (`Trecho de tag aberto` + `Remover trecho`), o Salvar/navegar fica bloqueado
  até `Restaurar`/`Remover trecho` ou `Voltar`;
- rodapé com a dica `←` `→` `entre linhas`, **Cancelar** (descarta o rascunho) e
  **Salvar** (habilitado só quando o texto mudou; grava o rascunho). `Esc`
  fecha; `←`/`→` navegam entre linhas aplicando o rascunho. O binário só muda
  com o **Salvar** global (`Ctrl+S`).

## Exportar / Importar

Na linha das abas, ao lado de **Empacotar PSARC**:

### Exportar

O menu **Exportar** usa o formato do seletor do header e o filtro de idiomas:

- **Exportar** (`todos os tipos`) — exporta cada tipo por inteiro num arquivo
  em `<mods>/exports`, com os nomes canônicos (ex.:
  `events_all_localizations_US_BR_ffx_ps3.json`). A operação é um lote com um
  passo por tipo no modal de progresso, terminando com o resumo dos arquivos e
  o destino;
- **Escopo** — checkboxes dos tipos que entram na exportação (Eventos, Sistema,
  Dicionário, Loc Kit, Painel de ajuda, Textos de batalha, Cloud, Tutorial,
  Texto menu principal, conforme a aba);
- **Exportar seleção** (`tipos marcados`) — exporta só os tipos marcados no
  Escopo. Se nada estiver marcado, aparece o toast `Nada para exportar — marque
  um tipo no escopo.`.

O botão **Exportar** exporta por escopo de **tipo**; a seleção individual de
itens da árvore é usada pelo **Exportar** do menu de contexto (marcados de
qualquer tipo; imagens vão para extração em lote). Quando a raiz de um tipo foi
marcada (tipo inteiro), o contexto exporta o artefato bulk único com prefixo
`tree_`.

CSV, XLSX e PO usam os mesmos nomes canônicos com outra extensão; a pasta é a
configurada em **Artefatos de exportação (texto)** (padrão `<mods>/exports`).
Detalhes de formato, dedup e nomes em
[JSON / Strings](../formatos/exportacao-json-strings.md),
[CSV / XLSX](../formatos/exportacao-csv-xlsx.md) e
[PO](../formatos/exportacao-po.md).

### Importar

O menu **Importar** tem o escopo de importação em lote (checkboxes **Tipos**,
independentes do escopo de exportação) e duas vias:

- **Importar** (`mods/translated`) — importa em lote os artefatos de
  `translated/text` da pasta de traduções. Antes abre o diálogo `Importar
  textos de mods/translated`: mostra o seletor de formato (os formatos
  detectados; um único formato é marcado sozinho), os tipos, o par
  `US → BR`, arquivos/entradas/textos alterados, arquivos fora do par, raiz da
  pasta, e blocos de `Arquivo(s) pulado(s)`/`Aviso(s)` com botão **Copiar**.
  Confirmar (`Importar`) aplica e mostra o resultado `Importar textos de
  mods/translated` (`Importado: N texto(s) alterado(s) em M arquivo(s).`), com
  as seções de pulados/ignorados;
- **Importar de…** (`arquivo`) — escolhe um `.json`, `.strings`, `.csv`, `.xlsx`
  ou `.po`, lê o arquivo e abre o resumo **Importar textos** antes de aplicar.

Enquanto a operação roda, o `ImportLoadingDialog` bloqueia com um título e
detalhe (`Lendo o arquivo de importação…`, `Preparando o resumo do import.` /
`Importando…`, `Gravando o binário em mods/.`; no lote, `Lendo mods/translated…`,
`Detectando os formatos dos artefatos.`, `Lendo os artefatos <FORMATO>…`,
`Importando os textos…`, `Gravando os binários em mods/ — não feche o app.`).

O diálogo **Importar textos** (resumo) mostra:

- descrição `Confira o resumo antes de aplicar. Somente o texto em inglês
  ("us") é importado; o formato não aceita entradas novas.`;
- badges do formato, tipo e versão do jogo, contagem de entradas, índices,
  textos alterados e idiomas, e o caminho do arquivo;
- aviso de versão do artefato: `v4 · gtk1` (identidade lógica, não posicional)
  ou `Artefato legado vN` (caminho de compatibilidade pela `SourceKey`,
  regravado em v4 com identidade `gtk1`);
- botão **Detalhes do resumo** (pulsa quando há rows/entradas fora do
  import; badge com a contagem);
- aviso `Ao confirmar, o texto importado será salvo em binário em mods/ e
  recarregado dali nas próximas sessões (continuidade da tradução).`;
- blocos de `Entradas ignoradas (N)` (entradas com erro são ignoradas e o resto
  importa) e `Importação bloqueada (N)` (bloqueadores globais desabilitam o
  botão);
- tabela por entrada: `Entrada`, `Índices`, `Store`, `Alterados`, `Ignoradas`,
  `Erro`; e as barras de `Limite binário` (bytes usados/limite por binário);
- rodapé **Cancelar** / **Importar** (`Importando…`).

**Detalhes do resumo** (`ImportSummaryDetailsDialog`) lista as **rows
ignoradas** (tabela `Entrada`, `Índice`, `Hash`, `Motivo`, `Texto` — origem não
encontrada, tag de controle divergente ou chave ausente) e as **entradas
ignoradas**, com a nota de que nada ali bloqueia a importação.

Ao concluir, o app mostra o resultado `Importar textos`:
`Importação concluída — N texto(s) atualizado(s) e salvos em binário (mods/).`
(sufixo com entradas/rows ignoradas quando houver) e as seções de avisos; o
evento `ImportDone` recarrega a árvore/tabela da aba preservando rascunhos.

### Exportar multi-escopo (`/w/#multi-export`)

A janela filha **Exportar multi-escopo** (menu `Texto ▸ Exportar
multi-escopo…`) exporta a mesma árvore de texto em várias versões ×
plataformas, gravando um artefato por tipo em `<mods>/exports`:

- **Versões** (`ChipToggleGroup`) — FFX, FFX Eternal Calm, FFX-2, FFX-2 Last
  Mission; início com a versão ativa;
- **Plataformas** - `Steam`, `PS3`, `PS4`, `NSW`; início com a plataforma ativa
  disponível. Plataforma sem jogo ou dados válidos fica desativada, com o
  motivo no title (`status.reason || 'Sem jogo ou dados válidos.'`) e a dica
  `Plataformas sem jogo ou dados válidos ficam desativadas.`; o item de menu só
  fica habilitado quando a plataforma ativa tem fonte validada (árvore
  `ffx_ps2/` não vazia ou containers VBF/PSARC legíveis; pasta do `FFX.exe`
  detectado como fallback de `data/steam` vazia) — app limpo com Steam
  detectada mantém ativo, console sem dump/data desativa com o motivo;
- **Exportar** fica desabilitado enquanto a disponibilidade carrega ou quando
  falta versão/plataforma selecionada;
- **Formato** — JSON, Strings, CSV, XLSX (Excel), PO (gettext);
- **Idiomas** — o mesmo seletor do header;
- **Dedupe de conteúdo** — checkbox (marcado por padrão); o dedupe de
  plataforma (`common`) é sempre aplicado;
- **ajuda** — botão de interrogação com popover explicando que a saída vai
  para `mods/exports`, que a seleção inteira sai no mesmo artefato por tipo e
  que o FFX não tem seleção de áudio;
- erro `Marque ao menos uma versão e uma plataforma para exportar.` quando
  faltar seleção;
- durante a execução, o painel de progresso do multi-export acompanha os
  passos;
- o **Resultado** mostra os chips `Arquivos`, `Rows`, `Comuns`, `Específicas`,
  `Content-only`, `Divergências`, `Pulados`, a lista de arquivos gerados, os
  `warnings` e, por escopo, `versão/plataforma: erro ou motivo`;
- rodapé `{N} versão(ões) × {M} plataforma(s)` com **Fechar** e **Exportar**.

O nome de saída carrega os qualificadores das versões e o segmento das
plataformas selecionadas (ex.:
`events_all_localizations_US_BR_ffx_ffx2_steam-ps3.json`), sem o token
"multi"; no metadata, `platform` é a plataforma única ou `multi`.

### Importar multi-escopo (`/w/#multi-import`)

A janela **Importar multi-escopo** (menu `Texto ▸ Importar multi-escopo
(translated/text)…`) é a contraparte do export multi-escopo e
independe da aba/versão/plataforma ativa:

- lê os artefatos de `<TranslateLocation>/text` (padrão `<mods>/translated/text`;
  a pasta é criada ao abrir a tela); o import normal (lote/arquivo) continua
  lendo a mesma pasta filtrando só a plataforma e a versão ativas;
- **Formato** (`ImportFormatSelector`): um formato por vez; o mais recente por
  `mtime` vem escolhido e o seletor mostra arquivos + data/hora;
- chips de **Plataformas** (`Steam`/`PS3`/`PS4`/`NSW`) e **Versões** (`FFX`,
  `FFX Eternal Calm`, `FFX-2`, `FFX-2 Last Mission`): só ativam os que existem
  nos artefatos v4 (`gtk1`); os ausentes ficam desativados;
- estado de carregamento (“Lendo artefatos multi-escopo…” / “Atualizando
  prévia…”) durante a leitura; o banner vermelho “Os binários das plataformas
  selecionadas serão sobrescritos sem aviso.” só aparece depois de carregar
  artefatos válidos (sem diálogo de confirmação);
- `Importar` aplica as plataformas × versões selecionadas numa passada, gravando
  cada plataforma em `<mods>/<segmento>/...` (raiz da plataforma preparada como
  no export multi), mostra o resultado por escopo e grava o log de ação próprio
  `logs/ffx-import-multi-<timestamp>.log` (resumo sempre; detalhes só com
  `VERBOSE_MODE=1`).

### Exportar texto apontado (`/w/#text-export`)

A janela **Exportar texto** (menu `Texto ▸ Exportar texto…`) é o fluxo avulso
apontado, independente da árvore:

- texto explicativo de que exporta cada binário apontado **ao lado dele**, com
  o nome do próprio binário + a extensão do formato escolhido, na gramática v4
  (`gtk1`), sem tocar na árvore do app;
- **Selecionar arquivos…** ou **Buscar em pasta…** (a pasta é varrida em todos
  os níveis; sem binários, avisa `Nenhum binário de texto encontrado em
  <pasta>.`);
- lista de arquivos com checkbox e tamanho formatado, contador
  `N de M arquivo(s)`, atalhos **Todos**/**Nenhum**; vazio: `Nenhum arquivo
  apontado ainda`;
- badge `v4 · gtk1`, seletor **Formato** (JSON, Strings, CSV, XLSX (Excel), PO
  (gettext)), checkbox **Dedupe** (marcado por padrão; tooltip `Dedupe ligado
  cria um único artefato com todos os textos, na pasta export/ dentro da pasta
  apontada.`);
- rodapé `N de M selecionado(s)` e botão **Exportar N arquivo(s)** (ou
  `Exportar texto`, desabilitado, sem seleção); ao concluir, o resultado lista
  os arquivos exportados e eventuais falhas;
- se o ambiente não suporta o fluxo, aparece `Não foi possível concluir` /
  `Exportar texto indisponível neste app.`.

### Importar texto (`/w/#text-import`)

A janela **Importar texto** (menu `Texto ▸ Importar texto…`) é o fluxo avulso
apontado, independente da aba/versão/plataforma ativa, e substitui o submenu
`Importar ▸ kind ▸ formato` do menu:

- aba **Arquivo**: botão inicial `Selecionar binário…` sempre aponta o binário
  primeiro (`.bin`/`.dcp`/`.sps2`/`.msb`); se houver texto compatível ao lado
  (mesmo nome-base + `.json/.strings/.csv/.xlsx/.po`) ele é carregado
  automaticamente; sem texto válido abre o seletor de texto. Campos editáveis
  `Binário` e `Arquivo de texto` com ícone de pasta para trocar o arquivo;
  reusar o botão inicial reseta a seleção anterior de texto;
- aba **Pasta**: aponta a pasta dos binários (varredura recursiva) e procura
  texto ao lado; só quando nenhum texto compatível é encontrado pede a pasta
  dos textos, casando pelo conteúdo (gtk1/metadata);
- resumo no padrão do import multi: badges `N binário(s)` × `M texto(s)` em
  verde quando iguais (`N > 0`), avisos/erros, listas limitadas de binários e
  textos, e **info** apenas informativa das versões/plataformas e da GTK casada
  do artefato (sem filtros; artefato legado v1–v3 avisado);
- `Importar` grava em `imported/` ao lado de cada binário apontado (original
  intacto) e abre o `OperationResult` compartilhado; se o ambiente não suporta
  o fluxo, aparece `Importar texto indisponível neste app.`.

### Separar / Unir artefatos (`/w/#separate` e `/w/#join`)

A janela compartilhada **Separar artefato** / **Unir artefatos** (menu `Texto ▸
Separar artefato…` / `Unir artefatos…`) tem o toggle **Separar**/**Unir** e o
modo **Arquivos**/**Pasta**:

- **Arquivos**: campo `Artefato para adicionar` (placeholder `Caminho do
  artefato (.json, .strings, .csv, .xlsx, .po)`), botão **Adicionar** e
  **Escolher…**; a lista permite remover arquivos;
- **Pasta**: campo `Pasta (ex.: a subpasta de um _all separado)`.
  **Escanear**/`Escolher pasta…` lista os artefatos até 2 níveis; **Formato de
  entrada** filtra o formato detectado (ex.: `JSON (3)`);
- **Separar** divide um `_all` em um artefato por arquivo interno, numa
  subpasta ao lado da entrada, mantendo o formato; **Unir** junta vários
  artefatos por arquivo interno num único `_all` (o formato precisa ser único;
  mistura mostra `Formatos de entrada mistos: <lista>` e bloqueia a união);
- logo abaixo do explicativo: checkboxes **Atualizar para a versão mais recente
  (v4 · gtk1)** e **Texto literal (sem dedup $hash)**, e no modo Unir o campo
  **Nome do _all de saída** (ex.: `events_all_localizations_US_BR_ffx_ps3.json`);
- a análise é automática (debounce de 500 ms) e cada item mostra um badge de
  formato/versão — os legados aparecem destacados com o tooltip `Gramática
  legada (v1–v3): lida por compatibilidade via SourceKey`; v1 sem checkbox de
  atualizar mostra `v1 sem gravador: a saída sobe para v4 (gtk1)`;
- status exibidos: **Separar** — `Pronto`, `Já separado`, `Separado`, `Erro`,
  `Ignorado (incompatível)`; **Unir** — `Pronto`, `Já unido`, `Unido`,
  `Conflito`, `Bloqueado`, `Erro` (nos inputs: `Entra na união`, `Duplicata
  ignorada`, `Conflito`, `Ignorado (incompatível)`, `Erro`);
- prévia de Separar mostra `N arquivo(s)`, entradas, `N para gravar`,
  ignorados, a lista de saídas (`Arquivos (N)` com `já existe igual`/erro),
  caminhos e avisos; a de Unir mostra formato/versão, contagem de entradas e
  linhas, destino, detalhe, warnings e a lista de entradas;
- conflitos pedem checkbox **Sobrescrever N arquivo(s) existente(s)** (Separar)
  ou **Sobrescrever o destino existente** (Unir);
- botões **Separar (N arquivo(s))** / **Unir em _all** (com `Analisando…`,
  `Separando…`, `Unindo…`); ao terminar, `Separação concluída: N arquivo(s)
  gravado(s)` ou `União concluída: N entrada(s) em <arquivo>` e **Nova
  operação**; erros mostram `Não foi possível concluir` e **Analisar
  novamente**.

Sem "Atualizar", a versão de cada artefato é mantida (v2/v3 legados são
regravados na própria gramática; v1 sobe sempre); marcado, tudo sai em
v4/`gtk1`. O jogo não é tocado.

### Conversor de artefatos (`/w/#convert`)

A janela **Conversor de artefatos** (menu `Arquivo ▸ Conversor de artefatos…`)
converte artefatos avulsos em lote para a gramática atual (v4 · gtk1) e entre
formatos suportados:

- modos **Arquivos** (`Artefato para adicionar`, placeholder `Caminho do
  artefato (.json, .strings, .csv, .xlsx, .po)`, **Adicionar**, **Escolher…** e
  lista com remoção) e **Pasta** (`Pasta (ex.: translated/text)`, **Escanear**,
  **Escolher pasta…**, `Formato de entrada` entre os detectados);
- explicativo: converte ao lado dos originais; no mesmo formato o artefato é
  atualizado no lugar; origens v1–v3 são lidas pelo caminho de compatibilidade
  (`SourceKey`) e regravadas em v4 com identidade `gtk1`; o jogo não é tocado;
- **Formato de destino** (JSON, Strings, CSV, XLSX (Excel), PO (gettext)),
  **Plataforma** (detectada por padrão; escolher manualmente vence a detecção)
  e checkbox **Texto literal (sem dedup $hash)**;
- formatos de entrada mistos mostram o aviso `Formatos de entrada mistos:
  <lista>` e bloqueiam o lote (o lote aceita um formato de entrada só);
- análise automática (debounce de 500 ms); cada item mostra o badge
  `{formato origem} {versão}` → `{formato destino} v4`, podendo ter o badge
  `upgrade no lugar` (mesmo arquivo regravado) — legados aparecem com tooltip
  `Origem legada (v1–v3): a saída v4 gera a identidade gtk1`;
- status: `Pronto`, `Convertido`, `Já está na versão atual`, `Duplicata
  idêntica`, `Conflito de destino`, `Já convertido`, `Erro`; a origem legada
  ganha o aviso adicional `N legado(s) para v4`;
- contadores do plano: `N pronto(s)`, `N legado(s) para v4`, `N no lugar`,
  `N já atualizados`, `N duplicata(s)`, `N já convertidos`, `N em conflito`,
  `N com erro`; conflitos exigem **Sobrescrever N destino(s) existente(s)**;
- botão **Converter (N)** (`Analisando…`, `Convertendo…`); ao concluir, o
  resumo `Lote concluído: N convertido(s)` (com `já convertido(s)`,
  `duplicata(s)`, `já atualizados`, `em conflito`, `com erro` quando houver) e
  **Nova conversão**; erro mostra `Não foi possível concluir` e **Analisar
  novamente**.

### Popular dados (`/w/#populate`)

A janela **Popular dados** (menu `Arquivo ▸ Popular dados da plataforma
ativa…`, que roda sem janela) materializa a árvore pristine da plataforma em
`data/` a partir dos containers do jogo, guiada pela lista embutida:

- seletores de **Plataforma** e **Parte** (exibidos quando há mais de uma
  opção; os iniciais são os ativos, mas a troca não muda a plataforma ativa do
  app);
- texto explicativo: fonte divergente (container com tradução inserida) é
  recusada; arquivo corrompido ou de outra plataforma no destino é reparado;
  nada fora da lista é removido;
- análise automática com `Analisando a fonte e o destino (conferindo
  hashes)…`; prévia com badge `Plataforma: <id>`, o destino e os contadores
  **Na lista**, **Na fonte**, **Já pristine**, **A reparar**, **A gravar**,
  **Não encontrados**, acompanhada de `Serão gravados N arquivo(s) (≈ tamanho),
  sendo X novos e Y reparos.` e amostras `Corrompidos ou de outra plataforma
  (serão reparados)` e `Não encontrados na fonte` (com aviso de que
  ficarão de fora);
- botão **Popular dados (N)** (`Populando…`); durante a execução aparece
  `Populando dados…`;
- ao concluir: `Popular dados concluído` (ou `com ressalvas`), com
  `destino — plataforma <p>: N gravado(s), N reparado(s), N já pristine, N
  faltante(s), N divergente(s) recusado(s) (tamanho)` e listas `Divergentes da
  lista (fonte não-pristine — NÃO escritos)`, `Corrompidos que foram
  reparados`, `Não encontrados na fonte` e `Falhas`; botão **Analisar
  novamente**;
- erro mostra `Não foi possível concluir` e **Analisar novamente**.

## Imagens / texturas

Selecionar um nó de imagem substitui a tabela pelo painel de textura:

- **ImagePanel (prévia)** — o container ocupa a altura disponível da aba; no
  ajuste a textura é contida com letterbox e em zoom maior a rolagem fica
  dentro do container (a página não rola). Zoom (`Ctrl+=`, `Ctrl+-`, `Ctrl+0`),
  espelho (`Ctrl+Alt+V`), alternância suave/pixelado e lupa (tamanho real);
- **Barra de ferramentas** (`ImageToolbar`):
  - seletor de formato da imagem — `DDS`, `PNG` ou `DDS + PNG` (preferência
    persistida em `localStorage` `ffx.image-export-format`, padrão DDS);
  - **Exportar ▾** — `Exportar` salva no formato selecionado direto em
    `mods/images` (sem diálogo); `Exportar para…` escolhe a pasta de destino e
    preserva o caminho interno;
  - **Importar ▾** — `Importar` (`mods/translated/images`) importa em lote os
    `.dds` diferentes dos já existentes em `mods/`; `Importar de…` (`arquivo`)
    escolhe um `.dds` local para a textura aberta (quando há cópias, propaga
    para o grupo conforme o diálogo);
  - **Replicar para N cópia(s)** — aparece quando há cópias idênticas e
    reempacota a textura aberta em `mods/` de cada cópia;
  - **Flip** / `Flip (on)` — espelha só a pré-visualização (não altera nem
    reenvia a imagem);
  - **Reanalisar** — reconstrói o índice de duplicatas (útil após editar a
    textura fora do app); ausente em textura somente leitura;
  - **Info** — oculta/exibe a coluna de informações (estado de sessão; o botão
    é sempre visível e o estado `aria-pressed` reflete a coluna visível).
- **ImageInfoPanel** — coluna com `Formato`, `Dimensões`, `Mipmaps`
  (`N (max M)` quando há), `Fonte` (`.dds em disco`, `.png em disco` ou
  `decodificado do .dds.phyre`), `Estado` (`importada (mods/)` ou `pristine
  (data/)`), `Idioma` (quando o caminho interno declara o código na pasta:
  `xx — Nome`; cosmético) e `Cópias extraídas` (caminhos `.dds`/`.png` ou
  `nenhuma`);
- **Repetidas** — quando há cópias idênticas (otimização do DVD): badge
  `×N idênticas` (N inclui a própria textura), total de bytes de cópias
  reaproveitados e a lista de cópias com o estado (`idêntica`, `importada` ou
  `pristine`); clicar numa cópia navega até ela na árvore. Sem cópias:
  `Repetidas: nenhuma (imagem única)`;
- **Diálogos de ação** — o menu de contexto e os botões abrem confirmações com
  a lista de cópias e o efeito de cada uma:
  - `Importar em N texturas?` — `Cancelar`, `Só nesta` e `Importar em N`
    (cópias divergentes são sobrescritas; cópias pristine recebem arquivo em
    `mods/`);
  - `Replicar <rótulo>` — confirma a propagação da textura aberta às cópias
    idênticas;
  - `Deletar <rótulo>?` / exclusão em lote — escolha do escopo (`Ambos (data/ e
    mods/)`, `Só o original (data/)`, `Só a substituição (mods/)`), irreversível;
  - o import em lote de `mods/translated/images` abre `Importar imagens
    traduzidas` com a seleção de imagens/cópias antes de confirmar;
  - a árvore `.vbf` também pode ter imagens extraídas pelo menu do container
    (`Extrair imagens (.dds + .png)`).

## Extrair imagens (`/w/#image-extract`)

Janela **Extrair imagens** (menu `Imagens ▸ Extrair imagens…`), fluxo apontado
independente de aba/versão:

- texto explicativo: extrai só as imagens escolhidas para ao lado do arquivo
  apontado (ou na pasta do container); o jogo e as pastas do app não são
  tocados;
- **Selecionar…** com o caminho do arquivo (placeholder `Nenhum arquivo
  selecionado`) e o seletor de formato `DDS` / `PNG` / `DDS + PNG`;
- se a seleção tiver registros não-imagem, aviso
  `N arquivo(s) ignorado(s) na seleção` com a lista (até 6 + `… e mais N`);
- com o arquivo lido: contagem `N imagem(ns) · N registro(s) não-imagem
  ignorado(s) · Destino: <dir> (ao lado do binário)`, prévia da imagem ativa à
  esquerda e a `ImageExtractList` à direita (busca `Buscar imagem…`, checkbox
  três estados, item com checkbox e prévia ao clicar; vazio: `Nenhuma imagem
  neste arquivo.` / `Nenhuma imagem casa com a busca.`);
- sem arquivo: `Nenhum arquivo apontado ainda`;
- rodapé `N de M selecionadas · <formato> · N arquivo(s)` e botão **Extrair N
  imagem(ns) (formato)** (`Extraindo…`; sem seleção, `Extrair imagens`);
  colisões de destino abrem `ImageExtractCollisionDialog` antes de gravar;
- erro: `Não foi possível concluir` com a mensagem; ambiente sem suporte:
  `Extrair imagens indisponível neste app.`.

## Importar imagens (`/w/#image-import`)

Janela **Importar imagens** (menu `Imagens ▸ Importar imagens…`), espelho da
extração:

- **Selecionar…** + caminho do binário/container, e **Selecionar várias…**
  (lote de `.dds`);
- se há `.dds` sem par no binário, aviso `N DDS sem par no binário` com a lista
  (`nome — motivo`, até 6 + `… e mais N`);
- com o binário lido: `N imagem(ns) · N com par · Destino: pasta imported/ ao
  lado do binário`; dois boxes lado a lado (prévia do binário à esquerda e o
  `.dds` escolhido à direita) e a `ImageImportList` abaixo (busca `Buscar
  imagem…`, item azul com `CheckCircle2` e tooltip `Par pronto: <dds>` quando o
  par está válido; vazio: `Nenhuma imagem neste arquivo.` / `Nenhuma imagem
  casa com a busca.`);
- o avulso casa por formato + dimensões (dispensa nome, só na imagem
  visualizada); o lote casa por nome + formato + dimensões. `.dds` rejeitado
  abre `DDS rejeitado` com o nome, os motivos e `Entendi` (o arquivo é
  descartado);
- sem binário: `Nenhum arquivo apontado ainda`;
- rodapé com `N par(es) · N sem par` (ou `Nenhum DDS selecionado`), **Limpar
  DDS**, **Fechar** e **Importar imagem** / **Importar N par(es)**
  (`Importando…`); a saída fica na pasta `imported/` ao lado do binário,
  reaproveitável entre importações;
- ambiente sem suporte: `Importar imagens indisponível neste app.`.

## Configuração (`Ctrl+,`)

O diálogo **Configurações** (e a janela `/w/#config` no desktop) usa commits
imediatos — não há botão Salvar: cada campo é aplicado no blur, no `Enter` ou
pelo seletor de arquivo/pasta (`Selecionar…`), o backend persiste e reemite o
snapshot completo.

Conteúdo:

- **Plataforma** — `Steam / PC`, `PlayStation 3`, `PlayStation 4`, `Nintendo
  Switch`, com o aviso contextual da plataforma (PSARC ativo/ausente e nota do
  store de mods/codec de imagem em PS3/PS4; no Switch, apenas `Switch: aponte a
  pasta romfs do dump (ex.: …\0100FE500D0CA000\romfs).`, sem a nota do store de
  mods);
- **Executável do jogo** (Steam) ou **Pasta romfs do dump (Switch)** — no
  Steam, `FFX.exe` ou `FFX-2.exe` (outro nome é recusado com toast e o campo
  volta ao persistido; vazio desliga as raízes VBF), com botão de procurar
  arquivo e **Detectar automaticamente** (`DetectAndApplyGameInstall`). No
  Switch, o campo recebe a pasta romfs (ex.: `…\0100FE500D0CA000\romfs`) pelo
  seletor de pasta (**Procurar pasta**), sem a checagem de nome de executável e
  sem a detecção automática (que é só da Steam). Com um caminho no campo
  (Steam/Switch) ou no campo de arquivos do jogo (PS3/PS4), a validação
  (`ValidateGameInstall`) aparece no diálogo: erros em vermelho, avisos,
  containers encontrados (`Containers: nome, nome (inválido)`) e a nota da
  detecção (`Instalação detectada: <raiz>`, `Nenhuma instalação do jogo
  encontrada na Steam.` ou `Não foi possível detectar a instalação.`);
- no PS3/PS4, o campo de arquivos do jogo (`Arquivos originais do jogo`) com o
  placeholder da plataforma (ex.: `Ex.: D:\…\PS3_GAME\USRDIR` / pasta do dump
  PS4); a validação da instalação aparece no diálogo com erros, avisos e
  containers;
- **Preferir binários traduzidos (mods)** — checkbox: ao carregar, usa primeiro
  os binários salvos em `mods/` e cai para os originais quando não existirem.
  Alternar descarta os caches de view e recarrega todo o conteúdo das abas a
  frio (o texto exibido troca na hora);
  - com **edições não salvas** (o mesmo estado que habilita o botão Salvar),
    alternar abre a guarda **Alterações não salvas** (`Há textos editados que
    ainda não foram salvos no jogo.`, alerta `Todo o conteúdo será recarregado`
    explicando que Salvar/Descartar aplicam a nova preferência e recarregam, e
    que somente Cancelar mantém tudo como está). Botões: **Cancelar** (volta o
    checkbox ao estado anterior, sem tocar rascunhos/`config.json`),
    **Descartar e recarregar** (joga os rascunhos da sessão fora e aplica) e
    **Salvar e recarregar** (salva primeiro com o mesmo motor do `Ctrl+S`,
    inclusive o gate de tags; se o salvar falhar/bloquear, o toggle **não** é
    aplicado e o checkbox volta ao estado anterior). Na janela filha de config,
    a decisão viaja pelo evento `EnableModsChange` para a janela principal, dona
    dos rascunhos;
- campos de diretório (com botão de procurar pasta):
  - **Arquivos originais do jogo** — padrão `<execução>/data`; em Steam e
    Switch fica desabilitado (em Steam é derivado do executável; no Switch é
    sempre `<app>/data/nsw`);
  - **Artefatos de tradução (mods)** — padrão `<app>/data/mods`; dentro ficam
    `<plataforma>/{ffx_ps2,ffx_data,ffx-2_data}`, `translated/` e `exports/`;
  - **Arquivos traduzidos (reimport)** — padrão `<mods>/translated` (pastas
    `text/` e `images/`);
  - **Artefatos de exportação (texto)** — padrão `<mods>/exports`
    (JSON/.strings/CSV/XLSX/PO e `macrodic/`).
- Digitar e apagar edita só o rascunho local do campo; o commit no blur/Enter
  valida (diretório vazio é revertido; no `Enter` avisa) e o eco do backend
  reaplica o valor persistido. Fechar descarta um rascunho em digitação.

## Empacotar PSARC (`PS3` / `PS4`)

Em plataformas de console, o botão **Empacotar PSARC** aparece na linha das
abas (não no cabeçalho) e tem um HoverCard explicativo (abre após 450 ms,
fecha em 120 ms) com o estado do archive (`PSARC ativo: <nome> (N entradas[, M
partes]).` ou o aviso de nenhum PSARC). Clicar abre o diálogo **Empacotar
PSARC**:

- descrição: gera um conjunto novo com os arquivos do `mods/`; o resto do
  archive é copiado intacto — a árvore do jogo não é tocada;
- prévia (recarregada a cada abertura) com número de arquivos do mods, tamanho
  aproximado, espaço livre, resumo das partes (`N partes: X reescritas, Y
  copiadas`), e avisos de arquivos soltos/ignorados/limpeza quando aplicáveis;
- bloqueios (`Não dá para empacotar`) ou estado vazio (nada no mods para
  aquela plataforma) aparecem no lugar do formulário, com **Fechar**;
- campo **Pasta de saída** (precisa ficar fora da árvore do jogo; vazio usa a
  pasta sugerida, padrão `<mods>/repack/<plataforma>`) com seletor de pasta;
- rodapé **Cancelar** / **Empacotar** (`Empacotando…`); ao concluir, o
  resultado `Empacotar PSARC` mostra o destino e o resumo (`N entradas
  substituídas · N partes reescritas · N partes copiadas · ... · tamanho
  gravado`) e os arquivos soltos copiados, quando houver.

## Menu nativo

O menu nativo do aplicativo (barra de título no Windows/Linux; menu superior no
macOS) tem:

- **Arquivo** — `Popular dados da plataforma ativa…`, `Conversor de artefatos…`,
  separador, `Sair` (`Ctrl+Q`);
- **Imagens** — `Extrair imagens…`, `Importar imagens…`;
- **Texto** — `Exportar texto…`, `Exportar multi-escopo…`, separador,
  `Importar texto…` (janela `/w/#text-import`, import avulso binário+texto ou
  pasta, abas Arquivo/Pasta; substitui o submenu `Importar` por kind/formato),
  `Importar multi-escopo (translated/text)…` (janela `/w/#multi-import`,
  independente da aba ativa; lê `<TranslateLocation>/text`); `Separar
  artefato…`, `Unir artefatos…`; submenu **Dedupe** com `Substituir repetidos
  por hash` e `Resolver hashes`;
- **Ajuda** — `Sobre`, separador, `Procurar atualizações…`.

Os itens `Exportar multi-escopo…` e `Importar multi-escopo (translated/text)…`
só ficam habilitados quando a plataforma ativa tem fonte de texto validada
(árvore `ffx_ps2/` não vazia ou containers VBF/PSARC legíveis, com a pasta do
`FFX.exe` detectado como fallback de `data/steam` vazia); console sem dump/data
fica desabilitado com o motivo no tooltip.

Os atalhos **Substituir repetidos por hash** e **Resolver hashes** (submenu
**Dedupe**) pedem um arquivo de artefato no diálogo nativo e gravam a saída ao
lado do original com os prefixos `dedupe_`/`dupe_`: o primeiro colapsa os
textos repetidos elegíveis em `$hash`; o segundo expande as referências de
volta ao texto literal.

As janelas abertas pelo menu são as mesmas descritas acima (`/w/#convert`,
`/w/#image-extract`, `/w/#image-import`, `/w/#text-export`, `/w/#text-import`,
`/w/#multi-export`, `/w/#multi-import`, `/w/#separate`, `/w/#join`).

## Janela de logs e avisos

- O checkbox **Logs** do cabeçalho abre a exibição de logs: no desktop, a
  janela `/w/#logs` (título `Logs`, com `LogPanelControls` na barra — contador
  `N linha(s)` e **Limpar**, cujo tooltip é `Limpar o histórico da janela — o
  arquivo de log continua íntegro`); no modo web, um drawer lateral direito
  não-modal com os mesmos controles. O fechamento pelo X/Esc desmarca o
  checkbox (sincronia nos dois sentidos).
- O painel (`LogPanel`) filtra por texto (`Filtrar por operação, evento ou ID`),
  por evento (`Evento`), e por nível (`Todos os níveis`, `Info`, `Sucesso`,
  `Aviso`, `Erro`), acompanha o fim automaticamente (pausa se você rolar para
  cima) e colore por nível. Vazio: `Nada registrado ainda — as operações do app
  (import, export, binários compilados) aparecem aqui em tempo real.`; sem
  resultado nos filtros: `Nenhuma entrada corresponde aos filtros.`.
- **Banner de atualização** — quando o auto-update emite eventos, surge no
  canto inferior direito o banner `Atualização disponível` (`vX → vY`, tamanho,
  **Ver detalhes** / **Depois**), o estado de trabalho (`Verificando
  atualizações…`, `Baixando atualização…` com progresso, `Verificando a
  integridade…`, `Preparando a nova versão…`) e `Atualização pronta`
  (`Reiniciar agora`). Detalhes do fluxo em [updater.md](../updater.md).

## Fluxo de trabalho típico

1. Abrir **Configurações** (`Ctrl+,`), escolher a plataforma e apontar o
   executável do jogo (Steam) ou a pasta romfs (Switch) / pasta do jogo
   (PS3/PS4) e as pastas de mods/exportação. Em PS3/PS4, o PSARC é aberto
   direto da pasta apontada.
2. Escolher a **aba de versão** (`Ctrl+1..4`) e navegar pela árvore até o
   arquivo (ou achar com `Ctrl+K`).
3. Traduzir: clicar na célula Traduzido / `Enter` e editar no diálogo (ou usar
   `Ctrl+F` para localizar e substituir no arquivo).
4. **Salvar** (`Ctrl+S`) — os rascunhos vão para o binário em `mods/`; a árvore
   original nunca é tocada.
5. Para tradução externa: escolher formato e idiomas e **Exportar**; traduzir
   no editor/planilha/CAT; **Importar de…** com prévia e aplicar.
6. Para imagens: selecionar o nó de imagem, exportar `.dds`/`.png`, editar o
   `.dds` fora do app e importar de volta (com replicação para cópias idênticas
   quando fizer sentido).
7. Em plataformas de console, **Empacotar PSARC** para gerar o conjunto novo a
   partir do `mods/` (saída padrão em `<mods>/repack/<plataforma>`).

Mudanças por versão do app: [changelog](../changelog.md).

## Atalhos de teclado

`Mod` é `Ctrl` no Windows/Linux e `⌘` no macOS. O catálogo real fica em
`frontend/shared/src/app/shortcuts.ts` e alimenta os tooltips.

| Ação | Tecla |
|---|---|
| Salvar no binário | `Ctrl+S` (`Mod+S`) |
| Abrir Configurações | `Ctrl+,` (`Mod+,`) |
| Buscar (modal) | `Ctrl+K` (`Mod+K`) |
| Buscar neste arquivo | `Ctrl+F` (`Mod+F`) |
| Trocar de versão (aba) | `Ctrl+1` … `Ctrl+4` (`Mod+1..4`) |
| Alternar formato de exportação JSON ↔ Strings | `Ctrl+Alt+F` |
| Abrir o editor da linha (tabela) | `Enter` |
| Expandir/abrir nó na árvore | `Enter` / `→` |
| Navegar linhas / nós | `↑` `↓` |
| Ir para a tabela (vindo da árvore) | `→` |
| Voltar para a árvore (vindo da tabela) | `←` |
| Navegar linhas dentro do diálogo de tradução | `←` `→` |
| Fechar diálogo (sem salvar) | `Esc` |
| Próximo/anterior match na busca do arquivo | `Enter` / `Shift+Enter` |
| Zoom da imagem | `Ctrl+=` / `Ctrl+-` / `Ctrl+0` (`Mod+=`/`Mod+-`/`Mod+0`) |
| Espelhar imagem | `Ctrl+Alt+V` (`Mod+Alt+V`) |
| Apagar imagem selecionada / marcadas (com confirmação) | `Delete` |
| Sair | `Ctrl+Q` |
