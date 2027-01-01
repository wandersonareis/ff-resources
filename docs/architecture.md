# Arquitetura (resumo)

Monorepo **ff-resources** (Go + Wails v3, um módulo raiz `ffresources`) com três
apps Wails: `apps/ffx`, `apps/ff13`, `apps/launcher`.

Consulte o plano completo em
`C:\Users\wande\.opencode\plan\ff-resources-ffx-ff13-launcher.md`.

## Camadas (e a regra de dependência)

```
apps/fx, apps/ff13, apps/launcher   (package main, bindings Wails)
        │ importa
        ▼
internal/families/ffx, internal/families/white
        │ importa
        ▼
internal/shared/*  (dto, artifact, hash, family, launcher, logging, progress, modslayout)
```

- `internal/shared` **nunca** importa `internal/families/*`.
- O launcher importa `apps/launcher/launcher` (contrato do manifesto) e
  `internal/shared/apppresence`; mais nada de `internal/shared`.
- `internal/platform` (janelas, updater, uilog, steam) é infraestrutura de app
  usada pelos **dois** apps. Menu nativo é por app: o do FFX vive em
  `apps/ffx/backend/menu`, o do FF13 em `apps/ff13/backend/menu`.

## Módulos Go

Um único `go.mod` na raiz (`ffresources`). Cada app é um `package main` em
`apps/<app>` (sem go.mod próprio) — validado: `wails3 build` funciona dentro do
módulo raiz. Fallback, se o Wails um dia exigir módulo por app: `go.work`.

## Status desta primeira etapa (scaffold)

Migrado de `F:\ffxWails\FFX_Resources` (somente leitura), reescrevendo apenas os
**caminhos de import**; os nomes de pacote ficaram como estavam (renome
cosmético fica para depois):

| Origem | Destino |
|---|---|
| `backend/dto` | `internal/shared/dto` |
| `backend/formatters` (exceto hash) | `internal/shared/artifact` |
| `backend/formatters/hash` | `internal/shared/hash` |
| `backend/loggingService` | `internal/shared/logging` |
| `backend/progress` | `internal/shared/progress` |
| `backend/core/*`, `backend/fileFormats/*` | `internal/families/ffx/codecs/*` |
| `backend/builders` | `internal/families/ffx/builders` |
| `backend/services` | `internal/families/ffx/service` |
| `backend/appcore` | `internal/families/ffx/appcore` |
| `backend/common` | `internal/families/ffx/profile/common` |
| `backend/interactions` | `internal/families/ffx/profile/interactions` |
| `backend/models`, `datastore`, `interfaces`, `data` | `internal/families/ffx/profile/*` |
| `backend/uilog`, `appwindows`, `appupdater` | `internal/platform/*` |
| `backend/appmenu` | `apps/ffx/backend/menu` (só o FFX usa) |
| raiz `package main` | `apps/ffx` |
| `frontend/` | `apps/ffx/frontend` |
| `testData/` | `testdata/ffx` (trazido manualmente) |

`build/` e a UI default de `ff13`/`launcher` são **gerados por wails3 init**
(nada copiado do `build/` do projeto antigo).

## Codecs White (trazidos)

Os formatos Go de `F:\ff13crypt` já foram trazidos para
`internal/families/white/codecs` (ver o `README.md` da pasta):

| Pacote | Origem | Estado |
|---|---|---|
| `filelist` | `filelistgo/backend/core/filelist` | testes verdes (golden WhiteBinTools, rebuild) |
| `whitebin` | `filelistgo/backend/fs/whitebin` | testes verdes (extração real quando o jogo existe) |
| `ztr` | `ztrgo/backend/fs/ztr` | testes verdes (oráculos byte a byte, comprimido/não comprimido) |
| `ztr/encoding` | `ztrgo/backend/core/encoding` | testes verdes (9 pares jogo × codepage) |
| `wpd` | `wpdgo/backend/fs/wpd` | compila; sem testes no original |
| `imgb/core` | `imgbgo/backend/core/imgb` | testes verdes (PS3/GTEX) |
| `imgb/fs` | `imgbgo/backend/fs/imgb` | compila; repack ainda frágil |

Validação atual:

```powershell
go build ./...                                  # verde
go test ./internal/families/white/codecs/... -count=1   # verde
```

O **texto** já está ligado a um serviço mínimo (`apps/ff13/textservice.go`):
lista os `.ztr` de `apps/ff13/bin/data/partN`, decodifica com `ztr/encoding`, lê a tradução
de `apps/ff13/bin/data/mods/partN` e grava edições em `bin/data/mods/`; `system` usa o mesmo
codec ZTR padrão (IDs e ordem das linhas preservados). A política de compressão e o serviço
de imagem ainda não estão integrados.

## Dados FF13 (bin/data/partN + bin/data/mods/partN)

O importador `scripts/ff13import` usa a lista de arquivos extraída do 7z,
casa cada caminho com o filelist por sufixo e:

1. extrai o **original** do white bin para `apps/ff13/bin/data/partN/<caminho interno>`;
2. normaliza a **tradução** do 7z para `apps/ff13/bin/data/mods/partN/<caminho interno>`. 

```powershell
go run ./scripts/ff13import -part part1 ^
  -game "D:\Steam\steamapps\common\FINAL FANTASY XIII" ^
  -data "F:\ff-resources\data\part1" ^
  -mods "F:\ff-resources\mods\part1"
```

Resultado atual (part1, com o esquema de zona):

| Part | Casados | Não casados | Observação |
|---|---:|---:|---|
| part1 | 617 | 102 | 88 índices de zona (cópias byte a byte) + 14 externos (`.exe/.cmd/.png`) |
| part2 | 575 | 3 | ok |
| part3 | 505 | 12 | ok |

O layout de `data/partN` é o **caminho interno** do filelist; o conteúdo de
zona ganha uma pasta por zona (sem o sufixo de idioma `c`/`u`):

```
data/part1/
  filelist/            cópias dos índices (globais + zone/) — o app não
                       precisa da pasta do jogo para listar a árvore
  gui/ txtres/ vfx/    conteúdo GLOBAL (por caminho interno)
  zone/<zona>/...      conteúdo de ZONA (uma pasta por zona)
mods/part1/            espelho com os arquivos traduzidos
```

A tradução é externa: entra só pela linha de comando do importador
(`-7z`/`-translation`). O app nunca lê de fora de `data/`, `mods/` e da
pasta do jogo.

`apps/ff13/bin/data/partN` e `apps/ff13/bin/data/mods/partN` são criados automaticamente pelo serviço e pelo
importador, mesmo quando ainda estão vazios. O app resolve a raiz do
monorepo pelo `go.mod`; para rodar de outro lugar, `FF_RESOURCES_ROOT`,
`FF_RESOURCES_DATA` e `FF_RESOURCES_MODS` sobrescrevem a raiz.

## Núcleo do FF13 (`internal/families/white`)

O app `apps/ff13` ficou como **casca Wails**: `main.go` (embeds/janela) e
`backend/service` + `backend/dialog`. O núcleo do jogo mora em `internal`,
espelhando o FFX:

- **`internal/families/white/codecs`** — codecs de formato (ZTR, WPD, filelist,
  whitebin, imgb).
- **`internal/families/white/imagery`** — conversão DDS→PNG usada pelo serviço
  de imagem.
- **`internal/families/white/profile/config`** — configuração de execução:
  raiz de dados/mods (`bin/data`), raiz de instalação por part, snapshot do
  config local e preferências (part ativa e `enableMods`). Inclui o
  `profile/appconfig` (arquivo local `ff13.config.json`).
- **`internal/families/white/profile/parts`** — particularidades de cada jogo
  (part1/part2/part3).
- **`internal/families/white/profile/common`** — DTOs compartilhados do
  navegador de filelist + os DTOs que só o FF13 usa (YKD, busca textual,
  import de texto/bulk, `FilelistRestoreResult`).
- **`internal/families/white/textsearch`** — dobra case/acento e recorte de
  snippet do índice de conteúdo (só o serviço do FF13 usa).
- **`internal/families/white/service`** — a **façade** do jogo. `Service`
  agrega os pacotes de domínio (embeds por valor) e é o único ponto que o app,
  o menu e o CLI conhecem; `compat.go` mantém os nomes antigos (aliases de
  DTO e atalhos de função) para não quebrar importadores. `deps.go` concentra
  o emissor de progresso: `New()` cria um único `Emitter` e o injeta em texto,
  imagens e export.
  - **`service/core`** — tipos e helpers compartilhados (`TextUnit`, `ImageRef`,
    `IndexEntry`/`TreeNode`, `BaselineMode`, codecs ZTR/WPD), os índices e o
    barramento de invalidação (`core.InvalidateCollection`, `core.InvalidateYkd`)
    que evita ciclos entre domínios. Cada hook é registrado por `init()` no
    domínio dono do cache (`text` e `images`); sem registro a chamada é no-op.
  - **`service/orchestrator.go`** — `Orchestrator` (embutido pela façade) reúne
    o que cruza domínios ou fala com o app: config da part, raiz do jogo e
    eventos (`GameRootChanged`, `AppConfigChanged`, `Notify`).
  - **`service/filelist`** — descoberta, índice, árvore, zona, baseline,
    patch/ledger, inserção no white bin, extração, validação da instalação e
    resolução de caminho interno → arquivo (data/, mods/ ou white bin).
    Escritas em `writer.go`; leituras em `filelist.go`/`extract.go`.
  - **`service/text`** — unidades de texto, coleção cacheada de `data/partN`,
    import (arquivo, nó e lote), validação, lint e busca. Nos arquivos mistos
    de import, `reader.go` concentra os previews e `writer.go` os imports.
  - **`service/images`** — WPD/TRB/faces, import de DDS/IMGB, quads XFV,
    validação e preview YKD; `reader.go`/`writer.go` separam leitura e
    escrita dos arquivos mistos de import/export.
  - **`service/export`** — lote de exportação por artefato.
  - **`service/catalog`** — catálogo de tags do editor.
  - **`service/artifact`** — dedupe/dupe de artefato importado.
  - **`service/servicetest`** — apoio aos testes (TestMain, raízes de fixture,
    diretório temporário com remoção tolerante no Windows).
- **`internal/families/white/family`** — contratos de família/perfil (hoje só
  o White implementa).

A DAG é acíclica: `core` ← `filelist` ← `images` ← `text`; `core` → `catalog`;
`core + filelist + text` → `export`; `core + text` → `artifact`; a façade
importa todos. Os caches são globais de pacote (keyed por part + raízes), como
antes; quem escreve em disco invalida pelo barramento do `core`. Os métodos
promovidos pelo embedding viram binding único no `FF13Service` do app — o FQN
usa o tipo registrado, então reorganizar arquivos/domínios não muda IDs.

No app, **`backend/service`** registra o `FF13Service` (que embute o núcleo
e promove os métodos de domínio para o binding), mais `GameInstallService`,
`LogService`, `WindowService`, `UpdateService` e os seletores nativos.
**`backend/dialog`** abre os seletores nativos (pasta/arquivo/salvar), como
no FFX.

Os testes ficam junto do pacote que exercitam (no `internal`); os caminhos
para `apps/ff13/bin/data` são resolvidos pelo `servicetest` a partir do
`go.mod`. Testes que cruzam domínios (import, export, observabilidade) moram
no pacote da façade; o e2e do binding do catálogo fica em
`apps/ff13/backend/service` (`task test:e2e --dir apps/ff13`).

## Backend do FFX (`apps/ffx/backend`)

O `main.go` fica na raiz do app (embeds, `application.New`, janela, menu e
updater). O resto é dividido por responsabilidade:

- **`backend/service`** — os serviços Wails por domínio: `App` (sessão e ciclo
  de vida), `ConfigService`, `TextService`, `ImageService`,
  `GameContentService` (fachada do navegador de conteúdo), `VbfService`
  (só os seletores de pasta do Extrair), `PsarcService`, `LogService`,
  `UpdateService` e `WindowService`, mais o `Services()` que os registra. Cada
  struct vira um módulo de bindings próprio.
- **`GameContentService`** é a fachada do navegador: resolve `vbfSource`
  (Steam) ou `psarcSource` (PS3/PS4) a partir da plataforma e delega árvore,
  texto, imagem, apply, extração e export. As duas implementações são
  independentes (`game_content_source.go`); o frontend lê `Capabilities` para
  decidir rótulos e ações, inclusive o gate do grupo `data/`
  (`has_local_data`). O reload da árvore chama `Refresh`, que reabre o conjunto
  PSARC da raiz/versão antes de listar (renomear/mover o arquivo em disco não
  exige reiniciar). O repack fica no `PsarcService` (não é leitura de
  container).
- **`backend/dialog`** — os seletores nativos (pasta, arquivo e "Salvar
  como"), compartilhados pelos serviços.

Os CODECS e o núcleo de dados do FFX continuam em `internal/families/ffx`
(codecs, metadata service, profile): o app é a casca Wails que orquestra esse
núcleo. O `profile/metadata` monta as chaves canônicas dos artefatos (event/
objects/help/macro/image) e o `artifactpaths` resolve os caminhos `exports/` —
ambos exclusivos do FFX.

### Detecção de instalação (FFX/FF13)

- **`internal/platform/steam`** resolve **app ID → diretório de instalação**.
  Não conhece jogo, executável nem conteúdo: a única entrada é o ID e a saída
  é o caminho (ou lista de candidatos). A raiz do Steam é descoberta por
  sistema, em arquivo com build tag (`root_windows.go` usa o registry;
  `root_linux.go`/`root_darwin.go` usam os caminhos padrão), e as bibliotecas
  saem de `libraryfolders.vdf`; o caminho final vem do `installdir` do
  `appmanifest_<id>.acf`.
- A **validação fica fora** do detector. O FFX valida `FFX.exe`/`FFX-2.exe` e
  os containers `FFX_Data.vbf`/`FFX2_Data.vbf` (`ValidateGameInstallAt`); o
  FF13 valida o par filelist + white bin da part (`ValidateGameRootAt`).
- **PS3/PS4: validação por VERSÃO ATIVA.** No PS3 só o `.psarc` da versão
  (`FFX_Data.psarc` para FFX/Eternal Calm; `FFX-2_Data.psarc` para
  FFX-2/Last Mission) entra na validação e na lista de `Containers`; no PS4,
  só as partes `FFX_Data_P*`/`FFX-2_Data_P*` da versão ativa (lacunas de
  numeração viram aviso). A árvore extraída (`ffx_ps2/` + `FFX_Data/`) é
  aceita como fallback de leitura, com aviso de que o repack não está
  disponível. O container/partes da outra versão não são exigidos nem
  listados.
- Cada app tem um **`GameInstallService`** que chama o detector e aplica a
  validação. No startup: caminho vazio sempre detecta; caminho inválido tenta
  um candidato válido e troca em silêncio; sem candidato, mantém o atual. A
  detecção automática não emite erro — o input manual é a única fonte de erro
  de validação.
- No FF13 a **aba ativa** chama `EnsureGameRootResolved` primeiro; as outras
  parts são resolvidas em background e o preload espera a resolução antes de
  ler filelists. O aviso `GameRootMissing` só aparece depois da resolução e
  quando não há caminho válido nem detecção válida.

### Import de texto do FFX

- Fonte única: `<TranslateLocation>/text` (padrão `<mods>/translated/text`).
  A varredura é **rasa**: subpastas são ignoradas; não há `partN` nem subpasta
  por versão.
- O lote aceita os 5 formatos (`json`, `strings`, `csv`, `xlsx`, `po`) e usa o
  mesmo seletor de formatos do FF13, **sem seleção padrão**. Detectar não
  parseia texto; só o formato escolhido é lido.
- As 4 versões (FFX, FFX-2, Eternal Calm, Last Mission) compartilham a pasta.
  Artefatos de outra versão são ignorados com aviso, não erro.
- Destino: **texto → binário** em `mods/`; não há inserção no VBF. O import
  edita só o slot `us` (o PT-BR vive nele) e grava **apenas o binário `us`**
  de cada entrada — e só quando o caminho existe na fonte da plataforma
  (PSARC/árvore solta/.vbf). O destino usa o nome/caixa reais da fonte
  (`SourceLocation`/`ModsPathForSource`); idiomas/caminhos que o jogo não
  carrega não viram fantasma.
- `translated/text` e `translated/images` são criados somente no clique de
  import; "Importar de…" de texto abre em `translated/text`.
- A detecção compartilhada recebe o `root` como parâmetro
  (`DetectTextFormats(root)`); nada de caminho fixo no pacote comum.

### Import de imagens do FFX

- Fonte única: `<TranslateLocation>/images`, com arquivos **`.dds`** (o formato
  de origem aceito). O `.dds.phyre` é o binário gerado e fica em `mods/` —
  nunca é lido da pasta traduzida.
- O lote reempacota cada `.dds` sobre o pristine de `data/` (mesmo formato,
  dimensões e mips) e grava o `.dds.phyre` em `mods/`, com as mesmas regras de
  cópias idênticas do fluxo de imagem única.
- O caminho relativo precisa conter `gamedata/ps3data/...`; um prefixo
  `ffx_data/` ou `ffx-2_data/` filtra a versão ativa. Caminho fora do padrão
  aparece como erro no preview.
- Sem o pristine correspondente em `data/`, o `.dds` não é reempacotado (não
  há criação de container do zero); o preview mostra o erro.
- `translated/images` é criado somente no clique de import; "Importar de…" de
  imagem abre nele.

### Import multi-escopo (appmenu) — FFX e FF13

- Fluxo **somente pelo appmenu** (`Texto ▸ Importar multi-escopo (translated/text)…`),
  independente da aba/plataforma/versão ativa; janela `/w/#multi-import`.
- **Disponibilidade**: os itens de menu Exportar/Importar multi-escopo ficam
  habilitados só quando a plataforma ativa tem pasta do jogo validada ou
  `data/` utilizável (app limpo: Steam detectada mantém ativos; console sem
  raiz/data desativa com motivo). O estado acompanha os eventos de config/fonte
  e a janela de export desabilita Exportar durante o carregamento/sem seleção.
  Erros de leitura de filelist/white bin/ZTR/containers entram no motivo do
  escopo e na mensagem final, em vez do genérico “0 itens”.
- Pastas: no FF13 `<mods>/translated/text` (neutra; o import normal usa
  `mods/<plataforma>/translated/text`); no FFX `<TranslateLocation>/text`
  (padrão `<mods>/translated/text`; o import normal lê a mesma pasta filtrando
  só a plataforma/versão ativas). A pasta é criada ao abrir a tela de import
  multi.
- Um formato por vez (o mais recente por `mtime` vem escolhido), chips de
  plataformas × versões/parts detectados nos artefatos v4 (`gtk1`), banner
  vermelho de sobrescrita; aplica as combinações selecionadas numa passada,
  gravando cada plataforma no seu overlay. O parser multi-escopo separa
  parts/variantes com o mesmo path pelo `metadata.key` e as rows `common` sem
  identidade/hash no pristine da plataforma são puladas com segurança (sem erro
  de escopo). Detalhes em [`import-multi-escopo.md`](import-multi-escopo.md).
- **Gate funcional de release** (`task test:release`, build tag `release`):
  exercita o round-trip export → releitura → tradução → preview → import nos
  cinco formatos para FF13 (win32/ps3/x360 × part1..part3 × áudios) e FFX
  (ffx/eternalcalm/ffx2/lastmiss × steam/ps3/ps4/nsw). É executado por todo
  `release:*` antes de buildar/publicar, barrando regressões de artefato,
  parser ou import.

### Import de texto avulso (appmenu) — FFX e FF13

- **Texto ▸ Importar texto…** abre a janela compartilhada `/w/#text-import`,
  substituindo os submenus de import por versão/kind/formato nos dois apps.
  Fluxo **APONTADO avulso**, independente da aba/part/plataforma/versão ativa:
  importa um binário avulso + o texto compatível (aba **Arquivo**) ou uma pasta
  de binários + textos (aba **Pasta**).
- **Aba Arquivo**: o botão inicial **sempre aponta o binário primeiro**; se
  existir texto compatível ao lado do binário (mesmo nome-base +
  `.json/.strings/.csv/.xlsx/.po`) ele é carregado automaticamente; sem texto
  válido ao lado, abre o seletor de texto. Binário e texto são campos editáveis
  com ícone de pasta para trocar o arquivo; reusar o botão inicial reseta a
  seleção anterior de texto.
- **Aba Pasta**: varre a pasta dos binários recursivamente; procura texto ao
  lado de cada binário (mesmo nome-base) e só pede a pasta de textos quando
  nenhum texto compatível é encontrado; a pasta de textos é varrida e casada
  por conteúdo (gtk1/metadata). O resumo segue o padrão do import multi:
  badges `N binário(s)` × `M texto(s)` em **verde** quando iguais (`N > 0`),
  avisos/erros e listas limitadas de binários/textos.
- **Múltiplas versões/plataformas**: exibidas apenas como informação (badges da
  GTK casada do artefato — título/versão/plataforma/part/variante/pares), sem
  chips de filtro; artefatos legados v1–v3 continuam aceitos com aviso de
  legado. Arquivos não-artefato na pasta de textos (ex.: `glossary_*.json`,
  dumps `.strings` crus) viram aviso agregado, sem derrubar o scan.
- **Aplicação**: grava o binário reconstruído em
  `<pasta-do-binário>/imported/<basename>` (`internal/shared/pointedimport`),
  mantendo o original intacto; reimportar sobrescreve a cópia anterior.
- **Núcleo**: FF13 em `internal/families/white/service/pointedtext`
  (decodifica `.ztr`/container WPD, casa unidade/part/variante/plataforma e
  aplica com os codecs do `core`); FFX estende `internal/families/ffx/appcore`
  (`ProbePointedText`/`ScanPointedText`/`ApplyPointedText`, reusando
  `DetectFile`/`importOne` e filtros de versão/plataforma). DTOs compartilhados
  em `internal/shared/dto/textimport.go`; contrato TS em
  `frontend/shared/src/api/textImport.ts` e tela em
  `frontend/shared/src/components/appmenu/text-import-window.tsx`.
- **Menu**: `Texto` fica com `Exportar texto…`, `Exportar multi-escopo…`,
  `Importar texto…` e `Importar multi-escopo (translated/text)…` nos dois apps;
  saíram os submenus legados por part/kind/formato e o lote por part do FF13.
  O import normal do header (lote/arquivo por nó) permanece inalterado.
- **Diagnóstico / server mode**: o appmenu é Wails puro e não abre no
  `run:server`; `scripts/textimport` (`go run ./scripts/textimport -app ff13|ffx
  -binary … [-text …]` ou `-folder … [-text-folder …]`, `-json`; task
  `diag:textimport`) chama `Probe`/`Scan` sem aplicar e imprime contagens,
  igualdade, GTK casada e avisos. No build `server` os seletores nativos
  retornam vazio na hora (`nativedialog.dialogs_server.go`) e os campos editáveis
  da tela aceitam o caminho digitado.

### Layout de mods por plataforma

O FFX separa a **árvore do jogo** (somente leitura) da **raiz de mods**
(config `ModsLocation`, default `<app>/data/mods` — ao lado do app, fora da
árvore do jogo). A raiz guarda:

```
<app>/data/
  steam/                     pristine local do Steam (árvore extraída)
  ps3/                       workspace local do PS3 (cópia/extração opcional)
  ps4/                       workspace local do PS4
  nsw/                       workspace local do NSW
  common/                    complemento compartilhado (opcional, criado só pelo populate)
  mods/                      overlay GLOBAL
    translated/{text,images} artefatos de tradução (portáteis, compartilhados)
    images/                  .dds/.png extraídos (o mesmo nas plataformas)
    exports/                 artefatos de exportação de texto (pasta única;
                              JSON/.strings/CSV/XLSX/PO + macrodic, plataforma
                              no nome do arquivo: …_<plataforma>.<ext>)
    <plataforma>/            steam | ps3 | ps4
      ffx_ps2/…              binários de texto reconstruídos
      ffx_data/… ffx-2_data/…  .dds.phyre compilados (DX11 × GCM × GNM)
```

- A árvore pristine é **por plataforma** (`<app>/data/<plataforma>`), com
  `data/common` opcional como complemento compartilhado: a leitura procura
  primeiro na plataforma e completa com common (nunca o contrário); mods
  continua na frente quando habilitado. Escrevas/remoções do app nunca tocam
  `data/common` (exceção: populate). `data/common` é sempre relativo ao
  executável/app, não ao `GameFilesRoot` (PS3/PS4 podem apontar dump externo).
  A `GameFilesLocation` ativa é a chave da plataforma (Steam **sempre**
  `data/steam`; PS3/PS4 apontam o dump/extração, ou o workspace local;
  NSW `data/nsw`).
  Configs antigas migram uma vez (`LayoutVersion` 2/3/4/5): a árvore compartilhada
  `<app>/data/{ffx_ps2,ffx_data,ffx-2_data}` vai para `data/steam`, o mods
  direto `<mods>/{ffx_ps2,...}` vai para `<mods>/steam`, os binários do NSW
  em `<mods>/nsw/{...}` vão para `<mods>/nsw/<TITLE_ID>/romfs/{...}` e os
  artefatos de `exports/<plataforma>/` achatam para a pasta única
  `exports/`, renomeados com `_<plataforma>` (LayoutVersion 5).
- **Escrita**: sempre no subtree da plataforma ativa
  (`common.ModsPathFor`/`ModsPathForSource`/`ModsExportsDir`/`ModsImagesRoot`).
  `ModsPathForSource` usa o nome/caixa reais da fonte: solto do PS3
  (`FFX_Data/GameData/PS3Data/LocKit/…`) ou `Entry.Name` do PSARC. Um arquivo
  que só existe no complemento `data/common` grava em mods no MESMO caminho
  relativo do original dentro do subtree da plataforma (ex.: o macrodic do
  FFX, idêntico nas 4 listas, lê de `data/common` e salva em
  `mods/<plataforma>/…/menu/macrodic.dcp`; no NSW,
  `mods/nsw/<TITLE_ID>/romfs/…`), então a leitura fora do container continua
  no mesmo caminho do container. **Exceção** NSW: o subtree de binários é
  composto —
  `<mods>/nsw/<TITLE_ID>/romfs/<rel>` (segmento de binário separado do de
  exportação no `modslayout`): sem injetar no `.vbf`, o Switch só aplica o
  arquivo solto por cima do container a partir de `<TITLE_ID>/romfs/`. O
  título é resolvido da origem configurada (segmento de 16 hex no caminho
  do dump, colado ou não no `romfs/`); sem título, vale a constante
  `common.NSWTitleID` (`0100FE500D0CA000`). `exports/` não tem segmento
  nenhum (pasta única; `…_nsw.json` no nome).
- **Leitura** (`getModdedFile`/`ResolveModsCIPath`): **somente** o subtree da
  plataforma ativa (`<mods>/<plataforma>/<rel>`; no NSW, o subtree
  `<TITLE_ID>/romfs` acima). Não existe fallback ao layout antigo sem
  plataforma (`<game>/mods/<rel>`/`<mods>/<rel>`): o `LayoutVersion` 3 migra
  o mods direto uma vez e ele deixa de ser lido; o 4 faz o mesmo com os
  binários do NSW salvos direto em `<mods>/nsw/`.
- `translated/` e `images/` são compartilhados: são a fonte portátil da
  tradução e a cópia entre plataformas é um diretório só.
- **O que é portátil**: os artefatos de texto de `translated/text` (v3, com
  chave) e os `.dds/.png` de `images/`. O que é **por plataforma**: os
  binários reconstruídos (`ffx_ps2`), os `.dds.phyre` (`ffx_data`/
  `ffx-2_data`) e os artefatos de `exports/` (gerados sobre o pristine da
  plataforma — o CONTEÚDO deles é portátil pela chave; o arquivo sai na
  pasta única `exports/` com a plataforma no nome, convenção de
  `shared/artifact.ArtifactNameSpec`, a mesma do FF13).
- **Layout compartilhado**: a resolução desses caminhos vive em
  `internal/shared/modslayout` (pacote neutro, sem família); o FFX monta o
  `Layout` com `ModsRoot()`/`CurrentPlatform()`/`ExportsLocation`. É o mesmo
  código que o FF13 vai usar quando migrar para o layout por plataforma.
- Distribuição: `psarc build -mods <ModsRoot>` acha o subtree do PS3 sozinho
  (`-platform` força); `ps3import` grava com `-out <ModsRoot>/ps3`.

### Popular dados: lista congelada por plataforma

Materializar `data/<plataforma>` a partir dos containers é ação manual pela
tela compartilhada `/w/#populate` (o menu nativo *Arquivo ▸ Popular dados…*
só a abre), por complemento: análise antecipada (preview) → confirmação →
gravação, sempre a plataforma ativa — no FFX todas as versões (FFX + FFX-2),
no FF13 a part escolhida na tela. O motor (codec da lista, preview/populate,
hash nas duas pontas) é **compartilhado** (`internal/shared/populate`); cada
família fornece só as listas embutidas e o índice dos seus containers por
trás de uma fachada fina (`appcore` no FFX, `filelist` no White), exposta
aos bindings para a tela.

- **Listas embutidas independentes, sem common**: cada plataforma tem lista
  própria (`internal/families/ffx/populate/lists/<plataforma>.bin.gz`, formato
  binário com checksum xxh64 via `go:embed`, fail-closed, sem edição pelo
  usuário e sem fallback para disco), com caminho nativo (twin de imagem,
  caixa real do solto do PS3, sem prefixo `common_data/` do NSW), tamanho e
  hash pristine lidos do container/instalação da **própria** plataforma
  (incluindo arquivos fora do container, como LocKit solto PS3). App novo e
  vazio popula qualquer plataforma, inclusive o próprio Steam, só com a lista
  embutida e os containers configurados. O populate calcula em runtime a
  divisão estrita `data/common/<...>` (presente em todas as plataformas com
  mesmo caminho lógico + Size + Hash) versus `data/<plataforma>/<...>`;
  texto/versão não cruzam (FFX ≠ FFX-2; FF13 por part). O mesmo populate roda
  por CLI em `scripts/populate-data` (`task diag:populate PLATFORM=nsw
  ROOT=<dump> [-preview]`, com `-dest` / `-common` para conferir a
  materialização fora do app). A seleção de imagens continua sendo a de
  `data/steam` (as que necessitam de tradução por
  edição): novas imagens encontradas nos containers não são acrescentadas; só
  textos novos úteis validados no codec ampliam a lista.
- **Só formatos compatíveis com o app** (`service.IsServableRel`, o mesmo
  matcher dos readers): texto servível e imagens `.dds.phyre`. Arquivos
  internos do runtime do jogo (`texlist.txt`, cache `.ftc`, áudio/vídeo)
  nunca são populados. **Exceção**: a pasta `flash/*.swf` entra em todas as
  plataformas - são as fontes de letras do menu especial adicionado ao
  remaster, editáveis externamente com o
  [JPEXS Decompiler](https://github.com/jindrapetrik/jpexs-decompiler) para
  o trabalho de tradução dessas fontes.
  - **Limite das fontes nos `.swf` (todas as plataformas)**: as fontes
    embutidas nesses arquivos são conjuntos fechados de glifos vetoriais já
    desenhados. No JPEXS dá para abrir o sprite de cada letra e
    **substituir/redesenhar o glifo de um caractere existente**, mas o
    formato **não permite criar um glifo novo nem adicionar um caractere
    inexistente** à fonte. Na prática, todo texto do menu especial só pode
    ser composto com caracteres que já existam na fonte embutida daquele
    `.swf`; uma letra da tradução sem glifo correspondente precisa
    reaproveitar (e redesenhar) a forma de um glifo existente — substituição
    1:1 — ou o texto precisa evitar esse caractere. Não há como “incluir a
    fonte” ou “adicionar o caractere que falta” no `.swf` original.
- **Idiomas**: os que o dump fonte realmente tem. Dumps ocidentais de
  console não trazem CJK completo (o PS3 NTSC de referência tem jp/kr/ch
  só no FFX e nada de `cn` no FFX-2; o PS4 MULTI não tem ch/kr; `cn` não é
  servível em nenhuma plataforma porque os readers não têm esse locale).
  Outra fonte/região muda a lista: regenere sob demanda com
  `task gen:populate-list PLATFORM=… ROOT=…`, confira o relatório
  (found/missing por idioma) e commite o `.bin` novo — nenhum build do app
  regenera listas.
- **Integridade nas duas pontas**: escrita atômica (tmp+rename) conferida
  por releitura (hash pós-escrita); existente só é pulado se tamanho **e**
  hash baterem — tamanho ou hash divergentes são reparados (corrompido por
  extração/disco ou árvore de outra plataforma replicada, casos em que só
  o tamanho não basta); hash da fonte ≠ lista recusa a escrita (fonte
  não-pristine: PSARC recriado com a tradução aplicada, `.vbf` appendado
  por ferramenta externa ou filelist/whitebin regravados — nenhum formato
  tem hash de conteúdo interno capaz de detectar a substituição, pois as
  ferramentas de inserção recomputam hashes internos, MD5 de cabeçalho e
  Adler32 do zlib; a âncora pristine é a lista embutida). Arquivos fora da
  lista nunca são removidos. O app nunca modifica o container de origem.
- **FF13**: listas por (plataforma, part) em
  `internal/families/white/service/filelist/populate/lists/`, codec
  compartilhado, listas independentes por plataforma com caminho nativo da
  própria instalação). O populate calcula `data/common/partN` em runtime
  (presente nas 3 plataformas da part com mesmo caminho lógico + Size +
  Hash); o restante fica em `data/<plataforma>/partN`. O índice casa os
  caminhos sem o token de plataforma (`.win32`/`.ps3`/`.x360`) e funde
  instalações multi-disco por disco (part1 x360). Ver
  `docs/ff13-platforms.md` §"Popular data".

### Container por plataforma: PSARC único × partes

- **PS3**: um `FFX_Data.psarc` / `FFX-2_Data.psarc` no USRDIR.
- **PS4**: o dump divide a árvore em `FFX_Data_P1..P13.psarc` e
  `FFX-2_Data_P1..P8.psarc`. O app abre **todas** as partes como um
  `psarc.Set`: os nomes/diretórios são a união dos índices e a primeira parte
  que declara um nome ganha (nos testes o conteúdo duplicado é idêntico).
- O formato é o mesmo (PSAR v1.4, zlib, entry 30 bytes, bloco 64 KiB, flags
  2), então o leitor é um só. A detecção do PS4 usa as partes + `eboot.bin`
  minúsculo/`sce_sys`; o `EBOOT.BIN` maiúsculo do PS3 continua PS3.
- O PSARC é **somente leitura** no uso normal: as edições vão para
  `mods/<plataforma>/` e o overlay as serve por cima (disco > archive). O
  `mods/` vira um conjunto novo pelo **repack**, que nunca sobrescreve a fonte
  (ver abaixo). O mesmo vale para o `.vbf` e para o navegador de **container**
  (`.vbf`/PSARC): o **container** é somente leitura, mas suas entradas de texto
  (`events`, `battletext`, `cloud`, `tutorial`, `menumain`, `help`, `macro`,
  `objects`, `lockit`) são editáveis no editor e o **Salvar grava o binário em
  `mods/`** — sem escrita nem inserção direta no container; o PSARC é
  reconstruído à parte pelo **Empacotar PSARC**.

### Repack do PSARC: conjunto novo sem recomprimir o que não mudou

`internal/platform/psarc` fecha o ciclo de escrita. O build **não**
recomprime o jogo inteiro: as entradas intocadas são copiadas **verbatim**
(mesmos bytes comprimidos, mesmo `zsize`, mesmo offset) e só as substituídas
passam pelo zlib; as partes sem nenhuma substituição são copiadas como
arquivo (`os.Rename`/cópia em streaming), não reescritas.

- **Layout medido** (`layout.go`): `offset[0] = startOfDatas`; para `i > 0`,
  entrada multi-bloco (`size > blockSize`) começa em fronteira de **8192
  bytes** e entrada de bloco único é contígua. O padding é registrado como um
  **slot extra de `zsize`** da entrada anterior (existe sempre que a PRÓXIMA
  é multi-bloco, com ou sem padding). Ignorar essa regra quebra o
  carregamento do jogo — por isso o build reproduce o layout de origem
  (`DetectLayout`) em vez de recalcular offsets "do zero".
- **Build** (`build.go`): `BuildArchive`/`BuildReplaceWithOptions` escrevem a
  TOC nova, copiam os blocos intocados em cópias por `io.Copy` de faixa e
  recomprimem só as substituições. `Verify` confere estrutura e tamanho;
  `VerifyDeep` relê os blocos intocados e compara com a fonte.
- **Conjunto** (`buildset.go`): `Set.BuildSet` agrupa as substituições pelo
  archive **dono** (`Set.Owner`, primeira parte ganha), reescreve só as
  partes afetadas e copia/ignora as demais (`CopyUntouched`). Antes de
  gravar, `CheckFreeSpace` compara o plano (`PlannedBytes`) com o espaço
  livre (`disk_windows.go`/`disk_other.go`).
- **Fluxo no app**: `mods/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data}` são o
  conteúdo; `exports/`, `translated/` e `images/` ficam de fora. A saída padrão
  é `<mods>/repack/<plataforma>`, sempre **fora da árvore do jogo**.
- **Dentro × fora do PSARC**: cada arquivo do mods é resolvido na fonte da
  plataforma. Se existe no PSARC, vira substituição (o TOC usa o `Entry.Name`
  original, preservando o case); se existe só SOLTO na árvore do jogo (ex.:
  `FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN` no PS3), é copiado
  para `<saída>/<caminho real>` ao lado do(s) PSARC(s), com a caixa do jogo.
  Caminho sem fonte é **fantasma** e é ignorado.
- **Idênticos e fantasmas**: uma substituição cujos bytes são iguais aos da
  fonte é pulada (`Redundant`); fantasmas não entram. A ação **"Limpar
  arquivos não usados"** (com confirmação) remove do mods os redundantes e os
  fantasmas e normaliza a caixa dos mantidos — nunca apaga uma tradução real.
- **Build só com soltos**: o conjunto pode ser gerado mesmo sem nenhuma
  entrada do archive a substituir (as partes são copiadas e os soltos
  estagiados).
- **No PS3** o mesmo writer gera o `FFX_Data.psarc` completo; no **PS4** cada
  parte é um arquivo independente e o conjunto é reproduzido parte a parte.
- Aceite: reempacotar uma parte real **sem substituições** reproduz o
  arquivo byte-a-byte (`TestBuildNoopRealPartIsByteIdentical`), e o CLI
  `psarc verify` confere o layout de todas as partes abertas.

### Formato dos artefatos (v3) e portabilidade entre plataformas

A row do FFX não tem id: a identidade é a posição no binário. Entre Steam,
PS3 e PS4 as posições mudam (há textos que só existem de um lado, como as 2
linhas iniciais de `dome0100`), então **todos os artefatos são v3** e a
identidade passa a ser a **chave estável**:

```
<xxh64 do us, sem {SPACE:…}>#<ocorrência>[|<name>]
```

- `common.SourceKey` calcula a chave; o export a atribui
  (`builders.AssignSourceKeys`) **antes** do filtro de idiomas, sobre o
  arquivo pristine completo — um subconjunto mantém as chaves do arquivo
  inteiro. `{SPACE:…}` é padding de tela e não entra no hash; o texto exibido
  continua intacto.
- JSON v3: `rows[].key/source/target` literais (sem dedup), `metadata` com
  `format_version`, `source_lang`, `target_lang` e `platform`.
- `.strings` v3: header `version=3` + `k=<chave>` como último campo da chave
  da linha; PO: `X-Format-Version: 3` + `key` no metadata; CSV/XLSX: coluna
  `row_key` no fim.
- **Import**: `reconcileImportEntryKeys` lê o pristine da plataforma ativa,
  remonta o dicionário de chaves e reescreve a row do artefato para a
  coordenada daqui (o índice do artefato é só dica). Chave inexistente no
  pristine vai para `Skipped` com motivo próprio — nunca cai no índice.
  Sem pristine, o casamento posicional continua e o resumo avisa.
- **Limite do texto repetido**: a ocorrência (`#0`, `#1`, …) desempata as
  cópias em ORDEM. Se a plataforma de origem tem mais cópias do que a daqui, a
  excedente é `Skipped` (nunca cai no índice); se o artefato traduz cópias do
  mesmo `us` de formas diferentes, o apply por grupo de texto idêntico colapsa
  na última aplicada — o app trata "mesmo texto-fonte" como uma tradução só
  (dedup), por desenho. Divergência de contagem é reportada, não adivinhada.
- **Compatibilidade**: a escrita do app é sempre v3; a leitura aceita v1,
  v2 e v3 pelo marcador do próprio arquivo (`format_version`, `version=`,
  `X-Format-Version` ou o header do CSV/XLSX). Versões antigas do app não
  leem JSON/`.strings` v3 (erro de versão); a migração é reexportar. A
  **única exceção à escrita sempre-v3** são as ferramentas avulsas de
  reestruturação (menu Texto ▸ Separar/Unir e o atalho Dedupe/Resolver):
  elas gravam na versão da entrada (v2 fica v2) ou sobem para a atual por
  escolha, via `Options.WriteVersion` — nunca rebaixam, e o v1 (sem
  gravador) sobe para a atual com aviso. Nessas ferramentas vale ainda a
  **guarda de app** (`Options.ArtifactKeyPrefixes` +
  `CollectionCompatible` no probe): artefato cuja `Metadata.Key` não
  começa com prefixo do app (FFX `ffx/…`, FF13 `part1|2|3/…`) é ignorado
  com aviso genérico. O conversor limpa a guarda de propósito (agnóstico
  de app); export/import não passam por ela. No FF13, a **variante de
  áudio** (u/c, a/v) mora no segmento da chave (`part1_u/…`): o export
  carimba da fonte e no nome do arquivo, o import só aplica carimbado na
  execução da mesma variante (neutro legado vale para os dois alvos), e
  as ferramentas avulsas carimbam neutros com a variante alvo da part
  (`Options.VariantFor`) — nunca emitem neutro quando resolúvel.

### Imagens: `.dds` é a fonte, `.dds.phyre` é o build

Decisão (mantida): o artefato portátil de imagem é o **`.dds`** (e o `.png`
exportado), guardado em `<mods>/images/<raiz>/<id>`; o **`.dds.phyre`** é
build por plataforma (`<mods>/<plataforma>/ffx_data/…`), porque o mesmo
caminho interno guarda DX11 no Steam, GCM no PS3 e GNM no PS4. O id com a
pasta de plataforma (`d3d11`/`gcm`/`gnm`) resolve o gêmeo ao ler
`mods/images`: um DDS traduzido no Steam/PS3 é reaproveitado no PS4, mas cada
plataforma gera o seu binário.

- Medição no store real (`apps/ffx/bin/data/mods`): `images/` = 50 arquivos
  (25 `.dds` + 25 `.png`, 13 MB); `ffx_data/` = 469 `.dds.phyre` (60 MB).
  Ou seja: as fontes portáteis são ~4× menores e não se corrompem ao trocar de
  plataforma (o container compilado é reempacotado a partir do pristine
  `data/` da plataforma ativa + `.dds`).
- Consequência: distribuir tradução de imagem = copiar `images/` (compart.) e
  reimportar por plataforma; o `.dds.phyre` nunca é copiado entre
  plataformas.
- `translated/images` continua a pasta de ORIGEM do import (arquivos `.dds`
  escolhidos pelo tradutor); `images/` é o cache extraído/gerado.

### Codecs de textura: DX11, GCM e GNM

- **DX11 (Steam)**: header LE de 84 bytes, platformId `0x44583131`, payload
  DDS linear.
- **GCM (PS3)**: header BE de 88 bytes, platformId `0x47434D00`; DXT linear,
  não comprimido em ordem Morton do RSX (`codecs/gcm`).
- **GNM (PS4)**: header LE de 88 bytes, magic `RYHP`, platformId
  `0x474E4D02`; namespace/instâncias/fixups têm o mesmo layout do DX11. O
  payload é **tile 8×8 elementos** (bloco DXT 4×4 ou pixel), tiles em
  row-major e Morton dentro do tile; `ddsphyre/gnm.go` faz unswizzle/swizzle
  (extração e reempacotamento). O DXT1 usa bloco de 8 bytes; DXT3/DXT5/BC5,
  16 bytes. A validação usa o gêmeo DX11: ARGB8 bate byte-a-byte e DXT5
  mantém >99% dos blocos únicos na posição.

### Encoding do FFX e a limitação conhecida do CJK

O encoding do jogo (`ffx_encoding/*.bin` do PS2/PC, constant-folded para
`internal/families/ffx/codecs/encoding/charset_tables.go`) é um charset
customizado com slots de `0x30` em diante, em seções de `0xD0` bytes
(`0x2B..0x2F` + byte baixo) mais uma extensão de 5 seções com prefixo
`0x04`. Os **glifos reais** moram nas fonts `.dds.phyre`: a tabela diz
*qual rune* cada slot representa, o font atlas desenha — o mesmo rune pode
aparecer em vários slots com desenhos diferentes (é por isso que slots
repetidos existem de propósito).

**O decode é funcional e completo.** `converter.BytesToString` lê qualquer
byte do jogo: slot simples, seção, extensão de 5 seções, operadores
(`{UNKOP}`, `{UNKCHR}`, `{UNKDBLCHR}`, `{UNKTPLCHR}`) e slots repetidos
(`{PUA:XX:CHAR}`, que preserva o byte exato). Nada é perdido na leitura.

**Limitação conhecida do encode (não corrigida, documentada).** O mapa
reverso é injetor por construção — um slot canônico por rune (a 1ª
ocorrência na tabela) — então os slots repetidos e as duas formas de
gravar o mesmo slot não têm como ser escolhidos de forma única. O
resultado medido no corpus (13.629 arquivos de texto do jogo):

| locale | divergência `encode(decode(bytes)) != bytes` |
|---|---|
| `ch` (chinês tradicional) | 196 em 150 arquivos — **todas** com o arquivo usando a forma `0x04` e o encoder a forma seção |
| `jp`, `kr`, `cn`, `us`, `de`, `fr`, `it`, `sp` | 0 na amostra |

Ou seja: a forma usada pelo jogo **varia por locale**, e uma escolha única
no encoder quebra os outros locales (medido: forçar a forma `0x04` levou a
suíte de 497 para 2.457 falhas, quebrando jp/kr). Por isso a correção não
é um ajuste local: exigiria preservar os bytes originais no writer quando
o texto não muda (ver `docs/plano-encoding-forma-ambigua.md`, solução C).

**Impacto:** o encode CJK é **funcional** — ch/jp/kr codificam todos os
runas vivos das tabelas (round-trip provado por tabela em
`codecs/converter/encoding_roundtrip_test.go`), e o writer
(`EncodeLocalizedStrings` → `FillByteList` → `CharToBytes`) grava pelo
charset do idioma, sem restrição de idioma. O que fica em aberto é mais
estreito do que "decode apenas": a fidelidade de **bytes** do locale ch
(a forma ambígua acima — solução C do plano, adiada por decisão) e os 37
runas de slot morto do FFX2_ch, que falham com `ErrSlotUnencodable`
(logados e pulados) em vez de corromper (auditoria abaixo). O encoding não
precisa ser byte-perfeito; a correção da fidelidade fica em aberto para
quem tiver conhecimento do idioma e do formato. Os testes de medição
(`internal/families/ffx/codecs/event/shape_alias_test.go`) registram o
comportamento e abortam sem fixture.

### Repetições CJK, charset cn e slots mortos (análise)

Auditoria das tabelas de encoding CJK com `scripts/cjk_encoding_audit` —
cruza cada tabela com os **glifos da font** (decodificando o `.dds.phyre` pelo
codec do repo) e com o **texto real do jogo**. A atlas é empacotada row-major,
9 colunas de 56px; `font_0_0` = slots de índice par, `font_0_1` = ímpares
(confirmado pelos slots sem glifo: o espaço `0x3A`/U+3000 cai na célula 5 de
`font_0_0`). Os PNG `ddsout*.png` soltos na pasta do jogo **não são a textura
do jogo** (re-renderizados, ~32% de diferença) — a fonte da verdade é o
`.dds.phyre`.

| tabela | repetições | veredito |
|---|---|---|
| ch / jp (FFX+FFX2), kr FFX2 | 0 | encode unívoco |
| kr FFX | 2 | `딤` (0x556/0x559) genuína (glifo idêntico); `웅`: 0x2FE real (usada em 영웅/배웅), 0x54E slot morto (glifo diferente, 0 usos no texto) |
| cn FFX | 33 | fusões de homógrafos Trad→Simpl (後/后→后, 隻/只→只, 衝/沖→冲…) — genuínas; 1 erro inerte (0x54C 能 por 慧) |
| cn FFX2 | 14 | 11 homógrafos genuínos; 3 (柜厅廊) em slots mortos |

O charset **cn não é usado** por nenhum idioma suportado
(`GetCharsetForLanguage`/`LanguageCodeToCharset` nunca devolvem "cn"), então
toda repetição cn é inerte na prática. **Não há troca tipo ç/Ç no texto real**
de ch/jp/kr: as repetições são genuínas (mesmo glifo) ou inertes.

A **abordagem de duas tabelas já existe**: `byteToChar` (decode, muitos-para-um,
todos os slots) + `charToByte` (encode, 1 canônico por rune — a 1ª ocorrência).
O round-trip `decode→encode→decode` é estável no nível do caractere: slot
repetido vira `{PUA:XX:CHAR}` (preserva o byte exato) e o canônico é sempre o
slot certo (o de `웅` é o real, 0x2FE).

**Bug corrigido — slots mortos.** O formato de texto codifica no máximo o
código `0x84F` (byte único 0x30..0xFF, seção 0x2C..0x2F → 0xD0..0x43F,
extensão `0x04` → 0x410..0x84F). O FFX2_ch termina em **37 slots inatingíveis**
(0x850..0x874: 譽脈富炒拔碟檢例併額譬揭姑娘哼唔呣愚蠢嗶灌儘嚐矇鼓乾逮霉綢繆患毫
獎樹倫脅) e o FFX2_cn em 3 (0x850..0x852). Um caractere cujo canônico caiu num
slot morto codificava em **bytes inválidos** — `額` → `[04 30 3A]` → decodifica
`懼 ` — corrompendo o round-trip em silêncio. Correção: `CharToBytes`
(`codecs/converter/string_to_bytes.go`) agora falha com
`ErrSlotUnencodable` (o chamador loga e pula, como em `ErrCharNotFound`) em vez
de corromper. Regressão: `TestCharsetEncodeDecodeRoundTrip` (percorre todas as
tabelas — todo rune ou falha com `ErrSlotUnencodable` ou round-tripia limpo) e
`TestDeadSlotCharsUnencodable` (`codecs/converter/encoding_roundtrip_test.go`).

### Migração do store existente (medido em `apps/ffx/bin/data/mods`)

O store real ainda é **v1**:

| Local | Conteúdo | Versão |
|---|---|---|
| `translated/text` | 17 JSON + 16 PO + 7 `.strings` (~12 MB) | v1 (sem `format_version`/`version=`) |
| `edits/` (layout antigo; hoje `exports/<plataforma>`) | 26 JSON, 27 `.strings`, 19 CSV, 18 XLSX, 18 PO (~506 MB) + 2 `.lg`/1 `.rar` legados | v1 |
| `ffx_ps2/` | 2.946 binários de texto (12,5 MB) | — (a tradução de verdade) |
| `ffx_data/` | 469 `.dds.phyre` (60 MB) | — (build de imagem) |
| `images/` | 25 `.dds` + 25 `.png` (13 MB) | — (fontes de imagem) |

- Artefato v1 **não é importável** pelo app novo (o import exige
  `source`/`target`). Mas a tradução mora nos binários de `mods/ffx_ps2` e
  `mods/ffx_data`: a migração é **reexportar** com o app novo (data/ pristine
  + mods/ traduzido), o que gera os artefatos v3 com chave em
  `exports/<plataforma>`.
  O caminho "app antigo → importar v1 → salvar em mods/ → app novo" só é
  necessário para quem guarda apenas o artefato, sem os binários.
- Os v1 de `translated/text`/`edits` (pasta antiga) podem ficar onde estão
  (não são lidos pelos fluxos novos); o reexport v3 convive em `exports/`.
  Recomendado limpar depois de conferir o reexport.
- No primeiro start após a troca, o `LayoutVersion` 2/3/4 migra a árvore
  compartilhada para `data/steam`, o mods direto para `<mods>/steam` e os
  binários do NSW para `<mods>/nsw/<TITLE_ID>/romfs`; depois disso o layout
  antigo **não é mais lido** (não há fallback, nem no Steam).
- **Reset de layout (`LayoutVersion`)**: config anterior ao formato atual
  (`ModsLocation`/`TranslateLocation`/`ExportsLocation`) volta aos defaults
  `<app>/data/mods`, `<mods>/translated` e `<mods>/exports` uma única vez. O
  caminho do jogo segue a chave da plataforma (Steam `data/steam`; PS3/PS4 o
  dump ou vazio); trocar de plataforma não herda o caminho anterior. Mudar a
  pasta mods no diálogo também reseta translated/exports para os defaults
  dentro da nova raiz.

## Observabilidade e logs de sessão

- **`internal/shared/logging`** grava JSON Lines por sessão, com `session_id`,
  `operation_id`, app, versão, evento, resultado, duração, contagens e
  `error_code`. Plataforma, arquitetura e PID aparecem uma única vez, no banner
  ASCII de `session.start`. O helper `StartOperation`/`Finish` mede operações
  longas sem registrar conteúdo.
- O diretório padrão é `logs/` ao lado do executável. Se não for gravável, o
  fallback é `os.UserCacheDir()/ff-resources/logs/<app>`. `FF_RESOURCES_LOG_DIR`
  permite override; `LOG_LEVEL` aceita `debug|info|warn|error` e
  `VERBOSE_MODE=1` força debug.
- A rotação mantém arquivos de 5 MB, 10 backups e retenção de 30 dias. O nome
  inclui timestamp e um sufixo curto da sessão.
- **Logs por ação do appmenu** (`internal/shared/logging.ActionLogService`):
  cada ação (por enquanto o export multi) grava um `.log` próprio em `logs/`,
  separado do log de sessão do app, no mesmo formato JSON Lines
  (`action.summary`/`action.details`). O resumo é sempre gravado; os detalhes
  completos (arquivos, divergências, warnings) só com `VERBOSE_MODE=1` — o
  modo normal fica leve.
- **`internal/platform/uilog`** mantém o buffer de 10.000 entradas, recebe os
  eventos estruturados do núcleo e alimenta a janela de logs dos dois apps.
  A janela permite filtrar por nível, evento e texto e mostrar IDs, duração,
  erros e contagens.
- O frontend captura erros globais e rejeições não tratadas como
  `frontend.error`. Toasts info/sucesso/loading não são copiados; warn/error
  viram `ui.toast` sem o texto da mensagem.
- Logs do Wails passam por um adapter `slog.Handler` que descarta `args`,
  `result` e payloads. Panics do Wails e do `main` viram `app.panic` com stack
  sanitizado.
- A política é local e segura por padrão: caminhos absolutos são redigidos,
  campos do frontend passam por allowlist e textos de tradução, snippets,
  credenciais e conteúdo de arquivo não entram no log. Não há telemetria
  remota nem agregação histórica entre sessões.

## Serialização compartilhada (DTO + Options)

`internal/shared/dto` guarda **só o contrato usado pelos dois lados**
(`TextRow`/`Collection`, `ImportBatch`/`ImportSummary`, `FilelistConflict*`,
`BulkTextFormat`, imagens, config, metadata). O DTO de um jogo só vive na
família dele:

| DTO | Onde ficou |
|---|---|
| `YkdScreen*`, `YkdTextPatch`, `TextSearch*`, `FilelistRestoreResult`, `ImportSource`, `TextImportOptions`, `BulkImport{Issue,Preview,Result}`, `BulkPreviewArtifact` | `internal/families/white/profile/common` |
| `VbfRoot`, `VbfNode`, `VbfExtractPreview`, `GameInstallContainer`, `GameInstallValidation`, `DetectedGameInstall` | `internal/families/ffx/profile/common` |

`FilelistConflict`/`FilelistConflictTarget` continuam em `shared/dto` porque o
`ImportSummary` (contrato dos dois apps) tem um campo `Conflict *FilelistConflict`;
`BulkTextFormat` fica porque `internal/shared/artifact/scan.go` também o usa.

`internal/shared` é **neutro**: não importa família nenhuma. Os apps/famílias
entregam o `dto.Collection` pronto e um `formatters.Options` por chamada:

- **idiomas** (`SourceLang`, `TargetLang`, `Languages`): cada família fornece
  o seu catálogo; o shared não conhece `us`/`br`/nenhum jogo;
- **identidade** (`Identity`): `Index` (FFX: `Index+Name`, ordem importa) ou
  `Key` (FF13: `TextRow.Key`/`Name`, permite paralelizar);
- **dedup** (`DisableDedup`, default ligado): o colapso de texto repetido em
  `$hash` vale para todos; a preferência do appmenu/CLI/futuro seletor entra
  pelo orquestrador e `DedupEnabled()` devolve `false` quando desligado.
- `CheckWrite`: a família injeta a própria trava de escrita (o FFX passa
  `common.CheckWritablePath`; o White não precisa).
- **Nome por par de idioma**: todo export de texto inclui
  `_<SOURCE>_<TARGET>` em maiúsculas antes do sufixo de versão/part e da
  **plataforma por último** (`resident_all_localizations_US_BR_part1_ps3.json`,
  `events_all_localizations_US_BR_ffx2_ps3.json` — convenção única em
  `shared/artifact.ArtifactNameSpec`; a pasta `exports/` é única e sem
  subpasta de plataforma). O sufixo é identificação visual;
  a classificação no import usa o metadata do formato (`DocumentInfo`), nunca
  o nome do arquivo. No FFX, escrita sempre usa o nome novo e leitura canônica
  tenta o nome novo antes do antigo (fallback para artefatos existentes).
- **Import por par**: o lote translated/bulk aplica apenas o par configurado.
  Outros pares são ignorados com aviso; arquivo avulso pode ser confirmado com
  aviso. Conflito de mesma chave/coordenada no mesmo par escolhe o arquivo com
  `mtime` mais recente (empate por caminho alfabético) e avisa uma vez por
  unidade/entrada.

Campos exclusivos de um jogo (`Character`/`Kind`, `Metadata.Files`,
`ImageEntry.AssetPath/DDSData/...`) ficam **opcionais no DTO único**; os
serializadores só os copiam quando existem. Campos do navegador de containers
do FFX são declarados no próprio app
(`apps/ffx/frontend/src/lib/ffx/vbf-extensions.d.ts`), fora do pacote
compartilhado.

## Auto-update e release

`internal/platform/appupdater` é **neutro** (não importa família): cada app
configura `Repository`, `AssetPrefix` (`spira`/`pulse`), título e tema em
`appupdater.Init`. O FF13 e o FFX usam o mesmo pacote; o FF13 expõe o
`UpdateService` (CheckNow/Restart/CurrentVersion/AppVersion) e o frontend
delega aos bindings.

Um release pode conter só os apps que mudaram: cada app compara a tag do
release train com a própria `currentVersion` e só atualiza se existir um
asset com o seu prefixo (`spira-`/`pulse-`/`launcher-`). Detalhes de
versionamento, artefatos e tasks em [`docs/release.md`](release.md).

## Menu nativo do FF13

`apps/ff13/backend/menu` monta o menu Wails v3 do FF13 (`app.Menu.Set` +
`UseApplicationMenu` na janela principal). As operações rodam no backend e não
dependem da UI: texto e imagens usam o mesmo núcleo
`internal/families/white/service` dos bindings. `internal/platform/nativedialog`
concentra os diálogos/selectores neutros compartilhados com o menu do FFX.

- **Part explícita**: cada grupo tem `FFXIII`, `FFXIII-2` e `LRFFXIII`; a ação
  usa a part escolhida no menu, não a aba visível.
- **Exportar texto**: `part > kind > JSON/Strings/CSV/XLSX/PO` (ou “Todos os
  tipos”, um arquivo por kind). Sai de `data/`, com todos os idiomas, e grava o
  caminho canônico em `mods/exports` (v2; identidade por chave; plataforma
  no nome: `…_<part>_<plataforma>.<ext>`, convenção compartilhada
  `shared/artifact`). Se o destino já
  existe, o menu pergunta antes de sobrescrever.
- **Exportar multi-escopo**: `Texto ▸ Exportar multi-escopo…` abre a janela
  filha `/w/#multi-export` (versões do jogo × plataformas × áudio — FF13 mostra
  Inglês/Japonês, com a sigla real resolvida por part×plataforma no backend;
  FFX não tem áudio). Abre com só a versão e a plataforma ativas selecionadas.
  Grava **um artefato por kind** com todas as versões × plataformas × áudios
  selecionados fundidos; o dedupe de plataforma (common/specific) é sempre
  ativo no backend, enquanto o dedupe de conteúdo v2 é selecionável e nasce
  marcado (`disable_dedupe` no request desliga o passe e o colapso `$hash`); sem
  “Unir em um arquivo”. Formato e idiomas de localização ficam no grid (o
  `ExportLangsMenu` mora em `frontend/shared` e é reusado pelo header; `languages`
  vazio = todos, e o usuário pode escolher um subconjunto). O nome segue o padrão
  do app e traz as versões e plataformas selecionadas unidas por hífen, sem o
  token `multi` (ex.: `..._part1-part2-part3_en_steam-ps3-x360.json`). A janela
  mostra uma tela de loading com os passos do progresso compartilhado
  (preparação por plataforma, leitura por versão×plataforma em ordem
  plataforma-major, dedupe de plataforma, dedupe de conteúdo e gravação por
  kind). No FFX cada plataforma é preparada uma única vez (index + temp tree) e
  todas as versões selecionadas leem dela; os events são descobertos só com
  `Discover` e lidos direto da fonte, sem carga dupla no store global. A carga
  dos containers roda em pipeline: uma plataforma por vez (sem duas cargas
  concorrentes), mas já adiantando as próximas enquanto o export — também
  sequencial, uma plataforma por vez — lê a árvore pronta e espera a carga da
  plataforma atual terminar; o resumo do log de ação `export-multi` leva o
  bloco `timings` (preparo/leitura/espera/limpeza por plataforma e versão). No FF13
  os white bins ficam abertos num `whitebin.ReaderCache` por export (leitura por
  `ReadAt`) e o loop também é plataforma-major. Em ambos, `languages` filtra a
  leitura dos arquivos de localização (mantendo o idioma fonte/default para
  tamanho das rows e chave gtk1). Como o Wails entrega eventos customizados a
  todas as webviews, cada
  snapshot leva `window: "multi-export"` e o `ProgressModal` da janela principal
  ignora batches de janelas filhas (o modal de conclusão não fica escondido
  atrás da janela modal). Fica no menu nativo por ser operação global,
  independente da aba visível; o dropdown Exportar do header fica com o
  export/import contextual da versão ativa.
- **o item de menu** `Exportar multi-escopo…` só fica habilitado quando a
  plataforma ativa tem pasta do jogo validada ou `data/` utilizável — app limpo
  com Steam detectada mantém ativo, console sem raiz/data fica desabilitado com
  o motivo no tooltip;
- Na janela `/w/#multi-export`, `Exportar` fica desabilitado enquanto a
  disponibilidade carrega ou quando falta versão/plataforma selecionada;
- erros de fonte/leitura (filelist, white bin, ZTR, container VBF/PSARC) viram
  motivo/erro de escopo e entram na mensagem final em vez do genérico “0 itens”.
- **Importar texto**: a janela compartilhada `Texto ▸ Importar texto…`
  (`/w/#text-import`, abas Arquivo/Pasta) substitui os submenus
  `part > kind > formato` e o lote por part; detalhes na seção "Import de
  texto avulso (appmenu)". O import normal do header (lote/arquivo por nó) e
  as APIs de serviço continuam inalterados.
- **Imagens**: sem `.dds.phyre` avulso, o menu aponta arquivos do jogo.
  `Exportar .dds/.png do container` expande os registros de imagem do
  container/arquivo e grava em `mods/exports/images/<part>[_<sigla>]` (rel
  preservado, sem marca de plataforma — o DDS é portátil); a sigla
  (`u`/`c` no part1/2, `a`/`v` no part3) vem do filelist aberto e o `<part>`
  sozinho continua neutro. `Importar DDS em imagem` pede o container e o
  `.dds`; o registro é o nome do DDS sem extensão, o par tabela + `.imgb` é
  validado em `data/partN`/filelist antes de aplicar, e o erro lista os
  registros disponíveis quando o nome não casa. Com Converter, o binário vai
  para `mods/<part>[_<sigla>]`.
- **Dedupe/Dupe**: JSON, Strings, CSV e XLSX (PO não tem refs `$hash`). A saída
  é `dedupe_<nome>`/`dupe_<nome>` ao lado do artefato; o par source/target
  declarado é preservado.
- **Sair**: emite `QuitRequested`; o `AppShell` salva os rascunhos e fecha
  também quando não há dirty (o `SaveRequested` antigo só fechava após um save
  efetivo).
- **Ajuda**: “Sobre” é um diálogo nativo com versões e URLs; “Procurar
  atualizações” reusa o `appupdater`.

## UI do FF13

A UI em `apps/ff13/frontend` é uma **cópia da UI do FFX** (Vite + React puro) com:

- `GAME_VERSIONS` = `part1`/`part2`/`part3` (exibição FFXIII/FFXIII-2/LRFFXIII);
- **kinds por DIRETÓRIO** na árvore (ver seção "Kinds de texto do FF13"
  abaixo): `ac`, `resident`, `zone`, `event` — mais `scenario` no part3;
- `src/adapters/ffxresources/*` como **adaptador** para os bindings gerados em
  `bindings` — a UI copiada não conhece o backend FF13 diretamente;
- `FF13Service.ListTextEntries/GetTextEntry/ApplyTextCollection/ConfigSnapshot`
  como fonte de dados.
- `FF13Service.ListFilelistRoots/ListFilelistDir/ListFilelistZone` — navegador de
  filelist: a árvore sai do índice (nada é decodificado), diretórios expandem sob
  demanda e **clicar numa folha de texto abre o editor**, com paridade com a
  seção `/data` (mesma unidade, mesmo rascunho compartilhado, save em
  `mods/partN`). O backend manda só **dados** (o DTO `internal/families/white/profile/common`:
  `FilelistRoot`/`FilelistNode` com `kind`, `source`, `language`, `zone`,
  `mergeChain`, `unitId`, `text` e `container`); **toda a formatação de texto é
  do frontend** (`src/lib/ffx/filelist-common.ts` + `filelist-tree.ts`).
  Filelists embutidos (`filelist_zXXX*.win32.bin`) vêm marcados e apontam para
  white bins externos.
- **Texto no filelist**: folhas `.ztr` soltos e containers `.bin` WPD viram
  entradas de texto (`unitId` = `<dir>/<base>` da unidade). O pristine sai de
  `data/partN`; **se o arquivo não estiver lá, os bytes vêm do white bin**,
  lidos em memória sob demanda (`whitebin.ExtractBytes`) — nada é gravado em
  `data/`. Sem o jogo instalado, o fallback não existe e vale o comportamento
  antigo (erro "unidade de texto não encontrada").
- **Inserção no filelist (import com "Inserir")**: o binário convertido vai
  para o FIM do white bin (alinhado a 2048) e todas as ocorrências do caminho
  nos índices são reapontadas. A cadeia embutida é regravada de baixo para
  cima (`filelist_z000u` → `white_imgu` → `filelistu`), e os filelists de disco
  são gravados por último, de forma atômica. O navegador de filelist passa a
  mostrar o conteúdo inserido; `/data` continua intocado. O ledger binário
  gob em `mods/partN/filelist-inserts.dat` guarda o tamanho original dos bins,
  o backup dos filelists, hashes do último estado, blobs (hash → posição/tempo)
  e patches por ocorrência com a linha original/previous/new. Não há cópia de
  white bin; o antigo JSON v2 é lido uma vez e migrado. No import de imagens os dois
  destinos são independentes: **Comprimir** (marcado por padrão) converte e
  grava em `mods/`; **Inserir** (desmarcado por padrão) grava no filelist.
  A escolha fica SEMPRE no sumário (bulk, arquivo único ou imagem aberta),
  nunca no popover do botão; sem nenhum dos dois o botão Importar fica
  desabilitado.
- **Import de texto**: lote de `mods/translated/text/<part>` — a varredura é
  RASA (só a raiz da part; subpastas são ignoradas) — além de
  um arquivo avulso (`mods/exports`, JSON/Strings/CSV/XLSX/PO). O import é por
  **chave do ZTR** (`Name`), então é parcial: linhas ausentes preservam a
  tradução atual e linhas com `Source` divergente ainda são aplicadas (com um
  aviso agregado por unidade) — diferente do FFX, que casa por índice. O
  pristine vem da **visão de baseline por caminho**: o backup do app quando o
  caminho está limpo (sem alteração externa), o filelist atual quando o caminho
  mudou fora do app (mods externos são esperados) e `data/partN` só como
  fallback quando a unidade não está no filelist. Ausência nas duas fontes é
  **erro**. Os destinos são os mesmos do import de imagens: **Comprimir** e/ou
  **Inserir**.
- **Lote sem fontes**: o import em lote não cai para `data/` nem para o
  filelist — as fontes são só `mods/<part>[_<sigla>]`,
  `mods/translated/text/<part>[_<sigla>]` e
  `mods/translated/images/<part>[_<sigla>]` (mais `mods/exports[/images]` com
  **Incluir exportados**; a legada `mods/<plat>/edits[/images]` entra como
  fallback). Sem nenhum artefato, o modal mostra um estado vazio
  por modo (Padrão/Binário/Texto-Imagem), explica que a instalação do jogo
  (filelist/white bin) e `data/` entram apenas como baseline e destino do
  **Inserir**, e mantém o Importar desabilitado. "Selecione uma fonte" só
  aparece quando existem 2+ fontes detectadas sem seleção.
- **Pastas de import**: `translated/text/<part>[_<sigla>]` e
  `translated/images/<part>[_<sigla>]` são criadas **somente no clique de
  import** (bulk, `Importar de…` e import por nó), se ainda não existirem; o
  startup e as demais operações não as criam. O `Importar de…` de texto abre em
  `translated/text/<part>` e o de imagem permite escolher a variante detectada
  em `translated/images/<part>[_<sigla>]`. `<part>` sozinho é o neutro legado;
  não há fallback de uma variante para outra.
- **Filtros nativos**: sem coringa `*.*`. O primeiro filtro é "todos os
  formatos compatíveis" (o padrão do diálogo) e cada formato aparece separado
  com a extensão (`*.po`, `*.strings`, `*.json`, `*.csv`, `*.xlsx`, `*.ztr`,
  `*.bin;*.wpd`, `*.dds`, `*.imgb`, containers de imagem).
- **Par source/target no import**: o lote aceita apenas artefatos cujo par
  declarado case com a configuração atual (`us→br` por padrão); outros pares
  ficam de fora com contagem e aviso agregado. O arquivo avulso é explícito:
  mantém o import, mas o resumo avisa quando o par diverge. Quando dois
  artefatos do MESMO par repetem a mesma chave do ZTR com tradução diferente,
  o arquivo com `mtime` mais recente vence (empate pelo caminho alfabético) e o
  resumo emite um único aviso por unidade com o vencedor e a alternativa.
- **Formatos de texto v2**: JSON, CSV e XLSX exportam **v2** e continuam lendo
  **v1**. JSON declara `format_version`/`source_lang`/`target_lang` no
  `metadata` e leva a tradução no próprio `text` (no idioma alvo, sempre
  literal); a row não tem mais `source`/`target` de conteúdo. CSV/XLSX emitem a
  tradução como linha própria do idioma alvo; as colunas `source`/`target` são
  booleanos (no máximo uma linha `source=true` e uma `target=true` por arquivo,
  com erro manual se houver mais de uma) e a versão é detectada pelo **header**,
  nunca pelo valor das células. PO continua no formato atual (`msgid`/`msgstr`
  já separam fonte/alvo) e passa a declarar o par nos headers
  `X-Source-Language`/`X-Target-Language`; PO antigo é lido como `us→br`. Os
  parsers expõem o par como `formatters.DocumentInfo` (`Declared=false` quando
  o formato não declara); os importadores normalizam artefatos v1/PO antigo
  para o par histórico `us→br`.
- **Values idênticos no import de texto**: a opção
  **Pular linhas idênticas no import de texto** em Configurações (global,
  desligada por padrão, persistida no `localStorage` como tema/layout) viaja em
  `TextImportOptions.skip_identical` no preview e no import, para arquivo
  avulso, import por nó do filelist e lote. **Desligada**, o import apenas
  avisa: linhas iguais ao texto atual do ZTR não mudam nada, mas linhas iguais
  ao original/pristine ainda podem ser aplicadas (revertendo a tradução) se o
  usuário confirmar. **Ligada**, linhas cujo value é 100% igual ao texto atual
  do ZTR **ou** ao original/pristine são puladas e o texto atual é preservado;
  só values realmente novos são aplicados. Import de **binário pronto** ignora
  a opção e continua validando apenas as chaves.
- **Lint de tags no import de texto**: cada target aplicável passa por
  `internal/shared/textlint` antes de entrar no plano. Tags malformadas,
  desconhecidas, valor fora do catálogo fixo, cor sem reset, itálico sem par e
  **quebra de linha crua** (LF/CR/CRLF; a única quebra válida é por tag)
  bloqueiam **a row**, não o arquivo. O preview mostra o motivo e o log
  estruturado guarda `file`, `line`, `key`, `index` e as razões; a linha é a
  física do artefato (JSON não tem linha por row: `line=0`).
- **Aviso de 100% e confirmação**: quando todos os values aplicáveis são
  idênticos ao ZTR atual e/ou ao original, o resumo mostra **uma linha agregada
  por operação de import** (contagem + poucos exemplos), nunca uma por unidade.
  O agregado só inclui unidades sem mudanças (`changed==0`); unidade 100% igual
  ao original que ainda reverteria tradução mantém aviso próprio. O aviso não
  bloqueia sozinho: no import por nó e no bulk o botão vira **Importar mesmo
  assim**; no arquivo avulso o botão permanece **Importar** (só erros globais
  bloqueiam). Se nenhuma linha for aplicada, o backend não grava binário no-op e
  o toast é **Nada a importar**; com mudanças e avisos, o toast é **Importado
  com avisos**.
- **Import em lote (bulk)**: uma tela única (sempre exibida) soma três fontes:
  **binários** de `mods/partN` (o que o import com "Comprimir" gravou),
  **textos** de `mods/translated/text/<part>[_<sigla>]` (só a raiz; subpastas
  ignoradas) e **imagens** de `mods/translated/images/<part>[_<sigla>]`.
  `mods/exports` (textos exportados/avulsos) e
  `mods/exports/images/<part>[_<sigla>]` só entram com o checkbox **Incluir
  exportados** (desmarcado por padrão). Cada variante é uma fonte própria: `u`
  lê `partN_u`, `c` lê `partN_c`, e o neutro lê `partN`; a gravação do binário
  segue o alvo da variante (`mods/<part>[_<sigla>]`). Os formatos de texto são **detectados** e mostrados
  num seletor **sem seleção padrão**: o lote lê só o formato escolhido (sem
  fallback), evitando misturar um JSON antigo com um PO atualizado ou duplicar
  o mesmo conteúdo em dois formatos. Os textos de
  outro par source/target não entram na validação nem na contagem de
  selecionados; o sumário mostra o par ativo e quantos artefatos ficaram fora.
  Modo **Padrão**
  usa binário válido e completa com texto/imagem (precedência binário > texto >
  imagem por alvo); **Binário** só insere no filelist; **Texto/Imagem** ignora
  binários.
  A compatibilidade é validada em memória contra a **visão de baseline por
  caminho**: backup pristine do app para caminhos limpos, filelist atual para
  caminhos alterados fora do app e `data/partN` como fallback. Mods externos no
  filelist/white bin são esperados e **não exigem o original**. Texto casa chaves
  por ocorrência (≥1 = compatível, parcial vira aviso, nenhuma = incompatível —
  chaves repetidas são repetições reais, inclusive `_all` por unidade). Binário
  ZTR segue a mesma regra; imagem exige o **nome do registro** no container alvo
  e compara DX/dimensões/mipmaps; `.imgb` é validado pelo layout da tabela
  pareada. Ausência da unidade no filelist **e** em `data` é **erro** (não há
  alvo para validar/importar). Só formatos conhecidos de binário contam
  (`.ztr`, `.imgb`, containers de imagem e `.bin`/`.wpd` classificados pelo
  registro ZTR); o desconhecido é ignorado em silêncio. Sem avisos/erros o
  sumário é compacto e o import vira só um toast de sucesso; com falhas, um
  relatório agrupa os erros por texto/imagem/binário.
- **Conflito por alvo no insert**: se a entrada de um alvo do import mudou fora
  do app (diferente do backup e do último insert do app), o preview reporta o
  conflito e o modal oferece **Rebasear** (adota o estado atual como nova base)
  ou **Abortar**. **Reverter não aparece no conflito**: alteração externa nunca
  é descartada automaticamente. O rebase atualiza o backup e o tamanho-base dos
  bins do índice afetado e **limpa os patches antigos**; o Reverter passa a
  desfazer só as inserções posteriores ao rebase.
- **Reverter inserções**: o fast path restaura o backup inteiro apenas quando
  todos os filelists estão exatamente no último estado gravado pelo app e o
  backup confere. Com qualquer mod externo, o restore é **por linha**: cada
  ocorrência alterada pelo app volta para a `OriginalFileInfo` exata gravada no
  ledger; linhas sem patch ficam intactas. Mod externo posterior na mesma linha
  (estado diferente do `NewFileInfo`) é preservado com aviso, e não há
  truncamento de bin nesse caminho. Mod de texto/imagem anterior pode ser
  sobrescrito pelo app; o restore devolve a linha original registrada, que
  aponta para o binário que já existia no white bin.
- **Fontes neutras e com sigla (áudio)**: `translated/text/partN` e `mods/partN` são **neutros** e podem preencher os dois áudios. Fontes com sigla usam `partN_<sigla>` (`u/c` no part1/2; `a/v` no part3 Steam e `u` no part3 PS3/Xbox 360) e aplicam **somente** ao filelist daquela sigla. A precedência é por fonte inteira e por alvo: se a sigla do alvo foi selecionada/detectada, o alvo usa só ela; senão usa o neutro. Não há merge unidade a unidade. O modal só lista fontes detectadas, com 2+ sem seleção inicial; pelo nó, o neutro aplica só ao nó e uma sigla incompatível é recusada.
- **Bulk sem restore**: o lote **não** desfaz mais as inserções anteriores antes
  de validar. A validação usa a visão de baseline (backup/atual por caminho) e o
  bulk preserva inserts feitos por import por nó/arquivo único. Inserção é
  idempotente: antes de anexar, o app compara os bytes já apontados pelo filelist
  e consulta o índice de blobs do ledger (SHA-256 do conteúdo); conteúdo idêntico
  não é reanexado, inclusive entre caminhos e execuções.
- **Avisos de 100% idêntico**: saem em **uma linha agregada por operação de
  import** (contagem + poucos exemplos), não uma por unidade. O agregado só
  inclui unidades sem mudanças (`changed==0`); unidade 100% igual ao original que
  ainda reverteria tradução mantém aviso próprio.

- **Busca**: duas camadas no mesmo modal. **Conteúdo** é um índice em memória
  por part, montado da fonte validada do filelist (com fallback `data/partN`) +
  overlay de `mods/`, só no idioma `us`, casando sem caixa/acento e com snippet
  no texto original; `WarmTextSearch` aquece no mount da aba e toda escrita
  invalida o índice. **Nome/caminho** varre o inventário de TODOS os arquivos
  do filelist (inclusive os não extraídos e os que o app não abre), devolvendo
  o id do nó + root/path para a árvore revelar o arquivo sob demanda. Resultado
  de texto usa a folha do filelist quando ela existe.
- **Fontes separadas no texto**: a folha do filelist carrega `filelist:
  {root, path}` no `EntryRow`; `GetTextEntry` resolve a unidade no próprio
  índice/white bin (e não no cache de `data/`). `mods/` continua como overlay;
  a unidade do índice carrega a variante de áudio do índice (`IndexVariant`) e
  o overlay lê `mods/<plataforma>/partN_<sigla>` mesmo sem `data/<plataforma>`
  (a variante é preenchida antes de `ReadUnitContent`).
  Com "Exibir mods" desligado, o filelist mostra o conteúdo do filelist
  (inclusive o inserido) e `/data` mostra o extraído.
- **Exportar com Descompactar/Extrair**: duas saídas independentes. O header
  **Exportar tudo/seleção é limitado a `data/`**: *Descompactar* gera o
  artefato de texto (ou DDS/PNG no painel de imagem), com o filtro de idiomas
  do header. O **filelist** entra pelo menu de contexto/painel de imagem e
  sempre pela **seleção** (nunca “tudo” por kind): *Descompactar* os formatos
  úteis da unidade (todos os idiomas) e/ou *Extrair* o binário **real** do
  white bin, descomprimido, em `data/partN/<caminho interno>` (existente =
  pulado, sem sobrescrever). Itens de `data/` não têm Extrair. O menu de
  contexto do filelist também oferece "Extrair binário em data/" direto para
  o nó/seleção.
- **Seleção na árvore (checkbox de exportação/extração)**: o estado é tri-state
  por kind; grupo com subárvore ainda não listada fica `indeterminate` de
  propósito (só o que foi listado está marcado). Como o Radix pede `true` em
  `indeterminate`, o próximo estado é decidido pelo modelo
  (`nextCheckState` em `frontend/shared/src/app/content-tree/model.ts`): se
  tudo o que está listado já está marcado, o clique **remove** — sem isso um
  grupo com container fechado ficava preso em "só marca". Ao marcar, os
  containers de imagem (WPD/TRB) fechados abaixo do nó são listados num
  **lote único** (`FF13Service.ListImageContainers`), com janela de
  coalescência de 120 ms no store (`entry-view-store.ts`), para os registros
  internos entrarem na seleção; o teto por clique é 400 containers.
- O código do FF13 é dividido por **partN**, porque cada jogo tem as suas
  particularidades de filelist e de `/data`:
  - backend `internal/families/white/profile/parts/{part1,part2,part3}.go`: pasta de dados
    (`white_data`/`alba_data`/`weiss_data`), diretórios de índice, game code e
    convenção do par filelist ↔ white bin;
  - frontend `src/lib/parts/{part1,part2,part3}.ts`: rótulos i18n, agrupamento
    da árvore de `/data`, a ordem das raízes de filelist e o rótulo do nó de
    zona (`Zone`); o nome de cada índice vem do `filelist-common` (comum aos
    três jogos);
  - a descoberta valida o par e registra **erro** para todo arquivo sem par
    (white bin sem filelist ou índice sem white bin).
- Os caminhos de instalação NÃO são hardcoded: vêm do arquivo local
  `apps/ff13/ff13.config.json` (gitignored, criado com placeholders quando
  falta). O backend lê esse arquivo (`internal/families/white/profile/appconfig`), os testes
  usam o MESMO arquivo e a interface mostra o caminho em
  Configuração → "Instalação do jogo (config local)".
- Os índices **embutidos** (um filelist dentro de um white bin, como
  `zone/filelist_z000u` dentro de `white_imgu`) são descobertos recursivamente:
  o índice é extraído do container (`whitebin`), lido e usado para casar os
  white bins que estavam sem par. No part1 o índice de zona alimenta o nó
  `Zone` (a união); no part2/part3 a UI abre esse índice pelo nó próprio
  (`pai#caminho/virtual`).
- Regras confirmadas pelo código do **Pulse** (Albeoris/Pulse, commit
  `a62bae0`): o par da raiz é `filelist`→`white_img`, `filelist_scr`→`white_scr`,
  `filelist_patch`→`white_patch`; o índice de zona mora no bin global e o
  conteúdo no bin de zona (`white_<zona>_img.win32.bin`); as entradas
  `*.bin2` são o 2º arquivo (índice de 1-2 entradas). Adotamos também a
  regra `IsUnexpectedEntry`: no part1, entradas `bg/locXXX` de outra zona
  dentro de um índice de zona são descartadas (`parts.Part.KeepZoneEntry`).

### Árvore do part1 (como aparece na tela)

```
Filelist                                  ← grupo 1 (texto editável)
├── filelistu (inglês)       ← filelistu.win32.bin      → white_imgu
├── filelistc (japonês)      ← filelistc.win32.bin      → white_imgc
├── filelist_scru (inglês)   ← filelist_scru.win32.bin  → white_scru
├── filelist_scrc (japonês)  ← filelist_scrc.win32.bin  → white_scrc
└── Zone                                  ← as ZONAS (só no part1)
    ├── z000                               ← união do índice de zona (c+u)
    ├── z002
    └── … 23 zonas (z000, z002, … z106)

Data                                    ← grupo 2 (editável)
├── gui/ txtres/ vfx/                  conteúdo global por caminho interno
└── zone/<zona>/txtres/…               conteúdo de zona (uma pasta por zona)
```

Regras do esquema:

- o nome exibido vem do **frontend** (`src/lib/ffx/filelist-common.ts`): o nome
  do índice sem a extensão `.win32.bin`, em minúsculas, com o idioma entre
  parênteses (`filelistu (inglês)`, `filelistc (japonês)`); o tooltip mostra a
  plataforma e a pasta da cópia vencedora (`PC · white_data`);
- a ordem também é do frontend (`PartUi.filelistRootOrder`): globais primeiro,
  inglês antes do japonês; as zonas ficam em ordem numérica;
- no **part1** (`PartUi.zoneAsTopLevel`) as zonas viram o nó de topo `Zone`,
  com um filho por zona: dentro da zona o conteúdo é a **união** do índice de
  zona (c/u) com as entradas `zone/<z>/…` dos demais índices
  (`ListFilelistZone`); no part2/part3 os índices de zona continuam no grupo
  `zone`, um nó por índice;
- diretórios com filho único são **fundidos** (regra do Pulse): o rótulo vira
  a cadeia (`empty/empty`) e o `path` é o diretório final;
- a pasta `zone/` dentro de um índice do part1 fica **oculta** (o conteúdo da
  zona vive só no nó `Zone`);
- `/data` mostra **todo** o conteúdo extraído: os `.ztr` são texto (editável),
  o resto (`.imgb`, `.xgr`, `.xfv`…) aparece como "fora do escopo" (`text=false`
  no sumário → folha sem `entry`, sem checkbox);
- no grupo **Filelist** valem as mesmas regras de texto: `.ztr` soltos e `.bin`
  que são containers WPD abrem a tabela (unidade completa, com os demais
  idiomas como referências); os outros formatos continuam "fora do escopo". O
  rótulo da folha de texto é o **nome do arquivo em minúsculas, com a
  extensão** (`auto_c01_us.bin`, `txtres_us.ztr`);
- a pasta `filelist/` de `data/partN` NÃO aparece em `/data`: os índices já
  estão no grupo "Filelist".

`wails3 build` do app FF13 passa (Vite build + bindings + exe). O binário fica
em `apps/ff13/bin/pulse.exe` (nome de distribuição; o launcher o copia para
`apps/launcher/bin/ff13/pulse.exe`).

## YKD (telas de UI do FF13)

O `apps/ff13` lê o `.ykd` (definição 2D de menu/HUD) e oferece **preview de tela**
+ **edição da largura das caixas de texto** para a tradução caber. O formato e
os limites estão em [`docs/ykd.md`](ykd.md).

- **Parser** `internal/families/white/codecs/ykd`: header, blocos (transform de
  5 × Vector4 float32 LE), entradas/keyframes, caudas e recursos. O `Payload`
  do WPD é big endian; o `ykd` é little endian.
- **Serviço** `internal/families/white/service/images/ykd.go`:
  - `GetYkdScreen` monta a lista plana de desenho (sprites + textos) com o
    transform acumulado dos pais;
  - resolve texturas no mesmo container e, como fallback, no índice global de
    `gui/**/*.win32.xgr` (cache por part);
  - calcula o teto de largura de cada texto a partir do pristine de `data/`
    (2× a largura original ou +64 px, limitado pela borda direita da tela);
  - `ApplyYkdText` altera **só os 4 bytes da largura** no registro e grava o
    container em `mods/partN` (offsets/tamanhos do WPD não mudam; o registro é
    reparseado antes da gravação).
- **UI** `apps/ff13/frontend/src/components/entry-view/ykd-panel`: canvas
  1280×720, sprites com recorte/escala/rotação/pivô/flip, **caixas de texto**
  tracejadas, wireframe, seletor de telas do mesmo container, destaque/ocultação
  de camadas e o card de edição da largura (com `original`, `atual` e `máx.`).
- **Árvore**: `ListImageContainer` marca registros `.ykd` com `kind: "ykd"`; o
  store abre a tela no painel e o kind entra em `KIND_LABELS` como
  "Telas (YKD)". O menu de contexto desse nó não oferece exportar/deletar.
- **Contrato**: `getYkdScreen`/`applyYkdText` são opcionais no `GameApi`
  compartilhado — o app FFX não é afetado.

## Kinds de texto do FF13 (a régua é o DIRETÓRIO)

O FF13 tem texto em **um formato só** (o `.ztr`). Dividir o escopo por tipo de
**arquivo** não separaria nada — a régua que separa é o **diretório**: o
`txtres` é praticamente o diretório pai de todos os subdiretórios com texto, e
a pasta logo abaixo dele é a **família** do conteúdo.

| kind | Diretório | part1 | part2 | part3 |
|---|---|---|---|---|
| `ac` | `txtres/ac` | só em zona | ✅ | — |
| `resident` | `txtres/resident` | ✅ | ✅ | ✅ |
| `zone` | `txtres/zone` | ✅ | ✅ | ✅ |
| `event` | `txtres/event` | ✅ | ✅ | ✅ |
| `scenario` | `db/ai/npc/pack` | — | — | ✅ |

Duas consequências dessa escolha, ambas verificadas contra os dados reais
(`apps/ff13/bin/data/part{1,2,3}` e os filelists dos três jogos instalados):

1. **O `scenario` é o único kind cujo texto NÃO é um `.ztr` solto**: o arquivo
   é um container `.bin` (WPD, magic `WPD\0`) que carrega o `.ztr` dentro
   (`auto_c00_us.bin` → `auto_c00.wdb` + `auto_c00_us.ztr`). No part3 o
   `db/ai/npc/pack` tem **3329** containers assim — e são os únicos dos três
   jogos (part1: 0 WPD; part2: 1619 WPD, **nenhum** com `.ztr`). Por isso o
   **importador não precisa de caminho especial por kind**: a rota
   `ApplyTextCollection` já reempacota o WPD preservando os demais registros,
   igual para todos os kinds.
2. **O `txtres/ac` do part1 não é global**: vive em
   `zone/zXXX/txtres/ac/…`. A regra do `txtres` pega os dois casos (o `txtres`
   global e o `txtres` de zona), então a mesma função serve para os dois.

**Duplicatas confirmadas por SHA-256 (só `/data`, nunca `/mods` — o `mods` está
traduzido e divergiria por construção):** no part1 há 17 diretórios com nome
repetido (`ev_hiku_495` em z003 e z004, `z003` em z003/z004/z015…) e os 17 têm
o `_us` **byte a byte idêntico**; part2 e part3 têm zero. As cópias são o mesmo
arquivo gravado em dois lugares, então um dedup por hash na exportação não
perde nada.

Onde a regra vive:

- **backend** `internal/families/white/profile/parts/kinds.go` — constantes dos kinds e
  `textKindByPath`/`scenarioKindByPath`; `Part.TextKind` (a interface
  `parts.Part` ganhou o método) classifica cada unidade e `Part.Kinds`
  (`parts.Kinds`) lista os que a part serve;
- **coleção** `DataEntry.Kind` + `white.TextUnitSummary.Kind` — o kind viaja
  até a UI junto do `Type` (que continua sendo a categoria de **conteúdo**, o
  ícone da linha; `kind` é o escopo — os dois eixos são independentes);
- **export** `internal/families/white/service/export/export.go` — `ExportArtifactBatch` filtra por kind e o
  artefato passa a se chamar `<kind>_all_localizations_<US_BR>_<part>.<ext>`
  (`resident_all_localizations_US_BR_part1.json`, `event_all_…`), então duas
  famílias e dois pares de idioma nunca colidem no mesmo arquivo. O kind legado
  `ztr` continua aceito e significa "todos os kinds da part";
- **frontend** `src/lib/ffx/kinds.ts` (lista por part), `src/lib/ffx/text-kind.ts`
  (o mesmo mapeamento do backend, para a folha do filelist abrir a unidade com
  o kind certo antes de qualquer listagem) e `buildUnitTree`
  (`src/lib/parts/unit-tree.ts`), que monta **uma raiz por kind**
  (`kind:resident` → "Residentes (N)") e reagrupa por diretório dentro dela.

## UI em React puro (FFX)

O app FFX deste repositório foi migrado de Next.js para **Vite + React**:

- `apps/ffx/frontend/vite.config.ts` — React, Tailwind v4 (`@tailwindcss/vite`),
  `tsconfigPaths`, plugin Wails e um resolvedor de `.js` → `.ts` dos bindings;
- `index.html` + `w/main.tsx` (multi-page) e `src/main.tsx`/`src/App.tsx` —
  roteamento mínimo: `/w/*` = janelas filhas, resto = janela principal;
- `src/components/window/window-host.tsx` substitui a rota `/w` do Next;
- o tema vem do pacote compartilhado via alias de `next-themes` (ver abaixo);
- os bindings foram regenerados como **classes** (`wails3 generate bindings -ts`,
  sem `-i`) para manter a API `dto.TextRow.createFrom` usada pela UI antiga;
- os imports da UI foram reescritos de um adaptador FFX para
  `bindings/ffresources/...` (o módulo real do monorepo).

O `wails3 build` do app FFX passa e o binário fica em `apps/ffx/bin/spira.exe`
(nome de distribuição; o launcher o copia para `apps/launcher/bin/ffx/spira.exe`).
Para abrir com a MESMA árvore do projeto antigo, o `apps/ffx/bin/config/`
recebeu o `config.json` antigo e `apps/ffx/bin/data` é um **junction** para
`F:\ffxWails\FFX_Resources\build\bin\data` (o projeto antigo não é alterado).

## Pacote compartilhado (`frontend/shared`)

Pacote local `@ff-resources/ui`, Wails-agnostic:

```
frontend/shared/
  package.json        @ff-resources/ui (exports . / ./theme / ./api/GameApi)
  vite-aliases.mjs   mapa de aliases comum (Vite + Vitest)
  vitest.config.mjs  suíte própria do pacote (jsdom) + vitest.setup.ts
  biome.jsonc        Biome do pacote (mesmas regras dos apps)
  oxlint.config.ts   React Compiler + type-aware do pacote
  tsconfig.json      typecheck do pacote (tsrs)
  src/index.ts        reexports
  src/theme.tsx       ThemeProvider/useTheme (API compatível com next-themes)
  src/api/GameApi.ts  contrato de UI + tipos de TagCatalog
  src/api/ApiProvider.tsx  ApiProvider/useApi (injeção do adapter)
  src/components/ui/  primitivas shadcn
  src/app/            stores/helpers agnósticos de jogo (+ testes)
  src/editor/         editor de texto + helpers (parser, tags, catálogo...)
  src/lib/utils.ts    cn
```

- **Fronteira:** entra no pacote só o que **os dois** apps usam. O que é de um
  app (ex.: navegador `.vbf` do FFX, parts/kinds do FF13) fica no app; o que é
  de uma família Go fica na família.
- **FFX e FF13** são Vite + React puro (react@latest = 19.3.1) e consomem o
  pacote pelo mesmo mapa de aliases (`frontend/shared/vite-aliases.mjs`).
- A árvore/tabela (`tree-data`) e o estado do editor usam o `GameApi` via `useApi()`/`getCurrentApi()` (registry): o pacote não importa bindings.
- O `GameApi` cobre texto, imagens, log e **plataforma** (`openWindow`,
  `closeWindow`, `setTheme`, `getUILog`, `clearUILog`): é o que permite o stack
  de logs, o toggle de tema e o diálogo de config serem compartilhados sem
  importar `bindings/*`.
- O catálogo de tags deixou de importar bindings: o editor compartilhado pede
  o catálogo ao `GameApi` injetado (`ApiProvider`), e cada app monta o seu
  adapter em `src/api.ts` (FFX sobre os bindings Wails, FF13 sobre o adaptor
  local que fala com o `FF13Service`).
- As cópias locais de `components/ui`, `components/editor`, dos helpers de
  texto e do stack de logs saíram dos dois apps — não há mais duplicação
  dessas peças.
- **Testes:** o pacote tem suíte própria (`bun run test`, task `test:shared`);
  os testes usam `setCurrentApi()` com um `GameApi` fake. `task check:shared`
  roda Biome + Oxlint + tsrs do pacote.
- A **árvore é data-driven**: o shared define o contrato `SideNode`
  (`app/content-tree/model.ts`) e o componente de renderização; cada app monta
  os nós como fizer sentido — FFX agrupa por evento, FF13 usa a árvore de
  UNIDADES (`buildUnitTree`, em `apps/ff13/frontend/src/lib/parts/unit-tree.ts`:
  uma pasta com UMA unidade vira o nó clicável). O renderizador só desenha o que
  receber.
- **Backend manda dados + `type`** (system, mission, event, zone, book,
  review, text, folder, file) e **não traduz**. O frontend decide rótulo/ícone
  via `typeLabels`/`typeIcons` no `ContentTreeProvider`; para controle total, o
  chamador pode passar `renderItem(node, depth, defaultContent)`. Isso deixa o
  backend em inglês e a i18n no frontend.
- A seleção de **kinds é por app** (`src/lib/ffx/kinds.ts`): FFX tem
  events/objects/macro/...; FF13 tem `ztr`.
- O CSS de cada app declara `@source "../../../../../frontend/shared/src";`
  para o Tailwind v4 varrer as classes dos componentes compartilhados.
- **Fontes são por app**: FFX usa Malva + Geist Mono; FF13 usa NewRodin Pro DB
  (fonte do jogo) no corpo e Fira Code no slot mono (`src/app/fonts.css` +
  `public/fonts/` em cada app).
- **Ícone do FF13**: `apps/ff13/build/appicon.png` + ícones gerados por
  `wails3 generate icons` (rodando em `apps/ff13/build`).
- **Chunks por feature** (nos dois apps): React Compiler via
  `babel-plugin-react-compiler`, `resolve.dedupe` das deps do pacote,
  `optimizeDeps.include`, `server.fs.allow` para o pacote compartilhado e
  `build.target` moderno. O boot fica em `boot.tsx`; cada fluxo pesado é um
  `import()` lazy (editor, importação, configurações, busca, ações de imagem).
  No FF13, a janela principal (`main.tsx`/`AppShell`) e as janelas filhas
  (`window.tsx`/`WindowHost`) são entries separados. `manualChunks` separa só
  os vendors grandes e de baixo uso (`react`, `tiptap`) — não há chunk manual
  por componente ou pasta.

## Launcher (UI, build e modos)

`apps/launcher` é a tela inicial da suíte: dois cards (**FFX Series** e
**FFXIII Series**) com capas WebP embutidas, manifesto lido de `manifest.json`
ao lado do executável e abertura dos apps via `LauncherService.Launch`.

- O contrato do manifesto (`AppEntry`, `ProfileRef`, `Manifest`,
  `LoadManifest`) vive em `apps/launcher/launcher` — só o launcher o usa. A
  presença dos apps continua em `internal/shared/apppresence` (os três apps
  consultam).

- `build:launcher` (e `build`) builda `spira.exe`/`pulse.exe`, compila o
  launcher e roda `stage:launcher`, deixando `apps/launcher/bin/{ffx,ff13}` ao
  lado de `launcher.exe`.
- `LauncherService.Mode` vem de build tag (`production`, `server`, `dev`).
  `Launch` só abre os apps em `production`; em `dev`/`server` os cards ficam
  desativados com aviso, porque dois processos Wails disputam porta.
- `dev:launcher` usa `stage:launcher:dev` (manifest + assets, sem apps), então
  não exige os builds dos jogos.
- Em produção o launcher esconde a janela para a bandeja ao abrir um app e só
  volta quando **todos** os apps monitorados fecham. O menu do tray tem
  “Mostrar launcher” e “Sair”; X e “Sair” encerram só o launcher.
- Os apps são descobertos por presença (`internal/shared/apppresence`):
  `named mutex` no Windows e `flock` em `$XDG_RUNTIME_DIR`/cache no Linux/macOS.
  O ID estável vem do `instance_id` do manifesto.
- `SingleInstance` está nos três apps: uma segunda instância foca a janela
  existente em vez de abrir outra.
- No Linux o tray usa StatusNotifierItem; se o desktop não o suportar, a janela
  também é minimizada para a barra de tarefas.
- App ausente mostra badge "Não instalado" e toast de erro.

## Pendente (próximos passos)

- **Contrato DTO/formato do plano**: `Key`/`Layout`/`Files` no DTO,
  `artifact.Options` com `SourceLang`/`TargetLang`/`Identity`, e o `Matcher`
  por família. Hoje o `internal/shared/artifact` ainda é a versão do FFX e
  importa `internal/families/ffx/profile/common` (dívida de acoplamento).
- **Testes Go do FFX**: dependem de `testdata/ffx` (a trazer) e do fixture de
  dados de jogo (`build/bin/data`, não copiado). Até lá, `go test ./...` não
  roda limpo; `go build ./...` passa.
- **Mover os componentes restantes para `frontend/shared`**: o pacote já tem
  tema + `GameApi` + `ApiProvider` + primitivas `components/ui` + a camada do
  editor (`src/editor`). Falta a árvore/tabela/imagem (`entry-view`, `dialogs`)
  e as libs por app (`display-names`, `event-group-names`, `shortcuts`), que
  devem passar a depender do `GameApi` em vez dos bindings.
- **`system`**: usa o mesmo codec ZTR padrão; IDs e ordem das linhas são
  preservados e cobertos por um teste de round-trip com o fixture real de
  `txtres/resident/system`.
- **Compressão**: a política `none`/`required`/`auto` (`auto_yus_us` e 256 KB)
  ainda não foi ligada ao fluxo de exportação/instalador.
- **Part1 `zone/FF13Z`**: 413 textos de zona + filelists aninhados não casaram
  com os pares principais; falta abrir os filelists de zona e extrair os
  originais correspondentes.
- **Launcher**: UI própria com os cards **FFX Series** e **FFXIII Series**
  (capas WebP embutidas no frontend), `LauncherService` com
  `Load`/`Launch`/`Installed`/`Mode` e `build:launcher` que builda FFX + FF13,
  compila o launcher e stageia `spira.exe`/`pulse.exe` em
  `apps/launcher/bin/{ffx,ff13}`. Em dev/server os cards ficam desativados
  (conflito de porta do Wails); `stage:launcher:dev` copia só manifest/assets.
