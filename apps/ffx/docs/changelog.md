# Changelog do FFX (Spira)

Espelho das mudanÃ§as do app FFX extraÃ­das do
[changelog do projeto](../../../docs/changelog.md) â€” que continua sendo a fonte
completa, com todos os apps. Aqui ficam sÃ³ as entradas que afetam o
FINAL FANTASY X | X-2 HD Remaster.

# NÃ£o lanÃ§ado

## Populate: CLI e leitura/escrita do common preservadas

- **Populate mantÃ©m a classificaÃ§Ã£o estrita**: o macrodic do FFX
  `depc/frpc/itpc/jppc/sppc/uspc` (byte-idÃªntico nas 4 plataformas) continua
  indo para `data/common`; `data/nsw` recebe sÃ³ os especÃ­ficos do Switch (FFX
  `chpc`/`krpc` + os 8 do FFX-2). O app lÃª `data/<plataforma>` completado por
  `data/common` e o save grava em `mods/` no MESMO caminho do original dentro
  do subtree da plataforma (no NSW, `mods/nsw/<TITLE_ID>/romfs/â€¦`), entÃ£o a
  leitura fora do container segue o mesmo caminho do container. Teste de
  regressÃ£o no `common.Env` cobre a fonte common â†’ mods com o prefixo
  `<TITLE_ID>/romfs`.
- **CLI do populate**: `scripts/populate-data` (task
  `task diag:populate PLATFORM=nsw ROOT="<romfs>" [-preview]`) roda o mesmo
  motor do "Popular dados" fora do app, com `-dest`/`-common` para conferir a
  materializaÃ§Ã£o (e `-no-common` para gravar tudo na plataforma).
- **Encoding no NSW lÃª os dois locais**: `reader.PrepareVersion` (charsets +
  macrodic) resolve cada localizaÃ§Ã£o pelo layer do `Env` (plataforma â†’
  `data/common`), entÃ£o o dicionÃ¡rio publicado sai completo com o macrodic
  dividido (`chpc`/`krpc` em `data/nsw`, `uspc`/`jppc`/â€¦ em `data/common`).
  Testes novos no NSW (`codecs/reader` e `service`) conferem que as tags
  `{MCR}` resolvem â€” o `azit0300` decodifica `{MCR:s06:l29:"Cid"}` nos
  diÃ¡logos do editor.
- **Teste de encoding do macrodic por plataforma**:
  `TestMacrodicAllLanguagesLoadedPerPlatform` (`codecs/reader`) confere, para
  `steam`/`ps3`/`ps4`/`nsw` Ã— FFX/FFX-2, que `reader.InitializeInternals`
  carrega todos os idiomas do macrodic vÃ¡lidos em `data/<plataforma>` âˆª
  `data/common` â€” havendo qualquer macrodic em data, usa sÃ³ o data (sem
  completar com container); sÃ³ quando nÃ£o hÃ¡ nada em data cai para o container
  (`.vbf`/`.psarc`) com a lista completa de idiomas suportados. Nas fontes
  atuais todas as plataformas carregam todos os idiomas presentes no data.

## ConfiguraÃ§Ãµes do Switch sem textos do Steam

- **Aviso do Switch enxuto**: o diÃ¡logo de ConfiguraÃ§Ãµes no Nintendo Switch
  mostra sÃ³ `Switch: aponte a pasta romfs do dump (ex.: â€¦\0100FE500D0CA000\romfs).`
  â€” saem a explicaÃ§Ã£o dos `.vbf` de `romfs/data` (texto/texturas NVN/Extrair) e
  a nota do store de mods (`<TITLE_ID>/romfs`, exefs), que descrevem o container
  do jogo e nÃ£o o campo de configuraÃ§Ã£o. O hint do campo do romfs
  (`Dele saem os containers .vbf do dumpâ€¦ Vazio desliga as raÃ­zes VBF.`) sai no
  Switch e fica sÃ³ no Steam.
- **Campo do romfs sem a regra do executÃ¡vel**: no Switch o campo "Pasta romfs
  do dump" nÃ£o passa pela checagem de nome `FFX.exe`/`FFX-2.exe` (dÃ¡ para digitar
  o caminho do dump), o botÃ£o **Detectar automaticamente** (sÃ³ Steam) some, o
  seletor Ã© de pasta (`Procurar pasta`), a validaÃ§Ã£o `ValidateGameInstall` parte
  do prÃ³prio campo do romfs e o campo **Arquivos originais do jogo** fica
  desabilitado como no Steam (`<app>/data/nsw` Ã© derivado). Trocar para o Switch
  nÃ£o herda o caminho do Steam no commit otimista.

## Aviso de mods Ã³rfÃ£os sem falso positivo (.vbf com prefixo/data)

- **Contraparte do mods no `.vbf`**: o alerta de arquivos em `mods/` sem
  contraparte passa a aceitar o prefixo de container (`common_data/` no
  `Common_Data.vbf` do Switch, `metamenu/` etc.) â€” os binÃ¡rios sob o prefixo
  nÃ£o sÃ£o mais reportados como Ã³rfÃ£os (eram 560 no `mods/nsw`).
- **Contraparte em `data/`**: o mesmo check resolve o caminho na Ã¡rvore `data/`
  da plataforma ativa (e no complemento `data/common`); sÃ³ avisa quando o
  arquivo de `mods/` nÃ£o existe em nenhum container **nem** em `data/`.

## Texto de container (.vbf/PSARC) editÃ¡vel e gravado em mods/

- **Container somente leitura, entrada editÃ¡vel**: a coluna Traduzido nÃ£o
  bloqueia mais toda entrada vinda do navegador de container. BinÃ¡rios de texto
  (`events`, `battletext`, `cloud`, `tutorial`, `menumain`, `help`, `macro`,
  `objects`, `lockit`) abrem no editor pelo clique (e por `Enter`) e o
  **Salvar grava em `mods/`** â€” mesmo tratamento do PSARC, sem escrita nem
  inserÃ§Ã£o direta no `.vbf`/PSARC. O PSARC Ã© reempacotado Ã  parte em **Empacotar
  PSARC**.
- **Aviso de console**: o diÃ¡logo de ConfiguraÃ§Ãµes em PS3/PS4 passa a descrever
  que o editor grava em `mods/<plataforma>/` e o repack Ã© pelo **Empacotar
  PSARC** (deixa de dizer que salvar texto no console Ã© TODO).

## Multi-escopo: USRDIR do PS3 nÃ£o Ã© Ã¡rvore extraÃ­da

- **DetecÃ§Ã£o de Ã¡rvore**: `isGameTreeDir` exige raiz de localizaÃ§Ã£o com
  arquivos (`ffx_ps2/<versÃ£o>/master/new_uspc/...`). O `USRDIR` do PS3 com sÃ³
  `ffx_encoding` em `ffx_ps2/` agora cai na materializaÃ§Ã£o dos `.psarc`; o
  escopo `ffx2/ps3` deixa de falhar com `no objects with text data found`.

## Import completa a base com as linhas do pristine

- **Import sobre o binÃ¡rio existente**: a base do import (store mods-first) Ã©
  completada com as rows do pristine (`data/`) ausentes no binÃ¡rio em `mods/`;
  o apply deixa de abortar com `o binÃ¡rio nÃ£o aceita menos linhas que o
  original` (`name_txt`/`btlend_txt` no Steam) e as rows do artefato nessas
  coordenadas voltam a casar. A poda segue removendo sÃ³ as Ã³rfÃ£s.

## Tela unificada "Importar texto" (avulso) no appmenu

- **Nova tela** (`Texto â–¸ Importar textoâ€¦`, `/w/#text-import`): substitui o
  submenu `Importar â–¸ kind â–¸ formato` por um import avulso com abas **Arquivo**
  e **Pasta**, independente da aba/versÃ£o/plataforma ativa.
  `Importar multi-escopo (translated/text)â€¦` vira item irmÃ£o em `Texto`.
- **Aba Arquivo**: botÃ£o inicial aponta o binÃ¡rio primeiro (`.bin`/`.dcp`/
  `.sps2`/`.msb`); o texto compatÃ­vel ao lado (mesmo nome-base + extensÃ£o de
  artefato) Ã© carregado sozinho; sem texto vÃ¡lido abre o seletor de texto; os
  campos tÃªm Ã­cone de pasta para trocar o arquivo e reusar o botÃ£o inicial
  reseta o texto anterior.
- **Aba Pasta**: varredura recursiva de binÃ¡rios; procura texto ao lado e sÃ³
  pede a pasta de textos quando nenhum texto compatÃ­vel Ã© achado; resumo com
  contagens (verde quando iguais e > 0), avisos/erros e versÃµes/plataformas +
  GTK casada apenas como informaÃ§Ã£o.
- **AplicaÃ§Ã£o**: grava em `imported/` ao lado do binÃ¡rio (original intacto);
  `appcore` ganhou `ProbePointedText`/`ScanPointedText`/`ApplyPointedText`
  reusando `DetectFile`/`importOne` e os filtros de versÃ£o/plataforma. O import
  normal do header segue inalterado.
- **DiagnÃ³stico**: `go run ./scripts/textimport -app ffx -folder â€¦ [-text-folder â€¦]`
  (ou `task diag:textimport APP=ffx â€¦`) chama Probe/Scan sem aplicar; no build
  `server` os seletores nativos retornam vazio e os campos editÃ¡veis aceitam o
  caminho digitado.

## Progresso multi: reserva de espaÃ§o do Ã­cone de conclusÃ£o

- **Progresso multi-escopo**: o Ã­cone de check (conclusÃ£o) passa a reservar espaÃ§o
  em cada linha desde o inÃ­cio do run, evitando deslocamento dos nÃºmeros de
  contagem quando a aÃ§Ã£o conclui (componente compartilhado).

## Multi-escopo: menu sÃ³ com fonte validada e erros especÃ­ficos

- **Menu**: `Exportar multi-escopoâ€¦` e `Importar multi-escopo (translated/text)â€¦`
  sÃ³ ficam habilitados quando a plataforma ativa tem fonte de texto vÃ¡lida
  (Ã¡rvore `ffx_ps2/` nÃ£o vazia, containers VBF/PSARC com headers legÃ­veis ou a
  pasta do `FFX.exe` detectado como fallback de `data/steam` vazia; console sem
  dump/data desabilita com o motivo no tooltip). O estado acompanha
  `AppConfigChanged`.
- **Erros especÃ­ficos**: falhas ao abrir/ler containers VBF/PSARC, extrair
  arquivos para a Ã¡rvore temporÃ¡ria ou ler a fonte entram no motivo/erro do
  escopo e na mensagem final (`nenhuma combinaÃ§Ã£o vÃ¡lida na seleÃ§Ã£o: ...`), em
  vez de virarem â€œ0 itensâ€; o import multi propaga o erro do preparo da
  plataforma e a janela `/w/#multi-export` mantÃ©m `Exportar` desabilitado
  enquanto carrega a disponibilidade ou sem seleÃ§Ã£o.

## FFX â€” Import multi-escopo pelo appmenu

- **Novo import multi-escopo** (`Texto â–¸ Importar â–¸ Importar multi-escopo
  (translated/text)â€¦`, janela `/w/#multi-import`): lÃª `<TranslateLocation>/text`
  (padrÃ£o `<mods>/translated/text`) e aplica as plataformas Ã— versÃµes
  selecionadas numa passada, independente da aba ativa, gravando cada
  plataforma em `<mods>/<segmento>/...` (com a raiz da plataforma preparada
  como no export multi). O import normal (lote/arquivo) segue filtrando sÃ³ a
  plataforma/versÃ£o ativas.
- **Regras**: um formato por vez (o mais recente por `mtime` vem como padrÃ£o;
  seletor com arquivos + data/hora), chips sÃ³ ativam plataformas/versÃµes
  presentes nos artefatos v4 (`gtk1`), banner vermelho de sobrescrita sem aviso
  e a pasta Ã© criada ao abrir a tela. DocumentaÃ§Ã£o em
  [`docs/import-multi-escopo.md`](../../../docs/import-multi-escopo.md).
- **Ajustes do import multi**: a janela mostra loading durante a leitura e o
  banner vermelho sÃ³ aparece depois de carregar artefatos vÃ¡lidos; o apply grava
  o log de aÃ§Ã£o prÃ³prio em `logs/ffx-import-multi-<timestamp>.log`. Linhas
  `common` presentes no artefato mas sem identidade/hash no pristine da
  plataforma sÃ£o puladas (o escopo nÃ£o cai em â€œnenhuma linha aplicÃ¡velâ€);
  entradas irmÃ£s por plataforma com o mesmo `Metadata.ID` sÃ£o somadas no filtro
  de versÃ£o; o parser compartilhado separa entradas do mesmo path por
  `metadata.key` em `.strings`/PO/CSV/XLSX v4. Script
  `scripts/importmulti -app ffx` faz o preview (load) sem importar.
- **Gate funcional de release** (`task test:release`, tag `release`): chamado
  por todo `release:*`; valida export â†’ releitura â†’ traduÃ§Ã£o â†’ preview â†’
  import multi-escopo do FFX nos cinco formatos para ffx/eternalcalm/ffx2/
  lastmiss Ã— steam/ps3/ps4/nsw, com rows `common` + especÃ­ficas de cada
  plataforma, conferindo os binÃ¡rios gravados em mods por plataforma/versÃ£o.

## FFX â€” Pipeline de preparaÃ§Ã£o no export multi + timings de benchmark

- **FFX export multi**: a preparaÃ§Ã£o dos containers (VBF/PSARC) deixou de
  bloquear a leitura do prÃ³ximo escopo. Um produtor Ãºnico carrega as
  plataformas **uma por vez e em ordem** e pode adiantar todas as cargas sem
  esperar o export; o consumidor Ãºnico exporta **uma plataforma por vez**, em
  ordem, esperando a carga daquela plataforma (se jÃ¡ estiver pronta, comeÃ§a na
  hora). NÃ£o hÃ¡ duas cargas nem dois exports em paralelo.
- **Benchmark/log**: o resumo do log de aÃ§Ã£o `export-multi` agora leva
  `timings` (total, preparo total/parede, leitura, espera de preparo, dedupe,
  gravaÃ§Ã£o e, por plataforma/versÃ£o: preparo, espera, leitura, cleanup e
  consumo), alÃ©m de linhas `verbose` por plataforma. Harness opt-in
  `TestMultiExportBenchmarkReal` (`FFX_MULTI_BENCH_CONFIG=<config.json>`) mede
  todas as versÃµes Ã— plataformas.

# 1.3.0

## FFX â€” Export multi sÃ³ com plataformas disponÃ­veis e selects escuros

- **Export multi**: o backend informa a disponibilidade de cada plataforma
  (`MultiExportPlatformAvailability`) numa checagem leve â€” raiz configurada
  com Ã¡rvore `ffx_ps2/` ou container/dump reconhecido (VBF/PSARC/partes). A
  janela desativa os chips sem jogo/dados vÃ¡lidos (com o motivo no `title`),
  nunca seleciona uma plataforma indisponÃ­vel por padrÃ£o e cai na primeira
  disponÃ­vel quando a plataforma ativa nÃ£o serve; `ChipToggleGroup` ganhou
  `disabled`/`title` por item.
- **Tema escuro nos seletores**: o `SelectMenu` compartilhado (mesmo
  `DropdownMenu` Radix do seletor de idiomas, no tema do app) substituiu o
  `<select>` nativo no formato do export multi; no Linux/WebKitGTK o popup
  nativo abria branco no tema escuro. `color-scheme: light` em `:root` e
  `color-scheme: dark` em `.dark` mantÃ©m os demais controles nativos no tema
  certo.

## FFX â€” Menu nativo apenas na janela principal no Linux

- **Causa (Wails v3.1.0)**: no Linux o `run()` do WebviewWindow anexa o menu
  global (`app.Menu.Set`) a qualquer janela sem menu explÃ­cito, ignorando
  `UseApplicationMenu` (no Windows o flag Ã© respeitado). Assim o appmenu
  aparecia dentro das janelas filhas (export multi-escopo, config, logs,
  Sobre etc.) e na janela do updater.
- **CorreÃ§Ã£o**: `appwindows.InstallMenuOnlyOnMain` registra um hook
  `Window.OnCreate` que chama `SetMenu(nil)` em toda janela criada fora da
  principal (`main`), marcando-a sem menu antes de nascer (inclusive as
  janelas do updater). O menu fica sÃ³ na janela principal.

## FFX â€” Build e pacotes Linux (Docker): .deb, .rpm e AppImage

- **Build Linux via Docker**: `task build:linux:ffx` gera
  `apps/ffx/bin/spira` usando a imagem `wails-cross` (`golang:1.27-trixie` +
  `wails3` + `file` + `dpkg-dev`), montando a raiz do monorepo em `/app` e
  compilando em `/app/apps/ffx`.
- **VersÃµes nos builds Docker**: o `build:docker` passa `RELEASE_VERSION` e
  `APP_VERSION` (lidos de `VERSION`/`apps/ffx/VERSION`) ao `docker run` e o
  `build.sh` da imagem injeta `-X main.currentVersion`/`-X main.appVersion` no
  ELF do FFX; os configs `nfpm.yaml` usam `${RELEASE_VERSION}` em vez de versÃ£o
  fixa nos pacotes `.deb`/`.rpm`.
- **`task package:linux:ffx`**: gera os pacotes soltos do FFX (`.deb`/`.rpm` de
  `spira`, AppImage `spira-x86_64.AppImage` e portÃ¡til).
- **Dados gravÃ¡veis no Linux**: com o executÃ¡vel read-only (`.deb`/AppImage),
  o FFX usa `~/.local/share/ff-resources/ffx` (respeitando `XDG_DATA_HOME`).
  Windows permanece portÃ¡til, sem instalador.
- **Auto-update no Linux**: o matcher do updater escolhe `.AppImage` quando
  roda de AppImage e `.zip`/`.tar.gz`/`.tgz` portÃ¡teis nos demais casos,
  ignorando `.deb`/`.rpm`; o AppImage Ã© trocado pelo prÃ³prio arquivo
  `$APPIMAGE` e o portÃ¡til em pasta gravÃ¡vel do usuÃ¡rio. Em instalaÃ§Ã£o
  `.deb`/`.rpm` (binÃ¡rio em `/usr/local/bin` sem escrita) o check de startup
  fica desligado e â€œProcurar atualizaÃ§Ãµesâ€ mostra um aviso para atualizar pelo
  gerenciador de pacotes.

## FFX â€” Log por aÃ§Ã£o do appmenu (export multi em .log separado)

- **ServiÃ§o reutilizÃ¡vel**: `internal/shared/logging.ActionLogService` abre um
  arquivo `.log` prÃ³prio por aÃ§Ã£o (ex.: `export-multi`) em `logs/`, separado do
  log de sessÃ£o do app, no mesmo formato JSON Lines do app (eventos
  `action.summary`/`action.details`, com os campos base de sessÃ£o/app).
- **Export multi**: passou a usar o serviÃ§o. O resumo Ã© gravado sempre; os
  detalhes completos (arquivos, divergÃªncias, warnings) sÃ³ em
  `VERBOSE_MODE=1`, mantendo o modo normal leve. Preparado para as demais
  funÃ§Ãµes do appmenu adotarem o mesmo log separado.

## FFX â€” Export multi-escopo mais rÃ¡pido (plataforma-major, cache e filtro na leitura)

- **FFX â€” plataforma-major e materializaÃ§Ã£o Ãºnica**: o export multi agora
  prepara cada plataforma uma vez (um `populate.BuildIndex` + extraÃ§Ã£o para o
  temp tree) e lÃª todas as versÃµes selecionadas daquela plataforma antes de
  passar para a prÃ³xima. Antes o mesmo container era reindexado/reextraÃ­do uma
  vez por versÃ£o (4Ã— por plataforma com todas as versÃµes). O progresso ganhou o
  passo `Preparando <plataforma>` e a ordem dos passos virou plataforma-major.
- **FFX â€” events sem carga dupla**: o multi-export descobre os IDs de event sÃ³
  com `Discover` (ReadDir) e lÃª cada event direto da fonte; nÃ£o carrega mais o
  store global inteiro sÃ³ para obter a lista de IDs e reler tudo em seguida.
  A invalidaÃ§Ã£o de caches passou a ser uma vez por plataforma, nÃ£o por versÃ£o.
- **FFX â€” filtro de idiomas na leitura**: `languages` agora tambÃ©m corta a
  leitura dos arquivos de localizaÃ§Ã£o (events, help, lockit, macro, tabelas),
  mantendo o idioma fonte/default para tamanho das rows e chave gtk1. O filtro
  de saÃ­da do artefato continua igual.

## FFX â€” Exportar multi-escopo: chips, dedupes e idiomas

- **SeleÃ§Ã£o em chips**: a janela do export multi usa os chips compartilhados
  (`ChipToggleGroup` em `frontend/shared`), com versÃµes do jogo e plataformas no
  mesmo azul da checkbox marcada (`bg-primary` + texto de contraste); o texto
  explicativo do topo virou um Ã­cone de ajuda (popover) no canto superior
  direito.
- **Um artefato por kind, sempre unindo a seleÃ§Ã£o**: o export multi grava um
  arquivo por tipo de texto (`events`, `objects`, `macro_dictionary`, `help`,
  `lockit`, etc.) com todas as versÃµes Ã— plataformas selecionadas fundidas.
  SaÃ­ram â€œUnir em um arquivoâ€ e o dedupe de plataforma opcional.
- **Dedupe**: o de plataforma (common para portÃ¡veis; especÃ­ficas, ContentOnly e
  divergÃªncias mantÃªm a plataforma real de origem) Ã© sempre executado no
  backend, sem controle do usuÃ¡rio; o de conteÃºdo (v2) Ã© selecionÃ¡vel,
  **marcado por padrÃ£o** (`disable_dedupe` desliga o passe v2 e o colapso
  `$hash` dos formatters).
- **Formato e idiomas no grid**: o dropdown Formato foi para o grid; o seletor
  de idiomas de exportaÃ§Ã£o virou o `ExportLangsMenu` compartilhado
  (`frontend/shared`) e Ã© usado no header e no export multi. Enviar
  `languages` filtra os idiomas de localizaÃ§Ã£o (vazio = todos) e o usuÃ¡rio pode
  deixar todos marcados (â€œTodosâ€) ou escolher um subconjunto.
- **Nome do artefato sem `multi`**: o token de plataforma do nome Ã© a seleÃ§Ã£o
  real unida por hÃ­fen (ex.: `events_all_localizations_US_BR_ffx_steam-ps3.json`).
- **Progresso sem modal duplicado**: a janela mostra a tela de loading com os
  passos do progresso compartilhado (leitura por versÃ£oÃ—plataforma, dedupe de
  plataforma, dedupe de conteÃºdo e gravaÃ§Ã£o por kind). Os snapshots carregam
  `window: "multi-export"`; o `ProgressModal` da janela principal ignora
  batches destinados a janelas filhas, evitando o modal de conclusÃ£o escondido
  atrÃ¡s da janela modal do export multi.

## FFX â€” Encoding CJK: repetiÃ§Ãµes auditadas e slots mortos corrigidos

- **Auditoria das tabelas de encoding CJK** (`scripts/cjk_encoding_audit`,
  cruza as tabelas com os glifos da font `.dds.phyre` e com o texto real do
  jogo): ch/jp/kr nÃ£o tÃªm repetiÃ§Ã£o problemÃ¡tica â€” as repetiÃ§Ãµes de cn sÃ£o
  fusÃµes de homÃ³grafos Tradâ†’Simpl (genuÃ­nas) e o charset cn nÃ£o Ã© usado por
  nenhum idioma suportado. O round-trip decodeâ†’encodeâ†’decode jÃ¡ era estÃ¡vel
  (as "duas tabelas" existem: `byteToChar` + `charToByte` canÃ´nico + tokens
  `{PUA:XX:CHAR}`).
- **CorreÃ§Ã£o â€” slots mortos**: o FFX2_ch terminava em 37 slots que o formato
  de texto nÃ£o alcanÃ§a (cÃ³digo > `0x84F`: è­½è„ˆå¯Œâ€¦é¡è­¬æ­å§‘å¨˜â€¦æ¨¹å€«è„…). CodificÃ¡-los
  corrompia em silÃªncio (`é¡` saÃ­a como `æ‡¼â£`). Agora `CharToBytes` falha com
  `ErrSlotUnencodable` â€” o chamador loga e pula, como caractere desconhecido â€”
  em vez de corromper o round-trip. RegressÃ£o em
  `codecs/converter/encoding_roundtrip_test.go`.

## FFX â€” Importar imagens apontadas (`/w/#image-import`)

- **Nova janela filha** (conteÃºdo compartilhado, espelho da extraÃ§Ã£o apontada):
  o binÃ¡rio Ã© apontado, a imagem Ã© visualizada (box esquerdo) e o .dds
  escolhido aparece ao lado (box direito â€” 50% para cada, quebrando a linha em
  telas estreitas). Menu: Imagens â–¸ Importar imagensâ€¦.
- **Import avulso sem hierarquia de diretÃ³rios**: a lista Ã© sÃ³ SELEÃ‡ÃƒO (o
  importar Ã© exclusivamente o botÃ£o do rodapÃ© â€” nÃ£o hÃ¡ botÃ£o de importar nas
  linhas); o DDS se escolhe no slot pontilhado do box de preview, e o botÃ£o
  "Trocar DDSâ€¦" troca o par a qualquer momento â€” a seleÃ§Ã£o nunca bloqueia a
  mudanÃ§a. O .dds casa por formato+dimensÃµes (dispensa nome) com a imagem
  selecionada â€” servindo, vira par (preview mostra binÃ¡rio + DDS); nÃ£o
  servindo, abre modal de rejeiÃ§Ã£o e o DDS Ã© descartado. A borda pontilhada
  existe enquanto nÃ£o hÃ¡ DDS para a imagem, INCLUSIVE com o diÃ¡logo de
  arquivo aberto â€” nesse perÃ­odo sÃ³ os botÃµes desabilitam; o texto
  "decodificando" aparece apenas na decodificaÃ§Ã£o real (DDS ou binÃ¡rio). O
  topo mantÃ©m sÃ³ "Selecionar vÃ¡riasâ€¦" (em lote: casa sozinho por
  nome+formato+dimensÃµes, 1:1, primeiroDDS-first) e a lista destaca EM AZUL
  os itens com par vÃ¡lido pronto para inserir. Os dois boxes de prÃ©via tÃªm
  dimensÃµes CONSTANTES (linhas iguais do grid, lado a lado ou empilhadas):
  abrir o diÃ¡logo, carregar prÃ©via ou trocar de estado nÃ£o redimensiona o
  layout. O input do caminho mostra o FINAL do caminho (o arquivo sempre
  visÃ­vel, comeÃ§o oculto); clicar/focar seleciona o caminho inteiro.
- **Comparador de conteÃºdo idÃªntico** (a rÃ©gua do Ã­ndice de cÃ³pias do app â€”
  `ddsphyre.PayloadHash` no FFX, com validaÃ§Ã£o de formato/dimensÃµes/mips
  antes): DDS que produz o MESMO conteÃºdo do binÃ¡rio sai do lote de importaÃ§Ã£o
  e DESLIGA o importar â€” gravar seria um no-op; nunca Ã© erro. O aviso Ã© sÃ³ o
  badge "conteÃºdo idÃªntico" no box do DDS (sem banner nem lista de nomes).
- **SaÃ­da em `imported/` ao lado do binÃ¡rio** â€” convenÃ§Ã£o Ãºnica e
  reaproveitÃ¡vel em `internal/shared/pointedimport`: todos os importados da
  mesma origem gravam na mesma pasta com o basename real (reimportar
  sobrescreve, sem acumular variantes). O FFX empacota sobre o phyre apontado
  (`ddsphyre.PackDDS`) com validaÃ§Ã£o explÃ­cita de formato/dimensÃµes/mips em
  todas as plataformas (o `PackDDS` sÃ³ checava dimensÃµes/mips em GNM/NVN).
- **Nenhum caminho canÃ´nico do app participa** (mesma rÃ©gua do extrair
  apontado): o jogo e as pastas do app nÃ£o sÃ£o tocados. Fachada por app â€” o
  contrato GameApi (`selectImportBinaries`, `selectImportDDS`,
  `selectImportDDSFiles`, `previewImageFile`, `importPointedImages`) Ã© ligado
  pelo adapter do app ao seu serviÃ§o (no FFX, `.dds.phyre`).

## FFX â€” Separar/Unir artefatos, menu Texto e dedupe com versÃ£o

- **Tela Separar/Unir** (`/w/#separate` e `/w/#join`, mesmo componente
  compartilhado, chunk lazy): um `_all` vira um artefato por arquivo
  interno numa subpasta ao lado da entrada; N arquivos voltam a um Ãºnico
  `_all` (nome derivado, editÃ¡vel na tela). Engine em
  `internal/shared/artifact/splitjoin.go` sobre o mesmo probe do
  conversor; serviÃ§o `artifactconvert` ganha os mÃ©todos
  Preview/Split/Join com a guarda de app ligada. O formato nunca muda.
- **VersÃ£o de escrita manter-ou-subir**: a escrita em gramÃ¡tica antiga
  mora sÃ³ nestas ferramentas (e no atalho dedupe/resolver) via
  `Options.WriteVersion` â€” v2 sai v2 (gravadores v2 ligados nos cinco
  formatos), v3 sai v3, e o v1 (sem gravador) sobe para a atual com
  aviso no preview; nunca hÃ¡ downgrade. O checkbox "Atualizar para a
  versÃ£o mais recente (v3)" forÃ§a a subida.
- **Menu Texto**: Separar/Unir abrem as janelas; o submenu Dedupe (atalhos
  nativos) saiu da raiz para dentro dele. Os atalhos ganham a mesma polÃ­tica
  de versÃ£o (diÃ¡logo Manter/Atualizar no v2; aviso prÃ©vio no v1) e o
  resultado mostra `vX â†’ vY`.
- **Guarda de compatibilidade por app** no shared
  (`Options.ArtifactKeyPrefixes` + `CollectionCompatible`): o app
  declara os prefixos da `Metadata.Key` que aceita (FFX `ffx/â€¦`) e artefato
  de outro app Ã© ignorado com um aviso genÃ©rico, sem detalhe. O conversor nÃ£o
  usa a guarda (segue agnÃ³stico de propÃ³sito); export/import nÃ£o sÃ£o tocados.
- **Dedup por arquivo de saÃ­da**: unir+dedup colapsa repetiÃ§Ãµes entre
  as origens (o ganho cresce com o tamanho do lote); separar+dedup sÃ³
  dentro de cada arquivo separado.

## FFX â€” Popular dados por lista embutida

- **Motor compartilhado** em `internal/shared/populate`: codec da lista
  congelada (formato FFPL â€” as listas do FFX nÃ£o mudaram), Ã­ndice
  em mapa, preview/populate por complemento e escrita atÃ´mica. O FFX
  (`internal/families/ffx/populate`) vira adaptador fino sobre ele.
- **Hash conferido nas duas pontas**: alÃ©m da fonte (jÃ¡ recusava hash
  divergente), o destino existente agora sÃ³ Ã© pulado se tamanho **e**
  xxh64 baterem â€” mesmo tamanho corrompido ou Ã¡rvore de outra plataforma
  Ã© reparado; e toda escrita Ã© conferida por releitura (hash pÃ³s-escrita).
  Nenhum formato de container (VBF/PSARC) tem hash de conteÃºdo interno
  capaz de detectar traduÃ§Ã£o inserida â€” a Ã¢ncora pristine Ã© a lista
  embutida, externa ao container.
- **Tela compartilhada** `/w/#populate` (chunk lazy, como o Conversor):
  anÃ¡lise antecipada com o resumo completo (a gravar/reparar/jÃ¡ pristine/
  faltantes, amostras), confirmaÃ§Ã£o e desfecho. O menu do FFX sÃ³ abre a
  janela; o fluxo de message boxes do FFX saiu. O item do Conversor foi
  renomeado para **Conversor de artefatos**.

## FFX â€” Export uniforme: `exports/` Ãºnica, plataforma no nome

- **ConvenÃ§Ã£o Ãºnica de nome de artefato de texto** em
  `internal/shared/artifact` (`ArtifactNameSpec` + `ResolveExportPath`/
  `ExportText`), junto aos formatos: base+escopo, par de idiomas,
  qualificadores do app (versÃ£o/part) e **plataforma por Ãºltimo**
  (`events_all_localizations_US_BR_ffx_ps3.json`). As fachadas de cada
  app sÃ³ traduzem kind/raiz; app novo herda nome+gravaÃ§Ã£o de graÃ§a.
- **FFX (LayoutVersion 5)**: artefatos saem da subpasta
  `exports/<plataforma>/` para a pasta Ãºnica `exports/` â€” migraÃ§Ã£o move e
  renomeia os existentes (sem sobrescrever), leitura mantÃ©m fallback para
  nome/pasta antigos. BinÃ¡rios seguem por plataforma.

## FFX â€” Popular dados por lista embutida (menu nativo)

- **Item de menu novo**: *Arquivo â–¸ Popular dados da plataforma ativaâ€¦*
  (Wails, message boxes nativos, sem frontend) â€” preview com a contagem da
  lista e o alerta de fonte, confirmaÃ§Ã£o, populate por complemento e resumo
  (gravados/reparados/pulados/faltantes/divergentes). Sempre a plataforma
  ativa e as duas versÃµes (FFX + FFX-2), todos os idiomas da lista.
- **Lista congelada por plataforma, embutida no binÃ¡rio**:
  `populate/lists/<plataforma>.bin.gz` (formato binÃ¡rio com checksum xxh64,
  `go:embed`, sem ediÃ§Ã£o pelo usuÃ¡rio e sem fallback para disco). Gerada uma
  vez por `scripts/populate-list` dos caminhos de `data/steam` contra os
  containers de cada plataforma (Steam 14.708, PS3 12.050, PS4 12.035,
  NSW 7.761 entradas), jÃ¡ com caminho nativo, tamanho e hash pristine por
  plataforma. Em runtime o populate depende sÃ³ da lista embutida e dos
  containers configurados â€” app novo e vazio popula atÃ© o prÃ³prio Steam.
  SÃ³ entram **formatos compatÃ­veis com o app** (`service.IsServableRel`):
  texto servÃ­vel e imagens `.dds.phyre`; arquivos internos do runtime do
  jogo (`texlist.txt`, cache `.ftc`, Ã¡udio/vÃ­deo) ficam fora. ExceÃ§Ã£o: a
  pasta `flash/*.swf` entra â€” sÃ£o as fontes de letras do menu especial
  adicionado ao remaster, editÃ¡veis externamente com o
  [JPEXS Decompiler](https://github.com/jindrapetrik/jpexs-decompiler)
  (limite do formato: a fonte embutida sÃ³ admite substituiÃ§Ã£o/redesenho de
  glifos jÃ¡ existentes â€” nÃ£o permite criar glifo novo nem adicionar
  caractere inexistente; texto do menu especial sÃ³ pode usar caracteres jÃ¡
  presentes na fonte daquele `.swf`).
  Os idiomas da lista sÃ£o os do dump fonte â€” dumps ocidentais de console
  nÃ£o trazem CJK; outra fonte/regiÃ£o regenera a lista sob demanda
  (`gen:populate-list` + commit do `.bin` novo). Arquivos que existam sÃ³ na
  plataforma de destino nÃ£o entram na lista.
- **Integridade**: escrita atÃ´mica (tmp+rename); existente com tamanho
  divergente Ã© reparado; hash da fonte â‰  lista recusa a escrita â€” fonte
  nÃ£o-pristine (PSARC recriado com a traduÃ§Ã£o, `.vbf` appendado por
  ferramenta externa) Ã© detectada arquivo a arquivo. O app nunca modifica
  o container de origem.
- **Removido** o espelho entre plataformas
  (`PopulateDataBetweenPlatforms`, cÃ³pia de `data/<origem>`): os bytes
  corretos de imagens/LocKit sÃ£o os do container da prÃ³pria plataforma.
  A extraÃ§Ã£o total de um container (`populate.Populate`) fica sÃ³ para os
  fixtures de teste.

## FFX â€” Switch: binÃ¡rios do NSW sob `<TITLE_ID>/romfs`

- **Prefixo obrigatÃ³rio no overlay do NSW**: os binÃ¡rios salvos no Switch
  iam para `mods/nsw/<caminho interno>` (ffx_ps2/â€¦, ffx_data/â€¦), onde o
  jogo nÃ£o os vÃª â€” sem injetar no `.vbf`, o arquivo solto sÃ³ Ã© aplicado por
  cima do container a partir de `<TITLE_ID>/romfs/<caminho interno>`. Agora
  o destino Ã© `mods/nsw/<TITLE_ID>/romfs/<caminho interno>` para texto e
  imagens `.dds.phyre`. O segmento de binÃ¡rio do `modslayout` foi separado
  do de exportaÃ§Ã£o: `exports/nsw`, `translated/` e `images/` nÃ£o ganham o
  prefixo. Steam/PS3/PS4 inalterados.
- **TÃ­tulo resolvido da origem, com fallback constante**: o
  `ResolveNSWTitleSegment` lÃª a pasta do dump configurada â€” segmento de 16
  hex (qualquer title id, em geral antes do `romfs/`) e `romfs/` presentes
  no caminho mandam; o que faltar (apontar `romfs/data`, pasta com `.vbf`
  soltos, nada configurado) cai para a constante `0100FE500D0CA000/romfs`.
  A config reaplica o segmento ao carregar, ao trocar de plataforma e ao
  trocar a pasta do dump.
- **MigraÃ§Ã£o de layout 4**: binÃ¡rios do NSW salvos no formato antigo em
  `mods/nsw/{ffx_ps2,ffx_data,ffx-2_data}` sÃ£o movidos uma vez para sob o
  tÃ­tulo resolvido, sem mesclar destino existente e sem fallback de
  leitura (mesma regra das migraÃ§Ãµes 2/3).

## FFX â€” Switch: todos os .vbf na Ã¡rvore e mensagens sem .exe

- **Todos os containers, nÃ£o sÃ³ dois**: a sidebar listava apenas
  `FFX_Data.vbf`/`FFX2_Data.vbf` (filtro `isContentVbf` em `ListVbfRoots`). O
  dump do Switch tem **quatro** em `romfs/data` â€” `Common_Data.vbf`,
  `metamenu.vbf` e os dois de conteÃºdo â€” e a pasta do jogo do Steam tambÃ©m
  pode ter mais. Agora entram todos; os de conteÃºdo vÃªm primeiro
  (`sortVbfRootsContentFirst`: FFX, FFX-2, depois os extras em ordem
  alfabÃ©tica) e cada container abre o prÃ³prio Ã­ndice. Arquivo que o app nÃ£o
  serve continua aparecendo na Ã¡rvore, com o aviso na abertura.
- **`common_data/` nÃ£o Ã© "formato incompatÃ­vel"**: `Common_Data.vbf` guarda
  tudo sob a raiz prÃ³pria `common_data/` e o `metamenu.vbf` sob `metamenu/`.
  O matcher de caminho comparava o caminho interno cru com o caminho canÃ´nico
  de `data/` e nÃ£o reconhecia **nenhum** arquivo desses containers â€” texto,
  textura, nada. Agora a raiz do container Ã© separada do caminho canÃ´nico
  (`splitVbfContainerPrefix`) e o overlay lÃª o caminho real (`prefix +
  canÃ´nico`): eventos, batalha, help, cloud, objects e macro do Common_Data
  abrem como no container de conteÃºdo.
- **Textura fora da raiz da versÃ£o tambÃ©m abre**: `common_data/gamedata/
  comdata/nvn` (pool compartilhado de texturas) e `metamenu/gamedata/ps3data/
  menucredit` nÃ£o tÃªm caminho canÃ´nico em `data/` para o `ddsphyre.RelPath`
  montar. O matcher passou a reconhecer **qualquer** `.dds.phyre` pelo
  formato (`Loose`), e a abertura lÃª os bytes direto do container (mods/
  primeiro quando ligado) para extrair DDS/PNG. O import grava a substituiÃ§Ã£o
  no mesmo caminho interno do container.
- **`Common_Data` nas duas abas**: o Ã­ndice do Common_Data tem
  `common_data/ffx_ps2/ffx` e `common_data/ffx_ps2/ffx2`. A raiz passou a
  carregar `versions` (detectado no Ã­ndice, nÃ£o pelo nome) e o filtro da
  sidebar usa essa lista: o Common_Data aparece nas abas **FFX e FFX-2**;
  `FFX_Data`/`FFX2_Data` continuam sÃ³ na prÃ³pria aba (o lockit do ffx2 dentro
  do FFX_Data nÃ£o conta como Ã¡rvore).
- **Mensagens sem `.exe` no Switch**: o aviso de "nenhum container .vbf"
  mandava apontar `FFX.exe`/`FFX-2.exe` â€” que o romfs nÃ£o tem. Passou a ser
  por plataforma: no Switch pede a **pasta romfs do dump** (e, com o caminho
  preenchido, procura nela e no `data/` dentro). O mesmo vale para a
  validaÃ§Ã£o da instalaÃ§Ã£o (`ValidateGameInstallAt`): "a pasta romfs do dump
  nÃ£o existe", "no Switch o campo guarda a PASTA romfsâ€¦" e "nÃ£o Ã© um dump do
  Switch: nenhum .vbf na pasta nem em data/".
- **Nada de recusa silenciosa**: `NormalizeGameRomfs` exigia os marcadores do
  `DetectPlatform`. Dump sem `Common_Data.vbf`, ou a pasta do tÃ­tulo
  (`0100FE500D0CA000`) em vez do `romfs`, eram descartados em silÃªncio â€” o
  campo voltava ao valor anterior e a Ã¡rvore aparecia vazia sem explicaÃ§Ã£o.
  Agora aceita tambÃ©m pasta com `romfs/` dentro e pasta com `.vbf` soltos; a
  varredura (`nswContainerDirs`) desce no `romfs/` nos dois casos, e o
  `hasNSWMarkers` reconhece o dump por lÃ¡ tambÃ©m.
- **Ãrvore local do Switch sempre local**: `GameFilesLocation` do NSW Ã©
  `<app>/data/nsw` e o **dump vive no campo do executÃ¡vel**. A chave da
  plataforma (`NSWGameFilesLocation`) Ã© forÃ§ada junto â€” `GetLocation` dÃ¡
  preferÃªncia a ela, entÃ£o uma config antiga com o caminho do dump nessa chave
  anulava a Ã¡rvore pristine e o container era lido como Ã¡rvore solta.

## FFX â€” Recarregar reabre a fonte (PSARC)

- **Reload reabre o overlay**: o botÃ£o Recarregar (`coldReload`) chama
  `GameContentService.Refresh` **antes** de listar. No PS3/PS4 isso reabre o
  conjunto PSARC da raiz/versÃ£o ativas (`common.RefreshPsarcForRoot`): renomear
  ou mover o arquivo com o app aberto passa a valer sem reiniciar. No Steam Ã©
  no-op â€” as raÃ­zes `.vbf` jÃ¡ sÃ£o varridas a cada listagem. Antes, sem PSARC no
  boot, o overlay ficava fechado atÃ© reiniciar.
- **Idempotente**: `RefreshPsarcForRoot` compara os caminhos do conjunto ativo
  com os candidatos da raiz e nÃ£o fecha nem relÃª o TOC quando jÃ¡ Ã© o mesmo
  conjunto (o reload pode ser clicado vÃ¡rias vezes).
- **Config junto**: o reload tambÃ©m relÃª o snapshot de config, para o cabeÃ§alho
  do grupo (`PSARC (arquivo, N partes)`) refletir o overlay recÃ©m-aberto.

## FFX â€” progresso do repack em volume e log enxuto

- **Barra por bytes**: o step do "Empacotar PSARC" deixou de contar partes
  (1/1 no PS3) e passou a acompanhar o VOLUME gravado â€” `2.1 GB/5.1 GB`. O
  total Ã© o planejado (`PlannedBytes`, o mesmo `bytes_complete` do preview) e
  o acumulado vem da escrita real: `BuildOptions.OnWrite` no `buildArchive`
  (header/TOC/entradas reaproveitadas/padding), `copyFile` das partes
  intocadas e os soltos copiados ao lado do PSARC.
- **Unidade no progresso**: `StepSpec.Unit`/`StepSnapshot.Unit` (`"bytes"`) e
  `Step.Add(n)` no pacote compartilhado; o modal formata a contagem com
  `formatBytes` quando a unidade Ã© bytes e mantÃ©m `301/301` nas demais aÃ§Ãµes.
- **Log enxuto**: o repack registra sÃ³ **inÃ­cio, fim ou erro**
  (`operation.started`/`operation.finished` + o resumo do destino) â€” nenhuma
  linha por porcentagem ou byte copiado.

## FFX â€” seletor de pasta do repack volta a abrir

- **BotÃ£o sÃ³ com Ã­cone**: em "Empacotar PSARC" o seletor de destino perdeu o
  texto "Escolherâ€¦" â€” sobra o Ã­cone, com `aria-label`/`title` ("Escolher pasta
  de saÃ­da") para leitor de tela e tooltip.
- **DiÃ¡logo nativo**: a pasta inicial do seletor Ã© normalizada para o ancestral
  existente mais prÃ³ximo (`existingDir` em `apps/ffx/backend/dialog`). O Wails
  aplica o caminho com `os.Stat` antes de abrir e, com a saÃ­da sugerida ainda
  inexistente (`<mods>/repack/<plataforma>`, criada sÃ³ no build), o diÃ¡logo nem
  abria â€” o clique parecia morto. A normalizaÃ§Ã£o vale tambÃ©m para os seletores
  de arquivo e "Salvar como".

## FFX â€” navegador de conteÃºdo com VBF e PSARC separados

- **Fachada Ãºnica**: `GameContentService`
  (`apps/ffx/backend/service/game_content.go`) expÃµe `Capabilities`,
  `ListRoots`, `ListDir`, `ListMacroChunks`, `OpenText`, `OpenImage`,
  `ApplyText`, `Extract`, `ExtractImages`, `ImportImage`, `SaveImage`,
  `ReplicateImage`, `ExportText` e `ImageExportPath`. O chamador nÃ£o pergunta a
  plataforma. O repack continua no `PsarcService` (nÃ£o Ã© leitura de
  container).
- **ImplementaÃ§Ãµes separadas**: `vbfSource` (Steam) e `psarcSource` (PS3/PS4)
  implementam o mesmo contrato interno (`game_content_source.go`); o `.vbf`
  nÃ£o tem mais branches de PSARC (`isPsarcTreePath`) e o PSARC deixou de morar
  no fluxo do `.vbf`. `psarc_tree.go` agora expÃµe o lado PSARC inteiro
  (Ã¡rvore, texto, imagem, export, extraÃ§Ã£o de imagens).
- **Sem superfÃ­cie duplicada**: o `VbfService` ficou sÃ³ com os seletores de
  pasta do "Extrair paraâ€¦"; navegar, abrir, aplicar, extrair e exportar Ã©
  sempre `GameContentService`.
- **UI guiada por capacidades**: o grupo da sidebar, o estado vazio e as aÃ§Ãµes
  do menu (extrair binÃ¡rio sÃ³ quando `can_extract`; imagens/texto nos dois)
  vÃªm de `Capabilities`, nÃ£o de `if platform`.
- **Grupo `data/` sÃ³ com Ã¡rvore local**: o grupo de kinds aparece apenas
  quando `<app>/data/<plataforma>` tem binÃ¡rios no disco (`has_local_data`).
  ConteÃºdo que vive sÃ³ no `.vbf`/PSARC nÃ£o conta â€” ele jÃ¡ Ã© navegÃ¡vel no grupo
  do container. O rÃ³tulo voltou a ser `Arquivos de data/<plataforma>`
  (steam|ps3|ps4).

## FFX â€” caminhos por plataforma sem fallback

- **Steam lÃª sempre `<app>/data/steam`**: o `GameExeLocation` define as raÃ­zes
  `.vbf`; o `<app>/data` antigo nÃ£o Ã© lido nem no Steam. O Extrair binÃ¡rio
  grava em `data/steam/â€¦`.
- **Sem fallback ao layout antigo**: `getModdedFile`/`ResolveModsCIPath` sÃ³
  leem `<mods>/<plataforma>/<rel>`; o mods direto Ã© migrado para
  `<mods>/steam` uma vez (`LayoutVersion` 3) e deixa de ser lido.
- **Troca de plataforma nÃ£o herda caminho**: `SetPlatform` usa a chave da
  plataforma destino; PS3/PS4 sem pasta ficam vazios (nÃ£o puxam `data/steam`)
  e `data/ps3|ps4` vazios deixam de ser criados/limpos.
- **Recarga ao trocar**: `onSourceChanged` dispara o cold reload da aba
  (plataforma/raiz/PSARC), entÃ£o a tabela mostra o que Ã© da fonte nova e
  esconde o da anterior.
- **TODO**: store por formato (events/eventtable/objects/macro/lockit/help)
  keyed por plataforma/versÃ£o/root para alternar sem reload.

## FFX â€” loading de import compartilhado

- **`ImportLoadingDialog` compartilhado** (`frontend/shared`): o bloqueio de
  import em lote Ã© usado no import de `mods/translated` do FFX (preview de
  formatos, leitura dos artefatos e gravaÃ§Ã£o), com tÃ­tulo/detalhe do que estÃ¡
  rodando, importado de `@ff-resources/ui`.
- **Arquivos de outra aba/versÃ£o ignorados em silÃªncio**: o lote do FFX nÃ£o
  avisa mais â€œN artefatos de outra versÃ£oâ€ nem â€œimporte na aba Eternal Calmâ€;
  o artefato Ã© pulado e o quadro de avisos fica sÃ³ com o que Ã© relevante.
  O `sc` do Eternal Calm continua pulando o arquivo inteiro (sem os avisos de
  `scene1..scene6`).

## FFX â€” binÃ¡rios por plataforma e repack com arquivos soltos

- **Import sÃ³ no `us`**: o import/apply de texto grava apenas o binÃ¡rio do
  idioma padrÃ£o de cada entrada (events, eventtable, objects, macro, lockit).
  O PT-BR vive no slot `us`; os outros idiomas sÃ£o referÃªncia de leitura. Isso
  elimina os fantasmas (`new_chpc/cloudsave`, `new_jppc/.../menumain`) e as
  cÃ³pias idÃªnticas nas 7 Ã¡rvores nÃ£o-`us`.
- **Destino com a caixa da plataforma**: `common.ModsPathForSource` resolve o
  caminho na fonte pristine (PSARC ou solto) e grava com o nome/caixa reais â€”
  ex.: `mods/ps3/FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN` no
  PS3. Sem fonte, o writer nÃ£o cria o binÃ¡rio.
- **Repack dentro Ã— fora do PSARC**: arquivos que vivem soltos na Ã¡rvore do
  jogo (LocKit do PS3) sÃ£o copiados ao lado do(s) PSARC(s), no caminho real do
  USRDIR; entradas idÃªnticas Ã  fonte sÃ£o puladas (`redundant`) e fantasmas
  ficam de fora. O conjunto pode ser gerado sÃ³ com soltos.
- **Limpeza com confirmaÃ§Ã£o**: "Limpar arquivos nÃ£o usados" remove do mods os
  redundantes e fantasmas e normaliza a caixa dos mantidos; traduÃ§Ãµes reais
  (bytes diferentes da fonte) nunca sÃ£o apagadas.
- **Dados por plataforma**: a Ã¡rvore pristine local agora Ã©
  `<app>/data/steam|ps3|ps4` (textos e imagens diferem entre as trÃªs). Configs
  antigas migram uma vez (`LayoutVersion` 2): a Ã¡rvore compartilhada
  `<app>/data/{ffx_ps2,ffx_data,ffx-2_data}` vai para `data/steam`; caminhos
  externos customizados sÃ£o preservados.

## FFX â€” diÃ¡logo de repack do PSARC mais simples

- **Repack sempre completo**: o diÃ¡logo **"Empacotar PSARCâ€¦"** deixou de
  oferecer "gravar sÃ³ as partes alteradas" e "verificaÃ§Ã£o profunda". O repack
  sempre mantÃ©m as entradas intocadas do archive (copiadas verbatim) e
  acrescenta o que vem do `mods/` â€” isso Ã© transparente ao usuÃ¡rio, que sÃ³
  escolhe a pasta de saÃ­da.
- **Estado vazio**: sem arquivo do mods que case com o conjunto, o corpo do
  diÃ¡logo vira o mesmo padrÃ£o de estado vazio do import em lote ("Nada para
  empacotar"), com a dica de `mods/<plataforma>/`; destino e botÃ£o somem.
- **Resumo enxuto**: a tabela por parte virou uma linha ("13 partes: 1
  reescrita, 12 copiadas") e os arquivos sem contraparte no archive ficam como
  contagem, sem lista aberta por padrÃ£o.
- **SumÃ¡rio dos arquivos fora do archive**: a linha de aviso ganhou o botÃ£o
  **"SumÃ¡rio"**, que lÃª a lista completa sob demanda (o preview manda sÃ³ uma
  amostra) e mostra os caminhos sem contraparte no prÃ³prio diÃ¡logo.
- **Bindings**: `PsarcService.BuildPsarc(version, destDir)` nÃ£o recebe mais
  flags â€” chama o build com verificaÃ§Ã£o estrutural e conjunto completo.

## FFX â€” Empacotar PSARC ao lado de Exportar/Importar + layout do mods

- **BotÃ£o**: o **"Empacotar PSARCâ€¦"** saiu do header e agora fica na linha do
  Exportar/Importar (sÃ³ PS3/PS4), com o mesmo cartÃ£o explicativo de hover.
- **Config**: trÃªs caminhos **globais** (iguais nas trÃªs plataformas) â€”
  `mods` (default `<app>/data/mods`, ao lado do app), `translated`
  (`<mods>/translated`) e `exports` (`<mods>/exports`). A separaÃ§Ã£o por
  plataforma Ã© interna (`<mods>/<plataforma>`). O diÃ¡logo ganhou o input de
  exports com exemplos de caminho, os inputs desceram para baixo das opÃ§Ãµes e a
  janela/modal passou a ter altura limitada com rolagem.
- **Avisos e validaÃ§Ã£o por plataforma**: o texto do diÃ¡logo mostra sÃ³ a
  plataforma escolhida (PS3/PS4/Steam), com os arquivos que aquela instalaÃ§Ã£o
  precisa. No PS3 a validaÃ§Ã£o exige sÃ³ o `FFX_Data.psarc`/`FFX-2_Data.psarc`
  da versÃ£o ativa; no PS4, sÃ³ as partes `FFX_Data_P*`/`FFX-2_Data_P*` da
  versÃ£o ativa (lacunas de numeraÃ§Ã£o viram aviso). O container/partes da outra
  versÃ£o nÃ£o sÃ£o exigidos nem listados.
- **Rename**: a pasta `mods/<plataforma>/edits` virou
  `mods/exports/<plataforma>` (JSON/.strings/CSV/XLSX/PO + macrodic). Sem
  migraÃ§Ã£o automÃ¡tica: a pasta antiga nÃ£o Ã© lida.
- **Defaults na mudanÃ§a**: config antiga (sem `LayoutVersion`) reseta
  `mods`/`translated`/`exports` para os defaults uma Ãºnica vez, preservando sÃ³
  o caminho do jogo; trocar a pasta mods no diÃ¡logo tambÃ©m reseta
  translated/exports dentro da nova raiz.
- **Layout compartilhado**: a resoluÃ§Ã£o de caminhos foi para
  `internal/shared/modslayout` (pacote neutro).

## FFX â€” suporte ao PS4 (dump MULTI)

- **PSARC multi-parte**: o PS4 divide a Ã¡rvore em `FFX_Data_P1..P13.psarc` /
  `FFX-2_Data_P1..P8.psarc`. O app abre todas as partes como um `psarc.Set`
  (ordem natural P1..PN, primeira ocorrÃªncia ganha) e serve a Ã¡rvore pelo
  mesmo caminho interno do PS3/PC, sem extrair.
- **CorreÃ§Ã£o do leitor de PSARC**: bloco cru agora Ã© identificado pelo
  `zsize` (0 = cheio, = tamanho = parcial), nÃ£o pelo primeiro byte `0x78`.
  O PS4 guarda muitos arquivos pequenos sem comprimir; o PS3 nÃ£o era afetado
  sÃ³ porque comprime quase tudo. `ProbeFile` valida o header sem abrir o
  Ã­ndice.
- **DetecÃ§Ã£o e validaÃ§Ã£o**: PS4 reconhecido pelas partes, `eboot.bin`
  minÃºsculo, elfs `phyreApp`/`SideStory` e `sce_sys`; `validatePS4` lista
  todas as partes (13 FFX + 8 FFX-2 no dump), avisa lacunas de numeraÃ§Ã£o e a
  parte esperada pela versÃ£o ativa. O `EBOOT.BIN` do PS3 nÃ£o Ã© confundido.
- **Texto/LocKit/macrodic**: o texto PS4 Ã© praticamente idÃªntico ao PC/PS3
  (498/512 `new_uspc` iguais; `macrodic.dcp` byte-a-byte igual); o LocKit PS4
  (481 registros) Ã© lido pelo mesmo codec e o import v3 por chave realinha.
- **Imagens GNM**: novo codec no `ddsphyre` (header LE de 88 bytes,
  platformId `0x474E4D02`, namespace/instÃ¢ncias iguais ao DX11). O payload Ã©
  tile 8Ã—8 elementos + Morton; extraÃ§Ã£o/reempacotamento validados contra as
  texturas DX11 gÃªmeas (ARGB8 byte-a-byte; DXT5 >99% dos blocos Ãºnicos na
  posiÃ§Ã£o). O `.dds` Ã© compartilhado e o binÃ¡rio GNM Ã© gerado em `mods/ps4`.
- **Config/UI**: botÃ£o PlayStation 4, status do PSARC com N partes e textos de
  somente leitura; a validaÃ§Ã£o da instalaÃ§Ã£o passa a aceitar a pasta de dados
  do console (o PS4 nÃ£o tem `FFX.exe`).
- **Ferramenta**: `scripts/ps4cov` compara texto, LocKit, macrodic e uma
  amostra de texturas GNM com a Ã¡rvore PC, sem escrever nas raÃ­zes.

## FFX â€” repack do PSARC (conjunto novo a partir do mods)

- **Repack sem recomprimir o que nÃ£o mudou**: `internal/platform/psarc`
  ganhou o escritor. As entradas que o `mods/` nÃ£o toca sÃ£o copiadas
  **verbatim** (mesmos bytes zlib, mesmo `zsize`) e sÃ³ as substituÃ­das sÃ£o
  recomprimidas; as partes sem substituiÃ§Ã£o sÃ£o copiadas como arquivo. O
  resultado Ã© um conjunto completo, pronto para uso.
- **Layout preservado**: o PSARC real alinha entradas multi-bloco em 8192
  bytes e registra o padding como um slot extra de `zsize` da entrada
  anterior. `DetectLayout`/`InspectLayout` reproduzem e conferem essa regra â€”
  reempacotar uma parte **sem substituiÃ§Ãµes reproduz o arquivo
  byte-a-byte** (teste com o dump real).
- **Conjunto (PS4)**: `Set.BuildSet` agrupa as substituiÃ§Ãµes pelo archive
  dono, reescreve sÃ³ as partes afetadas e copia as demais; hÃ¡ checagem de
  espaÃ§o livre antes de gravar e a lista de arquivos do `mods` sem contraparte
  no resumo.
- **App**: `PsarcService` (novo mÃ³dulo de bindings) expÃµe
  `PsarcBuildDefaults`, `PreviewPsarcBuild`, `BuildPsarc` e
  `SelectPsarcBuildDir`; o diÃ¡logo **"Empacotar PSARCâ€¦"** (header, apenas
  PS3/PS4) mostra as partes, escolhe a pasta de saÃ­da (padrÃ£o
  `<mods>/repack/<plataforma>`), grava o conjunto completo ou sÃ³ as partes
  alteradas e tem verificaÃ§Ã£o profunda opcional. O botÃ£o do header tem um
  cartÃ£o explicativo no hover, com delay padrÃ£o de 450 ms
  (`hoverDelayMs`) para nÃ£o abrir sÃ³ de o ponteiro encostar.
- **CLI**: `psarc build-set -in <pasta|psarc> -mods <mods> -out <dir>
  [-only-changed] [-verify] [-deep]` e `psarc verify -in <pasta|psarc>`.
- **Fora do escopo**: sobrescrever a Ã¡rvore do jogo (o repack sempre escreve
  fora dela) e o `MetaMenu.psarc`/`ffx_GameLauncher.elf`.

## FFX â€” traduÃ§Ã£o portÃ¡til entre todas as plataformas (chave gtk1)

- **Portabilidade entre todas as plataformas suportadas** (Steam, PS3, PS4 e
  NSW), nÃ£o apenas SteamÃ—PS3: a chave `gtk1` (identidade lÃ³gica independente
  do Ã­ndice) e o dedupe de plataforma valem para qualquer par de plataformas.
- **Artefatos v3 em todos os formatos** (JSON, PO, `.strings`, CSV, XLSX): a
  row deixa de depender do Ã­ndice e ganha a chave estÃ¡vel
  `<hash do us>#<ocorrÃªncia>[|<name>]` (`common.SourceKey`), atribuÃ­da no
  export sobre o pristine completo. JSON v3 passa a ser autocontido
  (`source`/`target` literais, sem dedup e sem `hash` por idioma).
- **Leitura v1/v2 mantida** no backend: a versÃ£o vem do marcador do prÃ³prio
  arquivo (`format_version`, `version=`, `X-Format-Version`, header do
  CSV/XLSX). O frontend nÃ£o parseia nem versiona artefato.
- **Import por chave**: `reconcileImportEntryKeys` reescreve a row do
  artefato na coordenada do pristine da plataforma ativa; chave ausente vai
  para `Skipped` (motivo prÃ³prio) em vez de cair no Ã­ndice. Sem pristine, o
  casamento posicional continua com aviso no resumo. O `appcore` passou a
  casar pela mesma chave (o `MatchBySourceHash` virou forÃ§ar o modo).
- **Mods por plataforma**: nova config `ModsLocation` (default
  `<game>/mods`), com `translated/` e `images/` compartilhados e
  `<mods>/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data,edits}` por plataforma.
  Escrita sempre no subtree ativo; leitura do layout antigo sÃ³ no Steam.
- **PS3 importÃ¡vel**: removido o bloqueio de import e o store de texto
  compartilhado; o import/save gravam em `<mods>/ps3` e o preview de uma
  traduÃ§Ã£o feita no Steam passa a ser o prÃ³prio import por chave.
- `psarc build -mods <ModsRoot>` aceita a raiz nova (acha o subtree do PS3) e
  `-platform` forÃ§a qual usar.
- JSON v3 sem dedup: `json-no-dedup`/dedupe viram equivalentes ao `json`
  (o artefato jÃ¡ Ã© literal); os comandos continuam resolvendo refs de v2.
- **MigraÃ§Ã£o medida**: o store real (`apps/ffx/bin/data/mods`) ainda Ã© v1
  (17 JSON + 16 PO + 7 `.strings` em `translated/text`; 26 JSON + 27
  `.strings` + 19 CSV + 18 XLSX + 18 PO em `edits/`). v1 nÃ£o Ã© importÃ¡vel
  pelo app novo (falta `source`/`target`), mas a traduÃ§Ã£o estÃ¡ nos binÃ¡rios
  (`ffx_ps2/`, 2.946 arquivos; `ffx_data/`, 469 `.dds.phyre`): reexportar gera
  v3 com chave, sem depender do app antigo.
- **Imagens**: `.dds`/`.png` continuam as fontes portÃ¡teis (`images/`, 13 MB
  no store real) e o `.dds.phyre` Ã© build por plataforma (`ffx_data/`,
  60 MB) â€” nunca copiado entre Steam e PS3.

## FFX â€” RefatoraÃ§Ã£o da fronteira `shared` Ã— FFX

- O menu nativo do FFX (`internal/platform/appmenu`) virou
  `apps/ffx/backend/menu`; o navegador de arquivos em carga
  (`entry-table-loading`) foi para o FFX; os DTOs de `.vbf`/instalaÃ§Ã£o foram
  para `internal/families/ffx`.
- O que era duplicado foi para `frontend/shared`: stack de logs (painel,
  drawer, janela, controles, store e buffer), notificaÃ§Ãµes de progresso,
  stores de arquivo ativo/Ã³rfÃ£os/imagem/busca/config, menus de exportaÃ§Ã£o e
  tema, e os diÃ¡logos de Ã³rfÃ£os/mod-guard/duplicatas/prune.
- O `GameApi` ganhou a superfÃ­cie de plataforma (`openWindow`, `closeWindow`,
  `setTheme`, `getUILog`, `clearUILog`) â€” Ã© o que permite esses mÃ³dulos serem
  compartilhados sem importar `bindings/*`.
- O pacote `frontend/shared` agora tem suÃ­te prÃ³pria (Vitest + jsdom), Biome,
  Oxlint e tsrs: `task install:shared`, `task test:shared`,
  `task check:shared`. Os testes dos mÃ³dulos movidos foram junto e mockam
  `setCurrentApi()` em vez dos bindings.

## FFX â€” single instance

- Single instance impede duas instÃ¢ncias do Spira, inclusive aberto direto
  pela pasta.

## FFX â€” detecÃ§Ã£o de instalaÃ§Ã£o pela Steam

- Novo pacote compartilhado `internal/platform/steam`: recebe o app ID e
  devolve o diretÃ³rio de instalaÃ§Ã£o. A raiz do Steam Ã© descoberta por sistema
  (registry no Windows e caminhos padrÃ£o em Linux/macOS), as bibliotecas saem
  de `libraryfolders.vdf` e o caminho final do `installdir` do `appmanifest`.
- O FFX ganhou um `GameInstallService` que chama o detector e aplica a
  validaÃ§Ã£o da famÃ­lia. A detecÃ§Ã£o automÃ¡tica Ã© silenciosa.
- Startup: caminho vazio sempre detecta; invÃ¡lido tenta um candidato vÃ¡lido e
  troca sem aviso; sem candidato vÃ¡lido, mantÃ©m o caminho atual.
- ValidaÃ§Ã£o de `FFX.exe`/`FFX-2.exe` + containers `.vbf`, com aviso de versÃ£o
  ativa e botÃ£o de detecÃ§Ã£o no painel.

# 1.2.0

## FFX â€” import em lote de traduÃ§Ãµes

- O lote de `<TranslateLocation>/text` passa a aceitar os 5 formatos
  (`.json`, `.strings`, `.csv`, `.xlsx`, `.po`). A varredura Ã© **rasa**:
  subpastas sÃ£o ignoradas.
- O seletor de formato Ã© compartilhado, **sem seleÃ§Ã£o padrÃ£o**; detectar nÃ£o
  parseia nem valida texto. SÃ³ o formato escolhido Ã© lido.
- A pasta Ã© Ãºnica para as 4 versÃµes (FFX, FFX-2, Eternal Calm, Last Mission).
  Artefatos de outra versÃ£o sÃ£o ignorados com aviso, nÃ£o erro.
- `translated/text` e `translated/images` sÃ£o criados **somente no clique de
  import**. "Importar deâ€¦" de texto abre em `translated/text`; o de imagem
  abre em `translated/images`.
- Textos: **texto â†’ binÃ¡rio** em `mods/`; nÃ£o hÃ¡ inserÃ§Ã£o no VBF.
- `translated/images` contÃ©m apenas **`.dds`** (fonte). O binÃ¡rio `.dds.phyre`
  Ã© gerado em `mods/`; o lote nÃ£o lÃª `.dds.phyre` da pasta traduzida.
- Filtros nativos sem `*.*`: "todos os formatos" primeiro e cada extensÃ£o
  separada.
- Server mode com timeouts maiores para o preview do lote.

## FFX â€” formatos de texto v2

- JSON, CSV e XLSX passam a gravar **v2** e continuam lendo **v1**.
- JSON declara `format_version`/`source_lang`/`target_lang` no `metadata` e
  leva a traduÃ§Ã£o no `text` do idioma alvo (literal); a row nÃ£o tem mais
  `source`/`target` de conteÃºdo.
- CSV/XLSX emitem a traduÃ§Ã£o como linha prÃ³pria do idioma alvo;
  `source`/`target` viram booleanos de declaraÃ§Ã£o (no mÃ¡ximo uma de cada por
  arquivo, com erro se houver mais de uma) e a versÃ£o Ã© detectada pelo header,
  nÃ£o pelo valor. O `source`/`target` de texto do v1 continua importando para
  nÃ£o perder traduÃ§Ãµes antigas. PO fica no formato atual.

## FFX â€” lint de tags no import

- O import de texto valida as tags do target antes de aplicar: tags
  malformadas, desconhecidas, valor fora do catÃ¡logo fixo, cor sem reset,
  itÃ¡lico sem par e quebra de linha crua (LF/CR/CRLF) bloqueiam sÃ³ a row.
- O preview mostra o motivo e o log registra arquivo, linha fÃ­sica do artefato
  e key da row; JSON nÃ£o tem linha por row e usa `line=0`.

# 1.0.0 â€” primeiro release

Primeiro release pÃºblico do editor de recursos de FINAL FANTASY X | X-2 HD
Remaster.

## Formatos de texto compatÃ­veis

- Eventos
- Objetos e sistema
- DicionÃ¡rio de macros
- Loc Kit
- PainÃ©is de ajuda
- Textos de batalha
- Cloud
- Tutorial
- Menu principal

## Formatos de imagem compatÃ­veis

- Texturas Phyre (`.dds.phyre`)
- ExportaÃ§Ã£o em DDS e PNG
- ImportaÃ§Ã£o de DDS
- NavegaÃ§Ã£o de containers VBF

## Comum

- EdiÃ§Ã£o por idioma, com os demais idiomas da unidade como referÃªncia
  somente-leitura
- GravaÃ§Ã£o sempre em `mods/`; o original em `data/` nÃ£o Ã© alterado
- DeduplicaÃ§Ã£o opcional de textos repetidos
- PrÃ©-visualizaÃ§Ã£o de texturas
- ExportaÃ§Ã£o de imagens sem alterar o original em `data/`

## Tipos de exportaÃ§Ã£o

- JSON
- Strings
- CSV
- XLSX
- PO

A exportaÃ§Ã£o de texto Ã© feita por famÃ­lia de conteÃºdo ou por unidade
selecionada. Imagens sÃ£o exportadas em DDS e PNG.
