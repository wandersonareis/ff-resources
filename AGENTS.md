# AGENTS.md

Instruções para agentes/contribuidores que mexem neste repositório.

## Build e execução: sempre via Task (Taskfile)

O build **não** é feito chamando `go build`/`npm run build` soltos para gerar
binário. Quem orquestra tudo é o **Taskfile** (`Taskfile.yml` na raiz, mais um
`Taskfile.yml` por app em `apps/<app>/`), rodando **a partir da raiz**:

```powershell
# Runner embutido no Wails v3 — funciona sem instalar o go-task:
wails3 task <task>
```

> Prefira `wails3 task` a `task`. Com o go-task instalado os dois são
> equivalentes, mas nesta máquina `task` cai num pacote npm não relacionado.

Listar as tasks e as descrições:

```powershell
wails3 task --list
```

### Tasks da raiz (`Taskfile.yml`)

| Task | O que faz |
|---|---|
| `compile` | Gate rápido: `go build ./...` (sem UI) |
| `test` | `go test ./...` (depende de `testdata/ffx` e do fixture em `apps/ff13/bin/data`) |
| `build` | `build:ffx` + `build:ff13` + `build:launcher` (com stage) |
| `build:ffx` | `wails3 build` do FFX → `apps/ffx/bin/spira.exe` |
| `build:ff13` | `wails3 build` do FF13 → `apps/ff13/bin/pulse.exe` |
| `build:launcher` | `stage:launcher` + `wails3 build` → `apps/launcher/bin/launcher.exe` |
| `stage:launcher` | Copia `spira.exe`/`pulse.exe` + `manifest.json` + `assets/` para `apps/launcher/bin/` |
| `dev:ffx` / `dev:ff13` / `dev:launcher` | `wails3 dev` de cada app (HMR da UI) |
| `build:server:ffx` / `build:server:ff13` | Binário modo server (HTTP, sem GUI) |
| `run:server:ffx` / `run:server:ff13` | Sobe o modo server (build DEV como dependência) |
| `bundle` | `build` + `scripts/bundle.ps1` → `dist/` |
| `release:dry` | Monta zips/hashes do FF13 sem publicar |
| `release:ffx` / `release:ff13` / `release:all` / `release:launcher` / `release:suite` | Publica release na tag `v<VERSION>` |

### Uso típico

```powershell
# Loop de dev da UI (o app escolhido, com backend Go):
wails3 task dev:ff13

# Conferir se o código Go ainda compila:
wails3 task compile

# Gerar os binários depois da mudança:
wails3 task build:ff13
wails3 task build            # os três apps + stage

# Distribuição completa:
wails3 task bundle
```

Para passar flags ao `wails3`, elas vão depois do nome da task, ex.:
`wails3 task build:ff13 GOOS=linux` (cross-compile, via `GOOS` do Taskfile do app).

### Tasks por app (`apps/<app>/Taskfile.yml`)

Geradas pelo `wails3 init`; a raiz só despacha. Se precisar rodar direto no app:

```powershell
task --dir apps/ff13 build        # ou: cd apps/ff13 && wails3 task build
task --dir apps/ff13 build:server
task --dir apps/ff13 run:server
task --dir apps/ff13 test:e2e     # e2e do catálogo de tags (tag de build `e2e`)
```

### Frontend (`apps/<app>/frontend`, `frontend/shared`)

O `wails3 build` já roda `npm install && npm run build` (Vite) do frontend. Para
gates e ajustes rápidos na UI, rode dentro da pasta do frontend:

```powershell
cd apps/ff13/frontend
npm run lint        # biome lint .
npm run check       # biome check . (lint + format + imports)
npm run test        # vitest run --coverage
npm run build       # vite build (usado pelo wails3 build)
```

O pacote local `@ff-resources/ui` (`frontend/shared`) é consumido via
`file:../../../frontend/shared`.

## Regras rápidas

- Rode tudo a partir da raiz (`F:\ff-resources`), a menos que o comando peça
  explicitamente a pasta do app/frontend.
- Não invente pipeline de build próprio: se falta uma etapa, **adicione uma task**
  no `Taskfile.yml` em vez de encadear comandos soltos.
- `go test ./...` ainda não roda limpo sem os fixtures (`testdata/ffx` e
  `apps/ff13/bin/data`); use `wails3 task compile` como gate mínimo.
- Commits em Conventional Commits em português, com escopo do app (`ff13`,
  `ffx`, `launcher`) ou área (`docs`, `chore`, `build`).
