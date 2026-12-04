# ff-resources

Suíte de editores de recursos de FINAL FANTASY em **Go + Wails v3**, migrada do
projeto `F:\ffxWails\FFX_Resources` (usado apenas como referência — **não foi
alterado**). Um módulo Go raiz (`ffresources`), três apps Wails e código
compartilhado em `internal/`.

Plano completo: `C:\Users\wande\.opencode\plan\ff-resources-ffx-ff13-launcher.md`.
Decisões de migração e status: `docs/architecture.md`.

## Apps

| App | Pasta | Estado |
|---|---|---|
| **ffx** | `apps/ffx` | backend + UI migrados; frontend **Vite + React puro**; `wails3 build` verde |
| **ff13** | `apps/ff13` | UI copiada do FFX em **Vite + React puro** + codecs White + texto `data/partN`/`mods/partN`; **compilado** |
| **launcher** | `apps/launcher` | UI própria (**FFX Series** / **FFXIII Series**) com capas AVIF; abre `spira.exe`/`pulse.exe` no build de produção; **compilado** |

## Estrutura

```
internal/shared/      dto, artifact, hash, family, launcher, logging, progress   (não conhece jogos)
internal/families/ffx  codecs, builders, service, appcore, profile               (FFX/X-2)
internal/families/white family, titles/ff13 (part1/2/3), codecs (filelist/ZTR/IMGB/WPD)
internal/platform/    menus, janelas, updater, uilog
apps/ffx | apps/ff13 | apps/launcher   (package main + bindings Wails)
apps/ffx/frontend/    UI do FFX em Vite + React puro (out/ gerado pelo Vite)
apps/ff13/frontend/   UI copiada do FFX (Vite + React puro) + adaptador ffxresources
scripts/ff13import/   originais -> bin/data/partN; 7z -> bin/data/mods/partN
apps/ff13/bin/data/partN       originais extraídos do filelist/white bin
apps/ff13/bin/data/mods/partN  traduções do 7z normalizadas para o caminho interno
frontend/shared/      pacote local @ff-resources/ui: tema, GameApi, primitivas UI e editor
assets/               capas AVIF do launcher, ícones
testdata/ffx/         fixtures Go do FFX (a trazer manualmente)
```

## Build

Todos os comandos abaixo rodam **a partir da raiz**. O `Taskfile.yml` despacha
para cada app — e como `wails3 task` embute o runner de tasks, funciona sem
instalar o go-task (com o `task` instalado, troque `wails3 task` por `task`):

```powershell
# Gate rápido (compila tudo, sem UI):
go build ./...

# Build dos três apps, já deixando ffx/ff13 acessíveis na distribuição do launcher:
wails3 task build

# Um app só (saídas: spira.exe, pulse.exe, launcher.exe):
wails3 task build:ffx
wails3 task build:ff13
# build:launcher builda FFX + FF13, compila o launcher e stageia os apps em bin/:
wails3 task build:launcher

# Só o stage (copia spira/pulse + manifest.json + assets/ para apps/launcher/bin/):
wails3 task stage:launcher

# Dev — `wails3 dev` não tem -dir, então cada task entra na pasta do app.
# O launcher em dev não abre os apps (conflito de porta do Wails) e não exige
# os builds dos jogos; stage:launcher:dev copia só manifest + assets:
wails3 task dev:ffx
wails3 task dev:ff13
wails3 task dev:launcher

# Pacote de distribuição: dist/ com launcher + spira + pulse + manifest + assets
wails3 task bundle
```

Nomes de distribuição (definidos em `manifest.json`): o FFX é **`spira.exe`** e
o FF13 é **`pulse.exe`** — o launcher lê o `manifest.json` ao lado do
executável e abre `ffx/spira.exe` ou `ff13/pulse.exe`.

# Importar dados FF13 (7z -> mods/partN; filelist -> data/partN):
go run ./scripts/ff13import -part part1 ^
  -game "D:\Steam\steamapps\common\FINAL FANTASY XIII" ^
  -data "F:\ff-resources\apps\ff13\bin\data\part1" ^
  -mods "F:\ff-resources\apps\ff13\bin\data\mods\part1"
```

## Notas

- Os `build/` de `ff13` e `launcher` são **gerados por wails3 init**; nada foi
  copiado do `build/` do projeto antigo. A UI do launcher, porém, é própria
  (cards FFX/FFXIII, capas AVIF e abertura de `spira.exe`/`pulse.exe`).
- A UI do FFX foi migrada de Next.js para **Vite + React puro**
  (`apps/ffx/frontend`), com o pacote local `frontend/shared`
  (`@ff-resources/ui`) para tema/GameApi. Os bindings do FFX são gerados como
  classes (`-ts`, sem `-i`) para manter a API `createFrom` da UI antiga.
- A UI do FF13 é a UI do FFX copiada (Vite + React puro), com adaptador em
  `apps/ff13/frontend/src/adapters/ffxresources` e bindings gerados em
  `apps/ff13/frontend/bindings`. O texto lê `data/partN` e `mods/partN`.
- Arquivos `system` usam o mesmo codec ZTR padrão; a preservação de IDs e da
  ordem das linhas é coberta por teste de round-trip com o fixture real de
  `txtres/resident/system`.
- Testes Go dependem de `testdata/ffx` e do fixture de dados de jogo; até serem
  adicionados, `go test ./...` não roda limpo (compilação via `go build` já passa).

## Licenca

Este projeto e distribuido sob a GNU General Public License v3.0, sem clausula de versao posterior (GPL-3.0-only). Veja o arquivo [LICENSE](LICENSE).

