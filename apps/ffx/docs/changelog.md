# Changelog do FFX (Spira)

Espelho das mudanças do app FFX extraídas do
[changelog do projeto](../../../docs/changelog.md) — que continua sendo a fonte
completa, com todos os apps. Aqui ficam só as entradas que afetam o
FINAL FANTASY X | X-2 HD Remaster.

# Não lançado

## Aviso de mods órfãos sem falso positivo (.vbf com prefixo/data)

- **Contraparte do mods no `.vbf`**: o alerta de arquivos em `mods/` sem
  contraparte passa a aceitar o prefixo de container (`common_data/` no
  `Common_Data.vbf` do Switch, `metamenu/` etc.) — os binários sob o prefixo
  não são mais reportados como órfãos (eram 560 no `mods/nsw`).
- **Contraparte em `data/`**: o mesmo check resolve o caminho na árvore `data/`
  da plataforma ativa (e no complemento `data/common`); só avisa quando o
  arquivo de `mods/` não existe em nenhum container **nem** em `data/`.

## Texto de container (.vbf/PSARC) editável e gravado em mods/

- **Container somente leitura, entrada editável**: a coluna Traduzido não
  bloqueia mais toda entrada vinda do navegador de container. Binários de texto
  (`events`, `battletext`, `cloud`, `tutorial`, `menumain`, `help`, `macro`,
  `objects`, `lockit`) abrem no editor pelo clique (e por `Enter`) e o
  **Salvar grava em `mods/`** — mesmo tratamento do PSARC, sem escrita nem
  inserção direta no `.vbf`/PSARC. O PSARC é reempacotado à parte em **Empacotar
  PSARC**.
- **Aviso de console**: o diálogo de Configurações em PS3/PS4 passa a descrever
  que o editor grava em `mods/<plataforma>/` e o repack é pelo **Empacotar
  PSARC** (deixa de dizer que salvar texto no console é TODO).

## Multi-escopo: USRDIR do PS3 não é árvore extraída

- **Detecção de árvore**: `isGameTreeDir` exige raiz de localização com
  arquivos (`ffx_ps2/<versão>/master/new_uspc/...`). O `USRDIR` do PS3 com só
  `ffx_encoding` em `ffx_ps2/` agora cai na materialização dos `.psarc`; o
  escopo `ffx2/ps3` deixa de falhar com `no objects with text data found`.

## Import completa a base com as linhas do pristine

- **Import sobre o binário existente**: a base do import (store mods-first) é
  completada com as rows do pristine (`data/`) ausentes no binário em `mods/`;
  o apply deixa de abortar com `o binário não aceita menos linhas que o
  original` (`name_txt`/`btlend_txt` no Steam) e as rows do artefato nessas
  coordenadas voltam a casar. A poda segue removendo só as órfãs.

## Tela unificada "Importar texto" (avulso) no appmenu

- **Nova tela** (`Texto ▸ Importar texto…`, `/w/#text-import`): substitui o
  submenu `Importar ▸ kind ▸ formato` por um import avulso com abas **Arquivo**
  e **Pasta**, independente da aba/versão/plataforma ativa.
  `Importar multi-escopo (translated/text)…` vira item irmão em `Texto`.
- **Aba Arquivo**: botão inicial aponta o binário primeiro (`.bin`/`.dcp`/
  `.sps2`/`.msb`); o texto compatível ao lado (mesmo nome-base + extensão de
  artefato) é carregado sozinho; sem texto válido abre o seletor de texto; os
  campos têm ícone de pasta para trocar o arquivo e reusar o botão inicial
  reseta o texto anterior.
- **Aba Pasta**: varredura recursiva de binários; procura texto ao lado e só
  pede a pasta de textos quando nenhum texto compatível é achado; resumo com
  contagens (verde quando iguais e > 0), avisos/erros e versões/plataformas +
  GTK casada apenas como informação.
- **Aplicação**: grava em `imported/` ao lado do binário (original intacto);
  `appcore` ganhou `ProbePointedText`/`ScanPointedText`/`ApplyPointedText`
  reusando `DetectFile`/`importOne` e os filtros de versão/plataforma. O import
  normal do header segue inalterado.
- **Diagnóstico**: `go run ./scripts/textimport -app ffx -folder … [-text-folder …]`
  (ou `task diag:textimport APP=ffx …`) chama Probe/Scan sem aplicar; no build
  `server` os seletores nativos retornam vazio e os campos editáveis aceitam o
  caminho digitado.

## Progresso multi: reserva de espaço do ícone de conclusão

- **Progresso multi-escopo**: o ícone de check (conclusão) passa a reservar espaço
  em cada linha desde o início do run, evitando deslocamento dos números de
  contagem quando a ação conclui (componente compartilhado).

## Multi-escopo: menu só com fonte validada e erros específicos

- **Menu**: `Exportar multi-escopo…` e `Importar multi-escopo (translated/text)…`
  só ficam habilitados quando a plataforma ativa tem fonte de texto válida
  (árvore `ffx_ps2/` não vazia, containers VBF/PSARC com headers legíveis ou a
  pasta do `FFX.exe` detectado como fallback de `data/steam` vazia; console sem
  dump/data desabilita com o motivo no tooltip). O estado acompanha
  `AppConfigChanged`.
- **Erros específicos**: falhas ao abrir/ler containers VBF/PSARC, extrair
  arquivos para a árvore temporária ou ler a fonte entram no motivo/erro do
  escopo e na mensagem final (`nenhuma combinação válida na seleção: ...`), em
  vez de virarem “0 itens”; o import multi propaga o erro do preparo da
  plataforma e a janela `/w/#multi-export` mantém `Exportar` desabilitado
  enquanto carrega a disponibilidade ou sem seleção.

## FFX — Import multi-escopo pelo appmenu

- **Novo import multi-escopo** (`Texto ▸ Importar ▸ Importar multi-escopo
  (translated/text)…`, janela `/w/#multi-import`): lê `<TranslateLocation>/text`
  (padrão `<mods>/translated/text`) e aplica as plataformas × versões
  selecionadas numa passada, independente da aba ativa, gravando cada
  plataforma em `<mods>/<segmento>/...` (com a raiz da plataforma preparada
  como no export multi). O import normal (lote/arquivo) segue filtrando só a
  plataforma/versão ativas.
- **Regras**: um formato por vez (o mais recente por `mtime` vem como padrão;
  seletor com arquivos + data/hora), chips só ativam plataformas/versões
  presentes nos artefatos v4 (`gtk1`), banner vermelho de sobrescrita sem aviso
  e a pasta é criada ao abrir a tela. Documentação em
  [`docs/import-multi-escopo.md`](../../../docs/import-multi-escopo.md).
- **Ajustes do import multi**: a janela mostra loading durante a leitura e o
  banner vermelho só aparece depois de carregar artefatos válidos; o apply grava
  o log de ação próprio em `logs/ffx-import-multi-<timestamp>.log`. Linhas
  `common` presentes no artefato mas sem identidade/hash no pristine da
  plataforma são puladas (o escopo não cai em “nenhuma linha aplicável”);
  entradas irmãs por plataforma com o mesmo `Metadata.ID` são somadas no filtro
  de versão; o parser compartilhado separa entradas do mesmo path por
  `metadata.key` em `.strings`/PO/CSV/XLSX v4. Script
  `scripts/importmulti -app ffx` faz o preview (load) sem importar.
- **Gate funcional de release** (`task test:release`, tag `release`): chamado
  por todo `release:*`; valida export → releitura → tradução → preview →
  import multi-escopo do FFX nos cinco formatos para ffx/eternalcalm/ffx2/
  lastmiss × steam/ps3/ps4/nsw, com rows `common` + específicas de cada
  plataforma, conferindo os binários gravados em mods por plataforma/versão.

## FFX — Pipeline de preparação no export multi + timings de benchmark

- **FFX export multi**: a preparação dos containers (VBF/PSARC) deixou de
  bloquear a leitura do próximo escopo. Um produtor único carrega as
  plataformas **uma por vez e em ordem** e pode adiantar todas as cargas sem
  esperar o export; o consumidor único exporta **uma plataforma por vez**, em
  ordem, esperando a carga daquela plataforma (se já estiver pronta, começa na
  hora). Não há duas cargas nem dois exports em paralelo.
- **Benchmark/log**: o resumo do log de ação `export-multi` agora leva
  `timings` (total, preparo total/parede, leitura, espera de preparo, dedupe,
  gravação e, por plataforma/versão: preparo, espera, leitura, cleanup e
  consumo), além de linhas `verbose` por plataforma. Harness opt-in
  `TestMultiExportBenchmarkReal` (`FFX_MULTI_BENCH_CONFIG=<config.json>`) mede
  todas as versões × plataformas.

# 1.3.0

## FFX — Export multi só com plataformas disponíveis e selects escuros

- **Export multi**: o backend informa a disponibilidade de cada plataforma
  (`MultiExportPlatformAvailability`) numa checagem leve — raiz configurada
  com árvore `ffx_ps2/` ou container/dump reconhecido (VBF/PSARC/partes). A
  janela desativa os chips sem jogo/dados válidos (com o motivo no `title`),
  nunca seleciona uma plataforma indisponível por padrão e cai na primeira
  disponível quando a plataforma ativa não serve; `ChipToggleGroup` ganhou
  `disabled`/`title` por item.
- **Tema escuro nos seletores**: o `SelectMenu` compartilhado (mesmo
  `DropdownMenu` Radix do seletor de idiomas, no tema do app) substituiu o
  `<select>` nativo no formato do export multi; no Linux/WebKitGTK o popup
  nativo abria branco no tema escuro. `color-scheme: light` em `:root` e
  `color-scheme: dark` em `.dark` mantém os demais controles nativos no tema
  certo.

## FFX — Menu nativo apenas na janela principal no Linux

- **Causa (Wails v3.1.0)**: no Linux o `run()` do WebviewWindow anexa o menu
  global (`app.Menu.Set`) a qualquer janela sem menu explícito, ignorando
  `UseApplicationMenu` (no Windows o flag é respeitado). Assim o appmenu
  aparecia dentro das janelas filhas (export multi-escopo, config, logs,
  Sobre etc.) e na janela do updater.
- **Correção**: `appwindows.InstallMenuOnlyOnMain` registra um hook
  `Window.OnCreate` que chama `SetMenu(nil)` em toda janela criada fora da
  principal (`main`), marcando-a sem menu antes de nascer (inclusive as
  janelas do updater). O menu fica só na janela principal.

## FFX — Build e pacotes Linux (Docker): .deb, .rpm e AppImage

- **Build Linux via Docker**: `task build:linux:ffx` gera
  `apps/ffx/bin/spira` usando a imagem `wails-cross` (`golang:1.27-trixie` +
  `wails3` + `file` + `dpkg-dev`), montando a raiz do monorepo em `/app` e
  compilando em `/app/apps/ffx`.
- **Versões nos builds Docker**: o `build:docker` passa `RELEASE_VERSION` e
  `APP_VERSION` (lidos de `VERSION`/`apps/ffx/VERSION`) ao `docker run` e o
  `build.sh` da imagem injeta `-X main.currentVersion`/`-X main.appVersion` no
  ELF do FFX; os configs `nfpm.yaml` usam `${RELEASE_VERSION}` em vez de versão
  fixa nos pacotes `.deb`/`.rpm`.
- **`task package:linux:ffx`**: gera os pacotes soltos do FFX (`.deb`/`.rpm` de
  `spira`, AppImage `spira-x86_64.AppImage` e portátil).
- **Dados graváveis no Linux**: com o executável read-only (`.deb`/AppImage),
  o FFX usa `~/.local/share/ff-resources/ffx` (respeitando `XDG_DATA_HOME`).
  Windows permanece portátil, sem instalador.
- **Auto-update no Linux**: o matcher do updater escolhe `.AppImage` quando
  roda de AppImage e `.zip`/`.tar.gz`/`.tgz` portáteis nos demais casos,
  ignorando `.deb`/`.rpm`; o AppImage é trocado pelo próprio arquivo
  `$APPIMAGE` e o portátil em pasta gravável do usuário. Em instalação
  `.deb`/`.rpm` (binário em `/usr/local/bin` sem escrita) o check de startup
  fica desligado e “Procurar atualizações” mostra um aviso para atualizar pelo
  gerenciador de pacotes.

## FFX — Log por ação do appmenu (export multi em .log separado)

- **Serviço reutilizável**: `internal/shared/logging.ActionLogService` abre um
  arquivo `.log` próprio por ação (ex.: `export-multi`) em `logs/`, separado do
  log de sessão do app, no mesmo formato JSON Lines do app (eventos
  `action.summary`/`action.details`, com os campos base de sessão/app).
- **Export multi**: passou a usar o serviço. O resumo é gravado sempre; os
  detalhes completos (arquivos, divergências, warnings) só em
  `VERBOSE_MODE=1`, mantendo o modo normal leve. Preparado para as demais
  funções do appmenu adotarem o mesmo log separado.

## FFX — Export multi-escopo mais rápido (plataforma-major, cache e filtro na leitura)

- **FFX — plataforma-major e materialização única**: o export multi agora
  prepara cada plataforma uma vez (um `populate.BuildIndex` + extração para o
  temp tree) e lê todas as versões selecionadas daquela plataforma antes de
  passar para a próxima. Antes o mesmo container era reindexado/reextraído uma
  vez por versão (4× por plataforma com todas as versões). O progresso ganhou o
  passo `Preparando <plataforma>` e a ordem dos passos virou plataforma-major.
- **FFX — events sem carga dupla**: o multi-export descobre os IDs de event só
  com `Discover` (ReadDir) e lê cada event direto da fonte; não carrega mais o
  store global inteiro só para obter a lista de IDs e reler tudo em seguida.
  A invalidação de caches passou a ser uma vez por plataforma, não por versão.
- **FFX — filtro de idiomas na leitura**: `languages` agora também corta a
  leitura dos arquivos de localização (events, help, lockit, macro, tabelas),
  mantendo o idioma fonte/default para tamanho das rows e chave gtk1. O filtro
  de saída do artefato continua igual.

## FFX — Exportar multi-escopo: chips, dedupes e idiomas

- **Seleção em chips**: a janela do export multi usa os chips compartilhados
  (`ChipToggleGroup` em `frontend/shared`), com versões do jogo e plataformas no
  mesmo azul da checkbox marcada (`bg-primary` + texto de contraste); o texto
  explicativo do topo virou um ícone de ajuda (popover) no canto superior
  direito.
- **Um artefato por kind, sempre unindo a seleção**: o export multi grava um
  arquivo por tipo de texto (`events`, `objects`, `macro_dictionary`, `help`,
  `lockit`, etc.) com todas as versões × plataformas selecionadas fundidas.
  Saíram “Unir em um arquivo” e o dedupe de plataforma opcional.
- **Dedupe**: o de plataforma (common para portáveis; específicas, ContentOnly e
  divergências mantêm a plataforma real de origem) é sempre executado no
  backend, sem controle do usuário; o de conteúdo (v2) é selecionável,
  **marcado por padrão** (`disable_dedupe` desliga o passe v2 e o colapso
  `$hash` dos formatters).
- **Formato e idiomas no grid**: o dropdown Formato foi para o grid; o seletor
  de idiomas de exportação virou o `ExportLangsMenu` compartilhado
  (`frontend/shared`) e é usado no header e no export multi. Enviar
  `languages` filtra os idiomas de localização (vazio = todos) e o usuário pode
  deixar todos marcados (“Todos”) ou escolher um subconjunto.
- **Nome do artefato sem `multi`**: o token de plataforma do nome é a seleção
  real unida por hífen (ex.: `events_all_localizations_US_BR_ffx_steam-ps3.json`).
- **Progresso sem modal duplicado**: a janela mostra a tela de loading com os
  passos do progresso compartilhado (leitura por versão×plataforma, dedupe de
  plataforma, dedupe de conteúdo e gravação por kind). Os snapshots carregam
  `window: "multi-export"`; o `ProgressModal` da janela principal ignora
  batches destinados a janelas filhas, evitando o modal de conclusão escondido
  atrás da janela modal do export multi.

## FFX — Encoding CJK: repetições auditadas e slots mortos corrigidos

- **Auditoria das tabelas de encoding CJK** (`scripts/cjk_encoding_audit`,
  cruza as tabelas com os glifos da font `.dds.phyre` e com o texto real do
  jogo): ch/jp/kr não têm repetição problemática — as repetições de cn são
  fusões de homógrafos Trad→Simpl (genuínas) e o charset cn não é usado por
  nenhum idioma suportado. O round-trip decode→encode→decode já era estável
  (as "duas tabelas" existem: `byteToChar` + `charToByte` canônico + tokens
  `{PUA:XX:CHAR}`).
- **Correção — slots mortos**: o FFX2_ch terminava em 37 slots que o formato
  de texto não alcança (código > `0x84F`: 譽脈富…額譬揭姑娘…樹倫脅). Codificá-los
  corrompia em silêncio (`額` saía como `懼␣`). Agora `CharToBytes` falha com
  `ErrSlotUnencodable` — o chamador loga e pula, como caractere desconhecido —
  em vez de corromper o round-trip. Regressão em
  `codecs/converter/encoding_roundtrip_test.go`.

## FFX — Importar imagens apontadas (`/w/#image-import`)

- **Nova janela filha** (conteúdo compartilhado, espelho da extração apontada):
  o binário é apontado, a imagem é visualizada (box esquerdo) e o .dds
  escolhido aparece ao lado (box direito — 50% para cada, quebrando a linha em
  telas estreitas). Menu: Imagens ▸ Importar imagens….
- **Import avulso sem hierarquia de diretórios**: a lista é só SELEÇÃO (o
  importar é exclusivamente o botão do rodapé — não há botão de importar nas
  linhas); o DDS se escolhe no slot pontilhado do box de preview, e o botão
  "Trocar DDS…" troca o par a qualquer momento — a seleção nunca bloqueia a
  mudança. O .dds casa por formato+dimensões (dispensa nome) com a imagem
  selecionada — servindo, vira par (preview mostra binário + DDS); não
  servindo, abre modal de rejeição e o DDS é descartado. A borda pontilhada
  existe enquanto não há DDS para a imagem, INCLUSIVE com o diálogo de
  arquivo aberto — nesse período só os botões desabilitam; o texto
  "decodificando" aparece apenas na decodificação real (DDS ou binário). O
  topo mantém só "Selecionar várias…" (em lote: casa sozinho por
  nome+formato+dimensões, 1:1, primeiroDDS-first) e a lista destaca EM AZUL
  os itens com par válido pronto para inserir. Os dois boxes de prévia têm
  dimensões CONSTANTES (linhas iguais do grid, lado a lado ou empilhadas):
  abrir o diálogo, carregar prévia ou trocar de estado não redimensiona o
  layout. O input do caminho mostra o FINAL do caminho (o arquivo sempre
  visível, começo oculto); clicar/focar seleciona o caminho inteiro.
- **Comparador de conteúdo idêntico** (a régua do índice de cópias do app —
  `ddsphyre.PayloadHash` no FFX, com validação de formato/dimensões/mips
  antes): DDS que produz o MESMO conteúdo do binário sai do lote de importação
  e DESLIGA o importar — gravar seria um no-op; nunca é erro. O aviso é só o
  badge "conteúdo idêntico" no box do DDS (sem banner nem lista de nomes).
- **Saída em `imported/` ao lado do binário** — convenção única e
  reaproveitável em `internal/shared/pointedimport`: todos os importados da
  mesma origem gravam na mesma pasta com o basename real (reimportar
  sobrescreve, sem acumular variantes). O FFX empacota sobre o phyre apontado
  (`ddsphyre.PackDDS`) com validação explícita de formato/dimensões/mips em
  todas as plataformas (o `PackDDS` só checava dimensões/mips em GNM/NVN).
- **Nenhum caminho canônico do app participa** (mesma régua do extrair
  apontado): o jogo e as pastas do app não são tocados. Fachada por app — o
  contrato GameApi (`selectImportBinaries`, `selectImportDDS`,
  `selectImportDDSFiles`, `previewImageFile`, `importPointedImages`) é ligado
  pelo adapter do app ao seu serviço (no FFX, `.dds.phyre`).

## FFX — Separar/Unir artefatos, menu Texto e dedupe com versão

- **Tela Separar/Unir** (`/w/#separate` e `/w/#join`, mesmo componente
  compartilhado, chunk lazy): um `_all` vira um artefato por arquivo
  interno numa subpasta ao lado da entrada; N arquivos voltam a um único
  `_all` (nome derivado, editável na tela). Engine em
  `internal/shared/artifact/splitjoin.go` sobre o mesmo probe do
  conversor; serviço `artifactconvert` ganha os métodos
  Preview/Split/Join com a guarda de app ligada. O formato nunca muda.
- **Versão de escrita manter-ou-subir**: a escrita em gramática antiga
  mora só nestas ferramentas (e no atalho dedupe/resolver) via
  `Options.WriteVersion` — v2 sai v2 (gravadores v2 ligados nos cinco
  formatos), v3 sai v3, e o v1 (sem gravador) sobe para a atual com
  aviso no preview; nunca há downgrade. O checkbox "Atualizar para a
  versão mais recente (v3)" força a subida.
- **Menu Texto**: Separar/Unir abrem as janelas; o submenu Dedupe (atalhos
  nativos) saiu da raiz para dentro dele. Os atalhos ganham a mesma política
  de versão (diálogo Manter/Atualizar no v2; aviso prévio no v1) e o
  resultado mostra `vX → vY`.
- **Guarda de compatibilidade por app** no shared
  (`Options.ArtifactKeyPrefixes` + `CollectionCompatible`): o app
  declara os prefixos da `Metadata.Key` que aceita (FFX `ffx/…`) e artefato
  de outro app é ignorado com um aviso genérico, sem detalhe. O conversor não
  usa a guarda (segue agnóstico de propósito); export/import não são tocados.
- **Dedup por arquivo de saída**: unir+dedup colapsa repetições entre
  as origens (o ganho cresce com o tamanho do lote); separar+dedup só
  dentro de cada arquivo separado.

## FFX — Popular dados por lista embutida

- **Motor compartilhado** em `internal/shared/populate`: codec da lista
  congelada (formato FFPL — as listas do FFX não mudaram), índice
  em mapa, preview/populate por complemento e escrita atômica. O FFX
  (`internal/families/ffx/populate`) vira adaptador fino sobre ele.
- **Hash conferido nas duas pontas**: além da fonte (já recusava hash
  divergente), o destino existente agora só é pulado se tamanho **e**
  xxh64 baterem — mesmo tamanho corrompido ou árvore de outra plataforma
  é reparado; e toda escrita é conferida por releitura (hash pós-escrita).
  Nenhum formato de container (VBF/PSARC) tem hash de conteúdo interno
  capaz de detectar tradução inserida — a âncora pristine é a lista
  embutida, externa ao container.
- **Tela compartilhada** `/w/#populate` (chunk lazy, como o Conversor):
  análise antecipada com o resumo completo (a gravar/reparar/já pristine/
  faltantes, amostras), confirmação e desfecho. O menu do FFX só abre a
  janela; o fluxo de message boxes do FFX saiu. O item do Conversor foi
  renomeado para **Conversor de artefatos**.

## FFX — Export uniforme: `exports/` única, plataforma no nome

- **Convenção única de nome de artefato de texto** em
  `internal/shared/artifact` (`ArtifactNameSpec` + `ResolveExportPath`/
  `ExportText`), junto aos formatos: base+escopo, par de idiomas,
  qualificadores do app (versão/part) e **plataforma por último**
  (`events_all_localizations_US_BR_ffx_ps3.json`). As fachadas de cada
  app só traduzem kind/raiz; app novo herda nome+gravação de graça.
- **FFX (LayoutVersion 5)**: artefatos saem da subpasta
  `exports/<plataforma>/` para a pasta única `exports/` — migração move e
  renomeia os existentes (sem sobrescrever), leitura mantém fallback para
  nome/pasta antigos. Binários seguem por plataforma.

## FFX — Popular dados por lista embutida (menu nativo)

- **Item de menu novo**: *Arquivo ▸ Popular dados da plataforma ativa…*
  (Wails, message boxes nativos, sem frontend) — preview com a contagem da
  lista e o alerta de fonte, confirmação, populate por complemento e resumo
  (gravados/reparados/pulados/faltantes/divergentes). Sempre a plataforma
  ativa e as duas versões (FFX + FFX-2), todos os idiomas da lista.
- **Lista congelada por plataforma, embutida no binário**:
  `populate/lists/<plataforma>.bin.gz` (formato binário com checksum xxh64,
  `go:embed`, sem edição pelo usuário e sem fallback para disco). Gerada uma
  vez por `scripts/populate-list` dos caminhos de `data/steam` contra os
  containers de cada plataforma (Steam 14.708, PS3 12.050, PS4 12.035,
  NSW 7.761 entradas), já com caminho nativo, tamanho e hash pristine por
  plataforma. Em runtime o populate depende só da lista embutida e dos
  containers configurados — app novo e vazio popula até o próprio Steam.
  Só entram **formatos compatíveis com o app** (`service.IsServableRel`):
  texto servível e imagens `.dds.phyre`; arquivos internos do runtime do
  jogo (`texlist.txt`, cache `.ftc`, áudio/vídeo) ficam fora. Exceção: a
  pasta `flash/*.swf` entra — são as fontes de letras do menu especial
  adicionado ao remaster, editáveis externamente com o
  [JPEXS Decompiler](https://github.com/jindrapetrik/jpexs-decompiler)
  (limite do formato: a fonte embutida só admite substituição/redesenho de
  glifos já existentes — não permite criar glifo novo nem adicionar
  caractere inexistente; texto do menu especial só pode usar caracteres já
  presentes na fonte daquele `.swf`).
  Os idiomas da lista são os do dump fonte — dumps ocidentais de console
  não trazem CJK; outra fonte/região regenera a lista sob demanda
  (`gen:populate-list` + commit do `.bin` novo). Arquivos que existam só na
  plataforma de destino não entram na lista.
- **Integridade**: escrita atômica (tmp+rename); existente com tamanho
  divergente é reparado; hash da fonte ≠ lista recusa a escrita — fonte
  não-pristine (PSARC recriado com a tradução, `.vbf` appendado por
  ferramenta externa) é detectada arquivo a arquivo. O app nunca modifica
  o container de origem.
- **Removido** o espelho entre plataformas
  (`PopulateDataBetweenPlatforms`, cópia de `data/<origem>`): os bytes
  corretos de imagens/LocKit são os do container da própria plataforma.
  A extração total de um container (`populate.Populate`) fica só para os
  fixtures de teste.

## FFX — Switch: binários do NSW sob `<TITLE_ID>/romfs`

- **Prefixo obrigatório no overlay do NSW**: os binários salvos no Switch
  iam para `mods/nsw/<caminho interno>` (ffx_ps2/…, ffx_data/…), onde o
  jogo não os vê — sem injetar no `.vbf`, o arquivo solto só é aplicado por
  cima do container a partir de `<TITLE_ID>/romfs/<caminho interno>`. Agora
  o destino é `mods/nsw/<TITLE_ID>/romfs/<caminho interno>` para texto e
  imagens `.dds.phyre`. O segmento de binário do `modslayout` foi separado
  do de exportação: `exports/nsw`, `translated/` e `images/` não ganham o
  prefixo. Steam/PS3/PS4 inalterados.
- **Título resolvido da origem, com fallback constante**: o
  `ResolveNSWTitleSegment` lê a pasta do dump configurada — segmento de 16
  hex (qualquer title id, em geral antes do `romfs/`) e `romfs/` presentes
  no caminho mandam; o que faltar (apontar `romfs/data`, pasta com `.vbf`
  soltos, nada configurado) cai para a constante `0100FE500D0CA000/romfs`.
  A config reaplica o segmento ao carregar, ao trocar de plataforma e ao
  trocar a pasta do dump.
- **Migração de layout 4**: binários do NSW salvos no formato antigo em
  `mods/nsw/{ffx_ps2,ffx_data,ffx-2_data}` são movidos uma vez para sob o
  título resolvido, sem mesclar destino existente e sem fallback de
  leitura (mesma regra das migrações 2/3).

## FFX — Switch: todos os .vbf na árvore e mensagens sem .exe

- **Todos os containers, não só dois**: a sidebar listava apenas
  `FFX_Data.vbf`/`FFX2_Data.vbf` (filtro `isContentVbf` em `ListVbfRoots`). O
  dump do Switch tem **quatro** em `romfs/data` — `Common_Data.vbf`,
  `metamenu.vbf` e os dois de conteúdo — e a pasta do jogo do Steam também
  pode ter mais. Agora entram todos; os de conteúdo vêm primeiro
  (`sortVbfRootsContentFirst`: FFX, FFX-2, depois os extras em ordem
  alfabética) e cada container abre o próprio índice. Arquivo que o app não
  serve continua aparecendo na árvore, com o aviso na abertura.
- **`common_data/` não é "formato incompatível"**: `Common_Data.vbf` guarda
  tudo sob a raiz própria `common_data/` e o `metamenu.vbf` sob `metamenu/`.
  O matcher de caminho comparava o caminho interno cru com o caminho canônico
  de `data/` e não reconhecia **nenhum** arquivo desses containers — texto,
  textura, nada. Agora a raiz do container é separada do caminho canônico
  (`splitVbfContainerPrefix`) e o overlay lê o caminho real (`prefix +
  canônico`): eventos, batalha, help, cloud, objects e macro do Common_Data
  abrem como no container de conteúdo.
- **Textura fora da raiz da versão também abre**: `common_data/gamedata/
  comdata/nvn` (pool compartilhado de texturas) e `metamenu/gamedata/ps3data/
  menucredit` não têm caminho canônico em `data/` para o `ddsphyre.RelPath`
  montar. O matcher passou a reconhecer **qualquer** `.dds.phyre` pelo
  formato (`Loose`), e a abertura lê os bytes direto do container (mods/
  primeiro quando ligado) para extrair DDS/PNG. O import grava a substituição
  no mesmo caminho interno do container.
- **`Common_Data` nas duas abas**: o índice do Common_Data tem
  `common_data/ffx_ps2/ffx` e `common_data/ffx_ps2/ffx2`. A raiz passou a
  carregar `versions` (detectado no índice, não pelo nome) e o filtro da
  sidebar usa essa lista: o Common_Data aparece nas abas **FFX e FFX-2**;
  `FFX_Data`/`FFX2_Data` continuam só na própria aba (o lockit do ffx2 dentro
  do FFX_Data não conta como árvore).
- **Mensagens sem `.exe` no Switch**: o aviso de "nenhum container .vbf"
  mandava apontar `FFX.exe`/`FFX-2.exe` — que o romfs não tem. Passou a ser
  por plataforma: no Switch pede a **pasta romfs do dump** (e, com o caminho
  preenchido, procura nela e no `data/` dentro). O mesmo vale para a
  validação da instalação (`ValidateGameInstallAt`): "a pasta romfs do dump
  não existe", "no Switch o campo guarda a PASTA romfs…" e "não é um dump do
  Switch: nenhum .vbf na pasta nem em data/".
- **Nada de recusa silenciosa**: `NormalizeGameRomfs` exigia os marcadores do
  `DetectPlatform`. Dump sem `Common_Data.vbf`, ou a pasta do título
  (`0100FE500D0CA000`) em vez do `romfs`, eram descartados em silêncio — o
  campo voltava ao valor anterior e a árvore aparecia vazia sem explicação.
  Agora aceita também pasta com `romfs/` dentro e pasta com `.vbf` soltos; a
  varredura (`nswContainerDirs`) desce no `romfs/` nos dois casos, e o
  `hasNSWMarkers` reconhece o dump por lá também.
- **Árvore local do Switch sempre local**: `GameFilesLocation` do NSW é
  `<app>/data/nsw` e o **dump vive no campo do executável**. A chave da
  plataforma (`NSWGameFilesLocation`) é forçada junto — `GetLocation` dá
  preferência a ela, então uma config antiga com o caminho do dump nessa chave
  anulava a árvore pristine e o container era lido como árvore solta.

## FFX — Recarregar reabre a fonte (PSARC)

- **Reload reabre o overlay**: o botão Recarregar (`coldReload`) chama
  `GameContentService.Refresh` **antes** de listar. No PS3/PS4 isso reabre o
  conjunto PSARC da raiz/versão ativas (`common.RefreshPsarcForRoot`): renomear
  ou mover o arquivo com o app aberto passa a valer sem reiniciar. No Steam é
  no-op — as raízes `.vbf` já são varridas a cada listagem. Antes, sem PSARC no
  boot, o overlay ficava fechado até reiniciar.
- **Idempotente**: `RefreshPsarcForRoot` compara os caminhos do conjunto ativo
  com os candidatos da raiz e não fecha nem relê o TOC quando já é o mesmo
  conjunto (o reload pode ser clicado várias vezes).
- **Config junto**: o reload também relê o snapshot de config, para o cabeçalho
  do grupo (`PSARC (arquivo, N partes)`) refletir o overlay recém-aberto.

## FFX — progresso do repack em volume e log enxuto

- **Barra por bytes**: o step do "Empacotar PSARC" deixou de contar partes
  (1/1 no PS3) e passou a acompanhar o VOLUME gravado — `2.1 GB/5.1 GB`. O
  total é o planejado (`PlannedBytes`, o mesmo `bytes_complete` do preview) e
  o acumulado vem da escrita real: `BuildOptions.OnWrite` no `buildArchive`
  (header/TOC/entradas reaproveitadas/padding), `copyFile` das partes
  intocadas e os soltos copiados ao lado do PSARC.
- **Unidade no progresso**: `StepSpec.Unit`/`StepSnapshot.Unit` (`"bytes"`) e
  `Step.Add(n)` no pacote compartilhado; o modal formata a contagem com
  `formatBytes` quando a unidade é bytes e mantém `301/301` nas demais ações.
- **Log enxuto**: o repack registra só **início, fim ou erro**
  (`operation.started`/`operation.finished` + o resumo do destino) — nenhuma
  linha por porcentagem ou byte copiado.

## FFX — seletor de pasta do repack volta a abrir

- **Botão só com ícone**: em "Empacotar PSARC" o seletor de destino perdeu o
  texto "Escolher…" — sobra o ícone, com `aria-label`/`title` ("Escolher pasta
  de saída") para leitor de tela e tooltip.
- **Diálogo nativo**: a pasta inicial do seletor é normalizada para o ancestral
  existente mais próximo (`existingDir` em `apps/ffx/backend/dialog`). O Wails
  aplica o caminho com `os.Stat` antes de abrir e, com a saída sugerida ainda
  inexistente (`<mods>/repack/<plataforma>`, criada só no build), o diálogo nem
  abria — o clique parecia morto. A normalização vale também para os seletores
  de arquivo e "Salvar como".

## FFX — navegador de conteúdo com VBF e PSARC separados

- **Fachada única**: `GameContentService`
  (`apps/ffx/backend/service/game_content.go`) expõe `Capabilities`,
  `ListRoots`, `ListDir`, `ListMacroChunks`, `OpenText`, `OpenImage`,
  `ApplyText`, `Extract`, `ExtractImages`, `ImportImage`, `SaveImage`,
  `ReplicateImage`, `ExportText` e `ImageExportPath`. O chamador não pergunta a
  plataforma. O repack continua no `PsarcService` (não é leitura de
  container).
- **Implementações separadas**: `vbfSource` (Steam) e `psarcSource` (PS3/PS4)
  implementam o mesmo contrato interno (`game_content_source.go`); o `.vbf`
  não tem mais branches de PSARC (`isPsarcTreePath`) e o PSARC deixou de morar
  no fluxo do `.vbf`. `psarc_tree.go` agora expõe o lado PSARC inteiro
  (árvore, texto, imagem, export, extração de imagens).
- **Sem superfície duplicada**: o `VbfService` ficou só com os seletores de
  pasta do "Extrair para…"; navegar, abrir, aplicar, extrair e exportar é
  sempre `GameContentService`.
- **UI guiada por capacidades**: o grupo da sidebar, o estado vazio e as ações
  do menu (extrair binário só quando `can_extract`; imagens/texto nos dois)
  vêm de `Capabilities`, não de `if platform`.
- **Grupo `data/` só com árvore local**: o grupo de kinds aparece apenas
  quando `<app>/data/<plataforma>` tem binários no disco (`has_local_data`).
  Conteúdo que vive só no `.vbf`/PSARC não conta — ele já é navegável no grupo
  do container. O rótulo voltou a ser `Arquivos de data/<plataforma>`
  (steam|ps3|ps4).

## FFX — caminhos por plataforma sem fallback

- **Steam lê sempre `<app>/data/steam`**: o `GameExeLocation` define as raízes
  `.vbf`; o `<app>/data` antigo não é lido nem no Steam. O Extrair binário
  grava em `data/steam/…`.
- **Sem fallback ao layout antigo**: `getModdedFile`/`ResolveModsCIPath` só
  leem `<mods>/<plataforma>/<rel>`; o mods direto é migrado para
  `<mods>/steam` uma vez (`LayoutVersion` 3) e deixa de ser lido.
- **Troca de plataforma não herda caminho**: `SetPlatform` usa a chave da
  plataforma destino; PS3/PS4 sem pasta ficam vazios (não puxam `data/steam`)
  e `data/ps3|ps4` vazios deixam de ser criados/limpos.
- **Recarga ao trocar**: `onSourceChanged` dispara o cold reload da aba
  (plataforma/raiz/PSARC), então a tabela mostra o que é da fonte nova e
  esconde o da anterior.
- **TODO**: store por formato (events/eventtable/objects/macro/lockit/help)
  keyed por plataforma/versão/root para alternar sem reload.

## FFX — loading de import compartilhado

- **`ImportLoadingDialog` compartilhado** (`frontend/shared`): o bloqueio de
  import em lote é usado no import de `mods/translated` do FFX (preview de
  formatos, leitura dos artefatos e gravação), com título/detalhe do que está
  rodando, importado de `@ff-resources/ui`.
- **Arquivos de outra aba/versão ignorados em silêncio**: o lote do FFX não
  avisa mais “N artefatos de outra versão” nem “importe na aba Eternal Calm”;
  o artefato é pulado e o quadro de avisos fica só com o que é relevante.
  O `sc` do Eternal Calm continua pulando o arquivo inteiro (sem os avisos de
  `scene1..scene6`).

## FFX — binários por plataforma e repack com arquivos soltos

- **Import só no `us`**: o import/apply de texto grava apenas o binário do
  idioma padrão de cada entrada (events, eventtable, objects, macro, lockit).
  O PT-BR vive no slot `us`; os outros idiomas são referência de leitura. Isso
  elimina os fantasmas (`new_chpc/cloudsave`, `new_jppc/.../menumain`) e as
  cópias idênticas nas 7 árvores não-`us`.
- **Destino com a caixa da plataforma**: `common.ModsPathForSource` resolve o
  caminho na fonte pristine (PSARC ou solto) e grava com o nome/caixa reais —
  ex.: `mods/ps3/FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN` no
  PS3. Sem fonte, o writer não cria o binário.
- **Repack dentro × fora do PSARC**: arquivos que vivem soltos na árvore do
  jogo (LocKit do PS3) são copiados ao lado do(s) PSARC(s), no caminho real do
  USRDIR; entradas idênticas à fonte são puladas (`redundant`) e fantasmas
  ficam de fora. O conjunto pode ser gerado só com soltos.
- **Limpeza com confirmação**: "Limpar arquivos não usados" remove do mods os
  redundantes e fantasmas e normaliza a caixa dos mantidos; traduções reais
  (bytes diferentes da fonte) nunca são apagadas.
- **Dados por plataforma**: a árvore pristine local agora é
  `<app>/data/steam|ps3|ps4` (textos e imagens diferem entre as três). Configs
  antigas migram uma vez (`LayoutVersion` 2): a árvore compartilhada
  `<app>/data/{ffx_ps2,ffx_data,ffx-2_data}` vai para `data/steam`; caminhos
  externos customizados são preservados.

## FFX — diálogo de repack do PSARC mais simples

- **Repack sempre completo**: o diálogo **"Empacotar PSARC…"** deixou de
  oferecer "gravar só as partes alteradas" e "verificação profunda". O repack
  sempre mantém as entradas intocadas do archive (copiadas verbatim) e
  acrescenta o que vem do `mods/` — isso é transparente ao usuário, que só
  escolhe a pasta de saída.
- **Estado vazio**: sem arquivo do mods que case com o conjunto, o corpo do
  diálogo vira o mesmo padrão de estado vazio do import em lote ("Nada para
  empacotar"), com a dica de `mods/<plataforma>/`; destino e botão somem.
- **Resumo enxuto**: a tabela por parte virou uma linha ("13 partes: 1
  reescrita, 12 copiadas") e os arquivos sem contraparte no archive ficam como
  contagem, sem lista aberta por padrão.
- **Sumário dos arquivos fora do archive**: a linha de aviso ganhou o botão
  **"Sumário"**, que lê a lista completa sob demanda (o preview manda só uma
  amostra) e mostra os caminhos sem contraparte no próprio diálogo.
- **Bindings**: `PsarcService.BuildPsarc(version, destDir)` não recebe mais
  flags — chama o build com verificação estrutural e conjunto completo.

## FFX — Empacotar PSARC ao lado de Exportar/Importar + layout do mods

- **Botão**: o **"Empacotar PSARC…"** saiu do header e agora fica na linha do
  Exportar/Importar (só PS3/PS4), com o mesmo cartão explicativo de hover.
- **Config**: três caminhos **globais** (iguais nas três plataformas) —
  `mods` (default `<app>/data/mods`, ao lado do app), `translated`
  (`<mods>/translated`) e `exports` (`<mods>/exports`). A separação por
  plataforma é interna (`<mods>/<plataforma>`). O diálogo ganhou o input de
  exports com exemplos de caminho, os inputs desceram para baixo das opções e a
  janela/modal passou a ter altura limitada com rolagem.
- **Avisos e validação por plataforma**: o texto do diálogo mostra só a
  plataforma escolhida (PS3/PS4/Steam), com os arquivos que aquela instalação
  precisa. No PS3 a validação exige só o `FFX_Data.psarc`/`FFX-2_Data.psarc`
  da versão ativa; no PS4, só as partes `FFX_Data_P*`/`FFX-2_Data_P*` da
  versão ativa (lacunas de numeração viram aviso). O container/partes da outra
  versão não são exigidos nem listados.
- **Rename**: a pasta `mods/<plataforma>/edits` virou
  `mods/exports/<plataforma>` (JSON/.strings/CSV/XLSX/PO + macrodic). Sem
  migração automática: a pasta antiga não é lida.
- **Defaults na mudança**: config antiga (sem `LayoutVersion`) reseta
  `mods`/`translated`/`exports` para os defaults uma única vez, preservando só
  o caminho do jogo; trocar a pasta mods no diálogo também reseta
  translated/exports dentro da nova raiz.
- **Layout compartilhado**: a resolução de caminhos foi para
  `internal/shared/modslayout` (pacote neutro).

## FFX — suporte ao PS4 (dump MULTI)

- **PSARC multi-parte**: o PS4 divide a árvore em `FFX_Data_P1..P13.psarc` /
  `FFX-2_Data_P1..P8.psarc`. O app abre todas as partes como um `psarc.Set`
  (ordem natural P1..PN, primeira ocorrência ganha) e serve a árvore pelo
  mesmo caminho interno do PS3/PC, sem extrair.
- **Correção do leitor de PSARC**: bloco cru agora é identificado pelo
  `zsize` (0 = cheio, = tamanho = parcial), não pelo primeiro byte `0x78`.
  O PS4 guarda muitos arquivos pequenos sem comprimir; o PS3 não era afetado
  só porque comprime quase tudo. `ProbeFile` valida o header sem abrir o
  índice.
- **Detecção e validação**: PS4 reconhecido pelas partes, `eboot.bin`
  minúsculo, elfs `phyreApp`/`SideStory` e `sce_sys`; `validatePS4` lista
  todas as partes (13 FFX + 8 FFX-2 no dump), avisa lacunas de numeração e a
  parte esperada pela versão ativa. O `EBOOT.BIN` do PS3 não é confundido.
- **Texto/LocKit/macrodic**: o texto PS4 é praticamente idêntico ao PC/PS3
  (498/512 `new_uspc` iguais; `macrodic.dcp` byte-a-byte igual); o LocKit PS4
  (481 registros) é lido pelo mesmo codec e o import v3 por chave realinha.
- **Imagens GNM**: novo codec no `ddsphyre` (header LE de 88 bytes,
  platformId `0x474E4D02`, namespace/instâncias iguais ao DX11). O payload é
  tile 8×8 elementos + Morton; extração/reempacotamento validados contra as
  texturas DX11 gêmeas (ARGB8 byte-a-byte; DXT5 >99% dos blocos únicos na
  posição). O `.dds` é compartilhado e o binário GNM é gerado em `mods/ps4`.
- **Config/UI**: botão PlayStation 4, status do PSARC com N partes e textos de
  somente leitura; a validação da instalação passa a aceitar a pasta de dados
  do console (o PS4 não tem `FFX.exe`).
- **Ferramenta**: `scripts/ps4cov` compara texto, LocKit, macrodic e uma
  amostra de texturas GNM com a árvore PC, sem escrever nas raízes.

## FFX — repack do PSARC (conjunto novo a partir do mods)

- **Repack sem recomprimir o que não mudou**: `internal/platform/psarc`
  ganhou o escritor. As entradas que o `mods/` não toca são copiadas
  **verbatim** (mesmos bytes zlib, mesmo `zsize`) e só as substituídas são
  recomprimidas; as partes sem substituição são copiadas como arquivo. O
  resultado é um conjunto completo, pronto para uso.
- **Layout preservado**: o PSARC real alinha entradas multi-bloco em 8192
  bytes e registra o padding como um slot extra de `zsize` da entrada
  anterior. `DetectLayout`/`InspectLayout` reproduzem e conferem essa regra —
  reempacotar uma parte **sem substituições reproduz o arquivo
  byte-a-byte** (teste com o dump real).
- **Conjunto (PS4)**: `Set.BuildSet` agrupa as substituições pelo archive
  dono, reescreve só as partes afetadas e copia as demais; há checagem de
  espaço livre antes de gravar e a lista de arquivos do `mods` sem contraparte
  no resumo.
- **App**: `PsarcService` (novo módulo de bindings) expõe
  `PsarcBuildDefaults`, `PreviewPsarcBuild`, `BuildPsarc` e
  `SelectPsarcBuildDir`; o diálogo **"Empacotar PSARC…"** (header, apenas
  PS3/PS4) mostra as partes, escolhe a pasta de saída (padrão
  `<mods>/repack/<plataforma>`), grava o conjunto completo ou só as partes
  alteradas e tem verificação profunda opcional. O botão do header tem um
  cartão explicativo no hover, com delay padrão de 450 ms
  (`hoverDelayMs`) para não abrir só de o ponteiro encostar.
- **CLI**: `psarc build-set -in <pasta|psarc> -mods <mods> -out <dir>
  [-only-changed] [-verify] [-deep]` e `psarc verify -in <pasta|psarc>`.
- **Fora do escopo**: sobrescrever a árvore do jogo (o repack sempre escreve
  fora dela) e o `MetaMenu.psarc`/`ffx_GameLauncher.elf`.

## FFX — tradução portátil entre todas as plataformas (chave gtk1)

- **Portabilidade entre todas as plataformas suportadas** (Steam, PS3, PS4 e
  NSW), não apenas Steam×PS3: a chave `gtk1` (identidade lógica independente
  do índice) e o dedupe de plataforma valem para qualquer par de plataformas.
- **Artefatos v3 em todos os formatos** (JSON, PO, `.strings`, CSV, XLSX): a
  row deixa de depender do índice e ganha a chave estável
  `<hash do us>#<ocorrência>[|<name>]` (`common.SourceKey`), atribuída no
  export sobre o pristine completo. JSON v3 passa a ser autocontido
  (`source`/`target` literais, sem dedup e sem `hash` por idioma).
- **Leitura v1/v2 mantida** no backend: a versão vem do marcador do próprio
  arquivo (`format_version`, `version=`, `X-Format-Version`, header do
  CSV/XLSX). O frontend não parseia nem versiona artefato.
- **Import por chave**: `reconcileImportEntryKeys` reescreve a row do
  artefato na coordenada do pristine da plataforma ativa; chave ausente vai
  para `Skipped` (motivo próprio) em vez de cair no índice. Sem pristine, o
  casamento posicional continua com aviso no resumo. O `appcore` passou a
  casar pela mesma chave (o `MatchBySourceHash` virou forçar o modo).
- **Mods por plataforma**: nova config `ModsLocation` (default
  `<game>/mods`), com `translated/` e `images/` compartilhados e
  `<mods>/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data,edits}` por plataforma.
  Escrita sempre no subtree ativo; leitura do layout antigo só no Steam.
- **PS3 importável**: removido o bloqueio de import e o store de texto
  compartilhado; o import/save gravam em `<mods>/ps3` e o preview de uma
  tradução feita no Steam passa a ser o próprio import por chave.
- `psarc build -mods <ModsRoot>` aceita a raiz nova (acha o subtree do PS3) e
  `-platform` força qual usar.
- JSON v3 sem dedup: `json-no-dedup`/dedupe viram equivalentes ao `json`
  (o artefato já é literal); os comandos continuam resolvendo refs de v2.
- **Migração medida**: o store real (`apps/ffx/bin/data/mods`) ainda é v1
  (17 JSON + 16 PO + 7 `.strings` em `translated/text`; 26 JSON + 27
  `.strings` + 19 CSV + 18 XLSX + 18 PO em `edits/`). v1 não é importável
  pelo app novo (falta `source`/`target`), mas a tradução está nos binários
  (`ffx_ps2/`, 2.946 arquivos; `ffx_data/`, 469 `.dds.phyre`): reexportar gera
  v3 com chave, sem depender do app antigo.
- **Imagens**: `.dds`/`.png` continuam as fontes portáteis (`images/`, 13 MB
  no store real) e o `.dds.phyre` é build por plataforma (`ffx_data/`,
  60 MB) — nunca copiado entre Steam e PS3.

## FFX — Refatoração da fronteira `shared` × FFX

- O menu nativo do FFX (`internal/platform/appmenu`) virou
  `apps/ffx/backend/menu`; o navegador de arquivos em carga
  (`entry-table-loading`) foi para o FFX; os DTOs de `.vbf`/instalação foram
  para `internal/families/ffx`.
- O que era duplicado foi para `frontend/shared`: stack de logs (painel,
  drawer, janela, controles, store e buffer), notificações de progresso,
  stores de arquivo ativo/órfãos/imagem/busca/config, menus de exportação e
  tema, e os diálogos de órfãos/mod-guard/duplicatas/prune.
- O `GameApi` ganhou a superfície de plataforma (`openWindow`, `closeWindow`,
  `setTheme`, `getUILog`, `clearUILog`) — é o que permite esses módulos serem
  compartilhados sem importar `bindings/*`.
- O pacote `frontend/shared` agora tem suíte própria (Vitest + jsdom), Biome,
  Oxlint e tsrs: `task install:shared`, `task test:shared`,
  `task check:shared`. Os testes dos módulos movidos foram junto e mockam
  `setCurrentApi()` em vez dos bindings.

## FFX — single instance

- Single instance impede duas instâncias do Spira, inclusive aberto direto
  pela pasta.

## FFX — detecção de instalação pela Steam

- Novo pacote compartilhado `internal/platform/steam`: recebe o app ID e
  devolve o diretório de instalação. A raiz do Steam é descoberta por sistema
  (registry no Windows e caminhos padrão em Linux/macOS), as bibliotecas saem
  de `libraryfolders.vdf` e o caminho final do `installdir` do `appmanifest`.
- O FFX ganhou um `GameInstallService` que chama o detector e aplica a
  validação da família. A detecção automática é silenciosa.
- Startup: caminho vazio sempre detecta; inválido tenta um candidato válido e
  troca sem aviso; sem candidato válido, mantém o caminho atual.
- Validação de `FFX.exe`/`FFX-2.exe` + containers `.vbf`, com aviso de versão
  ativa e botão de detecção no painel.

# 1.2.0

## FFX — import em lote de traduções

- O lote de `<TranslateLocation>/text` passa a aceitar os 5 formatos
  (`.json`, `.strings`, `.csv`, `.xlsx`, `.po`). A varredura é **rasa**:
  subpastas são ignoradas.
- O seletor de formato é compartilhado, **sem seleção padrão**; detectar não
  parseia nem valida texto. Só o formato escolhido é lido.
- A pasta é única para as 4 versões (FFX, FFX-2, Eternal Calm, Last Mission).
  Artefatos de outra versão são ignorados com aviso, não erro.
- `translated/text` e `translated/images` são criados **somente no clique de
  import**. "Importar de…" de texto abre em `translated/text`; o de imagem
  abre em `translated/images`.
- Textos: **texto → binário** em `mods/`; não há inserção no VBF.
- `translated/images` contém apenas **`.dds`** (fonte). O binário `.dds.phyre`
  é gerado em `mods/`; o lote não lê `.dds.phyre` da pasta traduzida.
- Filtros nativos sem `*.*`: "todos os formatos" primeiro e cada extensão
  separada.
- Server mode com timeouts maiores para o preview do lote.

## FFX — formatos de texto v2

- JSON, CSV e XLSX passam a gravar **v2** e continuam lendo **v1**.
- JSON declara `format_version`/`source_lang`/`target_lang` no `metadata` e
  leva a tradução no `text` do idioma alvo (literal); a row não tem mais
  `source`/`target` de conteúdo.
- CSV/XLSX emitem a tradução como linha própria do idioma alvo;
  `source`/`target` viram booleanos de declaração (no máximo uma de cada por
  arquivo, com erro se houver mais de uma) e a versão é detectada pelo header,
  não pelo valor. O `source`/`target` de texto do v1 continua importando para
  não perder traduções antigas. PO fica no formato atual.

## FFX — lint de tags no import

- O import de texto valida as tags do target antes de aplicar: tags
  malformadas, desconhecidas, valor fora do catálogo fixo, cor sem reset,
  itálico sem par e quebra de linha crua (LF/CR/CRLF) bloqueiam só a row.
- O preview mostra o motivo e o log registra arquivo, linha física do artefato
  e key da row; JSON não tem linha por row e usa `line=0`.

# 1.0.0 — primeiro release

Primeiro release público do editor de recursos de FINAL FANTASY X | X-2 HD
Remaster.

## Formatos de texto compatíveis

- Eventos
- Objetos e sistema
- Dicionário de macros
- Loc Kit
- Painéis de ajuda
- Textos de batalha
- Cloud
- Tutorial
- Menu principal

## Formatos de imagem compatíveis

- Texturas Phyre (`.dds.phyre`)
- Exportação em DDS e PNG
- Importação de DDS
- Navegação de containers VBF

## Comum

- Edição por idioma, com os demais idiomas da unidade como referência
  somente-leitura
- Gravação sempre em `mods/`; o original em `data/` não é alterado
- Deduplicação opcional de textos repetidos
- Pré-visualização de texturas
- Exportação de imagens sem alterar o original em `data/`

## Tipos de exportação

- JSON
- Strings
- CSV
- XLSX
- PO

A exportação de texto é feita por família de conteúdo ou por unidade
selecionada. Imagens são exportadas em DDS e PNG.
