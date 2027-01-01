# NÃ£o lanÃ§ado

## FFX â€” Populate: CLI e leitura/escrita do common preservadas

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

## FFX â€” ConfiguraÃ§Ãµes do Switch sem textos do Steam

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

## FFX â€” Aviso de mods Ã³rfÃ£os sem falso positivo (.vbf com prefixo/data)

- **Contraparte do mods no `.vbf`**: o aviso de arquivos em `mods/` sem
  contraparte agora aceita o prefixo de container (`common_data/` no
  `Common_Data.vbf` do Switch, `metamenu/` etc.) â€” os binÃ¡rios guardados sob o
  prefixo deixam de ser reportados como Ã³rfÃ£os (eram 560 no `mods/nsw`).
- **Contraparte em `data/`**: o check tambÃ©m resolve o caminho na Ã¡rvore
  `data/` da plataforma ativa (e no complemento `data/common`), entÃ£o sÃ³ gera o
  aviso quando o arquivo de `mods/` nÃ£o existe em nenhum container **nem** em
  `data/`.

## FFX â€” Texto de container (.vbf/PSARC) editÃ¡vel e gravado em mods/

- **Editor a partir do container**: o container `.vbf`/PSARC Ã© somente leitura,
  nÃ£o a entrada. A coluna Traduzido deixa de marcar toda entrada do navegador de
  container como somente leitura: binÃ¡rios de texto (`events`, `battletext`,
  `cloud`, `tutorial`, `menumain`, `help`, `macro`, `objects`, `lockit`) abrem
  no editor pelo clique (e por `Enter`) e o **Salvar grava em `mods/`**, o mesmo
  tratamento do PSARC. NÃ£o hÃ¡ inserÃ§Ã£o direta no container; o PSARC continua
  sendo reconstruÃ­do Ã  parte pelo **Empacotar PSARC**.
- **Aviso de console**: em PS3/PS4 o diÃ¡logo de ConfiguraÃ§Ãµes deixa de dizer
  que salvar ediÃ§Ãµes de texto Ã© TODO â€” edita-se no editor, o Salvar grava em
  `mods/<plataforma>/` e o repack Ã© pelo **Empacotar PSARC**.

## FFX â€” Multi-escopo nÃ£o confunde USRDIR do PS3 com Ã¡rvore extraÃ­da

- **DetecÃ§Ã£o de Ã¡rvore extraÃ­da**: `isGameTreeDir` passa a exigir uma raiz de
  localizaÃ§Ã£o com arquivos (`ffx_ps2/<versÃ£o>/master/new_uspc/...`), e nÃ£o
  apenas qualquer arquivo em `ffx_ps2/`. O `USRDIR` do PS3 traz sÃ³ as tabelas
  de `ffx_encoding`, entÃ£o agora os containers `.psarc` sÃ£o materializados
  como esperado â€” antes o multi-escopo lia uma Ã¡rvore vazia e o escopo
  `ffx2/ps3` falhava com `no objects with text data found`.

## FFX â€” Import completa a base com as linhas do pristine

- **Import por cima do binÃ¡rio existente**: o import (normal e multi-escopo)
  completa a base da store (mods-first) com as rows do pristine (`data/`) que o
  binÃ¡rio em `mods/` nÃ£o tem mais. O rascunho do apply passa a conter todas as
  linhas do original em vez de abortar com `o binÃ¡rio nÃ£o aceita menos linhas que
  o original` (caso do `name_txt` e do `btlend_txt` no Steam, cujas cÃ³pias em
  mods tinham cÃ©lulas vazias). As rows do artefato nessas coordenadas voltam a
  casar e a poda do save continua removendo sÃ³ as Ã³rfÃ£s.

# 1.3.1

## FF13 â€” Overlay de mods por variante no texto do filelist (PS3/X360)

- **Unidade do filelist com variante**: `ResolveFilelistTextUnit` passa a
  carregar `UnitSource.Variant` derivado do Ã­ndice (`IndexVariant`), igual ao
  `SourceIndex`. Unidades abertas pelo container/white bin (PS3/X360 sem
  `data/<plataforma>`) agora leem `mods/<plataforma>/partN_<sigla>` em vez de
  procurar sÃ³ o caminho neutro â€” a coluna de texto traduzido deixa de mostrar o
  pristine.
- **Leitura do overlay antes do conteÃºdo**: `GetTextEntry` (folha do filelist),
  `loadTextContentVariant` (busca/validaÃ§Ã£o/import) e `ExportEntryRows`
  preenchem a variante (`FillUnitVariant`) antes de `ReadUnitContent`, mantendo
  `Target` do export normal com a traduÃ§Ã£o (o export segue independente de
  `enableMods`; multi-escopo nÃ£o muda).

## FFX/FF13 - Tela unificada "Importar texto" (avulso) no appmenu

- **Nova tela** (`Texto â–¸ Importar textoâ€¦`, janela compartilhada
  `/w/#text-import`): substitui os submenus de import por versÃ£o/kind/formato
  (FF13 `part > kind > formato` e o lote por part; FFX `kind > formato`) por um
  import **APONTADO avulso** com abas **Arquivo** e **Pasta**, independente da
  aba/plataforma/versÃ£o ativa. O `Importar multi-escopo (translated/text)â€¦`
  passa a ser item irmÃ£o em `Texto` nos dois apps.
- **Aba Arquivo**: o botÃ£o inicial sempre aponta o binÃ¡rio primeiro; se houver
  texto compatÃ­vel ao lado do binÃ¡rio (mesmo nome-base + `.json/.strings/.csv/`
  `.xlsx/.po`) ele Ã© carregado automaticamente; sem texto vÃ¡lido, abre o seletor
  de texto. Os campos de binÃ¡rio e texto tÃªm Ã­cone de pasta para trocar o
  arquivo; reusar o botÃ£o inicial reseta a seleÃ§Ã£o anterior de texto.
- **Aba Pasta**: varredura recursiva dos binÃ¡rios compatÃ­veis; procura texto
  compatÃ­vel ao lado de cada binÃ¡rio e sÃ³ pede a pasta de textos quando nenhum
  texto compatÃ­vel Ã© encontrado (casando por gtk1/metadata). Resumo no padrÃ£o
  do import multi: `N binÃ¡rio(s)` Ã— `M texto(s)` (verde quando iguais e > 0),
  avisos/erros e detalhes limitados; mÃºltiplas versÃµes/plataformas aparecem sÃ³
  como informaÃ§Ã£o (badges da GTK casada do artefato, artefatos legados avisados),
  sem filtros.
- **AplicaÃ§Ã£o**: grava o binÃ¡rio reconstruÃ­do em
  `<pasta-do-binÃ¡rio>/imported/<basename>`, mantendo o binÃ¡rio original
  intacto; reimportar sobrescreve a cÃ³pia anterior. O FF13 ganha o importador
  apontado novo (`internal/families/white/service/pointedtext`) e o FFX
  reusa/estende o `appcore` (`ProbePointedText`/`ScanPointedText`/
  `ApplyPointedText`). DTOs em `internal/shared/dto/textimport.go` e contrato
  TS em `frontend/shared/src/api/textImport.ts`.
- **Import normal do header** (lote/arquivo por nÃ³) permanece inalterado.
- **DiagnÃ³stico sem aplicar**: `scripts/textimport` (`go run ./scripts/textimport -app ff13|ffx -binary â€¦ [-text â€¦]` ou `-folder â€¦ [-text-folder â€¦]`, `-json`; task `diag:textimport`) chama `Probe`/`Scan` e imprime contagens, igualdade, GTK casada, versÃµes/plataformas e avisos â€” Ãºtil porque o appmenu Ã© Wails puro e nÃ£o abre no `run:server`. No build `server` os seletores nativos retornam vazio na hora (os campos editÃ¡veis aceitam o caminho digitado).

## FF13 - RemoÃ§Ã£o do modal de conclusÃ£o no import multi-escopo

- **Import multi-escopo (FF13)**: o import multi nÃ£o cria mais um batch de
  progresso prÃ³prio ("Importando textosâ€¦") dentro de `applyTextImportPlan`,
  eliminando o modal de conclusÃ£o (web) que aparecia sobre a janela Wails do
  import multi. O progresso segue dirigido pelo batch externo da janela filha.

## FFX/FF13 - Reserva de espaÃ§o do Ã­cone de conclusÃ£o no progresso multi

- **Progresso multi-escopo**: o Ã­cone de check (conclusÃ£o) passa a reservar espaÃ§o
  em cada linha desde o inÃ­cio do run, evitando deslocamento dos nÃºmeros de
  contagem quando a aÃ§Ã£o conclui (compartilhado).

## FF13 - Menos falsos positivos no lint de tags do import multi

- **Lint de tags (import multi, FF13)**: linhas cuja fonte estÃ¡ vazia (pristine
  ausente) ou Ã© referÃªncia `$hash` (dedup) deixam de comparar tags com a fonte,
  eliminando os avisos â€œcontrol-tag-extraâ€ espÃºrios nesses casos (target com
  tags que a fonte nÃ£o tinha). A validaÃ§Ã£o de forma e dos bytes das tags de par
  no destino continua. O import multi cai de ~799 para ~118 avisos nÃ£o
  bloqueantes neste dataset.

## FFX/FF13 - Multi-escopo sÃ³ com fonte validada no menu e erros especÃ­ficos

- **Menus Exportar/Importar multi-escopo**: os dois itens ficam habilitados sÃ³
  quando a plataforma ativa tem pasta do jogo validada ou `data/` utilizÃ¡vel
  (FF13 valida o par filelist/white bin e unidades de texto; FFX valida a
  Ã¡rvore `ffx_ps2/` nÃ£o vazia / headers de VBF/PSARC, com a pasta do `FFX.exe`
  detectado como fallback quando `data/steam` estÃ¡ vazia). Um app limpo com
  Steam detectada mantÃ©m os itens ativos, mas console sem pasta/data vÃ¡lida
  fica desabilitado com o motivo no tooltip; o estado Ã© atualizado por
  `AppConfigChanged`/`GameRootChanged` (FF13) e `AppConfigChanged` (FFX).
- **Erros de leitura especÃ­ficos**: falhas de validaÃ§Ã£o/leitura de filelist,
  white bin, ZTR, unidade de `data/` e containers VBF/PSARC entram no motivo/
  erro do escopo e na mensagem final (`nenhuma combinaÃ§Ã£o vÃ¡lida na seleÃ§Ã£o:
  ...`), em vez de virarem â€œ0 itensâ€/â€œunidades sem linhas de textoâ€; o import
  multi do FF13 prÃ©-valida a fonte do combo e o FFX propaga a falha do preparo
  do container/plataforma.
- **Janela de export multi**: `Exportar` fica desabilitado enquanto a
  disponibilidade carrega ou quando falta versÃ£o/plataforma selecionada.
- **FF13 part3 Xbox 360**: jÃ¡ usa o par real do dump (`filelist2u.x360.bin` +
  `white_img2u.x360.bin`).

## FFX/FF13 - Import multi-escopo pelo appmenu

- **Novo import multi-escopo** (`Texto â–¸ Importar â–¸ Importar multi-escopoâ€¦`,
  janela `/w/#multi-import`): lÃª a pasta compartilhada `mods/translated/text`
  (`TranslateLocation/text` no FFX) e aplica as plataformas Ã— versÃµes/parts
  selecionadas numa passada, independente da aba ativa; o FF13 grava cada
  plataforma em `mods/<plataforma>/partN_<sigla>` (com `MultiScope` aceitando o
  artefato multi-part) e o FFX usa a raiz preparada de cada plataforma. A pasta
  Ã© criada ao abrir a tela; o import normal do app segue inalterado (plataforma
  e versÃ£o/part ativas).
- **Regras**: um formato por vez (o mais recente por `mtime` vem como padrÃ£o;
  seletor com arquivos + data/hora), chips ativando sÃ³ as plataformas/versÃµes
  presentes nos artefatos v4 (`gtk1`) e banner vermelho de sobrescrita sem
  aviso. DocumentaÃ§Ã£o em `docs/import-multi-escopo.md`.
- **Import multi (ajustes)**: unidades vazias de linhas de outra plataforma nÃ£o
  geram mais erros de resoluÃ§Ã£o; `common` jÃ¡ aplicado nÃ£o acusa â€œnenhuma linha
  aplicÃ¡velâ€; o parse dos artefatos Ã© reaproveitado entre descoberta e escopos;
  a janela mostra loading durante a leitura e o banner vermelho sÃ³ aparece
  depois de carregar artefatos vÃ¡lidos; o apply grava o log de aÃ§Ã£o prÃ³prio
  `import-multi`.
- **Artefato multi-escopo multi-part/multi-plataforma**: no `.strings` (blocos
  `/*key=partN_v/path*/`), PO e CSV/XLSX (v4 `gtk1`) o mesmo path de unidade em
  parts/variantes diferentes agora vira entradas separadas por `metadata.key`
  (e a identidade da row v4 inclui plataforma/part/variante/order), sem fundir
  linhas de outra part no escopo errado; no FFX o filtro de versÃ£o soma as
  entradas irmÃ£s por plataforma (mesmo `Metadata.ID`) em vez de sobrescrevÃª-las.
  Linhas `common` presentes no artefato mas sem identidade/hash no pristine da
  plataforma sÃ£o puladas (nÃ£o viram erro de â€œnenhuma linha aplicÃ¡velâ€ nem trocam
  de plataforma); unidade inteira sÃ³-`common` ausente sÃ³ vira pulo + aviso
  agregado com amostra de atÃ© 5 IDs quando a plataforma tem fonte/pristine
  utilizÃ¡vel e o id Ã© vÃ¡lido (`summary.Skipped`, `summary.Entries` e
  `coverage.common.skipped`), enquanto plataforma sem fonte, id invÃ¡lido e row
  especÃ­fica ausente continuam erro e o import normal segue estrito. Script
  `scripts/importmulti` chama o preview (load) sem aplicar, para diagnÃ³stico
  quando o appmenu nÃ£o abre no server.
- **Gate funcional de release** (`task test:release`, build tag `release`):
  exercita o round-trip export â†’ releitura â†’ traduÃ§Ã£o â†’ preview â†’ import
  multi-escopo nos cinco formatos (`json`, `strings`, `csv`, `xlsx`, `po`),
  cobrindo o FF13 (win32/ps3/x360 Ã— part1..part3 Ã— Ã¡udios en/ja, com colisÃ£o do
  mesmo path entre parts/plataformas) e o FFX (ffx/eternalcalm/ffx2/lastmiss Ã—
  steam/ps3/ps4/nsw, rows `common` + especÃ­ficas). Ã‰ chamado por todo
  `release:*` antes do build/publicaÃ§Ã£o (`scripts/release.ps1` e
  `scripts/release-linux.sh`). O export multi do FF13 tambÃ©m alinha a sigla de
  Ã¡udio do `part3` Ã  convenÃ§Ã£o de `parts.Part.Siglas` (Steam `a/v`; PS3 e Xbox
  360 `u`), e o par de texto do LRFFXIII no Xbox 360 Ã© o real do dump
  (`filelist2u.x360.bin` + `white_img2u.x360.bin`), nÃ£o o antigo `filelist2e`/
  `white_img2e` presumido â€” corrige a validaÃ§Ã£o da instalaÃ§Ã£o e o escopo
  `part3/Xbox 360/u` no export/import multi.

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

## FFX/FF13 - Export multi sÃ³ com plataformas disponÃ­veis, selects escuros e plataforma sincronizada

- **Export multi (FFX e FF13)**: o backend informa a disponibilidade de cada
  plataforma (`MultiExportPlatformAvailability`) numa checagem leve â€” no FFX,
  raiz configurada com Ã¡rvore `ffx_ps2/` ou container/dump reconhecido
  (VBF/PSARC/partes); no FF13, dados em `data/<plataforma>/partN` (ou
  `data/common/partN`) ou instalaÃ§Ã£o configurada com discos reconhecÃ­veis. A
  janela desativa os chips sem jogo/dados vÃ¡lidos (com o motivo no `title`),
  nunca seleciona uma plataforma indisponÃ­vel por padrÃ£o e cai na primeira
  disponÃ­vel quando a plataforma ativa nÃ£o serve; `ChipToggleGroup` ganhou
  `disabled`/`title` por item.
- **Tema escuro nos seletores**: o `SelectMenu` compartilhado (mesmo
  `DropdownMenu` Radix do seletor de idiomas, no tema do app) substituiu o
  `<select>` nativo no formato do export multi (FFX e FF13) e na plataforma
  do FF13; no Linux/WebKitGTK o popup nativo abria branco no tema escuro.
  `color-scheme: light` em `:root` e `color-scheme: dark` em `.dark` nos dois
  apps mantÃªm os demais controles nativos no tema certo.
- **FF13 - troca de plataforma sem reabrir o app**: `TextService.ConfigSnapshot`
  agora carrega `platform` e o `config-store` do FF13 sincroniza o
  `platform-store` (`applyPlatform`) ao receber o snapshot; o eco
  `AppConfigChanged` atualiza chip/aba na hora e a janela de config continua
  refletindo o valor persistido.

## FFX/FF13 - Menu nativo apenas na janela principal no Linux

- **Causa (Wails v3.1.0)**: no Linux o `run()` do WebviewWindow anexa o menu
  global (`app.Menu.Set`) a qualquer janela sem menu explÃ­cito, ignorando
  `UseApplicationMenu` (no Windows o flag Ã© respeitado). Assim o appmenu
  aparecia dentro das janelas filhas (export multi-escopo, config, logs,
  Sobre etc.) e na janela do updater.
- **CorreÃ§Ã£o**: `appwindows.InstallMenuOnlyOnMain` registra um hook
  `Window.OnCreate` que chama `SetMenu(nil)` em toda janela criada fora da
  principal (`main`), marcando-a sem menu antes de nascer (inclusive as
  janelas do updater). O menu fica sÃ³ na janela principal.

## Build e pacotes Linux (Docker) - .deb, .rpm e AppImage

- **Build Linux via Docker nos trÃªs apps**: `task build:linux` gera
  `apps/ffx/bin/spira`, `apps/ff13/bin/pulse` e `apps/launcher/bin/launcher`
  usando a imagem `wails-cross` (`golang:1.27-trixie` + `wails3` + `file` +
  `dpkg-dev`), montando a raiz do monorepo em `/app` e compilando em
  `/app/apps/<app>`.
- **VersÃµes nos builds Docker**: o `build:docker` passa `RELEASE_VERSION` e
  `APP_VERSION` (lidos de `VERSION`/`apps/<app>/VERSION`) ao `docker run` e o
  `build.sh` da imagem injeta `-X main.currentVersion`/`-X main.appVersion`
  nos ELFs do FFX e do FF13; os configs `nfpm.yaml` usam
  `${RELEASE_VERSION}` em vez de versÃ£o fixa nos pacotes `.deb`/`.rpm`.
- **`task package:linux`**: gera pacotes soltos sÃ³ dos apps (`.deb`/`.rpm`
  de `spira`/`pulse`, AppImage `spira-x86_64.AppImage`/`pulse-x86_64.AppImage`
  e portÃ¡til) e os pacotes de **suÃ­te Linux** com todos os apps
  (`ff-resources-suite.deb`/`.rpm` e `ff-resources-suite-linux-amd64.zip`
  com launcher + spira + pulse, manifest, `.desktop` e Ã­cones). O launcher
  ganhou `build/linux/manifest.json` (sem `.exe`, apps resolvidos no PATH) e
  os pacotes de suÃ­te o instalam em `/usr/local/bin/manifest.json`.
- **LimitaÃ§Ã£o do launcher/AppImage**: o launcher **nÃ£o Ã© publicado solto**
  (Windows ou Linux) â€” sÃ³ existe nos pacotes de suÃ­te, que trazem todos os
  apps. AppImage nÃ£o tem launcher nem pacote de suÃ­te: sÃ³ AppImages por app
  de FFX/FF13.
- **Dados gravÃ¡veis no Linux**: com o executÃ¡vel read-only (`.deb`/AppImage),
  o FFX usa `~/.local/share/ff-resources/ffx`, o FF13 usa
  `~/.local/share/ff-resources/ff13/data` e config
  `~/.config/ff-resources/ff13` (respeitando `XDG_DATA_HOME`/
  `XDG_CONFIG_HOME`). Windows permanece portÃ¡til, sem instalador.
- **Launcher em Linux**: `appExePath` procura o executÃ¡vel ao lado, no mesmo
  diretÃ³rio e no `PATH` (`exec.LookPath`), encontrando `spira`/`pulse`
  instalados pelos pacotes de suÃ­te `.deb`/`.rpm`.
- **Release Linux**: `scripts/release.ps1` publica os pacotes soltos sÃ³ de
  FFX/FF13 (`.deb`, `.rpm`, AppImage e portÃ¡teis `linux-amd64`) e os pacotes
  de suÃ­te Linux (`.deb`, `.rpm` e zip com launcher + spira + pulse), junto
  dos zips Windows; o launcher nÃ£o sai solto em nenhum formato e `-Apps
  launcher` Ã© rejeitado. Todos os assets entram no `SHA256SUMS` (`-SkipLinux`
  omite os Linux).
- **Auto-update no Linux**: o matcher do updater escolhe `.AppImage` quando
  roda de AppImage e `.zip`/`.tar.gz`/`.tgz` portÃ¡teis nos demais casos,
  ignorando `.deb`/`.rpm`; o AppImage Ã© trocado pelo prÃ³prio arquivo
  `$APPIMAGE` e o portÃ¡til em pasta gravÃ¡vel do usuÃ¡rio. Em instalaÃ§Ã£o
  `.deb`/`.rpm` (binÃ¡rio em `/usr/local/bin` sem escrita) o check de startup
  fica desligado e â€œProcurar atualizaÃ§Ãµesâ€ mostra um aviso para atualizar pelo
  gerenciador de pacotes.

## FF13/FFX - Log por aÃ§Ã£o do appmenu (export multi em .log separado)

- **ServiÃ§o reutilizÃ¡vel**: `internal/shared/logging.ActionLogService` abre um
  arquivo `.log` prÃ³prio por aÃ§Ã£o (ex.: `export-multi`) em `logs/`, separado do
  log de sessÃ£o do app, no mesmo formato JSON Lines do app (eventos
  `action.summary`/`action.details`, com os campos base de sessÃ£o/app).
- **Export multi**: passou a usar o serviÃ§o nos dois apps. O resumo Ã© gravado
  sempre; os detalhes completos (arquivos, divergÃªncias, warnings) sÃ³ em
  `VERBOSE_MODE=1`, mantendo o modo normal leve. Preparado para as demais
  funÃ§Ãµes do appmenu adotarem o mesmo log separado.

## FF13/FFX â€” Export multi-escopo mais rÃ¡pido (plataforma-major, cache e filtro na leitura)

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
- **FFX/FF13 â€” filtro de idiomas na leitura**: `languages` agora tambÃ©m corta a
  leitura dos arquivos de localizaÃ§Ã£o (events, help, lockit, macro, tabelas no
  FFX; unidades do FF13), mantendo o idioma fonte/default para tamanho das rows
  e chave gtk1. O filtro de saÃ­da do artefato continua igual.
- **FF13 â€” white bins abertos por export**: novo `whitebin.ReaderCache` mantÃ©m
  os containers abertos e lÃª por `ReadAt` durante o export, eliminando
  open/close por arquivo de texto; o loop tambÃ©m virou plataforma-major.
- **FF13 â€” leitura de idiomas sob demanda**: `pristineEntryRows` sÃ³ lÃª o idioma
  primÃ¡rio + os idiomas selecionados em `languages` (vazio = todos).
- **FF13 â€” config uma vez por varredura**: `ScanDataRoots` e a resoluÃ§Ã£o de
  unidades do filelist leem o idioma fonte/default uma vez por lote (nÃ£o mais
  `appconfig.Load()` por unidade) e `config.GameRootFor` nÃ£o toca mais a
  plataforma global quando recebe uma plataforma explÃ­cita.

## FF13/FFX â€” Exportar multi-escopo no appmenu (por kind, dedupes e idiomas)

- **Tela movida para o menu nativo**: `Texto â–¸ Exportar multi-escopoâ€¦` abre a
  janela filha `/w/#multi-export` (mesmo spec e padrÃ£o do FFX). SaÃ­ram do app o
  diÃ¡logo, o store de mÃ³dulo e a entrada do dropdown Exportar do header; o
  dropdown fica sÃ³ com o export/import contextual da versÃ£o ativa.
- **SeleÃ§Ã£o em chips**: versÃµes do jogo (FFXIII/FFXIII-2/LRFFXIII) e
  plataformas (Steam/PS3/Xbox 360) em chips com o mesmo azul da checkbox
  marcada (`bg-primary` + texto de contraste); os Ã¡udios do FF13 continuam em
  checkboxes (vazio = todos). A janela do FFX tambÃ©m usa os mesmos chips
  (`ChipToggleGroup` compartilhado em `frontend/shared`). O texto explicativo do
  topo virou um Ã­cone de ajuda (popover) no canto superior direito.
- **Um artefato por kind, sempre unindo a seleÃ§Ã£o**: o export multi grava um
  arquivo por tipo de texto (`resident`, `zone`, `event`, `scenario`/`ac` no
  FF13; `events`, `objects`, `macro_dictionary`, `help`, `lockit`, etc. no FFX)
  com todas as versÃµes Ã— plataformas Ã— Ã¡udios selecionados fundidos. SaÃ­ram
  â€œUnir em um arquivoâ€ e o dedupe de plataforma opcional.
- **Dedupe**: o de plataforma (common para portÃ¡veis; especÃ­ficas, ContentOnly e
  divergÃªncias mantÃªm a plataforma real de origem) Ã© sempre executado no
  backend, sem controle do usuÃ¡rio; o de conteÃºdo (v2) Ã© selecionÃ¡vel, **marcado
  por padrÃ£o** (`disable_dedupe` desliga o passe v2 e o colapso `$hash` dos
  formatters).
- **Ãudio (FF13)**: checkboxes **InglÃªs/JaponÃªs** (sigla u/c/a/v resolvida por
  partÃ—plataforma no backend); o FFX nÃ£o tem seleÃ§Ã£o de Ã¡udio.
- **Formato e idiomas no grid**: o dropdown Formato foi para o grid; o seletor
  de idiomas de exportaÃ§Ã£o virou o `ExportLangsMenu` compartilhado
  (`frontend/shared`) e Ã© usado no header e no export multi. Enviar
  `languages` filtra os idiomas de localizaÃ§Ã£o (vazio = todos) e o usuÃ¡rio pode
  deixar todos marcados (â€œTodosâ€) ou escolher um subconjunto.
- **Nome do artefato sem `multi`**: o token de plataforma do nome Ã© a seleÃ§Ã£o
  real unida por hÃ­fen (ex.: `..._part1_en_steam-ps3.json`; com todas as
  versÃµes/plataformas, `..._part1-part2-part3_en_steam-ps3-x360.json`), no FF13
  e no FFX.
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

## Compartilhado â€” Tela "Importar imagens" do appmenu (/w/#image-import)

- **Nova janela filha nos dois apps** (conteÃºdo compartilhado, espelho da
  extraÃ§Ã£o apontada): o binÃ¡rio Ã© apontado, a imagem Ã© visualizada (box
  esquerdo) e o .dds escolhido aparece ao lado (box direito â€” 50% para cada,
  quebrando a linha em telas estreitas). Menu: Imagem (FFX) / Imagens (FF13)
  â–¸ Importar imagensâ€¦.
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
  `payloadMatches` no White, `ddsphyre.PayloadHash` no FFX, com validaÃ§Ã£o de
  formato/dimensÃµes/mips antes): DDS que produz o MESMO conteÃºdo do binÃ¡rio
  sai do lote de importaÃ§Ã£o e DESLIGA o importar â€” gravar seria um no-op;
  nunca Ã© erro. O aviso Ã© sÃ³ o badge "conteÃºdo idÃªntico" no box do DDS (sem
  banner nem lista de nomes).
- **SaÃ­da em `imported/` ao lado do binÃ¡rio** â€” convenÃ§Ã£o Ãºnica e
  reaproveitÃ¡vel em `internal/shared/pointedimport`: todos os importados da
  mesma origem gravam na mesma pasta com o basename real (reimportar
  sobrescreve, sem acumular variantes). FF13 grava o PAR completo (a tabela
  Ã© copiada SEM alteraÃ§Ã£o â€” GTEX/tabela de mips nÃ£o mudam â€” e o .imgb Ã©
  remendado in-place, com um par por payload tocado); FFX empacota sobre o
  phyre apontado (`ddsphyre.PackDDS`) com validaÃ§Ã£o explÃ­cita de
  formato/dimensÃµes/mips em todas as plataformas (o PackDDS sÃ³ checava
  dimensÃµes/mips em GNM/NVN).
- **Nenhum caminho canÃ´nico do app participa** (mesma rÃ©gua do extrair
  apontado): o jogo e as pastas do app nÃ£o sÃ£o tocados. Fachada por app â€” o
  contrato GameApi (`selectImportBinaries`, `selectImportDDS`,
  `selectImportDDSFiles`, `previewImageFile`, `importPointedImages`) Ã© ligado
  pelo adapter de cada app ao seu serviÃ§o (peculiaridades: par container+
  .imgb no FF13, .dds.phyre no FFX); app futuro implementa sÃ³ a fachada.

## FF13 â€” Variante de Ã¡udio (u/c, a/v) no artefato

- **A variante mora no prefixo da chave** (`part1_u/<unit>`, `part3_a/<unit>`):
  todos os formatos a transportam sem campo novo, e a chave canÃ´nica
  (`part1/<unit>`) Ã© derivada na leitura â€” matching/guardas intactos.
  Legado sem segmento Ã© neutro e vale para os dois alvos no import.
- **Export carimba** a variante da fonte (`UnitSource.Variant`) na chave
  e no nome (`..._part1_u_...`); o diÃ¡logo de export do header ganha a
  escolha direta de variante (o export de contexto usa a do filelist
  alvo, sem escolha).
- **Import**: artefato carimbado sÃ³ aplica na execuÃ§Ã£o da sua variante
  (lote ignora divergente com aviso; avulso avisa e aplica); neutro
  segue valendo para os dois.
- **Ferramentas avulsas nunca emitem neutro** quando o app resolve a
  variante: converter, separar, unir, dedupe e resolver carimbam pela
  ordem declarada â†’ nome do arquivo â†’ variante alvo da part
  (`Options.VariantFor`, resolvida na factory do FF13). Unir bloqueia
  mistura de variantes. CSV/XLSX carregam a variante no segmento da
  coluna `key` â€” sem versÃ£o nova de gramÃ¡tica.

## Compartilhado â€” Separar/Unir artefatos, menu Texto e dedupe com versÃ£o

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
- **Menu Texto nos dois apps**: Separar/Unir abrem as janelas; o submenu
  Dedupe (atalhos nativos) saiu da raiz para dentro dele. Os atalhos
  ganham a mesma polÃ­tica de versÃ£o (diÃ¡logo Manter/Atualizar no v2;
  aviso prÃ©vio no v1) e o resultado mostra `vX â†’ vY`.
- **Guarda de compatibilidade por app** no shared
  (`Options.ArtifactKeyPrefixes` + `CollectionCompatible`): o app
  declara os prefixos da `Metadata.Key` que aceita (FFX `ffx/â€¦`, FF13
  `part1|2|3/â€¦`) e artefato de outro app Ã© ignorado com um aviso
  genÃ©rico, sem detalhe. O conversor nÃ£o usa a guarda (segue agnÃ³stico
  de propÃ³sito); export/import nÃ£o sÃ£o tocados.
- **Dedup por arquivo de saÃ­da**: unir+dedup colapsa repetiÃ§Ãµes entre
  as origens (o ganho cresce com o tamanho do lote); separar+dedup sÃ³
  dentro de cada arquivo separado.

## Compartilhado â€” Popular dados por lista embutida nos dois apps

- **Motor compartilhado** em `internal/shared/populate`: codec da lista
  congelada (formato FFPL idÃªntico â€” as listas do FFX nÃ£o mudaram), Ã­ndice
  em mapa, preview/populate por complemento e escrita atÃ´mica. O FFX
  (`internal/families/ffx/populate`) vira adaptador fino sobre ele.
- **Hash conferido nas duas pontas**: alÃ©m da fonte (jÃ¡ recusava hash
  divergente), o destino existente agora sÃ³ Ã© pulado se tamanho **e**
  xxh64 baterem â€” mesmo tamanho corrompido ou Ã¡rvore de outra plataforma
  Ã© reparado; e toda escrita Ã© conferida por releitura (hash pÃ³s-escrita).
  Nenhum formato de container (VBF/PSARC/whitebin) tem hash de conteÃºdo
  interno capaz de detectar traduÃ§Ã£o inserida â€” a Ã¢ncora pristine Ã© a
  lista embutida, externa ao container.
- **FF13 ganha listas congeladas por (plataforma, part)** em
  `internal/families/white/service/filelist/populate/lists/` (9 de 9
  geradas de dumps pristine), via
  `scripts/populate-list-ff13` / `task gen:populate-list-ff13`. A
  descoberta multi-disco do x360/part1 Ã© fundida por disco no Ã­ndice do
  populate. O `PopulateDataFromReference` antigo (lista viva de
  `data/steam`, sem chamadores) foi removido.
- **Tela compartilhada** `/w/#populate` (chunk lazy, como o Conversor):
  anÃ¡lise antecipada com o resumo completo (a gravar/reparar/jÃ¡ pristine/
  faltantes, amostras), confirmaÃ§Ã£o e desfecho. Os menus dos dois apps sÃ³
  abrem a janela; o fluxo de message boxes do FFX saiu. O item do
  Conversor foi renomeado para **Conversor de artefatos**.

## Launcher/FF13 â€” Imagens em WebP e build Linux no WSL

- **Capas do launcher e logos `part*-logo` convertidos de AVIF para WebP**
  (Ãºnico formato agora; saem tambÃ©m os PNG duplicados dos logos part1/part2,
  sem uso). O WebKitGTK do Linux (Ubuntu/Debian) nÃ£o decodifica AVIF â€” o
  `libwebkitgtk-6.0` dessas distros nÃ£o linka `libavif` â€” enquanto o WebView2
  do Windows decodifica; as imagens sumiam nos builds Linux e voltam com WebP
  nos dois motores.
- **`scripts/release-linux.sh`**: etapa Linux do release no WSL/Linux -
  instala as dependÃªncias de build (GTK4/WebKitGTK 6.0, Go/Bun/wails3 pinados),
  builda os trÃªs apps e monta zips portable sÃ³ dos apps (FFX/FF13) + suÃ­te
  Linux (launcher + apps) em `dist/release-linux/` com `SHA256SUMS`, sem
  publicar (a publicaÃ§Ã£o segue no `release.ps1` do Windows).

## Compartilhado â€” Export uniforme: `exports/` Ãºnica, plataforma no nome

- **ConvenÃ§Ã£o Ãºnica de nome de artefato de texto** em
  `internal/shared/artifact` (`ArtifactNameSpec` + `ResolveExportPath`/
  `ExportText`), junto aos formatos: base+escopo, par de idiomas,
  qualificadores do app (versÃ£o/part) e **plataforma por Ãºltimo**
  (`events_all_localizations_US_BR_ffx_ps3.json`,
  `resident_all_localizations_US_BR_part1_steam.json`). As fachadas de cada
  app sÃ³ traduzem kind/raiz; app novo herda nome+gravaÃ§Ã£o de graÃ§a.
- **FFX (LayoutVersion 5)**: artefatos saem da subpasta
  `exports/<plataforma>/` para a pasta Ãºnica `exports/` â€” migraÃ§Ã£o move e
  renomeia os existentes (sem sobrescrever), leitura mantÃ©m fallback para
  nome/pasta antigos. BinÃ¡rios seguem por plataforma.
- **FF13 (LayoutVersion 2)**: export de texto e imagens sai de
  `mods/<plataforma>/edits/` para `mods/exports/` (imagens em
  `exports/images/<part>[_<sigla>]`, rel preservado, **sem** sufixo de
  plataforma â€” o DDS Ã© portÃ¡til entre plataformas); migraÃ§Ã£o move e
  renomeia o existente. O opt-in do lote vira `IncludeExports`
  (frontend shared + bindings regenerados); o import bulk ainda lÃª a
  `edits/` legada como fallback.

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

## FFX/FF13 â€” loading de import compartilhado

- **`ImportLoadingDialog` compartilhado** (`frontend/shared`): o bloqueio de
  import em lote que nasceu no FF13 agora Ã© usado tambÃ©m no import de
  `mods/translated` do FFX (preview de formatos, leitura dos artefatos e
  gravaÃ§Ã£o), com tÃ­tulo/detalhe do que estÃ¡ rodando. A cÃ³pia local do FF13 foi
  removida; os dois apps importam `@ff-resources/ui`.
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
  plataforma Ã© interna (`<mods>/<plataforma>` e `<exports>/<plataforma>`).
  O diÃ¡logo ganhou o input de exports com exemplos de caminho, os inputs
  desceram para baixo das opÃ§Ãµes e a janela/modal passou a ter altura
  limitada com rolagem.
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
  `internal/shared/modslayout` (pacote neutro), reutilizÃ¡vel pelo FF13.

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

## FFXIII â€” serviÃ§o dividido por domÃ­nio

- `internal/families/white/service` virou **faÃ§ade**: `Service` embute os
  pacotes `core`, `filelist`, `text`, `images`, `export`, `catalog` e
  `artifact`, e `compat.go` mantÃ©m os nomes antigos (aliases de DTO e atalhos
  de funÃ§Ã£o) para os importadores jÃ¡ existentes.
- O emissor de progresso Ã© criado uma vez em `New()` (`deps.go`) e injetado em
  texto, imagens e export; a invalidaÃ§Ã£o de cache entre domÃ­nios passa pelo
  barramento do `core`, sem ciclos de import.
- O e2e do catÃ¡logo de tags foi para `apps/ff13/backend/service` e roda com
  `task test:e2e --dir apps/ff13`; os testes de domÃ­nio compartilham o apoio
  `service/servicetest` (TestMain, raÃ­zes de fixture e temp dir tolerante no
  Windows).
- A API pÃºblica do binding nÃ£o muda: reorganizar arquivos/domÃ­nios nÃ£o altera
  os IDs do `FF13Service`.

## RefatoraÃ§Ã£o â€” fronteira `shared` Ã— apps

- O que era de um Ãºnico app saiu do cÃ³digo compartilhado: o navegador de
  arquivos em carga (`entry-table-loading`) foi para o FFX; o menu nativo do
  FFX (`internal/platform/appmenu`) virou `apps/ffx/backend/menu`; o contrato
  do manifesto do launcher (`internal/shared/launcher`) virou
  `apps/launcher/launcher`; `textsearch` e os DTOs de YKD/busca/import
  passaram para `internal/families/white`, e os de `.vbf`/instalaÃ§Ã£o para
  `internal/families/ffx`.
- O que era duplicado nos dois apps foi para `frontend/shared`: stack de logs
  (painel, drawer, janela, controles, store e buffer), notificaÃ§Ãµes de
  progresso, stores de arquivo ativo/Ã³rfÃ£os/imagem/busca/config, menus de
  exportaÃ§Ã£o e tema, e os diÃ¡logos de Ã³rfÃ£os/mod-guard/duplicatas/prune.
- O `GameApi` ganhou a superfÃ­cie de plataforma (`openWindow`, `closeWindow`,
  `setTheme`, `getUILog`, `clearUILog`) â€” Ã© o que permite esses mÃ³dulos serem
  compartilhados sem importar `bindings/*`.
- O pacote `frontend/shared` agora tem suÃ­te prÃ³pria (Vitest + jsdom), Biome,
  Oxlint e tsrs: `task install:shared`, `task test:shared`,
  `task check:shared`. Os testes dos mÃ³dulos movidos foram junto e mockam
  `setCurrentApi()` em vez dos bindings.

## Launcher â€” bandeja, presenÃ§a e single instance

- O launcher agora esconde a janela para a bandeja ao abrir um app e volta
  somente quando todos os apps monitorados fecham.
- A bandeja permite mostrar o launcher durante a execuÃ§Ã£o (clique, duplo clique
  ou menu) e sair sem encerrar os jogos.
- Cards mostram **Em execuÃ§Ã£o** por app; o outro card continua utilizÃ¡vel.
- Apps sÃ£o descobertos por presenÃ§a nomeada (`named mutex` no Windows e `flock`
  no Linux/macOS), o que funciona com apps abertos fora do launcher e depois de
  fechar/reabrir o launcher.
- Single instance nos trÃªs apps impede duas instÃ¢ncias do launcher ou dos jogos,
  inclusive abertos direto pela pasta.
- Fechar a janela do launcher encerra sÃ³ o launcher; os apps continuam.

## FINAL FANTASY XIII â€” estado vazio do import em lote

- Abrir **Importar** numa pasta nova (sem `mods/` e sem `data/`) agora mostra
  "Nada para importar", lista as pastas lidas pelo modo (binÃ¡rios em
  `mods/<part>`, textos em `mods/translated/text/<part>` e imagens em
  `mods/translated/images/<part>`) e explica que a instalaÃ§Ã£o do jogo e
  `data/` sÃ£o apenas baseline do import e destino do **Inserir**.
- As mensagens "Selecione uma fonte acimaâ€¦" e "Selecione ao menos uma fonte
  detectadaâ€¦" ficam restritas ao caso de 2+ fontes detectadas sem seleÃ§Ã£o; com
  zero fontes o modal nÃ£o pede para selecionar o que nÃ£o existe.
- Se os artefatos estiverem em `mods/edits` ou `mods/edits/images`, o estado
  vazio aponta o **Incluir exportados**.

## FINAL FANTASY XIII â€” imagens por variante de Ã¡udio

- Exportar imagens do filelist agora grava em
  `mods/edits/images/<part>_<sigla>` (`u`/`c` no part1/2, `a`/`v` no part3),
  mantendo `mods/edits/images/<part>` como neutro. DDS e PNG da mesma imagem
  em Ã¡udios diferentes nÃ£o se sobrescrevem.
- Importar DDS com Converter grava o binÃ¡rio em `mods/<part>_<sigla>`; o
  neutro continua em `mods/<part>`. O import por nÃ³ usa a variante da prÃ³pria
  `ImageRef`, entÃ£o nÃ£o depende de o frontend reinterpretar o caminho.
- O lote detecta fontes de imagem por variante em
  `mods/translated/images/<part>_<sigla>` (e `mods/edits/images/...` com
  **Incluir exportados**). Uma variante sÃ³ de imagens passa a aparecer no
  seletor de fontes sem precisar de texto/binÃ¡rio junto.
- O modal de imagens traduzidas ganhou seletor de fonte (neutro/inglÃªs/japonÃªs)
  e aplica no alvo da variante escolhida. O export de texto nÃ£o mudou: o par
  source/target continua no nome do artefato (`..._US_BR_...`).
- Refs de imagem antigas (sem variante) continuam no caminho neutro; nÃ£o hÃ¡
  migraÃ§Ã£o automÃ¡tica de arquivos jÃ¡ gravados.

## FFX / FF13 â€” detecÃ§Ã£o de instalaÃ§Ã£o pela Steam

- Novo pacote compartilhado `internal/platform/steam`: recebe o app ID e
  devolve o diretÃ³rio de instalaÃ§Ã£o. A raiz do Steam Ã© descoberta por sistema
  (registry no Windows e caminhos padrÃ£o em Linux/macOS), as bibliotecas saem
  de `libraryfolders.vdf` e o caminho final do `installdir` do `appmanifest`.
- FFX e FF13 ganharam um `GameInstallService` que chama o detector e aplica a
  validaÃ§Ã£o da famÃ­lia. A detecÃ§Ã£o automÃ¡tica Ã© silenciosa.
- Startup: caminho vazio sempre detecta; invÃ¡lido tenta um candidato vÃ¡lido e
  troca sem aviso; sem candidato vÃ¡lido, mantÃ©m o caminho atual. No FF13 a aba
  ativa Ã© resolvida primeiro e as outras em background antes da carga dos
  filelists.
- FFX: validaÃ§Ã£o de `FFX.exe`/`FFX-2.exe` + containers `.vbf`, com aviso de
  versÃ£o ativa e botÃ£o de detecÃ§Ã£o no painel.
- FF13: validaÃ§Ã£o por part, aviso `GameRootMissing` para a part ativa quando
  nÃ£o hÃ¡ caminho vÃ¡lido nem detecÃ§Ã£o, e botÃ£o de detecÃ§Ã£o no painel.

# 1.2.0

## Launcher â€” nova interface e abertura dos apps

- Novo launcher da suÃ­te com os cards **FFX Series** e **FFXIII Series**, na
  ordem FFX â†’ FFXIII, com capas AVIF, chips das versÃµes, foco por teclado e
  acentos visuais por sÃ©rie.
- Clicar em um card abre `spira.exe` ou `pulse.exe` de verdade e fecha o
  launcher; app ausente mostra "NÃ£o instalado" e toast de erro.
- `build:launcher` agora builda FFX + FF13, compila o launcher e stageia os
  executÃ¡veis em `apps/launcher/bin/{ffx,ff13}`; `build` delega para ele.
- Em dev/server a abertura fica desativada para evitar conflito de porta do
  Wails; `dev:launcher` usa `stage:launcher:dev` e nÃ£o exige os builds dos jogos.
- Ãcone prÃ³prio da suÃ­te gerado pelo Wails.

## FINAL FANTASY XIII - baseline pristine e conflito de filelist

- O baseline de import passou a ser **por caminho**: backup pristine do app para
  caminhos limpos, filelist atual para caminhos alterados fora do app (mods
  externos sÃ£o esperados) e `data/partN` como fallback. NÃ£o Ã© mais exigido o
  â€œoriginalâ€ do jogo.
- Insert com alvo alterado fora do app abre um modal com **Rebasear** ou
  **Abortar**. AlteraÃ§Ã£o externa nÃ£o Ã© descartada automaticamente; o restore
  usa o backup inteiro sÃ³ quando o filelist estÃ¡ compatÃ­vel e, com mods
  externos, restaura apenas as linhas registradas.
- O bulk **nÃ£o** desfaz mais as inserÃ§Ãµes anteriores antes de validar; inserts
  feitos por nÃ³/arquivo Ãºnico sobrevivem. Inserir bytes idÃªnticos nÃ£o reanexa o
  conteÃºdo no white bin.
- O manifesto JSON virou um **ledger gob** (`filelist-inserts.dat`) com hash do
  conteÃºdo, posiÃ§Ã£o/tempo dos blobs e linha original/previous/new por ocorrÃªncia.
  Isso permite dedup entre caminhos/execuÃ§Ãµes e restore por linha sem copiar os
  white bins.
- Com mods externos, o restore nÃ£o restaura mais o filelist inteiro: ele devolve
  apenas as linhas inseridas pelo app e preserva as demais. Linha alterada por
  mod posterior Ã© preservada com aviso; nÃ£o hÃ¡ truncamento nesse caminho.
- Import por Ã¡udio: fontes neutras (`partN`) preenchem os dois filelists;
  fontes com sigla (`partN_u`/`partN_c` ou `partN_a`/`partN_v`) aplicam somente
  ao Ã¡udio correspondente. O modal sÃ³ mostra fontes detectadas e a sigla
  substitui o neutro naquele alvo (sem fallback de unidade).
- A extraÃ§Ã£o para `data/` usa o backup pristine quando o filelist estÃ¡ limpo,
  evitando gravar a traduÃ§Ã£o jÃ¡ inserida em `data/`.
- Avisos de 100% idÃªntico saem em uma linha agregada por operaÃ§Ã£o de import, com
  contagem e poucos exemplos.

## FINAL FANTASY XIII - import em lote de traduÃ§Ãµes

- O lote de texto lÃª somente a raiz `translated/text/<part>` (sem varredura
  recursiva): subpastas sÃ£o ignoradas. A raiz flat `translated/text` nÃ£o Ã©
  usada pelo lote.
- `mods/edits` e `mods/edits/images` deixam de ser fontes padrÃ£o; entram sÃ³ com
  **Incluir exportados** marcado. Isso evita gerar binÃ¡rios de imagem a partir
  de DDS exportados quando a intenÃ§Ã£o era importar sÃ³ texto.
- O bulk detecta os formatos de texto presentes e mostra um seletor **sem
  seleÃ§Ã£o padrÃ£o**. Sem formato escolhido, o texto nÃ£o Ã© validado e o import Ã©
  bloqueado; com um formato escolhido, sÃ³ ele Ã© lido (sem fallback/merge).
- Arquivos de outra part (pasta `part2/`, `part3/`) nÃ£o sÃ£o varridos na aba
  ativa; um arquivo misturado com `Metadata.Key` de outra part tem as entradas
  filtradas.
- O server mode do FF13 sobe com timeouts maiores: o preview do lote pode
  passar de 30 s sem o Wails fechar a conexÃ£o (`Empty reply from server`).
- `translated/text/<part>` e `translated/images/<part>` sÃ£o criados **somente
  no clique de import** (bulk, "Importar deâ€¦" e import por nÃ³), se ainda nÃ£o
  existirem. O startup e as demais operaÃ§Ãµes nÃ£o criam essas pastas.
- "Importar deâ€¦" de texto abre em `translated/text/<part>`; o de imagem abre em
  `translated/images/<part>`.
- Os seletores nativos nÃ£o tÃªm mais `*.*`: o filtro padrÃ£o Ã© "todos os formatos
  compatÃ­veis" e cada formato aparece separado com a extensÃ£o (`.po`,
  `.strings`, `.json`, `.csv`, `.xlsx`, `.ztr`, `.bin/.wpd`, `.dds`, `.imgb`,
  containers).

## FINAL FANTASY X / X-2 - import em lote de traduÃ§Ãµes

- O lote de `<TranslateLocation>/text` passa a aceitar os 5 formatos
  (`.json`, `.strings`, `.csv`, `.xlsx`, `.po`). A varredura Ã© **rasa**:
  subpastas sÃ£o ignoradas.
- O seletor de formato Ã© compartilhado com o FF13, **sem seleÃ§Ã£o padrÃ£o**;
  detectar nÃ£o parseia nem valida texto. SÃ³ o formato escolhido Ã© lido.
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

## FINAL FANTASY XIII / FINAL FANTASY X - formatos de texto v2

- JSON, CSV e XLSX passam a gravar **v2** e continuam lendo **v1**.
- JSON declara `format_version`/`source_lang`/`target_lang` no `metadata` e leva
  a traduÃ§Ã£o no `text` do idioma alvo (literal); a row nÃ£o tem mais
  `source`/`target` de conteÃºdo.
- CSV/XLSX emitem a traduÃ§Ã£o como linha prÃ³pria do idioma alvo; `source`/`target`
  viram booleanos de declaraÃ§Ã£o (no mÃ¡ximo uma de cada por arquivo, com erro se
  houver mais de uma) e a versÃ£o Ã© detectada pelo header, nÃ£o pelo valor.
- O `source`/`target` de texto do v1 continua importando para nÃ£o perder
  traduÃ§Ãµes antigas. PO fica no formato atual.

## FINAL FANTASY XIII â€” validaÃ§Ã£o de conteÃºdo no import

- BinÃ¡rios de `mods/partN` agora sÃ£o validados em memÃ³ria contra a fonte do
  destino: Comprimir usa o filelist/white bin primeiro e cai para `data/partN`;
  sÃ³ Inserir exige jogo vÃ¡lido e lÃª o filelist.
- ZTR: nenhuma chave em comum = erro; chaves parciais = aviso.
- Imagens: nome do registro no container alvo + DX/dimensÃµes/mipmaps; `.imgb`
  validado pelo layout da tabela pareada.
- Texto: chaves do ZTR alvo consultadas no artefato, inclusive `_all`; zero
  chaves na unidade bloqueia sÃ³ aquela unidade.
- Import por nÃ³ e view da imagem usam o mesmo nÃºcleo de comparaÃ§Ã£o; o view
  aceita DDS sem comparar o nome do arquivo.
- Import por nÃ³ do filelist: escolher o arquivo sÃ³ valida; a aplicaÃ§Ã£o sempre
  depende do clique em Importar (arquivo limpo nÃ£o mostra card de resumo).
- O destino exibido pelo Comprimir passa a ser `mods/partN` (o caminho real
  gravado); falha ao gravar em `mods/` vira erro quando nÃ£o hÃ¡ outro destino.
- Import de texto: aviso quando **100%** dos values sÃ£o idÃªnticos ao ZTR atual
  ou ao original; unidade sem mudanÃ§as reais nÃ£o grava binÃ¡rio no-op.
- ConfiguraÃ§Ãµes ganhou â€œPular linhas idÃªnticas no import de textoâ€ (desligado
  por padrÃ£o): pula values iguais ao ZTR atual ou ao original. O import de
  binÃ¡rio pronto continua validando sÃ³ as chaves.
- Avisos de 100% sÃ£o Ãºnicos (incorporam â€œnada a importarâ€); num `_all` 100%
  idÃªntico o aviso Ã© Ãºnico do artefato, sem uma linha por unidade.
- Bulk passa a varrer texto tambÃ©m em `mods/edits` (exportados/avulsos).

## FINAL FANTASY XIII / FINAL FANTASY X â€” lint de tags no import

- O import de texto valida as tags do target antes de aplicar: tags
  malformadas, desconhecidas, valor fora do catÃ¡logo fixo, cor sem reset,
  itÃ¡lico sem par e quebra de linha crua (LF/CR/CRLF) bloqueiam sÃ³ a row.
- O preview mostra o motivo e o log registra arquivo, linha fÃ­sica do artefato
  e key da row; JSON nÃ£o tem linha por row e usa `line=0`.
- No FF13, `{TEXT_NORMAL}` passa a ser aceito como alias de encode de
  `{TEXT_ITALIC}` (mesmo byte `0x02`); o decode continua emitindo
  `{TEXT_ITALIC}`.

## FINAL FANTASY XIII â€” telas de UI (YKD)

- Novo leitor de `.ykd` (header, blocos, transform, animaÃ§Ãµes, recursos e
  caudas) em `internal/families/white/codecs/ykd`.
- Preview de tela 1280Ã—720 no app FF13: sprites com recorte, posiÃ§Ã£o, escala,
  rotaÃ§Ã£o, pivÃ´ e flip; caixas de texto; wireframe; seletor das telas do mesmo
  container; destaque e ocultaÃ§Ã£o de camadas.
- Texturas resolvidas no mesmo WPD e, como fallback, no Ã­ndice global de
  `gui/**/*.win32.xgr` da part.
- EdiÃ§Ã£o da **largura das caixas de texto** para ajustar a traduÃ§Ã£o, com teto
  de 2Ã— a largura original (ou +64 px) limitado pela borda direita da tela.
  A gravaÃ§Ã£o altera sÃ³ o campo de largura e grava o container em `mods/partN`;
  `data/` e os offsets do WPD nÃ£o mudam.
- DocumentaÃ§Ã£o do formato e dos limites em [`docs/ykd.md`](ykd.md).

# 1.0.0 â€” primeiro release

Primeiro release pÃºblico do editor de recursos de FINAL FANTASY X | X-2 HD
Remaster e FINAL FANTASY XIII Trilogy.

## Formatos de texto compatÃ­veis

**FINAL FANTASY X | X-2 HD Remaster**

- Eventos
- Objetos e sistema
- DicionÃ¡rio de macros
- Loc Kit
- PainÃ©is de ajuda
- Textos de batalha
- Cloud
- Tutorial
- Menu principal

**FINAL FANTASY XIII Trilogy (part1, part2 e part3)**

- Arquivos de texto ZTR
- Containers WPD que carregam texto ZTR
- Escopos por famÃ­lia de conteÃºdo: `ac`, `resident`, `zone`, `event` e
  `scenario`

**Comum aos dois jogos**

- EdiÃ§Ã£o por idioma, com os demais idiomas da unidade como referÃªncia
  somente-leitura
- GravaÃ§Ã£o sempre em `mods/`; o original em `data/` nÃ£o Ã© alterado
- DeduplicaÃ§Ã£o opcional de textos repetidos

## Formatos de imagem compatÃ­veis

**FINAL FANTASY X | X-2 HD Remaster**

- Texturas Phyre (`.dds.phyre`)
- ExportaÃ§Ã£o em DDS e PNG
- ImportaÃ§Ã£o de DDS
- NavegaÃ§Ã£o de containers VBF

**FINAL FANTASY XIII Trilogy**

- Texturas IMGB, incluindo as faces residentes do GUI
- Containers de imagem WPD e TRB e as extensÃµes de container suportadas
- Arquivos diretos DDS e PNG
- PrÃ©-visualizaÃ§Ã£o e exportaÃ§Ã£o em DDS e PNG
- ImportaÃ§Ã£o de DDS em lote de `mods/translated/images/<part>` (pasta =
  caminho do container, arquivo = nome do registro) ou avulsa para a imagem
  aberta, validando dimensÃµes, formato DX e mipmaps

**Comum aos dois jogos**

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
