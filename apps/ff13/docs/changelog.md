# Changelog do Pulse (FF13)

Histórico do app FF13 extraído/adaptado do changelog do monorepo
(`docs/changelog.md`), mantendo apenas o que afeta o Pulse e os componentes
compartilhados que ele usa. Versão atual do app: **1.3.1**.

# Não lançado

# 1.3.1

## Overlay de mods por variante no texto do filelist (PS3/X360)

- **Unidade do filelist com variante**: a resolução pelo índice/white bin
  carrega a sigla de áudio do índice (`IndexVariant`), e a variante é
  preenchida antes de `ReadUnitContent` em `GetTextEntry`, na validação/busca
  e no `ExportEntryRows`. Unidades de PS3/X360 (sem `data/<plataforma>`) passam
  a ler `mods/ps3|x360/partN_<sigla>` e exibem/exportam o texto traduzido; com
  `enableMods` desligado a tela volta ao pristine, o export normal segue
  gravando pristine em `Source/Text` e mods em `Target`.

## Tela unificada "Importar texto" (avulso) no appmenu

- **Nova tela** (`Texto ▸ Importar texto…`, `/w/#text-import`): substitui os
  submenus `Importar ▸ FFXIII/FFXIII-2/LRFFXIII ▸ kind ▸ formato` e o lote por
  part por um import avulso com abas **Arquivo** e **Pasta**, independente da
  aba/part/plataforma ativa. `Importar multi-escopo (translated/text)…` vira
  item irmão em `Texto`.
- **Aba Arquivo**: botão inicial aponta o binário primeiro (`.ztr`/`.wpd`/
  `.bin`); o texto compatível ao lado dele (mesmo nome-base + extensão de
  artefato) é carregado sozinho; sem texto válido abre o seletor de texto; os
  dois campos têm ícone de pasta para trocar o arquivo e reusar o botão inicial
  reseta o texto anterior.
- **Aba Pasta**: varredura recursiva de binários; procura texto ao lado e só
  pede a pasta de textos quando nenhum texto compatível é achado; resumo com
  contagens de binários × textos (verde quando iguais e > 0), avisos/erros,
  versões/plataformas e GTK casada apenas como informação (artefato legado com
  aviso).
- **Aplicação**: grava em `imported/` ao lado do binário (original intacto);
  núcleo novo `internal/families/white/service/pointedtext` com DTOs
  compartilhados (`internal/shared/dto/textimport.go`). O import normal do
  header segue inalterado.
- **Diagnóstico**: `go run ./scripts/textimport -app ff13 -folder … [-text-folder …]`
  (ou `task diag:textimport …`) chama Probe/Scan sem aplicar; no build `server`
  os seletores nativos retornam vazio e os campos editáveis aceitam o caminho
  digitado.

## Import multi: remoção do modal de conclusão

- **Import multi-escopo**: o import multi não cria mais um batch de progresso
  próprio ("Importando textos…") dentro de `applyTextImportPlan`, eliminando o
  modal de conclusão (web) que aparecia sobre a janela Wails do import multi.

## Progresso multi: reserva de espaço do ícone de conclusão

- **Progresso multi-escopo**: o ícone de check (conclusão) passa a reservar espaço
  em cada linha desde o início do run, evitando deslocamento dos números de
  contagem quando a ação conclui (componente compartilhado).

## Lint de tags: menos falsos positivos no import multi

- **Lint de tags (import multi)**: linhas cuja fonte está vazia (pristine
  ausente) ou é referência `$hash` (dedup) não comparam mais tags com a fonte,
  evitando os avisos “control-tag-extra” espúrios (target com tags que a fonte
  não tinha) nesses casos. A validação de forma/bytes do target continua.
  O import multi passa de ~799 para ~118 avisos não bloqueantes neste dataset.

## Multi-escopo: menu só com fonte validada e erros específicos

- **Menu**: `Exportar multi-escopo…` e `Importar multi-escopo (translated/text)…`
  só ficam habilitados quando a plataforma ativa tem fonte de texto válida
  (pasta do jogo com par filelist/white bin validado ou unidade de texto em
  `data/`; app limpo com Steam detectada mantém ativos, console sem raiz/data
  desabilita com o motivo no tooltip). O estado acompanha
  `AppConfigChanged`/`GameRootChanged`.
- **Erros específicos**: falhas de leitura/validação de filelist, white bin,
  ZTR e unidades de `data/` viram erro/motivo do escopo e aparecem na mensagem
  final (`nenhuma combinação válida na seleção: ...`), em vez do genérico
  “0 itens”/“unidades sem linhas de texto”; o import multi pré-valida a fonte
  de cada combo e reporta o motivo real. A janela `/w/#multi-export` mantém
  `Exportar` desabilitado enquanto carrega a disponibilidade ou sem seleção.

## Import multi-escopo pelo appmenu

- **Novo import multi-escopo** (`Texto → Importar → Importar multi-escopo
  (translated/text)…`, janela `/w/#multi-import`): lê a pasta compartilhada
  `mods/translated/text` (neutra de plataforma; o import normal continua em
  `mods/<plataforma>/translated/text/<part>[_<sigla>]`) e aplica as
  plataformas × parts × variantes selecionadas numa passada, independente da
  aba ativa; o `MultiScope` aceita o artefato multi-part e cada plataforma
  grava no seu `mods/<plataforma>/partN_<sigla>`.
- **Regras**: um formato por vez (o mais recente por `mtime` vem como padrão;
  seletor mostra arquivos + data/hora), chips só ativam plataformas/versões
  presentes nos artefatos v4 (`gtk1`), banner vermelho de sobrescrita sem aviso
  e a pasta é criada ao abrir a tela. Detalhes em
  [`docs/import-multi-escopo.md`](../../../docs/import-multi-escopo.md).
- **Ajustes do import multi**: unidades/linhas só entram quando aplicáveis à
  plataforma/part (sem erros de resolução por linhas de outra plataforma),
  `common` já aplicado não acusa falta de linha aplicável, o parse é
  reaproveitado entre descoberta e escopos, a janela mostra loading durante a
  leitura (banner vermelho só com artefatos válidos carregados) e o apply grava
  o log de ação próprio em `logs/ff13-import-multi-<timestamp>.log`.
- **Multi-part/multi-plataforma no artefato**: `.strings` agrupa blocos por
  (`metadata.key`, id da linha) e a identidade v4 inclui plataforma/part/
  variante/order (PO e CSV/XLSX v4 separam por `metadata.key`/escopo), então
  parts/variantes com o mesmo path não se misturam; linha `common` sem
  identidade/hash no pristine é pulada (com aviso) sem virar erro de escopo, e
  unidade inteira só-`common` ausente na plataforma também é pulada com um
  aviso agregado (não erro por unidade) — só quando a plataforma tem
  fonte/pristine utilizável e o id é válido, com registro em `summary.Skipped`/
  `summary.Entries` e amostra de até 5 IDs no aviso; linha específica da
  plataforma ativa, id inválido e plataforma sem fonte/pristine continuam erro.
  Script `scripts/importmulti -app ff13` faz o preview (load) sem importar.
- **Gate funcional de release** (`task test:release`, tag `release`): chamado
  por todo `release:*`; valida export → releitura → tradução → preview →
  import multi-escopo do FF13 nos cinco formatos para win32/ps3/x360 ×
  part1..part3 × áudios en/ja, com o mesmo path de unidade entre parts e
  plataformas, conferindo os binários em `mods/<plataforma>/partN_<sigla>`. O
  export multi do `part3` usa a sigla da convenção de `parts.Part.Siglas`
  (Steam `a/v`; PS3 e Xbox 360 `u`). O par de texto do LRFFXIII no Xbox 360 usa
  os nomes reais do dump (`filelist2u.x360.bin` + `white_img2u.x360.bin`, não
  `filelist2e`/`white_img2e`), corrigindo a validação da instalação e o escopo
  `part3/Xbox 360/u` no export/import multi.

# 1.3.0

## Export multi-escopo (appmenu) e evolução

- **Tela movida para o menu nativo**: `Texto → Exportar multi-escopo…` abre a
  janela filha `/w/#multi-export`. O dropdown Exportar do header ficou só com
  o export/import contextual da versão ativa.
- **Seleção em chips**: versões (FFXIII/FFXIII-2/LRFFXIII) e plataformas
  (Steam/PS3/Xbox 360) em chips; os áudios do FF13 seguem em checkboxes
  Inglês/Japonês (vazio = todos os áudios de cada versão). O texto explicativo
  virou um ícone de ajuda (popover).
- **Um artefato por kind, sempre unindo a seleção**: todas as versões ×
  plataformas × áudios selecionados num arquivo por tipo de texto; não há
  mais "Unir em um arquivo" nem dedupe de plataforma opcional.
- **Dedupe**: o de plataforma é sempre executado (linhas portáteis viram
  `common`; específicas, `ContentOnly` e divergências mantêm a plataforma
  real); o de conteúdo (v2) é selecionável, **marcado por padrão**
  (`disable_dedupe` desliga o passe e o colapso `$hash`).
- **Nome do artefato sem `multi`**: o token de plataforma no nome é a seleção
  real unida por hífen (`..._part1-part2-part3_en_steam-ps3-x360.json`).
- **Progresso**: a janela mostra os passos do progresso compartilhado
  (leitura por plataforma×versão, dedupe de plataforma, dedupe de conteúdo e
  gravação por kind); snapshots com `window: "multi-export"` não abrem o modal
  de progresso da janela principal.
- **Plataformas disponíveis**: o backend informa a disponibilidade
  (`MultiExportPlatformAvailability`): dados em `data/<plataforma>/partN` (ou
  `data/common/partN`) ou instalação configurada com discos reconhecíveis. A
  janela desativa chips sem fonte válida (motivo no tooltip), nunca seleciona
  uma plataforma indisponível por padrão e cai na primeira disponível quando a
  ativa não serve.
- **Selects escuros**: o `SelectMenu` compartilhado substituiu o `<select>`
  nativo no formato do export multi e na plataforma do FF13 (no Linux/WebKitGTK
  o popup nativo abria branco no tema escuro).
- **Export multi mais rápido**: leitura plataforma-major; `whitebin.ReaderCache`
  mantém os white bins abertos (ReadAt) durante o export; leitura dos idiomas
  sob demanda (`pristineEntryRows` lê o primário + os idiomas selecionados);
  `ScanDataRoots` e a resolução de unidades do filelist leem o idioma
  fonte/default uma vez por lote; `config.GameRootFor` não toca a plataforma
  global quando recebe uma plataforma explícita. O filtro de idiomas
  (`languages`) corta também a leitura dos arquivos de localização.
- **Log por ação**: o export multi grava um `.log` próprio separado do log de
  sessão (`logs/ff13-export-multi-<timestamp>.log`), com resumo sempre e
  detalhes completos só em `VERBOSE_MODE=1`, via
  `internal/shared/logging.ActionLogService`.

## Variante de áudio (u/c, a/v) no artefato

- **A variante mora no prefixo da chave** (`part1_u/<unit>`, `part3_a/<unit>`):
  todos os formatos a transportam sem campo novo; a chave canônica
  (`part1/<unit>`) é derivada na leitura. Legado sem segmento é neutro e vale
  para os dois alvos no import.
- **Export carimba** a variante da fonte (`UnitSource.Variant`) na chave e no
  nome (`..._part1_u_...`); o diálogo de export do header ganhou escolha
  direta de variante (o export de contexto usa a do filelist alvo).
- **Import**: artefato carimbado só aplica na execução da sua variante (o lote
  ignora divergente com aviso; o avulso avisa e aplica); neutro segue valendo
  para os dois. Fontes neutras (`partN`) preenchem os dois áudios; fontes com
  sigla (`partN_u`/`partN_c` ou `partN_a`/`partN_v`) aplicam só ao áudio
  correspondente.
- **Ferramentas avulsas nunca emitem neutro** quando o app resolve a variante:
  conversor, separar, unir, dedupe e resolver carimbam pela ordem declarada →
  nome do arquivo → variante alvo da part (`Options.VariantFor`); unir bloqueia
  mistura de variantes. CSV/XLSX carregam a variante no segmento da `key` sem
  mudar a gramática.
- **Imagens por variante de áudio**: export de imagens do filelist grava em
  `mods/exports/images/<part>_<sigla>` (DDS/PNG de áudios diferentes não se
  sobrescrevem); importar DDS com Converter grava em `mods/<part>_<sigla>`; o
  import por nó usa a variante da `ImageRef`; o lote detecta fontes de imagem
  por variante (`mods/translated/images/<part>_<sigla>`) e o modal de imagens
  traduzidas ganhou seletor de fonte; o neutro é legado.

## Popular dados e ferramentas de artefato (shared)

- **Popular dados por lista embutida**: motor compartilhado
  `internal/shared/populate` (formato FFPL, índice, preview/populate por
  complemento, escrita atômica). O FF13 ganhou **9 listas congeladas** por
  (plataforma, part) em
  `internal/families/white/service/filelist/populate/lists/`
  (`<plataforma>-<part>.bin.gz`), geradas por `scripts/populate-list-ff13` /
  `task gen:populate-list-ff13`; a descoberta multi-disco do x360/part1 é
  fundida por disco no índice. O antigo `PopulateDataFromReference` foi
  removido.
- **Integridade**: hash xxh64 conferido na fonte e no destino; existente só é
  pulado se tamanho **e** hash baterem; corrompido/outra plataforma é
  reparado; escrita atômica com releitura. A divisão `data/common/partN` é
  calculada em runtime (caminho presente nas três plataformas com mesmo
  tamanho e hash).
- **Tela compartilhada** `/w/#populate` (chunk lazy): análise antecipada,
  confirmação e desfecho; o menu dos dois apps só abre a janela. O item do
  conversor foi renomeado para **Conversor de artefatos**.
- **Separar/Unir artefatos** (`/w/#separate`, `/w/#join`): janelas
  compartilhadas com engine em `internal/shared/artifact/splitjoin.go`;
  política de versão (v2 sai v2, v3 sai v3, v1 sobe para a atual; "Atualizar
  para a versão mais recente" opcional), guarda de app
  (`Options.ArtifactKeyPrefixes` — `part1/2/3` e variantes) e dedupe por
  arquivo de saída.
- **Menu Texto**: Separar/Unir abrem as janelas; submenu **Dedupe** com
  `Substituir repetidos por hash…` e `Resolver hashes…` (diálogos nativos com
  escolha de versão de saída e de variante quando neutro; PO é recusado).

## Export uniforme e layout (`LayoutVersion` 2)

- **Pasta única `mods/exports/`**: export de texto e imagens sai de
  `mods/<plataforma>/edits/` para a pasta única; imagens em
  `mods/exports/images/<part>[_<sigla>]` com o rel interno preservado e **sem**
  sufixo de plataforma (o DDS é portátil). A plataforma entra no nome dos
  artefatos de texto (`resident_all_localizations_US_BR_part1_steam.json`).
- **Migração 1→2**: move os artefatos de `mods/<plat>/edits/` para
  `mods/exports/` e renomeia os textos com `_<plataforma>`; destino existente
  não é sobrescrito; a leitura do bulk ainda aceita `edits/` legado como
  fallback. O opt-in do lote virou `IncludeExports`.
- O nome canônico de artefato passou a ser montado por
  `ArtifactNameSpec`/`ResolveExportPath`/`ExportText` em
  `internal/shared/artifact` (base + escopo, par de idiomas, qualificadores do
  app e plataforma por último).

## Imagens, YKD e compartilhado

- **Tela compartilhada "Importar imagens"** (`/w/#image-import`, menu Imagens):
  espelho da extração apontada; binário apontado + DDS lado a lado, casamento
  por formato/dimensões (sem nome), saída em `imported/` ao lado do binário
  (FF13 grava o par completo: tabela copiada + `.imgb` remendado). Comparador
  de conteúdo idêntico (`payloadMatches`/DDS → conteúdo igual vira badge
  `conteúdo idêntico` e sai do lote). Nenhum caminho canônico do app participa.
- **Importar/Extrair imagens apontadas** ganharam a janela própria no menu
  Imagens; o **Exportar texto apontado** (`/w/#text-export`) gera um artefato
  por binário ao lado dele.
- **Launcher/FF13 WebP**: logos e capas em WebP (o WebKitGTK do Linux não
  decodifica AVIF); `scripts/release-linux.sh` para build/release no WSL.
- **Menu nativo só na janela principal (Linux)**: `appwindows.InstallMenuOnlyOnMain`
  remove o menu das janelas filhas e do updater no Linux (o Wails v3.1.0
  anexava o menu global a toda janela).
- **Troca de plataforma sem reabrir o app**: `TextService.ConfigSnapshot`
  passou a carregar `platform` e o `config-store` sincroniza o
  `platform-store`; o eco `AppConfigChanged` atualiza chip/aba e a janela de
  config na hora.
- **Serviço FF13 dividido por domínio**: `internal/families/white/service`
  virou fachada sobre `core`, `filelist`, `text`, `images`, `export`,
  `catalog`, `artifact`; o e2e do catálogo de tags foi para
  `apps/ff13/backend/service` (`task --dir apps/ff13 test:e2e`).
- **Fronteira shared × apps**: o menu nativo do FF13, DTOs de YKD/busca/import
  e `textsearch` foram para o lado do FF13; logs (painel, drawer, janela,
  controles, store), diálogos de órfãos/mod-guard/duplicatas, progresso and
  stores de UI foram para `frontend/shared`; o `GameApi` ganhou a superfície de
  plataforma (`openWindow`, `closeWindow`, `setTheme`, `getUILog`,
  `clearUILog`). `frontend/shared` ganhou suíte própria (`task test:shared`,
  `task check:shared`).
- **Loading de import compartilhado**: o `ImportLoadingDialog` do FF13 virou
  compartilhado no pacote de UI (usado também pelo FFX).
- **Detecção de instalação pela Steam**: `GameInstallService` do FF13 detecta
  automaticamente as instalações Steam (App IDs `292120`/`292140`/`345350`);
  a detecção é silenciosa no startup; a aba ativa é resolvida primeiro e as
  demais em background; aviso `GameRootMissing` quando a part ativa não tem
  caminho válido (com botão de detecção no painel).
- **Import em lote: estado vazio**: abrir Importar numa pasta nova mostra
  "Nada para importar", lista as pastas lidas e explica que a instalação e
  `data/` são baseline/destino do Inserir; dica de "Incluir exportados" quando
  há artefatos em `mods/exports`.
- **Build e pacotes Linux (Docker)**: `.deb`, `.rpm`, AppImage e portátil do
  Pulse; dados/config no home do usuário quando o executável é read-only
  (`~/.local/share/ff-resources/ff13/data` e `~/.config/ff-resources/ff13`);
  auto-update no Linux troca o AppImage (`$APPIMAGE`) ou o binário portátil em
  pasta gravável; `.deb`/`.rpm` em `/usr/local/bin` sem escrita não se
  auto-atualizam (check de startup desligado; menu mostra aviso para usar o
  gerenciador de pacotes). `scripts/release.ps1` publica os pacotes soltos do
  Pulse + suíte Linux + `SHA256SUMS`.
- **Versões no build Docker**: `RELEASE_VERSION`/`APP_VERSION` injetados via
  ldflags nos ELFs; configs `nfpm.yaml` usam `${RELEASE_VERSION}`.

# 1.2.0

## Baseline pristine e conflito de filelist

- O baseline de import passou a ser **por caminho**: backup pristine do app
  para caminhos limpos, filelist atual para caminhos alterados fora do app
  (mods externos são esperados) e `data/partN` como fallback. Não é mais
  exigido o "original do jogo".
- **Inserir** com alvo alterado fora do app abre um modal com **Rebasear** ou
  **Abortar**; alteração externa nunca é descartada automaticamente.
- Inserir bytes idênticos não reanexa o conteúdo no white bin; o hash do
  ledger permite dedup entre caminhos/execuções.
- O **manifesto JSON** virou um **ledger gob** (`filelist-inserts.dat` na raiz
  da variante), com tamanhos originais dos bins, backup dos filelists, hashes
  e patches por ocorrência (linha original/anterior/nova); o JSON antigo é
  lido uma vez e migrado.
- **Restore**: fast path restaura os filelists do backup e trunca os white
  bins ao tamanho original quando todos os filelists estão no último estado do
  app; com mods externos, restaura só as linhas inseridas pelo app (linha
  alterada por mod posterior é preservada com aviso) e não trunca os bins.
- A extração para `data/` usa o backup pristine quando o filelist está limpo,
  evitando gravar a tradução já inserida em `data/`.
- O import separa o áudio do filelist da língua do texto no nome; o modal
  mostra fontes detectadas e a sigla substitui o neutro naquele alvo (sem
  fallback de unidade).
- Avisos de 100% idêntico saem em uma linha agregada por operação.

## Import em lote de traduções

- O lote de texto lê somente a raiz `mods/translated/text/<part>[...]` (raso,
  sem subpastas); subpastas são ignoradas e a raiz flat `translated/text` não é
  usada pelo lote.
- `mods/exports` (então `mods/edits`) deixa de ser fonte padrão; entra só com
  **Incluir exportados** marcado.
- O lote detecta os formatos de texto presentes e mostra um seletor **sem
  seleção padrão** (com um único formato detectado, marca sozinho); sem
  formato escolhido o import não é liberado.
- Arquivos de outra part/versão são filtrados/ignorados; `translated/text` e
  `translated/images` só são criados no clique de import.
- "Importar de." de texto abre em `translated/text/<part>`; o de imagem abre
  em `translated/images/<part>`. Filtros nativos sem `*.*`: todos os formatos
  compatíveis + cada extensão separada.
- Server mode com timeouts maiores para o preview do lote não estourar o
  timeout padrão do Wails.

## Formatos de texto e importação

- **Formatos de texto v2 (base do v4 atual)**: JSON, CSV e XLSX passaram a
  gravar v2 com par source/target declarado no metadata/header e a ler v1; PO
  ficou no formato atual. Hoje a escrita é **v4** com chave `gtk1` (ver
  [formatos/exportacao-json-strings.md](formatos/exportacao-json-strings.md));
  a leitura continua aceitando v1–v4.
- **Validação de conteúdo no import**: binários de mods validados em memória
  contra a fonte do destino (Comprimir usa filelist/white bin e cai para
  `data/partN`; só Inserir exige jogo válido e lê o filelist). ZTR: nenhuma
  chave em comum = erro, chaves parciais = aviso. Imagens: nome do registro no
  container alvo + DX/dimensões/mipmaps; `.imgb` validado pelo layout da
  tabela pareada. Texto: chaves do ZTR alvo consultadas no artefato,
  inclusive `_all`; zero chaves na unidade bloqueia só aquela unidade.
- **Avisos de idênticos e `Pular linhas idênticas`**: aviso quando 100% dos
  values são idênticos ao ZTR atual ou ao original; unidade sem mudanças reais
  não grava binário no-op. Configuração "Pular linhas idênticas no import de
  texto" (desligada por padrão) e filtro por kind no import por menu.
- **Lint de tags no import (FF13/FFX)**: valida as tags do target antes de
  aplicar — tags malformadas/desconhecidas, valor fora do catálogo fixo, cor
  sem reset, itálico sem par e quebra de linha crua (LF/CR/CRLF) bloqueiam só
  a row; o preview mostra o motivo e o log registra arquivo, linha física e
  key. No FF13, `{TEXT_NORMAL}` passou a ser aceito como alias de encode de
  `{TEXT_ITALIC}` (mesmo byte `0x02`).

## Telas de UI (YKD)

- Novo leitor de `.ykd` (header, blocos, transform, animações, recursos e
  caudas) em `internal/families/white/codecs/ykd`.
- Preview de tela 1280×720: sprites com recorte, posição, escala, rotação,
  pivô e flip; caixas de texto; wireframe; seletor de telas do mesmo
  container; destaque/ocultação de camadas. Texturas resolvidas no mesmo WPD
  e, como fallback, no índice global de `gui/**/*.win32.xgr` da part.
- Edição in-place da **largura das caixas de texto** (teto seguro: 2× a largura
  original ou +64 px, limitado pela borda direita da tela), gravando o
  container em `mods/<plataforma>/partN_<sigla>/` sem alterar offsets nem
  `data/`.
- Documentação do formato e dos limites em [formatos/ykd.md](formatos/ykd.md).
  (Nas versões seguintes o painel ganhou altura/fonte em blocos tipo 5,
  recorte de sprites, aba Atlas, aba Animações, edição do Now Loading e
  gravação com o par `.imgb` — ver o documento.)

# 1.0.0 — primeiro release

Primeiro release público do editor de recursos de FINAL FANTASY X | X-2 HD
Remaster e FINAL FANTASY XIII Trilogy.

## FFXIII Trilogy (Pulse)

- **Texto**: arquivos `.ztr` e containers WPD que carregam `.ztr`; escopos por
  família de conteúdo `ac`, `resident`, `zone`, `event` e `scenario` (part1,
  part2 e part3).
- **Edição por idioma**: com os demais idiomas da unidade como referência
  somente-leitura; gravação sempre em `mods/` (o original em `data/` não é
  alterado).
- **Deduplicação opcional** de textos repetidos.
- **Imagens**: texturas IMGB, incluindo faces residentes do GUI; containers
  WPD/TRB e extensões suportadas (`xgr`, `xfv`, `trb`, `bin`, `wpd`, `wdb`,
  `xwb`, `xwp`, `grs`); arquivos diretos DDS e PNG.
- **Pré-visualização e exportação em DDS e PNG**.
- **Importação de DDS** em lote de `mods/translated/images/<part>` (pasta =
  caminho do container, arquivo = nome do registro) ou avulsa para a imagem
  aberta, validando dimensões, formato DX e mipmaps.
- **Exportação de texto** por família de conteúdo ou unidade selecionada, nos
  formatos JSON, Strings, CSV, XLSX e PO.
