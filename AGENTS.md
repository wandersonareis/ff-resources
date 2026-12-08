# AGENTS.md

Instruções para agentes/contribuidores que mexem neste repositório.

## Build de uso: Wails, orquestrado pelo Task

Este é um app **Wails v3** (Go + WebView). O binário utilizável **só** sai de
`wails3 build` — e, neste monorepo, sempre pela task correspondente do
`Taskfile.yml`, porque a raiz não é projeto Wails: cada app (`apps/<app>`) tem o
seu `build/` e o seu Taskfile, e a raiz apenas despacha.

`go build`, `go test`, `bun run build`, `tsc` e afins **não geram nada para
uso**: servem apenas para checar erros de compilação/testes. Nunca distribua um
binário produzido por `go build` deste repositório.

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
| `release:ffx` / `release:ff13` / `release:all` / `release:launcher` / `release:suite` | Publica release na tag `v<VERSION>` |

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
  `<app>/data/mods`, ao lado do app). Use `common.ModsPathFor(rel)`,
  `ModsExportsDir()` e `ModsImagesRoot()` — nunca monte `<game>/mods/...` na
  mão. O layout de pastas é do pacote neutro `internal/shared/modslayout`
  (compartilhado com o FF13 quando ele migrar).
- Layout: `<mods>/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data}` por plataforma;
  `<mods>/translated` e `<mods>/images` compartilhados; artefatos de
  exportação em `<mods>/exports/<plataforma>` (config `ExportsLocation`,
  global). A leitura cai no layout antigo (`<game>/mods/<rel>`) **só no
  Steam**.
- Config antiga (sem `LayoutVersion`) reseta `ModsLocation`,
  `TranslateLocation` e `ExportsLocation` para os defaults uma única vez; só
  o caminho do jogo é preservado. Mudar a pasta mods no diálogo também reseta
  translated/exports para os defaults da nova raiz.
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

  $env:FFX_PC_ROOT='F:\ff-resources\apps\ffx\bin\data'
  go test ./internal/families/ffx/codecs/ddsphyre -run 'GnmMatchesDX11Twin' -count=1
  ```

- Cobertura PS4 × PC: `go run ./scripts/ps4cov -pc <data> -ps4 <dump> -part 1 -images 100`.

## Regras rápidas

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
