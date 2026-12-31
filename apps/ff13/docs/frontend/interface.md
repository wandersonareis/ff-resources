# Interface (frontend)

Guia de uso da interface do **Pulse** (app FF13): o que cada tela faz, onde as
ações vivem e como o trabalho flui do arquivo original até o binário em
`mods/` (ou no filelist do jogo).

A UI é um frontend **React 19 + Vite + Tailwind 4** renderizado em WebView
nativo pelo Wails v3. Componentes, diálogos e telas comuns vivem no pacote
`@ff-resources/ui` (`frontend/shared`); a comunicação com o Go usa os bindings
gerados pelo Wails (`frontend/bindings`) através de adaptadores em
`apps/ff13/frontend/src/adapters/ffxresources/`. As janelas filhas são abertas
em `/w/#<nome>` e montadas pelo `WindowHost`; a janela principal é o editor.

As janelas filhas (título mostrado na barra da janela) são:

| Hash | Título | Conteúdo |
|---|---|---|
| `/w/#config` | `Configurações` | formulário de configuração (janela no desktop / modal no browser) |
| `/w/#convert` | `Conversor de artefatos` | conversor em lote (shared) |
| `/w/#separate` | `Separar artefato` | separar `_all` (shared) |
| `/w/#join` | `Unir artefatos` | unir em `_all` (shared) |
| `/w/#populate` | `Popular dados` | popular a árvore pristine (shared) |
| `/w/#image-extract` | `Extrair imagens` | extração apontada de imagens (shared) |
| `/w/#image-import` | `Importar imagens` | importação apontada de `.dds` (shared) |
| `/w/#text-export` | `Exportar texto` | exportação apontada de texto (shared) |
| `/w/#text-import` | `Importar texto` | importação apontada de binário+texto ou pasta (shared) |
| `/w/#multi-export` | `Exportar multi-escopo` | exportação versões × plataformas × áudios (FF13) |
| `/w/#multi-import` | `Importar multi-escopo` | importação multi-escopo (FF13) |
| `/w/#logs` | `Logs` | painel de logs da sessão (companheira à direita) |

O corpo das janelas é carregado sob demanda (lazy, `Suspense` com fallback
vazio); hash desconhecido ou ausente fecha a janela em vez de deixar uma
janela órfã. O `config` chama `fitContent` (a altura acompanha o formulário).

## Visão geral da tela principal

```
+------------------------------------------------------------------------------+
| Cabeçalho: logo da aba + chip de plataforma | tema ● config ● formato ●       |
|            idiomas ▾ ● Logs                                                   |
+------------------------------------------------------------------------------+
| Abas: FFXIII | FFXIII-2 | LRFFXIII          [Exportar ▾] [Importar ▾]          |
+----------------------+-------------------------------------------------------+
| Conteúdo (sidebar)   | Barra da tabela: Tipo · arquivo, progresso, busca,    |
|  ▸ Filelist          | Salvar                                                |
|    filelistu (inglês)| [Buscar neste arquivo...] (Ctrl+F)                    |
|    ...               | Tabela (Original/Traduzido) OU painel de imagem OU    |
|  ▾ Data              | painel YKD                                            |
|    ▾ Texto (N)       |                                                       |
|      ▸ Habilidades   |                                                       |
|      ▸ Residentes    |                                                       |
|      ▸ Zonas         |                                                       |
|      ▸ Eventos       |                                                       |
|      ▸ Cenários      |                                                       |
|    ▸ Imagens (N)     |                                                       |
+----------------------+-------------------------------------------------------+
| Rodapé: dicas de setas ─ progresso do arquivo ─ avisos do backend            |
+------------------------------------------------------------------------------+
```

O layout persistido entre sessões é a largura da sidebar (percentual do grupo
redimensionável) e a largura da coluna de informações do painel de imagens. A
visibilidade da coluna de informações da imagem é preferência de sessão.

## Cabeçalho e linha de abas

À esquerda, o título **FINAL FANTASY XIII Trilogy Resources Editor** é
substituído pelo logo em WebP da aba ativa (`/part1-logo.webp`,
`/part2-logo.webp`, `/part3-logo.webp`); a part3 usa o efeito de raios
(`LightningText`) e as part1/part2 um glow pulsante. Ao lado fica o **chip da
plataforma ativa**: `Steam` (tooltip `Plataforma ativa: Steam (PC)`), `PS3`
(`PlayStation 3`) ou `Xbox 360`; trocar a plataforma nas Configurações atualiza
o chip ao vivo.

À direita ficam:

- **Tema** (claro/escuro; o tema inicial é escuro; persistido em
  `localStorage` pelo `next-themes`; o backend do FF13 não guarda tema — a
  janela de update usa o tema padrão do updater);
- **Configurações** (`Ctrl+,`) — no desktop abre a janela `/w/#config`; no
  browser/modo server abre o modal Radix;
- **Formato** — seletor do formato de exportação usado por todas as
  exportações: `JSON`, `Strings`, `CSV`, `XLSX (Excel)` e `PO (gettext)`.
  Fica salvo em `localStorage` (`ffx.export-format`, chave compartilhada com o
  FFX); padrão `JSON`. `Ctrl+Alt+F` alterna rapidamente JSON ↔ Strings e mostra
  um toast com o formato escolhido;
- **Idiomas** — seletor dos idiomas de referência exportados: o idioma fonte
  (`defaultLanguage` da config) sai sempre (sem checkbox, no topo) e os extras
  marcáveis vêm de `ListLanguages` (`jp, fr, gr, it, sp, ch, kr, ck, uk, ru`
  quando o source é `us`); persistido em `localStorage`
  (`ffx.export-langs`). Sem preferência salva, todos os extras ficam marcados;
  trocar o source nas Configurações recalcula a lista (o novo source sai do
  conjunto, o antigo volta como extra);
- **Logs** — checkbox com tooltip `Logs de operações`; liga/desliga a janela
  `/w/#logs` (desktop) ou o drawer lateral (modo web). Estado só de sessão
  (começa desmarcado). O fechamento da janela pelo X/Esc desmarca o checkbox
  via evento `LogWindowClosed`.

A linha seguinte traz as **abas de versão** (`FFXIII`, `FFXIII-2`,
`LRFFXIII`; `Ctrl+1..3`, persistido no `tab-storage`, troca assíncrona via
`startTransition`) e, à direita, o par **Exportar ▾ / Importar ▾** da aba
ativa.

Os botões **Exportar** e **Importar** do cabeçalho da aba operam sobre a
versão ativa:

- **Exportar ▾** (sempre `data/` → `mods/exports`, sempre conversão; não há
  binário para extrair ali):
  - `Exportar todos os tipos` — um artefato por kind de texto da part;
  - **Escopo** — checkboxes dos kinds servidos pela part (`Habilidades`,
    `Residentes`, `Zonas`, `Eventos`, `Cenários` conforme a part);
  - **Variante de áudio** — rádio `Automática (da fonte)` ou a sigla
    (`u - inglês`/`c - japonês` no part1/part2; `a - inglês`/`v - japonês` no
    part3), carimbada nas chaves e no nome;
  - `Exportar seleção` — exporta os kinds marcados no **Escopo** (não a
    seleção de checkboxes da árvore; essa é o menu de contexto da árvore).
  O modal de progresso mostra um passo por kind, com contagem e resumo de
  arquivos/destino;
- **Importar ▾** (o destino `Converter` / `Inserir` é escolhido no resumo):
  - `Importar` (`mods`) — importação em lote: binários de
    `mods/<part>[...]`, textos em `mods/translated/text/<part>[...]` e imagens
    em `mods/translated/images/<part>[...]`;
  - `Importar de.` (`arquivo`) — importa um único artefato de texto (JSON,
    Strings, CSV, XLSX, PO) ou binário de texto (`.ztr`/`.bin`/`.wpd`).

## Barra lateral de conteúdo

A sidebar **Conteúdo** tem o botão **Recarregar** (recarga a frio: limpa e
relê a árvore, invalida a busca e limpa as marcações da versão) e o gatilho da
busca (`Ctrl+K`, campo `Buscar nome ou texto`). A árvore combina **dois grupos**,
nesta ordem, e só mostra um grupo quando ele tem nós:

### 1. Filelist

Grupo `Filelist`: o mapa real do jogo lido dos índices da instalação
configurada (e das cópias extraídas em `data/<plataforma>/partN` /
`data/common/partN`). Cada filelist em disco vira uma raiz expansível com
rótulo em minúsculas + idioma entre parênteses (`filelistu (inglês)`,
`filelist_scrc (japonês)`, ...); o tooltip mostra plataforma e pasta de origem.

- **Zone** — no part1 (`FFXIII`) os índices de zona viram um nó **`Zone`** no
  topo com um filho por zona (`z000`, `z002`, ...). Cada zona é a **união** do
  índice de zona com as entradas `zone/<z>/...` dos outros índices (o prefixo
  `zone/<z>/` é removido; o índice de zona tem precedência). No part2/part3
  não há nó `Zone` de topo: os índices de zona ficam no grupo `zone` como
  raízes normais;
- **diretórios** — pastas com cadeia de filho único fundida em um rótulo só
  (`empty/empty`);
- **texto** — folha `.ztr` ou `.bin`/`.wpd` com registro `ztr` abre a unidade
  correspondente na tabela, com o **idioma do arquivo** (`txtres_us.ztr` →
  `us`; o editor bloqueia a edição se esse idioma não for o source);
- **imagens** — folha de imagem direta `.dds`/`.png` abre o painel de imagem;
  containers (`.xgr`, `.xfv`, `.trb`, `.wpd`, `.bin`, ...) são expansíveis e
  listam seus registros (`imagem` para GTEX e `ykd` para telas `.ykd`); o
  placeholder do jogo (`title0_us.win32.xgr`, ... WPD válido sem registros) é
  linha inerte sem chevron/checkbox, com tooltip e aviso no clique;
- **fora do escopo** — arquivos que o app não decodifica aparecem como folha
  não selecionável (com aviso no clique), sem checkbox;
- **índice embutido** — um `filelist*.bin` dentro de um white bin aparece como
  nó expansível sob o pai e lista o próprio índice;
- **seleção de exportação** — o checkbox tri-state marca folhas para o
  **menu de contexto**; a marcação é separada por fonte (`data/` e `filelist`
  têm buckets próprios). Marcar um grupo carrega antes as folhas ainda não
  listadas (containers de imagem em lote, até o teto de 400 refs por clique) e
  marca só formatos compatíveis (texto/imagem). Alguns nós não têm checkbox
  (atalhos de áudio e pasta-atalho de texto).

### 2. Data

Grupo `Data`: o inventário de `data/<plataforma>/partN` (com complemento
`data/common/partN`), montado pelo backend e cacheado por part. Contém:

- **Texto (N)** — raiz com uma entrada por kind de texto da part:
  `Habilidades (N)`, `Residentes (N)`, `Zonas (N)`, `Eventos (N)` e, no
  part3, `Cenários (N)`. O número é o de **unidades de texto** daquela
  família, não de arquivos. Cada unidade agrupa os `.ztr` de mesmo nome-base na
  mesma pasta (`txtres/resident/book/txtres_us.ztr`, `_jp.ztr`, ...) e a árvore
  esconde o prefixo estrutural (`txtres/<kind>`, `zone/<z>/`, `db/ai/npc/pack`)
  e colapsa diretórios vazios;
- **Imagens (N)** — pastas reais de `data/partN` com texto e imagem
  misturados; containers de imagem são expansíveis (mesma regra de placeholder
  acima), folhas de imagem abrem o painel de imagem.

Como as unidades aparecem:

- **um áudio e um ztr** → a pasta/unidade abre o texto direto;
- **um áudio e vários ztrs** → a pasta vira atalho para o ztr do source
  (`defaultLanguage`) e os ztrs ficam como filhos para escolha;
- **vários áudios** → a pasta mostra atalhos **Inglês** (`u`/`a`) e **Japonês**
  (`c`/`v`), cada um abrindo o ztr do áudio, e os ztrs ficam visíveis como
  filhos (com a sigla real; siglas regionais desconhecidas caem em `E`/`J`,
  etc.); o ztr sem membership de áudio (cópia neutra legada) entra em todos os
  áudios do grupo;
- **cópias duplicadas do mesmo caminho visual** (ex.: a cópia global
  `txtres/...` e a de zona `zone/<z>/txtres/...` no part1) viram UMA entrada;
  vence a que tem membership de áudio, depois a que tem tradução em `mods/`,
  depois a global/mais curta;
- cada unidade pode ser expandida até os arquivos `.ztr` (rótulos
  `txtres_us.ztr`, ou `*.ztr` para WPD no part3, ex.: `auto_c01_us.ztr`).

### Menu de contexto (árvore e painel de imagem)

O `EntryActionsMenu` é o mesmo na árvore e no painel de imagem; o alvo é o nó
clicado (não a entrada selecionada). Itens:

- **Exportar** — em `data/`: exporta os marcados da fonte `data/` (textos por
  kind + imagens; sem marcados, exporta o próprio nó). Em `filelist`: abre o
  diálogo `Exportar seleção do filelist` com um único checkbox **Converter**:
  marcado = texto/imagem convertidos em `mods/` (texto → artefato no formato
  ativo; imagem → DDS/PNG em `mods/exports/images`), desmarcado = extrai o
  **binário real** do filelist/white bin para `data/<plataforma>/partN`
  (descomprime zlib; sobrescreve). Sempre volta em Converter ao abrir;
- **Importar** (só em nó do filelist, exceto YKD) — abre o import por nó para
  aquele arquivo (texto ou imagem; ver abaixo);
- **Abrir até o arquivo** — revela no Explorer/gerenciador de arquivos;
- **Replicar para N cópia(s)** — só para imagem e quando existem cópias
  idênticas (no FF13 o índice de duplicatas é stub e sempre devolve lista
  vazia — ver Limitações);
- **Deletar** (imagem) — diálogo de exclusão (escopo `data/`, `mods/` ou
  ambos; pode incluir as cópias); para imagem de filelist fica desabilitado
  (somente leitura);
- **Deletar N imagem(ns) selecionada(s)** — lote das imagens marcadas na
  árvore, mesma fonte do nó (o grupo do filelist apaga as marcadas do
  filelist; o resto apaga as de `data/`).

Imagens de `data/` também abrem o diálogo `Extrair <label>?` ao clicar
**Exportar** sem marcados: gera `.dds` e `.png` em `mods/exports/images`
(escolhendo só esta ou também as cópias, quando houver). No `DeleteImageDialog`
o aviso lista exatamente os arquivos que serão apagados (tabela + `.imgb`
pareado ou imagem direta) e dá o escopo escolhido (irreversível, fora da
lixeira).

### Busca (`Ctrl+K`)

O modal de busca (estilo DocSearch, título acessível `Buscar nome ou texto`,
campo `Buscar nome de arquivo ou texto (us).`) é o único lugar com busca de
conteúdo; a árvore não é filtrada.

- digite a partir de **2 caracteres**; a consulta ao backend sai 600 ms depois
  da última tecla ou imediatamente com `Enter`/lupa;
- resultados em hierarquia: o **arquivo** como cabeçalho e as **linhas com
  correspondência** abaixo; clicar na linha abre o arquivo e foca aquela linha;
  clicar no arquivo abre-o com a primeira ocorrência focada. Também há
  resultados por nome de arquivo;
- o status mostra `Buscando conteúdo.`, contagens (`N rows em M arquivo(s)`,
  aviso de truncamento `mostrando os primeiros K`), `N arquivo(s) por nome`,
  `Nenhum resultado.` ou `Digite para buscar (conteúdo a partir de 2 caracteres).`;
- o termo e os resultados ficam guardados por **versão** (abrir o modal em
  outra aba e voltar mantém o estado). Salvar, importar ou recarregar
  invalida os resultados;
- a busca lê o idioma fonte nas unidades de `data/` + `mods/` (conteúdo
  decodificado); foco por setas/Enter no modal.

### Teclado da árvore e da tabela

- **Na árvore**: `↑`/`↓` movem o foco entre os nós visíveis; `Enter`
  expande/recolhe grupo/raiz ou abre o arquivo (folha); `→` numa folha abre o
  arquivo e leva o foco à primeira linha da tabela, e num grupo colapsado
  expande; `Delete` apaga as imagens marcadas (ou a imagem selecionada) com
  confirmação;
- **Na tabela**: `↑`/`↓` navegam entre linhas; `Enter` abre o editor na linha
  (nas refs/dedup inexistentes no FF13); `←` devolve o foco à árvore;
- **Na janela estreita**: a sidebar vira gaveta (botão `Abrir conteúdo` na
  barra da tabela; `Esc` fecha; escolher um arquivo fecha).

## Tabela de entradas (centro)

Acima da tabela, a **barra da tabela** mostra `{Tipo} · {arquivo}`, o badge de
progresso `N/M linhas traduzidas (P%)` (verde quando completo; oculto em telas
estreitas), o botão de busca no arquivo (`Ctrl+F`) e **Salvar** (`Ctrl+S`),
habilitado só quando há rascunho pendente; durante a gravação o texto vira
`Salvando.`.

As colunas são `#` (índice técnico no `.ztr`), `Original` e `Traduzido`:

- **Original** — o texto pristine (`row.original`) na língua exibida
  (`textLoc`: o idioma do arquivo aberto no filelist, ou o source). Se a row
  não tem contraparte no original mostra `-` em vermelho (`MissingInOriginal`,
  contrato compartilhado; no FF13 o backend monta as rows a partir do próprio
  arquivo primário, então isso não ocorre no fluxo normal). O texto é
  renderizado com `GameTextView` (tags viram chips/cores; `LF` marca quebra
  real);
- **Traduzido** — a célula editável do texto atual (`row.text[textLoc]`, já
  considerando `mods/` quando **Preferir binários traduzidos** está ligado;
  desligado mostra o pristine). Acima dela aparece o badge `TextKeyBadge` da
  chave `gtk1` (forma curta, completa no tooltip). Clicar (ou `Enter`) abre o
  diálogo de tradução; hover mostra **Reverter** quando o valor difere do
  original (no source). Em folha do filelist de **outro idioma** (≠ source) a
  célula é somente leitura: a tabela mostra o texto daquele binário como
  referência;
- linha que só existe no original (`MissingInTranslated`) aparece com `-` e
  não abre o diálogo. No FF13 não há refs dedupadas na tabela
  (`row.refs`/`RefLink` vazio) nem divergência — ver Limitações.

Um arquivo sem nenhuma linha servível mostra o aviso de tabela vazia.

### Busca e substituição local (`Ctrl+F`)

O botão de busca da barra (ou `Ctrl+F`) abre a barra estilo VSCode abaixo da
save bar, só em arquivos de texto:

- campo `Buscar neste arquivo.`; digitar já destaca e salta para o primeiro
  match (todos os matches ficam marcados na tabela; o ativo com destaque
  distinto);
- contador `N/M` (ou `0/0`), `Aa` (diferenciar maiúsculas), palavra inteira,
  match anterior/próximo e fechar (`Esc`);
- `Enter` = próximo, `Shift+Enter` = anterior, `Esc` fecha e devolve o foco à
  linha destacada;
- o chevron abre a linha de substituição: `Substituir por.`, **Substituir**
  (troca o match ativo e segue) e **Substituir todos** (troca tudo e mostra
  toast com **Desfazer**). A substituição mexe só no texto visível (tags são
  preservadas) e grava no **rascunho**; o binário só muda no Salvar.

O motor (`use-entry-find` + `find-in-text`) casa apenas o texto visível da
coluna Traduzido (o mesmo mostrado pela tabela) e usa a mesma regra de
roteamento do editor.

## Diálogo de tradução

Aberto pela célula Traduzido ou `Enter` (o editor completo está em
[editor-de-texto.md](editor-de-texto.md)). Componente compartilhado
`TranslationCellDialog` com o wrapper do FF13 (`sourceEditable=false`,
referências filtradas pelo que a unidade tem). Mostra:

- título `Linha #{índice}` + `· {nome}` e badge `TextKeyBadge` da chave
  `gtk1`; botões **Anterior** / **Próxima** (desabilitados nas pontas; a
  navegação percorre o arquivo aberto) e setas `←`/`→`;
- descrição `Este editor salva apenas o rascunho; o botão Salvar do app grava
  no binário.`;
- **Referências (`Referências (idiomas)`)** — só os idiomas que a unidade
  realmente tem (exceto o source), com nome e código e o texto pristine via
  `GameTextView` (`-` quando ausente). Botão de copiar no hover:
  `Copiar referências como texto (sem tags nem formatação)` (cabeçalho
  `Nome (código)`, linhas em branco entre idiomas; toasts de sucesso/erro);
- label `Tradução (us) - rascunho até salvar em binário` (idioma fonte da
  config); **Promover tradução** desabilitado (`A fonte não é editável neste
  contexto` — o FF13 edita apenas o slot fonte do arquivo); **Copiar source →
  target** preenche a célula editável com o texto fonte (não salva);
- editor TipTap com toolbar;
- **gate de tags**: se a edição removeu tag protegida (`N tag(ns)
  protegida(s) removida(s)` + lista e `Restaurar`) ou deixou `{` aberto
  (`Trecho de tag aberto` + `Remover trecho`), Salvar/navegar fica bloqueado
  até resolver ou `Voltar`;
- rodapé com dica `←` `→` `entre linhas`, **Cancelar** (descarta o rascunho)
  e **Salvar** (habilitado só se o texto mudou; grava o rascunho). `Esc`
  fecha. O binário só muda com o **Salvar** global (`Ctrl+S`).

### Salvar rascunhos

`Ctrl+S` ou o botão **Salvar** executam `saveAllDrafts`:

- restaura tags protegidas por célula editada e avisa quantas;
- se sobrar tag protegida obrigatória ausente ou `{` aberto, **bloqueia** o
  salvamento com toast (`Salvamento bloqueado: ... Abra a linha e use
  Restaurar/Corrigir.`);
- agrupa os rascunhos por part/kind e chama `ApplyTextCollection` para cada
  lote: o backend regrava o `.ztr` comprimido (TieMinLast) ou o registro
  `.ztr` do WPD preservando os demais registros, e grava em
  `mods/<plataforma>/partN_<sigla>/<caminho interno>`; `data/` não é alterado;
- conclui com `Alterações salvas no jogo.` e recarrega/valida a entrada
  aberta.

O fechamento pela barra de título do app/menu **Sair** usa o mesmo fluxo:
havendo rascunho, salva antes de sair (cancelar um bloqueio de tag impede a
saída); sem rascunho, fecha direto.

## Painel de imagem

Ao selecionar uma imagem (folha direta `.dds`/`.png` ou registro `imgb` de um
container), ocupa o lugar da tabela:

- **prévia** PNG vinda do backend (data URL; nenhum decoder de imagem no JS),
  com zoom (`Ctrl+=`/`Ctrl+-`/`Ctrl+0`), ajuste automático, **Flip** vertical
  só visual (`Ctrl+Alt+V`) e o toggle **Info** da coluna de informações; o
  layout da largura da coluna é persistido;
- **toolbar**:
  - seletor de formato de exportação de imagem (persistido em
    `ffx.image-export-format`): `DDS` (padrão), `PNG` ou `DDS + PNG`;
  - **Exportar ▾** — no filelist, o menu mostra o checkbox **Converter**:
    marcado grava o formato escolhido em `mods/exports/images`, desmarcado
    extrai o binário real para `data/`; em `data/` não há binário de filelist,
    então sempre converte. `Exportar` grava no destino canônico;
    `Exportar para.` escolhe uma pasta de destino e grava os formatos
    preservando o caminho interno (sempre conversão);
  - **Importar ▾** — `Importar` (lote de `mods/translated/images/<part>[...]`:
    pasta = caminho do container, arquivo = nome do registro), `Importar de.`
    (aplica um `.dds` escolhido na imagem aberta; o nome do arquivo não
    importa) e `Reverter inserções` (desfaz as inserções no filelist: restaura
    os filelists do backup e trunca os white bins ao tamanho original; com
    mods externos restaura só as linhas registradas, sem truncar);
  - **Flip**, **Quads** (aparece quando o container tem quads `vanm`/`veff`:
    abre o editor de retângulos UV/pos em `.xfv`), e **Info** (mostra/oculta a
    coluna). O painel não mostra `Replicar` nem `Reanalisar` (`showReplicate`/
    `showRefresh` desligados na página; o menu de contexto ainda expõe
    Replicar quando houver cópias);
- **coluna de informações**: `Formato`, `Dimensões`, `Mipmaps` (com
  `(max N)`), `Fonte` (`data/` ou `filelist` + badge do áudio), `Estado`
  (`pristine (data/)` ou `importada (mods/)`), `Idioma` (só quando o nome do
  arquivo tem sufixo `_XX`, ex.: `system_us.win32.xgr`), `Repetidas` e
  `Cópias extraídas` (caminhos `.dds`/`.png`). Hoje `Repetidas` sempre mostra
  `nenhuma (imagem única)` porque o índice de duplicatas está stub no FF13;
- **import de imagem aberta**: escolhido o `.dds`, abre o sumário
  `Importar imagem` com o destino **Converter/Inserir** e, se houvesse cópias,
  o alcance (só esta / todas); o destinos são independentes: Converter grava
  o par no layout de mods da variante, Inserir reanexa no white bin e
  reaponta o filelist; sozinho Inserir não grava em `mods/`;
- **import em lote** (`Importar` do menu): varre a fonte de imagens
  (`translated/images/<part>_<sigla>`, ou `neutral` legado), mostra o seletor
  de fontes detectadas, o resumo `ImportImagesDetailedDialog` com
  checkboxes por imagem e por cópia (tri-state), filtros, avisos/erros e o
  mesmo destino Converter/Inserir. Só o que está marcado é gravado; DDS
  idêntico ao conteúdo do binário vira badge `conteúdo idêntico` e não é
  regravado;
- **imagem de filelist**: somente leitura para delete/replicate; import e
  export (Converter/Inserir) continuam disponíveis;
- **botão direito** em qualquer ponto do painel abre o mesmo menu de contexto
  da árvore (`Exportar`, `Abrir até o arquivo`, `Replicar`, `Deletar`).

Observação sobre Xbox 360: o export/import de imagens X360 só é aceito quando
o tiling é exatamente o conhecido (`CanTileX360`); fora desse regime o backend
recusa com mensagem explícita. O DTO `ImageEntry.Writable` é sempre `true`
hoje (`EnsureImageWritable` é no-op), então a trava não aparece como aviso
prévio no painel — o erro vem na ação.

## Painel YKD (telas de UI)

Para registros `.ykd` (dentro de containers WPD como `system.win32.xgr`,
`title0`, `review`, ...) o painel é o **Telas (YKD)**, documentado em detalhe
em [../formatos/ykd.md](../formatos/ykd.md). Resumo da interface:

- toolbar com nome do arquivo, estatísticas (`blocos · recursos · sprites
  texturizados · textos`, texturas ausentes), abas **Tela / Atlas / Animações
  / Now Loading** (esta só na tela reconhecida `gr_now_loading`), seletor de
  telas irmãs do mesmo container, toggles `wireframe`, `pivô` e `IDs`, zoom
  (−/+/%atual/Encaixar);
- **Tela**: canvas 1280×720 com sprites (posição, escala, rotação, pivô, flip,
  recorte, texturas em data URL) e caixas de texto tracejadas. Clicar num
  bloco seleciona; à direita:
  - **Caixa de texto** — `Largura` (1..`maxWidth`), `Altura (0=auto)` (0..720)
    e, em blocos tipo 5, `Fonte px` (4..128); blocos tipo 6 mostram o
    `Estilo` fixo. Botões `Aplicar`, `descartar` e `restaurar original`;
  - **Recorte do sprite** — `X`, `Y`, `Largura`, `Altura` do recorte
    (`SourceX/Y/W/H`) contra a dimensão da atlas, com `Aplicar` e `restaurar`;
  - **Texturas ausentes** e **Blocos** — lista agrupada por cadeia `parent`,
    checkbox de visibilidade por item (`Mostrar tudo` quando há ocultos),
    checkbox tri-state **isolar** (esconde fora da subárvore da seleção / só a
    seleção);
- **Atlas**: cada atlas (textura) resolvido, com os retângulos `Fragment`/`Extra`
  desenhados nas coordenadas reais, lista ordenada e editor de retângulo
  (arrastar/alças/campos X/Y/L/A com clamp na textura, zoom até 500%);
  `Aplicar em lote` grava cada recurso alterado em `mods/` e recarrega;
- **Animações**: clipes lidos dos blocos (`in`, `loop`, `loop_seek`, `out`, ...)
  e os blocos que participam de cada um; tabela de ocorrências de sprite por
  atlas com o recurso atual e o seletor para outro recurso já existente da
  mesma atlas (troca in-place de 4 bytes; repetições mostradas como `#24 ×2`);
  não reproduz keyframes;
- **Now Loading** (part1/part2, `gr_now_loading` reconhecido): campo de texto
  (glifos aceitos A-Z 0-9 . % ! ? + e espaço; até 13 glifos e no máximo 9
  distintos), checkbox para ocultar as camadas pré-renderizadas em `nlfont`,
  botões `Aplicar nas duas camadas` e `Restaurar NOW LOADING...`, mais os
  limites por camada (recortes, posições, repetições).

Toda gravação do YKD é in-place em `mods/<plataforma>/partN_<sigla>/...`
(container + `.imgb` pareado copiado se ainda não existir em mods, preservado
se já existir); `data/` permanece intacto.

## Importação

### Artefato único de texto (`Importar de.`)

1. o seletor nativo abre em `translated/text/<part>` (ou na única variante
   detectada; o neutro é legado e não vira default) e cria as pastas de
   tradução somente no clique de import;
2. o backend faz o preview e abre `Importar textos` com:
   - badges do formato (`JSON`, `STRINGS`, ...), kind, part, par
     `SRC → DST`, fontes, áudio/variante, `N entrada(s)`, índices, `N
     texto(s) alterado(s)`, idiomas e `ImportVersionNotice` quando o artefato
     declara versão antiga (v1-v3) vs v4 (`gtk1`);
   - **Destino do import**: checkboxes **Converter** (grava binários em
     `mods/<plataforma>/partN_<sigla>`) e **Inserir** (grava no filelist —
     **modifica a instalação do jogo**; sozinho converte em memória e não
     grava em mods). Ambos independentes; os avisos amarelos explicam cada um;
   - contagens, botão `Detalhes do resumo` (pulsante quando há rows/entradas
     ignoradas), tabela de entradas com erro/avisos, lista de rows puladas;
   - conflito de filelist (alvo alterado fora do app) mostra aviso e, ao
     Importar, o `FilelistConflictDialog` com **Abortar** ou **Rebasear e
     continuar** (adota o estado atual como nova base; nunca reverte
     alteração externa automaticamente);
   - `Inserir` exige instalação válida (`useInsertAvailability` consulta
     `ValidateGameRoot`); sem ela o botão bloqueia com o motivo;
3. confirmar aplica e mostra toast/resumo (`showOperationResult`, com
   `Nada a importar` quando `changed = 0`), recarrega a aba e emite
   `ImportDone`.

### Importação em lote (`Importar`)

`Importar em lote` abre o diálogo com:

- **Modo**: `Padrão` (binários de `mods/<part>` + textos/imagens),
  `Binário` (só binários já comprimidos; avisa que precisam de **Inserir** para
  entrar no filelist) ou `Texto/Imagem`;
- **Incluir exportados (mods/exports)** — opcional: inclui artefatos de
  `mods/exports` e DDS de `mods/exports/images`; desmarcado, o lote lê só
  `translated/`;
- **Pular linhas idênticas no import** (mesma preferência global de
  Configurações);
- contadores do preview, seletor de **formato de texto** (sem escolha padrão
  quando há 2+ formatos; com um único formato detectado ele marca sozinho;
  sem formato escolhido o lote não é aplicado), **fontes detectadas** por
  variante de áudio (`Neutro (legado)`, `Inglês (u/a)`, `Japonês (c/v)`), com a
  regra: a sigla substitui o neutro no áudio dela; unidades ausentes na pasta
  da sigla não são preenchidas pelo neutro; o neutro marcado sem as siglas
  preenche os dois áudios (ou é "Não usado" se os dois já estão marcados);
- **Destino** Converter/Inserir (mesmas regras), avisos, erros, listas de
  artefatos binários/textos/imagens do preview, e estado vazio `Nada para
  importar` (lista as pastas lidas e explica que a instalação e `data/` são
  baseline/destino do Inserir), com dica de marcar **Incluir exportados** se
  houver artefatos em `mods/exports`;
- durante a aplicação, `ImportLoadingDialog` (bloqueia a UI); ao final um
  `showOperationResult` com contagens (binários, textos, linhas alteradas,
  imagens) e seções de texto/imagem/binário + avisos.

Os arquivos de outra part/versão são filtrados/ignorados; o lote só lê a
raiz `translated/text/<part>[...]` (sem subpastas).

### Import por nó do filelist

No menu de contexto de uma folha do filelist, **Importar** abre
`Importar em <label>`:

- seletor do arquivo (`Escolher arquivo.`): para texto aceita os 5 formatos
  ou binário pronto `.ztr`/`.bin`/`.wpd` (a extensão decide o caminho); para
  imagem oferece o modo `Imagem (DDS)` ou `Binário pronto` (par tabela +
  `.imgb`);
- **Destino** Converter/Inserir (em binário pronto Converter fica desabilitado
  e o destino é só Inserir);
- **Áudio**: se a folha já tem variante, mostra `Somente <sigla>`; senão
  exige a escolha (`Inglês (u/a)` ou `Japonês (c/v)` — o neutro é legado e não
  é permitido);
- o preview mostra o resumo (`Chaves: N presentes / N faltando / N extras
  (unidade N)` para texto; para imagem: `DX esperado → atual`, dimensões,
  mips; para binário pronto: tamanho original × importado e percentual),
  avisos/erros (`Ver avisos`/`Ver erros`) e incompatibilidade (botão vira
  `Incompatível`); sem problemas o botão é `Importar`; havendo avisos mas
  compatível, `Importar mesmo assim`;
- conflito de filelist idem ao import de artefato; `Inserir` exige instalação
  válida; nada é aplicado só por escolher o arquivo — precisa do clique em
  **Importar**.

### Importação apontada de imagens (`/w/#image-import`)

Janela `Importar imagens` do menu **Imagens**: aponta-se o binário/container;
a lista de imagens permite selecionar (inclusive várias), escolhe-se o `.dds`
no slot pontilhado (ou `Selecionar várias.`), casa-se por formato/dimensões
(sem exigir nome); o DDS que produz conteúdo idêntico ao binário sai do lote
(badge `conteúdo idêntico`). Aplicar grava a pasta `imported/` ao lado do
binário (para o FF13, o par completo: tabela copiada + `.imgb` remendado).
Não toca em `data/`, `mods/` canônico nem no filelist.

## Configurações (`/w/#config`)

O formulário tem três seções:

1. **Plataforma e instalação**:
   - botões `Steam (PC)`, `PlayStation 3`, `Xbox 360` (seleção persiste no
     `ff13.config.json` e recarrega a árvore/conteúdo; os dados ficam separados
     por plataforma);
   - campo `Instalação do jogo (config local)` (somente leitura) + botão de
     pasta: no Steam o seletor pede o **executável** (`FFXiiiLauncher.exe`,
     `FFXiii2Launcher.exe` ou `LRFF13.exe`) e grava a pasta dele como raiz; em
     PS3/Xbox 360 pede a **pasta do jogo** (normaliza `PS3_GAME/USRDIR`);
   - botão de lupa `Detectar automaticamente` (só habilitado no Steam; usa os
     App IDs 292120/292140/345350 e grava um caminho válido; em consoles o
     title diz que a detecção automática é só Steam);
   - erros de validação da instalação ativa aparecem em lista vermelha abaixo
     (raiz configurada é validada: tipo, plataforma detectada, discos
     multi-disco, filelist/white bin parseáveis e endereços cabendo no bin);
     raiz vazia não é erro;
2. **Idiomas**:
   - `Idioma fonte (source)` — dropdown com os idiomas permitidos
     (`us, jp, fr, gr, it, sp, ch, kr`, ordenados pelo rótulo);
   - `Idioma alvo (target)` — input de 2 letras (default `br`); commit no
     blur quando tem 2 letras;
3. **Mods**:
   - `Preferir binários traduzidos (mods)` — ligado mostra o texto de `mods/`
     na tabela; desligado mostra o pristine. Alternar com rascunho sujo abre o
     `ModsToggleGuardDialog` (Salvar/Descartar/Cancelar; a decisão viaja pelo
     evento `EnableModsChange` para a janela principal, dona dos rascunhos,
     que grava/descarta e aplica; salvar bloqueado aborta o toggle);
   - `Pular linhas idênticas no import de texto` — preferência global
     (`localStorage`); não se aplica a import de binário pronto.

No modo browser/server o mesmo formulário aparece como modal Radix. A janela
filha no desktop reutiliza o webview (fechar com X/Esc apenas oculta) e nasce
ancorada ao topo da principal com `fitContent`.

## Janelas e diálogos compartilhados

- **Conversor de artefatos** (`/w/#convert`, menu `Arquivo`): converte um ou
  vários artefatos para a gramática atual (`v4`/`gtk1`) e entre formatos
  suportados, com preview, plataforma e opção de dedupe desligado; grava com
  nome canônico/prefixo e confirma sobrescrita. O FF13 não usa a guarda de
  prefixo do conversor (ele é agnóstico de app).
- **Separar artefato** (`/w/#separate`) e **Unir artefatos** (`/w/#join`):
  separa um `_all` em um artefato por arquivo interno numa subpasta ao lado, ou
  une N arquivos em um `_all` (nome editável). Preservam a versão de origem
  por padrão (v2 sai v2, v3 sai v3; v1 sobe para v4 pois não há gravador v1) e
  aceitam "Atualizar para a versão mais recente"; dedupe opcional; validam a
  guarda de app (`part1/2/3` e variantes) e nunca emitem neutro quando a
  variante alvo é resolvível.
- **Dedupe** (menu nativo `Texto → Dedupe`): `Substituir repetidos por hash…`
  e `Resolver hashes…` são diálogos nativos que operam num artefato avulso
  (JSON/Strings/CSV/XLSX; PO é recusado), com escolha de versão de saída
  (v2: manter/atualizar; v1: aviso e sobe para v4) e, se o artefato for neutro,
  escolha de variante de áudio; geram arquivo com prefixo
  `dedupe-`/`dupe-` (via `ArtifactPrefixedPath`) e mostram resultado/versão.
- **Popular dados** (`/w/#populate`, menu `Arquivo`): análise antecipada
  (gravar/reparar/já pristine/faltantes/amostras), confirmação e execução sobre
  a lista congelada embutida por (plataforma, part); a plataforma/part
  iniciais são as ativas, e a troca na tela não muda a seleção ativa do app.
  Ver [../plataformas.md](../plataformas.md).
- **Extrair imagens** (`/w/#image-extract`, menu `Imagens`): fluxo apontado
  para um binário/container no disco: lista as imagens, seleciona formato
  (DDS/PNG/ambos) e extrai ao lado do binário, sem tocar no jogo nem nas
  pastas canônicas.
- **Exportar texto** (`/w/#text-export`, menu `Texto`): aponta binários
  `.ztr`/`.wpd`/`.bin` (múltipla seleção) ou busca recursivamente numa pasta;
  para cada binário gera um artefato ao lado com o nome do próprio binário +
  extensão do formato escolhido (JSON/Strings/CSV/XLSX/PO), com opção de
  sobrescrever e dedupe de conteúdo (padrão ligado). Decodifica pelo codec do
  idioma do sufixo do arquivo (ou source configurado se não houver sufixo),
  sem depender de part/plataforma/aba ativa.
- **Importar texto** (`/w/#text-import`, menu `Texto ▸ Importar texto…`): tela
  compartilhada com abas **Arquivo** e **Pasta**, fluxo APONTADO avulso
  independente da aba/part/plataforma ativa; substitui os submenus por
  versão/kind/formato (e o lote por part) do menu:
  - **Arquivo**: botão inicial `Selecionar binário…` sempre aponta o binário
    primeiro (`.ztr`/`.wpd`/`.bin`); se houver texto compatível ao lado (mesmo
    nome-base + `.json/.strings/.csv/.xlsx/.po`) ele é carregado
    automaticamente; sem texto válido abre o seletor de texto. Campos editáveis
    `Binário` e `Arquivo de texto` com ícone de pasta para trocar o arquivo;
    reusar o botão inicial reseta a seleção anterior de texto;
  - **Pasta**: aponta a pasta dos binários (varredura recursiva) e procura
    texto ao lado; só quando nenhum texto compatível é encontrado pede a pasta
    dos textos, casando pelo conteúdo (gtk1/metadata);
  - **Resumo** no padrão do import multi: badges `N binário(s)` × `M texto(s)`
    em verde quando iguais (`N > 0`), avisos/erros, listas limitadas de
    binários e textos, e **info** apenas informativa das versões/plataformas e
    da GTK casada do artefato (sem filtros; artefato legado v1–v3 avisado);
  - `Importar` grava o binário reconstruído em `imported/` ao lado do binário
    apontado, mantendo o original intacto; o resultado abre o
    `OperationResult` compartilhado.
- **Exportar multi-escopo** (`/w/#multi-export`, menu `Texto`): janela com:
  - chips **Versões do jogo** (`FFXIII`, `FFXIII-2`, `LRFFXIII`) e
    **Plataformas** (`Steam`, `PS3`, `Xbox 360`); plataformas sem dados do
    jogo ficam **desativadas** com o motivo no tooltip e nunca são escolhidas
    por padrão (se a ativa não serve, cai na primeira disponível);
  - o item de menu só fica habilitado quando a plataforma ativa tem pasta do
    jogo validada (par filelist/white bin) ou unidade de texto em `data/`; sem
    isso fica desabilitado com o motivo, incluindo console sem raiz/data em um
    app limpo (Steam detectada mantém os itens ativos);
  - `Exportar` fica desabilitado enquanto a disponibilidade carrega ou quando
    não há versão/plataforma selecionada;
  - checkboxes **Áudio**: `Inglês`, `Japonês` (nenhum marcado = todos os áudios
    de cada versão);
  - checkbox **Dedupe de conteúdo** (marcado por padrão; o dedupe de
    plataforma é sempre aplicado);
  - selects `Formato` (JSON/Strings/CSV/XLSX/PO) e `Idiomas` (mesmo seletor do
    header, "Todos" por padrão);
  - botão de ajuda (popover) e rodapé com contagem de versões/plataformas,
    `Fechar` e `Exportar`;
  - durante a exportação mostra o progresso compartilhado (`MultiExportProgressPanel`)
    com steps por leitura (plataforma-major), dedupe de plataforma, dedupe de
    conteúdo e gravação por kind;
  - resultado com badges (`arquivos`, `rows`, `comuns`, `específicas`,
    `content-only`, `divergências`, `pulados`), lista de arquivos gerados,
    avisos e escopos com problema (erro/motivo); toast de sucesso/erro.
  - o resultado grava o log de ação separado em
    `logs/ff13-export-multi-<timestamp>.log`.
- **Importar multi-escopo** (`/w/#multi-import`, menu `Texto ▸ Importar
  multi-escopo (translated/text)…`): janela independente da aba ativa
  que lê a pasta compartilhada `mods/translated/text` (criada ao abrir a tela)
  e aplica as plataformas × parts × variantes selecionadas numa passada,
  gravando cada plataforma em `mods/<plataforma>/partN_<sigla>`:
  - chips de **Plataformas** (`Steam`/`PS3`/`Xbox 360`) e **Versões**
    (`FFXIII`/`FFXIII-2`/`LRFFXIII`): só ativam os que existem nos artefatos
    v4 (`gtk1`) do formato escolhido; os ausentes ficam desativados;
  - seletor **Formato** com arquivos e data/hora (`ImportFormatSelector`; um
    formato por vez, o mais recente por `mtime` vem escolhido);
  - estado de carregamento (“Lendo artefatos multi-escopo…” / “Atualizando
    prévia…”) enquanto a leitura roda; o banner vermelho “Os binários das
    plataformas selecionadas serão sobrescritos sem aviso.” só aparece depois
    de carregar artefatos válidos (sem diálogo de confirmação);
  - `Importar` grava em `mods/` (WriteMods), mostra o resultado por escopo e
    grava o log de ação próprio `logs/ff13-import-multi-<timestamp>.log`
    (resumo sempre; detalhes só com `VERBOSE_MODE=1`).

## Menu nativo

O menu do Wails fica **somente na janela principal** (no Linux um hook remove o
menu das janelas filhas e do updater). Estrutura (`apps/ff13/backend/menu`):

- **Arquivo**: `Conversor de artefatos…`, `Popular dados…`, separador, `Sair`
  (`Ctrl+Q`; pede ao frontend que salve e feche);
- **Imagens**: `Extrair imagens…`, `Importar imagens…` (janelas apontadas);
- **Texto**:
  - `Exportar texto…` (binários apontados);
  - `Exportar multi-escopo…`;
  - `Importar texto…` (janela `/w/#text-import`: import avulso binário+texto ou
    pasta, abas Arquivo/Pasta; substitui os submenus por part/kind/formato e o
    lote por part do menu);
  - `Importar multi-escopo (translated/text)…` (janela `/w/#multi-import`,
    independente da aba ativa; lê `mods/translated/text`, criada ao abrir a
    tela; aplica plataformas × parts × variantes selecionadas);
  - `Separar artefato…`, `Unir artefatos…`, e **Dedupe** →
    `Substituir repetidos por hash…`, `Resolver hashes…`;
- **Ajuda**: `Sobre` (diálogo nativo com as versões do app e do release e os
  links do repositório/releases) e `Procurar atualizações…` (abre a janela de
  atualização e roda check → download → verificação → stage).

Os itens `Exportar multi-escopo…` e `Importar multi-escopo (translated/text)…`
usam o backend puro (não dependem da aba ou seleção visível) e seguem a guarda
de disponibilidade da plataforma ativa; os itens legados `Exportar` por
part/kind continuam usando o backend puro e perguntam antes de sobrescrever
destinos existentes, emitindo o resultado via `OperationResultHost`.

## Barra de status (rodapé)

Três faixas:

- **esquerda** — dicas das setas (`↑` `↓` `→` `←`) com tooltip do que cada
  uma faz na árvore/tabela;
- **centro** — progresso do arquivo aberto (`{rótulo}: N/M linhas
  traduzidas (P%)`); clicar abre um alerta com `{Tipo} · {rótulo}`, `N de M
  linhas comparáveis traduzidas (P%)` e a explicação de que a contagem é fixa
  na abertura (linhas sem original de `data/` ficam fora; no FF13 não há refs
  dedup na tabela). A contagem é fixa na abertura do arquivo;
- **direita** — avisos do backend (`StatusWarning`); com mais de um, rotacionam
  a cada 3 segundos; clicar abre o alerta com o texto completo e, quando
  houver, o diagnóstico `N linhas no binário atual · N no original de data/`
  com até 6 rows `Só na tradução:` / `Só no original:`. O **X** descarta o
  aviso pelo resto da sessão.

Além disso, `ProgressNotifier` roteia eventos `Notify` para toasts (enfileirados
enquanto um modal de progresso está aberto), o `ProgressModal` exibe o
progresso de operações longas e o `OperationResultHost` mostra os resultados
dos fluxos nativos.

## Toasts, banner de atualização e logs

- **Toasts** (Sonner): erros/avisos de interface passam por `loggedToast`, que
  também grava no log do backend via `WriteLog` (`ui.toast`, nível `error`/
  `warn`); sucesso/info são só UI;
- **Banner de atualização** (`UpdateBanner`, canto inferior direito): oculto
  por padrão; reage aos eventos `wails:updater:*` (`update-available`,
  `check-started`, `download-*`, `verifying`, `installing`, `update-ready`,
  `no-update`, `error`). Em "Atualização disponível" oferece `Ver detalhes`
  (abre `CheckNow`) e `Depois`; durante o download mostra progresso; quando
  pronto oferece `Reiniciar agora` (`Restart`);
- **Logs**: o checkbox do header abre a janela `/w/#logs` no desktop (janela
  companheira à direita, reutilizada/ocultada ao fechar) ou o drawer lateral no
  modo web; título `Logs` com contador e `Limpar`; filtros por texto, evento e
  nível; a lista é a mesma em ambos os hosts. Ver
  [../janela-de-logs.md](../janela-de-logs.md).

## Atalhos de teclado

| Ação | Atalho |
|---|---|
| Salvar rascunhos no binário | `Ctrl+S` |
| Abrir Configurações | `Ctrl+,` |
| Buscar nome/texto (`Ctrl+K`) | `Ctrl+K` |
| Buscar & substituir no arquivo aberto | `Ctrl+F` |
| Trocar de aba (`FFXIII`/`FFXIII-2`/`LRFFXIII`) | `Ctrl+1`, `Ctrl+2`, `Ctrl+3` |
| Alternar formato JSON ↔ Strings | `Ctrl+Alt+F` |
| Espelhar imagem (só visual) | `Ctrl+Alt+V` |
| Zoom da prévia de imagem | `Ctrl+=` / `Ctrl+-` / `Ctrl+0` |
| Navegação na árvore/tabela | `↑` `↓` `→` `←` / `Enter` |
| Excluir imagens marcadas/selecionada | `Delete` |
| Sair | `Ctrl+Q` |
| Diálogo de tradução: linha anterior/próxima | `←` / `→` |
| Busca no arquivo: próximo/anterior/fechar | `Enter` / `Shift+Enter` / `Esc` |
| Popup de autocomplete: navegar / aceitar / fechar | `↑` `↓` / `Enter`/`Tab` / `Esc` |

Os atalhos de ação vêm do catálogo compartilhado
(`frontend/shared/src/app/shortcuts.ts`); os tooltips mostram a tecla formatada
para a plataforma.

## Limitações atuais do FF13 (não são bugs de UI)

- **Duplicatas de imagem/sprite**: o índice de cópias idênticas por payload é
  stub no backend (`imageDuplicates` devolve `{duplicates: [], dupPayload: 0}`,
  `RefreshImageDuplicates` é no-op e `replicateImage` devolve um batch vazio).
  Por isso `Repetidas` mostra `nenhuma (imagem única)`, `Replicar` fica
  desabilitado e `Reanalisar` não aparece no painel; o código de UI para
  cópias/grupos permanece pronto para quando o índice existir.
- **Dedupe/refs na tabela**: o backend do FF13 não preenche `FileEntry.refs`
  (o dedupe `$hash` é de artefato, não da visão do editor); não há células
  azuis, divergência de cópia nem poda de órfãos na tabela/salvar como no FFX.
- **Xbox 360 com tiling fora do regime conhecido**: export/import de imagem
  falha com erro explícito (não corrompe); a trava fina é `x360Convertible` no
  backend, não uma flag de UI.
- **`writable`**: `EnsureImageWritable` é no-op no FF13; o aviso âmbar de
  "textura Xbox 360 (tiled/swizzled)" do painel existe no componente, mas só
  apareceria se o DTO trouxesse `writable=false`.
- **YKD**: edição é in-place (não cria/remove recursos; não reproduz
  keyframes); o conteúdo dos textos e a rolagem não estão no arquivo.
