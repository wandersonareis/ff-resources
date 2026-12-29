# Auto-update do Spira — contrato de release e build

> Guia de referência para quem for mexer no auto-update, publicar um release
> do Spira ou tocar no build. Os invariantes abaixo são o que o updater do
> Wails v3 (`pkg/updater`) exige — violar qualquer um deles quebra o update
> em runtime, não no build.

**Repositório:** `wandersonareis/ff-resources` · releases em
`https://github.com/wandersonareis/ff-resources/releases`
**Framework:** `github.com/wailsapp/wails/v3 v3.1.0` (`pkg/updater` presente —
não há dependência extra a instalar).

Este documento cobre apenas o app FFX (Spira). O updater é **por app**: o
mesmo repositório pode conter assets de outros aplicativos, e o Spira só
considera os assets com prefixo `spira-`.

---

## 1. Fluxo

```
check (API GitHub) ─► escolhe asset spira-* ─► download ─► SHA-256 vs SHA256SUMS ─► stage
     │                                                                              │
     └─ sem release nova: estado "Você está atualizado"                             ▼
                                                                          restart (binário)
                                                                 o PRÓPRIO spira.exe renasce
                                                                 como helper (WAILS_UPDATER_HELPER=1),
                                                                 troca o binário e relança
```

- **Não existe executável auxiliar separado**: `application.New()` chama
  `updater.HandleHelperMode()` antes de qualquer coisa. Se o processo nascer
  com `WAILS_UPDATER_HELPER=1`, ele troca o binário e sai **sem chegar no
  restante do `main`**.
- O helper é esperado por `HelperReadyTimeout` (30 s default) — se o app não
  sair nesse tempo (ex.: diálogo de "alterações não salvas" cancelado), a
  atualização **fica em stage** e pode ser aplicada depois.
- No **modo servidor** (`-tags server`) não há janela nativa: `Init` só
  registra as versões, `StartupCheck` é no-op e `CheckNow`/`Restart`
  devolvem o erro `"atualização automática indisponível no modo servidor"`.

## 2. Contrato dos assets de release

O release train publica os assets do Spira junto com `SHA256SUMS`. Para o
Spira, são considerados apenas os arquivos com prefixo `spira-`:

| Arquivo | Regra |
|---|---|
| `spira-<train>-portable-windows-amd64.zip` | zip com **UM ÚNICO entry de topo** = `spira.exe`; nome contém `windows` e `amd64` (o matcher casa por substring) |
| `spira-<train>-linux-amd64.deb` | pacote Debian; não se auto-atualiza (`ErrInstallUnsupported`) |
| `spira-<train>-linux-amd64.rpm` | pacote RPM; não se auto-atualiza (`ErrInstallUnsupported`) |
| `spira-<train>-linux-amd64.AppImage` | AppImage; atualiza usando `$APPIMAGE`/`$APPDIR` |
| `spira-<train>-portable-linux-amd64.zip` | portátil Linux; atualiza pelo fluxo de zip portátil |
| `SHA256SUMS` | linhas `<hex-digest><2 espaços><nome-do-asset>` (formato `sha256sum`, minúsculas); inclui os assets publicados |

Invariante por invariante:

1. **Um entry de topo só.** `maybeExtractInto` (`pkg/updater/extract.go`)
   rejeita archive com mais de uma entrada de topo → install falha. Não
   publique README/pasta junto do `spira.exe` no zip.
2. **`SHA256SUMS` é obrigatório.** O provider é configurado com
   `ChecksumAsset: "SHA256SUMS"`; sem o sidecar o `Check` falha
   (fail-closed). Publicar binários e checksum em momentos diferentes também
   derruba o install (o sidecar é buscado separado).
3. **Matcher pega o PRIMEIRO asset compatível.** Instaladores e checksums são
   pulados; o `Config` do Spira usa `AssetPrefix: "spira"`, então assets de
   outros apps do repositório não entram na escolha. Evite publicar dois
   candidatos `spira-*` compatíveis com a mesma plataforma/arquitetura.
4. **Tag = `v` + a versão do arquivo `VERSION` da raiz** (ex.: `v1.3.0` ↔
   `1.3.0`). O updater compara sem o `v`; divergência entre tag e
   `main.currentVersion` faz o app achar que está defasado (loop de update)
   ou que não há nada novo.
5. **Assets por plataforma** seguem `runtime.GOOS`/`GOARCH` do app rodando.
   No Linux, `linuxUpdateAsset` escolhe o AppImage quando o app roda de um
   AppImage (`runningFromAppImage`) e o zip portátil caso contrário; `.deb`
   e `.rpm` instalados em caminho sem escrita retornam
   `appupdater.ErrInstallUnsupported`.

## 3. Versão — duas fontes, injetadas por ldflags

| Arquivo | O que é | Uso |
|---|---|---|
| `VERSION` (raiz) | versão do **release train** (semver, monotônica) | tag do GitHub, nome dos assets e comparação do updater |
| `apps/ffx/VERSION` | versão **do app Spira** (semver própria) | exibição (`AppVersion`) |

O build injeta as duas:

```
-ldflags "-X main.currentVersion=<VERSION> -X main.appVersion=<apps/ffx/VERSION>"
```

- O updater compara a **tag** com `currentVersion` (train).
- `appupdater.CurrentVersion()` devolve o train; `appupdater.AppVersion()`
  devolve a versão do app; `appupdater.ReadyVersion()` devolve a versão em
  stage (vazia quando não há nada).
- Sem ldflags (`task dev:ffx`), `currentVersion` e `appVersion` valem
  `"dev"`: isso **desliga o check silencioso de startup** — em dev a janela
  de update nunca abre sozinha. O menu *Ajuda ▸ Procurar atualizações…*
  continua funcionando em dev (quando houver GUI).
- Versão atual: train `1.3.0` e app `1.3.0`.

## 4. Comandos

| Comando | O que faz |
|---|---|
| `task dev:ffx` | sobe o app em desenvolvimento (sem ldflags de release) |
| `task build:ffx` | gera `apps/ffx/bin/spira.exe` (build de uso) |
| `task release:ffx` | monta os assets do Spira, gera `SHA256SUMS` e publica o release via `scripts/release.ps1 -Apps ffx` |
| `task build:linux:ffx` | build Linux via Docker (`apps/ffx/bin/spira`) |
| `task package:linux:ffx` | gera pacotes Linux do Spira (`.deb`, `.rpm`, AppImage, portátil) |

Fluxo de release do Spira:

1. Atualize `VERSION` (train) e/ou `apps/ffx/VERSION` conforme o caso e
   commite. A tag precisa ser nova e maior que a última tag `v*`.
2. Rode `task release:ffx` (requer `gh auth status` ok). O script monta o zip
   portátil Windows (com `spira.exe`), os pacotes Linux versionados e o
   `SHA256SUMS`, e cria a tag `v<train>` com `gh release create`. Sem
   arquivo de notas, usa `--generate-notes`.
3. O changelog do app fica em [changelog.md](changelog.md).

`dist/` é apagado/reescrito a cada execução; o build precisa existir antes
do empacotamento (`spira.exe` / binário Linux).

## 5. Configuração do updater no app

Em `apps/ffx/main.go`, depois de `application.New` e antes do event loop:

```go
appupdater.Init(app, currentVersion, appVersion, appupdater.Config{
    Repository:  "wandersonareis/ff-resources",
    AssetPrefix: "spira",
    WindowTitle: "Atualização - FINAL FANTASY X | X-2 HD Remaster",
    Theme: func() string {
        return interactions.NewInteractionService().FFXAppConfig().GetTheme()
    },
})
```

- `Config{Repository, AssetPrefix, ChecksumAsset, WindowTitle, Theme}`:
  `ChecksumAsset` default é `"SHA256SUMS"`; `Theme` devolve o tema atual do
  app (`dark`/`light`, default `dark`) para a janela nativa de update, que
  é uma webview separada sem acesso ao `localStorage` do frontend.
- `appupdater.Init(app, version, appVersion, cfg)` configura o provider e
  injeta o estado de versão/tema.
- `appupdater.StartupCheck(app)` roda o check silencioso (~5 s depois) e só
  abre a janela se houver release mais nova. `appupdater.CheckNow()` abre a
  janela e roda o fluxo completo (check → download → verificação → stage).
  `appupdater.Restart()` aplica o que está em stage.
- `appupdater.CurrentTheme()`/`SetTheme(t)` espelham o tema do app (o
  `ConfigService` chama `SetTheme` ao carregar o config e ao alternar no
  frontend); `emitTheme` avisa a janela aberta.
- `appupdater.ReadyToApply()` informa se há atualização baixada e em stage
  (o `App.shouldQuit` usa para trocar o diálogo de saída).

## 6. Janela de atualização

Arquivo: `internal/platform/appupdater/window.html` — cópia adaptada do
template `pkg/updater/assets/window.html` (MIT) com textos em pt-BR e tokens
de cor do tema do app (claro/escuro via `CurrentTheme`/`SetTheme`).

> **Contrato — não mexer:** `data-state` no `<main>`, todos os `id` dos
> elementos, o JS inteiro (`setState`, `renderMarkdown`, `announce()`), os
> `Events.On("wails:updater:…")` e os `Events.Emit("wails:updater:user:…")`.
> Mover/renomear qualquer um desses faz os botões virarem mudo ou a janela
> travar no primeiro estado. Texto e CSS são livres.

- O renderer de notas é um **subconjunto** de Markdown: parágrafos, negrito,
  itálico, `code`, fences, listas, tabelas GFM e headings (até h3). **Sem
  imagens** — release notes com imagem aparecem como texto literal.
- Título/chrome: `WindowTitle` do `Config` (não no HTML).

## 7. Eventos (para UI própria)

Publicados no **bus do app** (`app.Event`) — o frontend da janela principal
recebe todos (é como o banner em
`apps/ffx/frontend/src/components/update-banner.tsx` acorda). Payloads em
`pkg/updater/types.go`.

| Evento | Payload | Campos |
|---|---|---|
| `wails:updater:check-started` | — | |
| `wails:updater:update-available` | `Release` | `version`, `notes`, `artifact{filename,size,…}`, `publishedAt` |
| `wails:updater:no-update` | — | |
| `wails:updater:download-started` | `Release` | |
| `wails:updater:download-progress` | `Progress` | `written`, `total`, `rate`, `provider` |
| `wails:updater:download-complete` | `Release` | |
| `wails:updater:verifying` | — | |
| `wails:updater:installing` | — | |
| `wails:updater:update-ready` | `Release` | install em stage, falta reiniciar |
| `wails:updater:error` | `ErrorInfo` | `stage` ∈ `check\|download\|verify\|install`, `message` |
| `wails:updater:meta` | `Meta` | `currentVersion`, `skippedVersion` |
| `wails:updater:window:ready` | — | janela de update terminou de carregar |

Ações do usuário (emitidas pela janela; **não** emitir de outro lugar sem
abrir a janela antes): `wails:updater:user:{install,skip,remind,cancel,restart}`.

No frontend use `import { Events, Updater } from "@wailsio/runtime"` e as
constantes (`Updater.Events.UpdateAvailable`…) — o literal **tem o prefixo
`wails:`**.

## 8. Onde vive o código

| Arquivo | Papel |
|---|---|
| `internal/platform/appupdater/version.go` | estado (`CurrentVersion`, `AppVersion`, `ReadyVersion`, `ReadyToApply`, `CurrentTheme`, `SetTheme`, `ErrInstallUnsupported`, `checksumAsset`) |
| `internal/platform/appupdater/config.go` | `Config{Repository, AssetPrefix, ChecksumAsset, WindowTitle, Theme}` |
| `internal/platform/appupdater/appupdater.go` | `//go:build !server` — `Init`, `StartupCheck`, `CheckNow`, `Restart`, seletor de assets, `linuxUpdateAsset`/`runningFromAppImage` |
| `internal/platform/appupdater/appupdater_stub.go` | `//go:build server` — no-ops; `CheckNow`/`Restart` devolvem `errNoGUI` |
| `internal/platform/appupdater/window.html` | janela de update pt-BR (embed) |
| `internal/platform/appupdater/install_support_linux.go` | suporte a instalação Linux (AppImage/portátil; `.deb`/`.rpm` → `ErrInstallUnsupported`) |
| `apps/ffx/main.go` | `currentVersion`/`appVersion` (ldflags) + `appupdater.Init` + `appupdater.StartupCheck` |
| `apps/ffx/backend/menu` | item *Ajuda ▸ Procurar atualizações.* → `appupdater.CheckNow()` |
| `apps/ffx/backend/service/update.go` | `UpdateService` (`CheckNow`, `Restart`, `CurrentVersion`, `AppVersion`) |
| `apps/ffx/backend/service/app.go` | `ShouldQuit`/`confirmUpdateRestart` com diálogo de atualização em stage |
| `apps/ffx/frontend/src/components/update-banner.tsx` | banner de estado no frontend |
| `scripts/release.ps1` + `Taskfile.yml` | versão train/app, montagem de assets e release |
| `VERSION` / `apps/ffx/VERSION` | versão do release train / versão do app |

### Integração com a saída (cuidado)

`App.shouldQuit` roda **durante** o `Restart` do updater (`Restart → Quit`).
Com edições não salvas, ele troca o diálogo normal por
`confirmUpdateRestart` — três saídas: *Salvar e reiniciar* (SaveRequested →
frontend salva → segunda passada libera), *Descartar e reiniciar*,
*Cancelar* (aborta o restart; a atualização **continua em stage**).

Ao mexer no `shouldQuit`, mantenha: **se `appupdater.ReadyToApply()` for
true, o restart não pode morrer num diálogo que o usuário não entende.**

## 9. Limitações conhecidas (não são bugs)

- **Só o executável é trocado.** Tudo que é `go:embed` (`frontend/out`,
  tabelas) atualiza junto; arquivo solto em `data/`/`config/` **não** viaja
  na release (o zip tem só o exe) — mantenha o app autocontido.
- **Windows sem Authenticode** → SmartScreen no exe novo (é preciso
  certificado de assinatura).
- **Sem assinatura Ed25519**: `updater.Config.PublicKey` vazio = apenas
  SHA-256. Serviria de chave pública embutida + `PublicKey` no `Init`.
- **Sem CI**: release é manual pela task. Sem `CheckInterval` (só o check de
  startup de 1 vez + menu).
- **`.deb`/`.rpm` não se auto-atualizam** (`ErrInstallUnsupported`); use o
  pacote/AppImage/portátil para atualizar.
- **Modo servidor** não atualiza (stub) — sem janela nativa.

## 10. Checklist antes de fechar uma mudança

- [ ] `task compile` e o build com `-tags server` passam.
- [ ] Testes Go relevantes verdes (`go test ./internal/platform/appupdater/...`).
- [ ] Trocou a versão? `VERSION` (train) e/ou `apps/ffx/VERSION` atualizados.
- [ ] Mexeu no `window.html`? `data-state`, `id`s e o JS intactos; só texto/CSS.
- [ ] Mexeu em evento? Constantes Go **e** uso no banner seguem o literal
      `wails:updater:*`.
- [ ] Publicou release? Zip do Spira com **um** entry de topo (`spira.exe`) +
      `SHA256SUMS` juntos, assets `spira-<train>-*`, tag = `v` + `VERSION`.
- [ ] Mudou o fluxo de saída? `shouldQuit` continua tratando `ReadyToApply`.
