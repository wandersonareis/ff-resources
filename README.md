# ff-resources

[![Release](https://img.shields.io/github/v/release/wandersonareis/ff-resources?label=release&color=2ea44f&logo=github)](https://github.com/wandersonareis/ff-resources/releases/latest)
[![License](https://img.shields.io/badge/license-GPL--3.0--only-2ea44f)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](go.mod)
[![Wails](https://img.shields.io/badge/Wails-v3.1-DF0000)](https://v3.wails.io)
[![Bun](https://img.shields.io/badge/Bun-1.4-000000?logo=bun&logoColor=white)](https://bun.sh)

**Editores de recursos para FINAL FANTASY X · X-2 HD Remaster e a trilogia
FINAL FANTASY XIII — com um launcher que reúne a suíte.**

Aplicativo de desktop em **Go + Wails v3** (WebView, sem Electron), com backend
Go compartilhado e UI em **React 19 + Vite + Tailwind 4**. Traduza, revise e
substitua textos e imagens dos jogos, navegue nos arquivos internos e importe
traduções em lote — tudo com integração direta à instalação do jogo.

## Download

A forma mais simples é baixar a suíte completa em
**[Releases](https://github.com/wandersonareis/ff-resources/releases/latest)**:

| Arquivo | Conteúdo |
|---|---|
| `ff-resources-suite.zip` | suíte Windows: launcher + `spira.exe` + `pulse.exe` + manifesto + capas |
| `spira-<versão>-portable-windows-amd64.zip` | só o editor do FFX |
| `pulse-<versão>-portable-windows-amd64.zip` | só o editor do FFXIII |
| `ff-resources-suite-linux-amd64.zip` | suíte Linux portátil: launcher + `spira` + `pulse` + manifesto |
| `ff-resources-suite-<versão>-linux-amd64.deb/.rpm` | suíte Linux instalável: launcher + `spira` + `pulse` |
| `spira-<versão>-linux-amd64.deb/.rpm/.AppImage` + `spira-<versão>-portable-linux-amd64.zip` | só o editor do FFX no Linux |
| `pulse-<versão>-linux-amd64.deb/.rpm/.AppImage` + `pulse-<versão>-portable-linux-amd64.zip` | só o editor do FFXIII no Linux |
| `SHA256SUMS` | hashes dos pacotes publicados |

Link fixo para a última suíte:
[`ff-resources-suite.zip`](https://github.com/wandersonareis/ff-resources/releases/latest/download/ff-resources-suite.zip)

> O **launcher só existe nos pacotes de suíte** (que trazem todos os apps):
> ele não é publicado solto no Windows nem no Linux. Os pacotes soltos
> (portáteis, `.deb`, `.rpm`) são apenas dos editores FFX/FFXIII; os
> **AppImage** são só por app, sem launcher e sem suíte.

> Os pacotes Windows (amd64) são portáteis: descompacte e execute. No Linux há
> pacotes `.deb`/`.rpm`, AppImage e portáteis; os editores se atualizam
> sozinhos a partir dos releases (no Linux, AppImage/portátil; `.deb`/`.rpm`
> pelo gerenciador de pacotes).

## Apps

| App | Executável | Jogos | O que faz |
|---|---|---|---|
| **Spira** | `spira.exe` | FFX, FFX-2, Eternal Calm, Last Mission | edita texto, imagens (`.imgb`) e arquivos `.vbf` |
| **Pulse** | `pulse.exe` | FFXIII, XIII-2, LR: FFXIII | edita texto (`.ztr`), imagens e o filelist da trilogia |
| **Launcher** | `launcher.exe` | — | escolhe a série e abre `spira.exe`/`pulse.exe` |

## Recursos

### Spira — FINAL FANTASY X · X-2

- Editor de texto com chips de tags, busca, catálogo de tags e proteção das
  tags do jogo; exportação/importação em **JSON, Strings, CSV, XLSX e PO**.
- Importação em lote de traduções por tipo de conteúdo, com pré-visualização
  e contagem de alterações.
- Imagens: extrair, importar DDS, replicar, excluir e resolver duplicatas,
  com preview e exportação em PNG/DDS.
- Arquivos `.vbf`: navegar em pastas e macro chunks, extrair seleções e editar
  texto/imagens internos.
- Detecção automática da instalação do jogo e atualização integrada.

### Pulse — trilogia FINAL FANTASY XIII

- Texto de `part1`/`part2`/`part3` no codec **ZTR**, com encoding por codepage
  do jogo e traduções lidas/gravadas em `mods/partN`.
- Imagens a partir do filelist (IMGB/GTEX), com variantes por áudio
  (`u`/`c` no part1 e part2, `a`/`v` no part3), exportação/importação de
  DDS e PNG e detecção de duplicatas.
- Importação em lote: detecta fontes em `mods/`, `mods/translated/` e
  `mods/exports/`, mostra o que será aplicado e permite incluir exportados.
- Busca no texto, catálogo de tags, exportação por formato e baseline
  opcional da instalação do jogo para o **Inserir**.

### Launcher

- Cards **FFX Series** e **FFXIII Series** com capas WebP, lidos de
  `manifest.json`.
- Abre `ffx/spira.exe` ou `ff13/pulse.exe` no build de produção.
- Ícone na bandeja, detecção de apps em execução (nomeada, via mutex/`flock`)
  e instância única nos três apps.

## Requisitos

Para usar: Windows com WebView2 (já incluso no Windows 10/11) e uma cópia
legítima dos jogos.

Para desenvolver:

- **Go 1.27+** (o Wails v3 exige 1.26+)
- **Wails v3 CLI** (`wails3`)
- **Bun ≥ 1.4** — único gerenciador do frontend
- **go-task** (`task`) — opcional; `wails3 task` executa o mesmo Taskfile
- Node.js apenas para `npx` e editores

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 doctor

winget install Task.Task          # ou: scoop install task
irm bun.sh/install.ps1 | iex      # Bun (Windows)
```

## Build

Todos os comandos rodam **a partir da raiz**. O binário de uso sai sempre do
`wails3 build` orquestrado pelo `Taskfile.yml` — `go build`, `tsc` e
`bun run build` servem apenas para checar erros.

```powershell
task install       # dependências dos frontends (Bun)

task dev:ff13      # app completo: backend Go + Vite com HMR (idem dev:ffx)
task dev:launcher  # launcher em dev (não abre os apps: conflito de porta)

task build:ffx     # só o editor do FFX   → apps/ffx/bin/spira.exe
task build:ff13    # só o editor do FFXIII → apps/ff13/bin/pulse.exe
task build         # FFX + FFXIII + launcher → apps/launcher/bin/
task bundle        # build + pacotes de distribuição em dist/
```

Sem o go-task instalado, troque `task` por `wails3 task`. Para cross-compile,
passe `GOOS`/`GOARCH` depois do nome da task:

```powershell
task build:ff13 GOOS=linux
```

> `task dev:launcher` mantém os cards desativados e não exige os builds dos
> jogos: `stage:launcher:dev` copia só o manifesto e as capas.

### Linux (Docker)

No Windows/macOS o build Linux usa a imagem `wails-cross` (Docker Desktop).
As saídas vão para `apps/<app>/bin/`:

```powershell
task --dir apps/ffx setup:docker   # uma vez: constrói a imagem wails-cross
task build:linux                   # ELF dos 3 apps: spira, pulse, launcher
task package:linux                 # pacotes soltos de spira/pulse + suítes com todos os apps
```

- Só `spira` e `pulse` geram AppImage (`spira-x86_64.AppImage`,
  `pulse-x86_64.AppImage`), sem launcher e sem suíte.
- O launcher **não é empacotado solto**: ele só vai nos pacotes de suíte
  (`ff-resources-suite-linux-amd64.zip`, `ff-resources-suite-<ver>-linux-amd64.deb/.rpm`,
  além de `ff-resources-suite.zip` no Windows), que trazem launcher + os dois apps.
- No Linux o executável instalado é read-only (`.deb`/AppImage), então dados
  e config vão para o home do usuário: FFX em
  `~/.local/share/ff-resources/ffx`; FF13 em
  `~/.local/share/ff-resources/ff13/data` e config em
  `~/.config/ff-resources/ff13` (respeitando `XDG_DATA_HOME`/
  `XDG_CONFIG_HOME`).
- Windows continua apenas portátil (zips com `.exe`), sem instalador.
- No Linux o auto-update funciona no AppImage e no binário portátil em pasta
  gravável do usuário; instalações `.deb`/`.rpm` são atualizadas pelo
  gerenciador de pacotes (o app avisa em “Procurar atualizações”).

## Estrutura

```
apps/ffx/            editor FFX / FFX-2        → spira.exe
apps/ff13/           editor da trilogia XIII   → pulse.exe
apps/launcher/       launcher da suíte         → launcher.exe

internal/families/ffx/     codecs, builders, service, appcore e perfis do FFX/X-2
internal/families/white/   FFXIII: serviço (texto, imagens, export, catálogo),
                           codecs filelist/ZTR/IMGB/WPD e títulos
internal/shared/           dto, artifact, hash, logging, progress, fsutil,
                           textlint e apppresence (não conhece jogos)
internal/platform/         janelas, updater, uilog, Steam e diálogos nativos

frontend/shared/     @ff-resources/ui: tema, GameApi e UI compartilhada
                     (React 19 + Vite + Tailwind 4)
scripts/             ff13import, release, bundle, stage e utilitários
testdata/            fixtures dos testes Go
docs/                arquitetura, changelog e processo de release
```

Os apps são `package main` dentro do módulo Go da raiz (`ffresources`); as
regras de dependência entre as camadas estão em
[docs/architecture.md](docs/architecture.md).

## Dados do FINAL FANTASY XIII

O Pulse trabalha com os dados já extraídos em `apps/ff13/bin/data/partN`
(originais) e `apps/ff13/bin/data/mods/partN` (traduções). Para montar essas
pastas a partir do jogo instalado e de um pacote de tradução (7z):

```powershell
go run ./scripts/ff13import -part part1 `
  -game "D:\Steam\steamapps\common\FINAL FANTASY XIII" `
  -data "F:\ff-resources\apps\ff13\bin\data\part1" `
  -mods "F:\ff-resources\apps\ff13\bin\data\mods\part1"
```

Repita com `-part part2` e `-part part3` conforme os jogos instalados.

## Verificações

```powershell
task compile                            # go build ./... (só erros)
task test                               # go test ./... (precisa dos fixtures)
task --dir apps/ff13 test:e2e           # e2e do catálogo de tags
task check:ff13                         # Biome + Oxlint + tsrs
task check:ffx                          # idem, FFX
task check:shared                       # idem, frontend/shared
task test:ff13                          # Vitest + coverage (idem ffx/shared)
```

`go test ./...` depende de `testdata/ffx` e do fixture em `apps/ff13/bin/data`;
sem eles, use `task compile` como gate mínimo. O passo a passo completo de
qualidade (Biome, Oxlint, tsrs, Vitest) está no [AGENTS.md](AGENTS.md).

## Documentação

- [docs/architecture.md](docs/architecture.md) — camadas, codecs e decisões.
- [docs/changelog.md](docs/changelog.md) — o que mudou e o que vem por aí.
- [docs/release.md](docs/release.md) — versões, zips, `SHA256SUMS` e updater.
- [AGENTS.md](AGENTS.md) — build com Task, Bun obrigatório e gates de qualidade.
- [frontend/shared/README.md](frontend/shared/README.md) — pacote `@ff-resources/ui`.

## Contribuindo

Commits seguem **Conventional Commits em português**, com escopo do app (`ff13`,
`ffx`, `launcher`) ou da área (`docs`, `chore`, `build`). Antes de abrir um PR,
rode `task check:ff13`, `task check:ffx` (ou `task check:shared`) e os testes
correspondentes. O frontend usa **Bun**; `npm`, `yarn`, `pnpm` e
`package-lock.json` são proibidos.

## ❤️ Apoie o projeto

Se o ff-resources te ajuda a traduzir, revisar e personalizar seus FINAL
FANTASY, considere apoiar o desenvolvimento. Cada contribuição — mensal ou
pontual — ajuda a manter os editores, os codecs e as traduções evoluindo.
Obrigado pelo carinho! 🎮✨

[![](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/wandersonareis)

## Licença

Distribuído sob a **GNU General Public License v3.0, sem cláusula de versão
posterior (GPL-3.0-only)**. Veja [LICENSE](LICENSE).

## Aviso legal

Projeto de fãs, sem vínculo com a Square Enix. FINAL FANTASY e todos os nomes
relacionados são marcas de seus respectivos proprietários. Nenhum asset
original de jogo é distribuído: é necessário possuir uma cópia legítima dos
jogos para utilizá-lo.
