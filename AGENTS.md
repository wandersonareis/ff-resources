# AGENTS.md

Instruções para agentes/contribuidores que mexem neste repositório.

## ⚠️ Repositório principal — nunca excluir, nunca worktree

Este diretório (`F:\ff-resources`) **é o repositório principal** do projeto
`ff-resources` e está na branch **`main`**. Nunca é um worktree temporário:
- **Nunca** exclua este diretório nem os arquivos que nele estão.
- **Nunca** rode `git worktree remove` nesta raiz nem `git worktree add` apontando
  para dentro dela.
- Se precisar de um worktree para testar algo isolado, crie-o **fora** desta
  raiz (ex.: outro diretório) e, quando terminar, faça o merge na `main` aqui e
  remova o worktree externo.
- Qualquer alteração feita neste diretório afeta diretamente a `main`; commite
  só o que estiver pronto e revisado.

## Build de uso: Wails, orquestrado pelo Task

Este é um app **Wails v3** (Go + WebView). O binário utilizável **só** sai de
`wails3 build` — e, neste monorepo, sempre pela task correspondente do
`Taskfile.yml`, porque a raiz não é projeto Wails: cada app (`apps/<app>`) tem o
seu `build/` e o seu Taskfile, e a raiz apenas despacha.

`go build`, `go test`, `bun run build`, `tsc` e afins **não geram nada para
uso**: servem apenas para checar erros de compilação/testes. Nunca distribua um
binário produzido por `go build` deste repositório.

## Definição de pronto (obrigatório)

Uma mudança só é dada como **concluída** com as três evidências abaixo — passar
em compilação/testes/lint **não** basta:

1. **Mudança visual** (componente, layout, rótulo, árvore, diálogo, ícone —
   qualquer coisa que o usuário vê): testada **no navegador** (ou pela skill de
   browser) contra o app rodando de verdade. Suba o app em modo server
   (`task run:server:ffx` / `task run:server:ff13`, HTTP em
   `http://localhost:9246`) e confirme o comportamento na tela; Vitest,
   `bun run build` e typecheck não substituem esse teste.
2. **Toda implementação**: um `task build:<app>` do app modificado **depois da
   última alteração** (`task build:ffx` → `apps/ffx/bin/spira.exe`,
   `task build:ff13` → `apps/ff13/bin/pulse.exe`; `task build` para a suíte).
   `go build`, `task compile`, `bun run build` e `task build:server:*` não
   contam: não produzem o binário de uso (ver a seção acima).
3. **Documentação**: toda mudança que altera comportamento, layout, fluxo, menu
   ou UI atualiza a **doc do projeto** (`docs/changelog.md` e a página da área
   em `docs/`) **e** a **doc exclusiva do app afetado**
   (`apps/<app>/docs/changelog.md`, `apps/<app>/docs/frontend/interface.md` e o
   doc de formato/área correspondente). Sem essa atualização a tarefa também
   continua **aberta**.

Sem essas três evidências a tarefa continua **aberta**; se o gate não puder
rodar (ambiente sem GUI/navegador), diga isso explicitamente em vez de declarar
concluído.

## Pré-requisitos

- Go, **Bun ≥1.4** (gerenciador e runner do frontend) e o CLI do Wails v3
  (`wails3`).
- Node.js apenas para `npx` e editores; as dependências do projeto são sempre
  instaladas/rodadas com Bun.
- **go-task instalado** (o comando `task` é o runner do Taskfile):

  ```powershell
  winget install Task.Task          # ou: scoop install task
  # ou: go install github.com/go-task/task/v3/cmd/task@latest
  task --version
  ```

  Instalação do Bun (Windows):

  ```powershell
  irm bun.sh/install.ps1 | iex
  bun --version
  ```

Todos os comandos rodam **a partir da raiz** (`F:\ff-resources`). O runner
embutido do Wails (`wails3 task <task>`) executa o mesmo Taskfile como
alternativa, mas o padrão aqui é `task`.

Listar as tasks e as descrições:

```powershell
task --list
```

## Tasks da raiz (`Taskfile.yml`)

| Task | O que faz |
|---|---|
| `build` | `build:launcher` (que builda FFX + FF13, compila e stageia) — **produto** |
| `build:ffx` | `wails3 build` do FFX → `apps/ffx/bin/spira.exe` |
| `build:ff13` | `wails3 build` do FF13 → `apps/ff13/bin/pulse.exe` |
| `build:launcher` | Builda FFX + FF13, `wails3 build` do launcher e `stage:launcher` → `apps/launcher/bin/` |
| `stage:launcher` | Copia `spira.exe`/`pulse.exe` + `manifest.json` + `assets/` para `apps/launcher/bin/` |
| `stage:launcher:dev` | Copia só `manifest.json` + `assets/` (sem apps) para o `dev:launcher` |
| `dev:ffx` / `dev:ff13` / `dev:launcher` | `wails3 dev` (HMR da UI, com backend Go); o launcher em dev não abre os apps |
| `build:server:ffx` / `build:server:ff13` | Binário modo server (HTTP, sem GUI) |
| `run:server:ffx` / `run:server:ff13` | Sobe o modo server (build DEV como dependência) |
| `build:linux` / `build:linux:<app>` | Build Linux via Docker (`wails-cross`): ELF em `apps/<app>/bin/<nome>` |
| `package:linux` / `package:linux:<app>` | Build Linux + pacotes soltos só de FFX/FF13 (`.deb`/`.rpm`/AppImage/portátil) + pacotes de suíte Linux (launcher + spira + pulse em `.deb`/`.rpm`/zip) em `dist/linux-suite/` |
| `bundle` | `build` + `scripts/bundle.ps1` → `dist/` — **distribuição** |
| `compile` | Só `go build ./...`: confere erros de compilação, **não** gera app |
| `test` | `go test ./...` (depende de `testdata/ffx` e do fixture em `apps/ff13/bin/data`) |
| `install` | `bun install` nos três frontends + no pacote `frontend/shared` |
| `install:shared` | `bun install` do pacote `frontend/shared` (suíte própria) |
| `install:ffx` / `install:ff13` / `install:launcher` | `bun install` do frontend respectivo |
| `check:ffx` / `check:ff13` | `bun run check:all` (Biome + Oxlint + tsrs) |
| `typecheck:ffx` / `typecheck:ff13` | `bun run typecheck:tsrs` (tsrs lê o tsconfig) |
| `lint:oxc:ffx` / `lint:oxc:ff13` | `bun run lint:oxc` (React Compiler + type-aware) |
| `test:ffx` / `test:ff13` | `bun run test` (Vitest + coverage) |
| `test:shared` | `bun run test` no `frontend/shared` (Vitest + coverage do pacote) |
| `check:shared` | Biome + Oxlint + tsrs do `frontend/shared` |
| `release:dry` | Monta zips/hashes do FF13 sem publicar |
| `release:ffx` / `release:ff13` / `release:all` / `release:suite` | Publica release na tag `v<VERSION>` (launcher só nas suítes) |

## Uso típico

```powershell
# Desenvolvimento do app escolhido (wails3 dev, com o backend Go):
task dev:ff13

# Gerar o binário de uso:
task build:ff13
task build:launcher   # builda FFX + FF13 e stageia tudo em apps/launcher/bin/
task build            # o mesmo que build:launcher (produto da suíte)

# Distribuição completa:
task bundle
```

> Em `task dev:launcher` os cards ficam desativados: o launcher só abre
> `spira.exe`/`pulse.exe` no build de produção (`production`), para não disputar
> porta com outro processo Wails. `task dev:launcher` também não exige os builds
> dos jogos (`stage:launcher:dev` copia só manifest + assets).

Para passar flags ao `wails3`, elas vão depois do nome da task, ex.:
`task build:ff13 GOOS=linux` (cross-compile, via `GOOS` do Taskfile do app).

Verificações (não produzem nada para uso):

```powershell
task compile    # go build ./... (só erros de compilação)
task test       # go test ./...
```

## Tasks por app (`apps/<app>/Taskfile.yml`)

Geradas pelo `wails3 init`; a raiz só despacha. Para rodar direto no app:

```powershell
task --dir apps/ff13 build
task --dir apps/ff13 build:server
task --dir apps/ff13 run:server
task --dir apps/ff13 test:e2e     # e2e do catálogo de tags (tag de build `e2e`)
```

## Frontend (`apps/<app>/frontend`, `frontend/shared`)

O `wails3 build` já roda `bun install && bun run build` (Vite) do frontend — é
o bundle que entra no app, não um produto separado. Para gates e ajustes
rápidos na UI, rode dentro da pasta do frontend (ou use as tasks da raiz):

```powershell
cd apps/ff13/frontend
bun install         # dependências (bun.lock)
bun run lint        # biome lint .
bun run check       # biome check . (lint + format + imports)
bun run lint:oxc    # Oxlint: React Compiler + type-aware
bun run typecheck:tsrs  # tsrs (Rust, TS 7.1) — typecheck do projeto
bun run check:all   # Biome + Oxlint + tsrs
bun run test        # vitest run --coverage
```

O pacote local `@ff-resources/ui` (`frontend/shared`) é consumido via
`file:../../../frontend/shared`. Os apps usam `bunfig.toml` com
`linker = "hoisted"` para manter o layout npm-like de `node_modules` esperado
pelo `tsconfig` (`node_modules/@ff-resources/ui`).

> O `file:` do Bun instala uma **cópia** do pacote (não um symlink). Depois de
> criar/renomear arquivo em `frontend/shared/src`, rode `bun install` no app
> (ou `task install`) para `tsc`/`tsrs` enxergarem o arquivo novo. O Vite dev
> resolve pelo alias e não precisa do reinstall.

O próprio `frontend/shared` tem suíte e gates: `bun install`, `bun run test`
e `bun run check:all` dentro da pasta (ou `task install:shared`,
`task test:shared`, `task check:shared`). Os testes usam `setCurrentApi()` com
um `GameApi` fake — nunca bindings.

**Fronteira do pacote:** só entra o que os **dois** apps usam. Código de um app
só (`lib/ffx/vbf*`, `lib/parts/*`, `kinds`, `game-version`, `config-store`,
`export-langs`, `image-action-*`) fica no app.

**Código compartilhado sempre em `frontend/shared`:** componente/hook/store
usado pelos dois apps mora em `frontend/shared/src` e é importado via
`@ff-resources/ui` (ou `@ff-resources/ui/...`); não duplicar no app. Exemplos:
`ImportLoadingDialog`, `IssueListDialog`, `ImportFormatSelector`. Ao criar/renomear
um arquivo no shared, rode `bun install` no app (ou `task install`) — o
`file:` do Bun instala uma cópia e o `tsrs`/`tsc` só enxerga o arquivo novo
depois disso.

## Quando usar o quê

| Situação | Comando | Por quê |
|---|---|---|
| Rodar o app de verdade (Wails + backend Go) | `task dev:ff13` / `task dev:ffx` | Sobe o backend Go, **gera os bindings** e inicia o Vite com HMR. |
| Gerar o binário de distribuição | `task build:ff13` / `task build:ffx` / `task build` | Único caminho com `wails3 build`; produz `pulse.exe`/`spira.exe`. |
| Iterar só na UI (bindings já gerados) | `bun run dev` dentro de `apps/<app>/frontend` | Só Vite/HMR; não gera bindings nem compila Go. |
| Build só do frontend | `bun run build` | Gera `out/`; entra no app, mas não produz executável. |
| Gate completo antes de commitar | `task check:ff13` / `task check:ffx` | Biome + Oxlint + tsrs numa passada. |
| Formatar/organizar imports rápido | `bun run check` | Só Biome (lint + format + imports). |
| Regras do React Compiler/type-aware | `bun run lint:oxc` | Cobre o que o Biome não tem; rode ao mexer em hooks/componentes. |
| Typecheck rápido | `bun run typecheck:tsrs` | `tsrs` (Rust, TS 7.1 beta), ~2× mais rápido que o `tsc`. |
| Conferir paridade com o TS estável | `bun run typecheck` | `tsc --noEmit`; use se o `tsrs` divergir ou antes de trocar TS. |
| Testes unitários | `bun run test` / `task test:ff13` | Vitest + coverage. |
| Verificar Go | `task compile` / `task test` | `go build ./...` / `go test ./...`; **não** gera app. |
| Instalar/atualizar deps | `task install` ou `bun install` | Bun é o único gerenciador. |
| CLI avulso (scaffold/análise) | `npx <pacote>` | Cache do npx, não instala no projeto. |
| Script/binário do projeto | `bun run <script>` | Usa a versão do `node_modules` e o `bun.lock`. |

Fluxo típico:

```powershell
task install                 # 1. dependências
task dev:ff13                # 2. app completo (gera bindings)
bun run check                # 3. durante a edição (Biome)
bun run lint:oxc             # 4. se mexeu em hooks/componentes
task check:ff13              # 5. antes do commit (Biome + Oxlint + tsrs)
task test:ff13               # 6. testes
task build:ff13              # 7. binário de uso
```

> `bindings/` é gerado pelo Wails e **não** deve ser editado. Se `bun run dev`
> ou `bun run build` falhar por bindings ausentes, rode `task dev:ff13` ou
> `task build:ff13` uma vez para regenerar. No ff13 os adaptadores manuais
> ficam em `src/adapters/ffxresources` (não em `bindings/`).

## Gerenciador de pacotes: Bun (obrigatório)

Bun é o único gerenciador do frontend. `bun.lock` é versionado;
`package-lock.json` é proibido (fica no `.gitignore`). Nunca rode `npm`, `yarn`
ou `pnpm`.

- **Projeto (deps e scripts): sempre Bun.**
- **CLI pontual (scaffold, analisador, migrador): `npx` é o padrão.** O npx usa
  `%LocalAppData%\npm-cache\_npx` e não altera o projeto.
- **`bunx`:** só quando o binário precisar do runtime/cache do Bun.

```powershell
bun install                      # dependências de um app
bun install --frozen-lockfile    # CI / reprodutível
bun add <pacote>                 # dependency
bun add -d <pacote>              # devDependency
bun remove <pacote>
bun update
bun run <script>                 # scripts do package.json
npx <pacote>                     # binário avulso, sem tocar no projeto
```

Instalar os três apps de uma vez: `task install`.
Gates: `task check:ff13`, `task test:ff13` (idem ffx).

## Typecheck e Oxlint (tsrs)

- `tsrs` é o port Rust do TypeScript 7.1 (beta, pinado em `devDependencies`).
  `bun run typecheck:tsrs` checa o projeto inteiro; `bun run typecheck` mantém
  o `tsc` como baseline.
- `bun run lint:oxc` cobre o que o Biome não tem: regras do React Compiler
  (o compiler está ligado no Vite) e regras type-aware do TypeScript.
- `bun run check:all` = Biome + Oxlint + tsrs (é o que `task check:ff13` roda).
- O Biome continua sendo o formatter/linter base; a config do Oxlint fica em
  `oxlint.config.ts` de cada app.

### Divisão de responsabilidades

| Ferramenta | Cuida de | Comando |
|---|---|---|
| **Biome** | formatação, imports, lint base (recommended, a11y, unused) | `bun run check` / `bun run check:fix` |
| **Oxlint** | React Compiler + regras type-aware que o Biome não tem | `bun run lint:oxc` |
| **tsrs** | typecheck (TS 7.1 em Rust) | `bun run typecheck:tsrs` |
| **tsc** | baseline/paridade do typecheck | `bun run typecheck` |
| **Vitest** | testes | `bun run test` |

O Biome **não** foi removido: ele roda em `lint`, `format`, `check`,
`check:fix` e dentro do `check:all`. O Oxlint entra só nas regras extras
(React Compiler/type-aware), com `categories.correctness = off` para não
duplicar diagnóstico.

**Quando usar:**

- `bun run check` a cada edição; `bun run check:fix` para aplicar correções
  seguras do Biome.
- `bun run lint:oxc` depois de mexer em componentes/hooks; `bun run lint:oxc:fix`
  para fixes seguros.
- `bun run typecheck:tsrs` como typecheck padrão; `bun run typecheck` (tsc)
  quando precisar de paridade ou investigar divergência do `tsrs`.
- `task check:ff13` / `task check:ffx` (ou `bun run check:all`) antes de
  commitar/abrir PR.
- **Não** rode `tsrs`/`oxlint` via `npx`: use os scripts, que fixam as versões
  do `bun.lock`. O `oxlint`/`tsrs` são beta pinados; não atualize sem rodar
  `check:all` e a suíte.

## Mods, artefatos e plataformas (FFX)

- A árvore do jogo (`GameFilesLocation`) é **somente leitura**; tudo que o app
  grava vai para o **`ModsRoot`** (config `ModsLocation`, default
  `<app>/data/mods`, ao lado do app). Use `common.ModsPathFor(rel)`/
  `common.ModsPathForSource(rel)`, `ModsExportsDir()` e `ModsImagesRoot()` —
  nunca monte `<game>/mods/...` na mão. O layout de pastas é do pacote neutro
  `internal/shared/modslayout` (compartilhado com o FF13 quando ele migrar).
- A árvore pristine local é **por plataforma**: `<app>/data/steam|ps3|ps4`
  (textos e imagens diferem entre as três; nunca compartilham a raiz). O
  `mods/` continua global. `ModsPathForSource` usa o nome/caixa reais da fonte
  (solto PS3 `FFX_Data/GameData/PS3Data/LocKit/…` ou `Entry.Name` do PSARC);
  sem fonte, o writer não grava (nada de fantasma).
- **Steam lê sempre `<app>/data/steam`**; o `GameExeLocation` (FFX.exe/FFX-2.exe)
  define as raízes `.vbf`, e o Extrair binário grava em `data/steam/…`. O
  `<app>/data` antigo não é lido, nem no Steam.
- Layout: `<mods>/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data}` por plataforma —
  **exceto o NSW**, cujo overlay de binários é
  `<mods>/nsw/<TITLE_ID>/romfs/{ffx_ps2,ffx_data,ffx-2_data}` (prefixo
  obrigatório: sem injetar no `.vbf`, o Switch só aplica o arquivo solto a
  partir de `<TITLE_ID>/romfs/<caminho interno>`; o título sai da pasta do
  dump configurada e, sem título no caminho, vale a constante
  `common.NSWTitleID` = `0100FE500D0CA000`). `<mods>/translated` e
  `<mods>/images` compartilhados; artefatos de exportação na pasta **única**
  `<mods>/exports` (config `ExportsLocation`, global) — **sem subpasta de
  plataforma**: a plataforma vai no NOME do arquivo de texto
  (`…_<plataforma>.<ext>`, convenção de `shared/artifact.ArtifactNameSpec`,
  a mesma do FF13 saindo de `mods/exports/`). Imagens (DDS) nunca levam
  plataforma no nome/caminho — são portáteis entre plataformas.
  **Não há fallback ao layout antigo de binários** (`<game>/mods/<rel>` ou
  `<mods>/<rel>` sem plataforma): o `LayoutVersion` 3 migra o mods direto para
  `<mods>/steam` uma vez, o 4 migra os binários do NSW para sob o título e
  o 5 achata `exports/<plataforma>/` renomeando com `_<plataforma>` (a
  leitura de artefatos mantém fallback para os nomes/pastas antigos).
- O import de texto edita só o slot `us` e grava **apenas o binário `us`** de
  cada entrada (events/eventtable/objects/macro/lockit). O repack copia
  arquivos soltos (LocKit do PS3) para ao lado do(s) PSARC(s) com a caixa
  real; idênticos à fonte são pulados e fantasmas ficam de fora. A ação
  "Limpar arquivos não usados" remove redundantes/fantasmas com confirmação.
- Config antiga sem `LayoutVersion` reseta `ModsLocation`,
  `TranslateLocation` e `ExportsLocation` para os defaults uma única vez.
  `LayoutVersion` 2 migra a árvore compartilhada antiga
  (`<app>/data/{ffx_ps2,ffx_data,ffx-2_data}`) para `data/steam`; o 3 migra o
  mods direto para `<mods>/steam` e remove `data/ps3|ps4` vazios. Trocar a
  plataforma não herda o caminho da anterior; PS3/PS4 sem caminho ficam
  vazios e o frontend recarrega a fonte (`onSourceChanged`). Mudar a pasta
  mods no diálogo também reseta translated/exports para os defaults da nova
  raiz.
- Artefatos de texto são **v3** na escrita (JSON/PO/`.strings`/CSV/XLSX) e a
  identidade é a chave `common.SourceKey` (`<hash do us>#<ocorrência>[|name]`),
  nunca o índice. A leitura aceita v1/v2/v3 pelo marcador do arquivo — o
  versionamento mora no backend, o frontend só recebe DTO/resumo.
- Chave/plataforma nova em artefato: ajuste `json/v3.go`, `tabulares` e
  `.strings` **e** `reconcileImportEntryKeys` (import por chave), além dos
  testes de round-trip por formato.

## PS4 (dump MULTI)

- A árvore do PS4 é dividida em `FFX_Data_P1..P13.psarc` e
  `FFX-2_Data_P1..P8.psarc`. O app abre todas as partes como um
  `psarc.Set` (ordem natural P1..PN, primeira ocorrência ganha) e lê pelo
  mesmo caminho interno do PS3/PC (`ffx_ps2/...`, `ffx_data/...`).
- O PSARC (PS3 e PS4) é **somente leitura** no uso normal: as edições vão
  para `mods/<plataforma>/` e o overlay as serve por cima.
- **Repack**: `mods/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data}` viram um
  conjunto NOVO em `<mods>/repack/<plataforma>` (fora da árvore do jogo). As
  entradas intocadas vão **verbatim** (sem recomprimir) e só as substituídas
  são recomprimidas; as partes sem substituição são copiadas como arquivo. O
  layout real (alinhamento de 8192 bytes + slots de padding no `zsize`) é
  preservado — reempacotar sem substituições reproduz o arquivo
  byte-a-byte. Não recalcule offsets "do zero": use `layout.go`/`build.go`.

  ```powershell
  go run ./scripts/psarc verify    -in <dump|pasta> [-game ffx|ffx2]
  go run ./scripts/psarc build-set -in <dump|pasta> -mods <mods> -out <dir> -only-changed -verify
  ```

- Texto/LocKit/macrodic são compatíveis (o LocKit PS4 tem mais registros; o
  import v3 por `SourceKey` realinha).
- Texturas são **GNM** (`platformId 0x474E4D02`, header LE 88): layout em
  tile 8×8 + Morton em `codecs/ddsphyre/gnm.go`. O `.dds` é compartilhado;
  o binário `.dds.phyre` é por plataforma e o id resolve o gêmeo
  (`gnm`/`gcm`/`d3d11`) em `mods/images`.
- Testes reais opt-in (não dependem de fixture de CI):

  ```powershell
  $env:FFX_PS4_ROOT='D:\...\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE'
  go test ./internal/families/ffx/profile/common ./internal/families/ffx/codecs/ddsphyre ./internal/families/ffx/service -run 'PS4|Gnm|PsarcBuild' -count=1
  go test ./internal/platform/psarc -run 'Real' -count=1

  $env:FFX_PC_ROOT='F:\ff-resources\apps\ffx\bin\data\steam'
  go test ./internal/families/ffx/codecs/ddsphyre -run 'GnmMatchesDX11Twin' -count=1
  ```

- Cobertura PS4 × PC: `go run ./scripts/ps4cov -pc <data> -ps4 <dump> -part 1 -images 100`.

## Fixtures de teste: NUNCA no git

Binários e textos do jogo usados como fixture **não entram no repositório** —
são gigabytes de material com copyright e o repo tem de continuar clonável em
segundos. Só o **código** de teste (`*.go` sob `testdata/`) é versionado. A
regra vale para **qualquer caminho** em que um binário do jogo possa nascer:
`testdata/`, as árvores de runtime dos apps (`apps/<app>/bin/data`,
gitignored), os caches de extração/populate e os configs locais
(`ff13.config.json`, `apps/<app>/bin/config/config.json` — gitignored). Se um
fluxo novo de teste materializar bytes do jogo em algum lugar, esse lugar tem
de ser gitignored — nunca o commit.

Regras (valem para qualquer agente/PR):

- **Nunca** commite arquivo de dados de jogo em `testdata/`: `.bin`, `.dcp`,
  `.sps2`, `.msb`, `.psarc`, `.vbf`, `.dds`, `.phyre`, imagens e artefatos
  exportados. O `.gitignore` bloqueia por extensão e pelas árvores
  `testdata/ffx/FFX/` e `testdata/ffx/FFX-2/`; se um caso novo pedir outra
  extensão, ela entra no bloqueio, nunca no commit.
- Antes de commitar, confira que nada de dado subiu:
  `git status --porcelain testdata/` e `git diff --cached --stat -- testdata/`
  (só `*.go` pode aparecer).
- Os testes **não podem falhar** por fixture ausente: a resolução da árvore
  fica em `testdata/fixtures` (ambiente → `data/steam` → extração do
  container `.vbf`/PSARC → `data/`) e, sem nenhuma fonte, o teste dependente
  **aborta** (`t.Skip`) com o motivo — nunca `t.Fatal` de "arquivo não
  encontrado". Um teste que dorme sem fixture é dívida; um que falha sem
  fixture é ruído.
- **Complemento por populate no BeforeAll** (os dois apps): a árvore de dados
  de teste é completada/reparada a partir dos containers/instalação
  **disponíveis**, por complemento (arquivo pristine é pulado por
  tamanho+hash, corrompido é reparado, fonte com tradução inserida é recusada
  — nada é sobrescrito à força). FFX: `testdata/fixtures.complementTree` roda
  dentro da resolução da raiz (fontes: `FFX_CONTAINER_ROOT`/`FFX_GAME_EXE` +
  as localizações do config do app); FF13: `servicetest.Main` chama
  `filelist.PopulatePartsForTest` (hook `PopulatePartsHook`) e completa
  `apps/ff13/bin/data/steam/partN` a partir da instalação do config. Sem
  fonte disponível o populate falha e os testes dependentes pulam — a suíte
  nunca quebra por isso.
- **Envs dos testes de dados**: `FFX_TESTDATA_ROOT` (raiz explícita: árvore
  com `FFX/binary` e `FFX-2/binary`, ou a árvore plana `data/steam`),
  `FFX_CONTAINER_ROOT`/`FFX_GAME_EXE` (containers para o populate),
  `FFX_TESTDATA_NO_EXTRACT` (desliga extração E complemento),
  `FFX_TESTDATA_POPULATE=0`/`FF13_TESTDATA_POPULATE=0` (desligam só o
  complemento). Sem fonte configurada, os testes dependentes pulam.
- **Config de teste do FF13 é pinado**: `servicetest.Main` copia os
  roots/binários/idiomas do config do app para um config temporário, mas
  crava `platform: win32` e `enableMods: false` — a suíte não pode herdar o
  estado vivo do app (o usuário troca de plataforma/mods no app; os testes
  continuam determinísticos). Testes de outra plataforma usam o parâmetro
  explícito, não o config.
- **Testes não gravam em mods real**: todo fluxo de gravação dos testes
  (save/edit/export/import/insert) aponta `FF_RESOURCES_MODS`/raiz de mods
  para um diretório temporário (`SetupInsertEnv`/`TempDir`/`t.Setenv`). O
  populate do BeforeAll grava só em `data/` (complemento validado por hash).
  O núcleo parametrizado do populate FF13 é `filelist.PopulateDataTo` (o
  destino é parâmetro; a fachada do serviço passa o caminho do config).

## Regras rápidas

- **Definição de pronto**: mudança visual só conta depois de vista no navegador
  (app em modo server), e nenhuma tarefa termina sem o `task build:<app>` do app
  tocado depois da última alteração e sem atualizar a doc do projeto (`docs/`) e
  a doc exclusiva do app (`apps/<app>/docs/`) (ver "Definição de pronto").
- Binário de uso é `task build:*` / `task build` / `task bundle`; `task compile`
  e `go build` são só checagem de erro.
- Dependências do frontend: `bun install`; nunca `npm install` nem
  `package-lock.json`. O lock versionado é `bun.lock`.
- Rode tudo a partir da raiz, a menos que o comando peça explicitamente a pasta
  do app/frontend.
- Não invente pipeline de build próprio: se falta uma etapa, **adicione uma task**
  no `Taskfile.yml` em vez de encadear comandos soltos.
- `go test ./...` ainda não roda limpo sem os fixtures (`testdata/ffx` e
  `apps/ff13/bin/data`); use `task compile` como gate mínimo.
- `wails3 generate bindings -clean=true -ts` regenera `frontend/bindings`
  quando um serviço Go muda; sem o `-ts` o Wails gera JS e o typecheck da UI
  quebra.
- Commits em Conventional Commits em português, com escopo do app (`ff13`,
  `ffx`, `launcher`) ou área (`docs`, `chore`, `build`).
