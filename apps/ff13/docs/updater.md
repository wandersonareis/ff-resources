# Auto-update do Pulse — contrato de release e build

> Guia de referência para quem for mexer no auto-update, publicar um release
> do Pulse ou tocar no build. Os invariantes abaixo são o que o updater do
> Wails v3 (`pkg/updater`) exige — violar qualquer um deles quebra o update
> em runtime, não no build.

**Repositório:** `wandersonareis/ff-resources` — releases em
`https://github.com/wandersonareis/ff-resources/releases`
**Framework:** `github.com/wailsapp/wails/v3 v3.1.0` (`pkg/updater` presente —
não há dependência extra a instalar).

Este documento cobre apenas o app FF13 (Pulse). O updater é **por app**: o
mesmo repositório contém assets de outros aplicativos (Spira, launcher, suíte),
e o Pulse só considera os assets com prefixo `pulse-`.

---

## 1. Fluxo

```
check (API GitHub) → escolhe asset pulse-* → download → SHA-256 vs SHA256SUMS → stage
     │                                                                                  │
     └─ sem release nova: estado "Você está atualizado"                                 │
                                                                               restart (binário)
                                                                         o PRÓPRIO pulse.exe renasce como
                                                                         helper (WAILS_UPDATER_HELPER=1),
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
  registra as versões, `StartupCheck` é no-op e `CheckNow`/`Restart` devolvem
  `"atualização automática indisponível no modo servidor"`.
- No **startup** (`main.go`): `appupdater.StartupCheck(app)` roda em goroutine
  ~5 s após abrir, com timeout de check de 30 s; se houver release mais nova,
  abre a janela nativa e roda `CheckAndInstall`. Em release de dev
  (`currentVersion == "dev"`) o check de startup é desligado; o menu
  *Ajuda → Procurar atualizações…* continua funcionando.
- No **Linux**, `installSupportIssue` testa a escrita na pasta do executável
  antes de checar: instalação `.deb`/`.rpm` em `/usr/local/bin` (sem escrita)
  desliga o check de startup e o menu mostra o aviso `ErrInstallUnsupported`
  ("atualização indisponível nesta instalação; use o AppImage ou um binário
  portátil em pasta do usuário"). AppImage (detectado por `$APPIMAGE`+`$APPDIR`)
  e zip portátil em pasta gravável atualizam normalmente.

## 2. Contrato dos assets de release

O release train publica os assets do Pulse junto com `SHA256SUMS`. Para o
Pulse, só são considerados os arquivos com prefixo `pulse-`:

| Arquivo | Regra |
|---|---|
| `pulse-<train>-portable-windows-amd64.zip` | zip com **UM ÚNICO entry de topo** = `pulse.exe`; nome contém `windows` e `amd64` (o matcher casa por substring) |
| `pulse-<train>-linux-amd64.deb` | pacote Debian; não se auto-atualiza (`ErrInstallUnsupported`) |
| `pulse-<train>-linux-amd64.rpm` | pacote RPM; não se auto-atualiza (`ErrInstallUnsupported`) |
| `pulse-<train>-linux-amd64.AppImage` | AppImage; atualiza usando `$APPIMAGE`/`$APPDIR` |
| `pulse-<train>-portable-linux-amd64.zip` | portátil Linux (zip de entrada única `pulse`, modo 0755); atualiza pelo fluxo de zip portátil |
| `SHA256SUMS` | linhas `<hex-digest><2 espaços><nome-do-asset>` (formato `sha256sum`, minúsculas); inclui os assets publicados |

O release do Pulse também publica os pacotes de **suíte** Linux
(`ff-resources-suite-<train>-linux-amd64.deb`/`.rpm` e
`ff-resources-suite-linux-amd64.zip` com launcher + spira + pulse); esses
assets NÃO têm o prefixo `pulse-` e são ignorados pelo updater do Pulse
(assim como `spira-*`).

Invariante por invariante:

1. **Um entry de topo só.** `maybeExtractInto` (`pkg/updater/extract.go`)
   rejeita archive com mais de uma entrada de topo → install falha. Não
   publique README/pasta junto do `pulse.exe`/`pulse` no zip.
2. **`SHA256SUMS` é obrigatório.** O provider é configurado com
   `ChecksumAsset: "SHA256SUMS"`; sem o sidecar o `Check` falha
   (fail-closed). Publicar binários e checksum em momentos diferentes também
   derruba o install (o sidecar é buscado separado).
3. **Matcher pega o PRIMEIRO asset compatível.** O `Config` do Pulse usa
   `AssetPrefix: "pulse"` (`prefixAssetMatcher`): exige o prefixo `pulse-` e
   contém o OS/arch correntes (`windows`, `amd64`/`x64`); no Linux ele ignora
   `.deb`/`.rpm`/`.pkg.tar.zst`/`.apk` e aceita `.AppImage` quando roda de
   AppImage ou `.zip`/`.tar.gz`/`.tgz` nos demais casos. Assets de outros apps
   do repositório não entram na escolha. Evite publicar dois candidatos
   `pulse-*` compatíveis com a mesma plataforma/arquitetura.
4. **Tag = `v` + a versão do arquivo `VERSION` da raiz** (ex.: `v1.3.0` ↔
   `1.3.0`). O updater compara sem o `v`; divergência entre tag e
   `main.currentVersion` faz o app achar que está defasado (loop de update) ou
   que não há nada novo.
5. **Assets por plataforma** seguem `runtime.GOOS`/`GOARCH` do app rodando.
   No Linux, `linuxUpdateAsset` escolhe o AppImage quando o app roda de um
   AppImage (`runningFromAppImage`) e o zip portátil caso contrário; `.deb` e
   `.rpm` instalados em caminho sem escrita retornam
   `appupdater.ErrInstallUnsupported`.
6. **Release sem asset compatível** é tratado como "sem atualização"
   (`noAssetIsUpToDate`): releases mistos que só publicaram o outro app não
   acusam update falso no Pulse.

## 3. Versão — duas fontes, injetadas por ldflags

| Arquivo | O que é | Uso |
|---|---|---|
| `VERSION` (raiz) | versão do **release train** (semver, monotônica) | tag do GitHub, nome dos assets e comparação do updater |
| `apps/ff13/VERSION` | versão **do app Pulse** (semver própria) | exibição (`AppVersion`) e ficha Sobre |

O build de release injeta as duas (tasks Windows/Linux/macOS do app):

```
-ldflags "-X main.currentVersion=<VERSION> -X main.appVersion=<apps/ff13/VERSION>"
```

- O updater compara a **tag** com `currentVersion` (train).
- `appupdater.CurrentVersion()` devolve o train; `appupdater.AppVersion()`
  devolve a versão do app; `appupdater.ReadyVersion()` devolve a versão em
  stage (vazia quando não há nada).
- Sem ldflags (`task dev:ff13`), `currentVersion` e `appVersion` valem
  `"dev"`: isso **desliga o check silencioso de startup** — em dev a janela de
  update nunca abre sozinha. O menu *Ajuda → Procurar atualizações…* continua
  funcionando em dev (quando houver GUI).
- Versão atual: train `1.3.0` e app `1.3.0`.

## 4. Comandos

| Comando | O que faz |
|---|---|
| `task dev:ff13` | sobe o app em desenvolvimento (sem ldflags de release) |
| `task build:ff13` | gera `apps/ff13/bin/pulse.exe` (build de uso) |
| `task release:ff13` | monta os assets do Pulse, gera `SHA256SUMS` e publica o release + suíte via `scripts/release.ps1 -Apps ff13` |
| `task build:linux:ff13` | build Linux via Docker (`apps/ff13/bin/pulse`) |
| `task package:linux:ff13` | gera pacotes Linux do Pulse (`.deb`, `.rpm`, AppImage, portátil) em `apps/ff13/bin/` |
| `task release:dry` | monta os zips/hashes sem publicar (`release.ps1 -Apps ff13 -DryRun -SkipBuild`) |

Fluxo de release do Pulse:

1. Atualize `VERSION` (train) e/ou `apps/ff13/VERSION` conforme o caso e
   commite. A tag precisa ser nova e maior que a última tag `v*`.
2. Rode `task build:ff13` (e `task package:linux:ff13` se for publicar os
   assets Linux).
3. Rode `task release:ff13` (requer `gh auth status` ok). O script (`scripts/release.ps1`):
   - monta `dist/<train>/pulse-<train>-portable-windows-amd64.zip` com
     `pulse.exe` de `apps/ff13/bin/`;
   - monta `pulse-<train>-linux-amd64.deb`, `.rpm`, `.AppImage` e
     `pulse-<train>-portable-linux-amd64.zip` a partir de `apps/ff13/bin/`
     (exige `task package:linux:ff13` antes);
   - monta os pacotes de suíte Linux via `package:linux:suite:pack`;
   - gera `SHA256SUMS` com todos os assets publicados e cria a tag
     `v<train>` com `gh release create` (sem arquivo de notas, usa
     `--generate-notes`).
4. O changelog do app fica em [changelog.md](changelog.md).

`dist/` é apagado/reescrito a cada execução; o build precisa existir antes do
empacotamento (`pulse.exe` / binário Linux).

## 5. Configuração do updater no app

Em `apps/ff13/main.go`, depois de `application.New` e antes de `app.Run()`:

```go
appupdater.Init(app, currentVersion, appVersion, appupdater.Config{
    Repository:  "wandersonareis/ff-resources",
    AssetPrefix: "pulse",
    WindowTitle: "Atualização — FINAL FANTASY XIII Trilogy",
})
```

- `Config{Repository, AssetPrefix, ChecksumAsset, WindowTitle, Theme}`:
  `ChecksumAsset` default é `"SHA256SUMS"`; `Theme` devolve o tema atual do
  app (`dark`/`light`, default `dark`) para a janela nativa de update. **O
  Pulse não passa `Theme`** (o `ConfigService.SetTheme` do FF13 é no-op e o
  tema do FF13 é só do frontend em `localStorage`), então a janela de update
  usa o HTML com o tema `dark` padrão (`appupdater.CurrentTheme()` → `"dark"`).
  Se um dia o FF13 passar a sincronizar tema, basta preencher `Theme` aqui (o
  `config.go` já suporta).
- `appupdater.Init(app, version, appVersion, cfg)` configura o provider e
  injeta o estado de versão/tema.
- `appupdater.StartupCheck(app)` roda o check silencioso (~5 s depois) e só
  abre a janela se houver release mais nova; `appupdater.CheckNow()` abre a
  janela e roda o fluxo completo (check → download → verificação → stage);
  `appupdater.Restart()` aplica o que está em stage.
- O frontend acessa as ações pelo `UpdateService` do backend FF13
  (`apps/ff13/backend/service/update.go`), exposto nos bindings:
  `CheckNow`, `Restart`, `CurrentVersion`, `AppVersion` (o adaptador
  `updateservice.ts` reexporta `CheckNow`/`CurrentVersion`/`Restart`; o banner
  de atualização usa esses bindings).
- O **menu nativo** chama `appupdater.CheckNow()` diretamente
  (`apps/ff13/backend/menu/help.go`, item *Ajuda → Procurar atualizações…*);
  o **Sobre** mostra `AppVersion()` e `CurrentVersion()` em diálogo nativo
  (o FF13 não tem a janela HTML Sobre do FFX).
- No fechamento do app, o FF13 usa o fluxo `SaveRequested`/`QuitRequested`
  do frontend (rascunhos salvos/descartados antes de `Quit()`), não um
  `App.shouldQuit` próprio com diálogo nativo de update; o estágio do updater
  é aplicado pelo `Restart()`/banner.

## 6. Janela de atualização

Arquivo: `internal/platform/appupdater/window.html` — cópia adaptada do
template `pkg/updater/assets/window.html` (MIT) com textos em pt-BR e tokens
de cor do tema do app (claro/escuro via `CurrentTheme`/`SetTheme`). É a janela
comum aos dois apps; o título vem de `Config.WindowTitle` (`Atualização —
FINAL FANTASY XIII Trilogy`).

> **Contrato — não mexer:** `data-state` no `<main>`, todos os `id` dos
> elementos, o JS inteiro (`setState`, `renderMarkdown`, `announce()`), os
> `Events.On("wails:updater:*")` e os `Events.Emit("wails:updater:user:*")`.
> Mover/renomear qualquer um desses faz os botões virarem mudo ou a janela
> travar no primeiro estado. Texto e CSS são livres.

- O renderer de notas é um **subconjunto** de Markdown: parágrafos, negrito,
  itálico, `code`, fences, listas, tabelas GFM e headings (até h3). **Sem
  imagens** — release notes com imagem aparecem como texto literal.
- Título/chrome: `WindowTitle` do `Config` (não no HTML).
- A janela de update não recebe o menu nativo (o hook
  `appwindows.InstallMenuOnlyOnMain` remove o menu de toda janela fora da
  principal, inclusive a do updater no Linux).

## 7. Eventos (para UI própria)

Publicados no **bus do app** (`app.Event`) — o frontend da janela principal
recebe todos (é como o banner em
`apps/ff13/frontend/src/components/update-banner.tsx` acorda). Payloads em
`pkg/updater/types.go`.

| Evento | Payload | Campos |
|---|---|---|
| `wails:updater:check-started` | - | |
| `wails:updater:update-available` | `Release` | `version`, `notes`, `artifact{filename,size,…}`, `publishedAt` |
| `wails:updater:no-update` | - | |
| `wails:updater:download-started` | `Release` | |
| `wails:updater:download-progress` | `Progress` | `written`, `total`, `rate`, `provider` |
| `wails:updater:download-complete` | `Release` | |
| `wails:updater:verifying` | - | |
| `wails:updater:installing` | - | |
| `wails:updater:update-ready` | `Release` | install em stage, falta reiniciar |
| `wails:updater:error` | `ErrorInfo` | `stage` → `check\|download\|verify\|install`, `message` |
| `wails:updater:meta` | `Meta` | `currentVersion`, `skippedVersion` |
| `wails:updater:window:ready` | - | janela de update terminou de carregar |

Ações do usuário (emitidas pela janela; **não** emitir de outro lugar sem
abrir a janela antes): `wails:updater:user:{install,skip,remind,cancel,restart}`.

No frontend use `import { Events, Updater } from "@wailsio/runtime"` e as
constantes (`Updater.Events.UpdateAvailable`) — o literal **tem o prefixo
`wails:`**. O banner do Pulse usa strings literais `wails:updater:*` no
`useWailsEvent` (o mesmo listener do FFX).

### Banner de atualização do Pulse

`UpdateBanner` fica no canto inferior direito, acima da `StatusBar`, e só
existe quando algum evento `wails:updater:*` o acorda (em modo servidor o
updater é stub e nenhum evento chega; nada pisca no boot). Fases: `available`
(`Atualização disponível` com versão atual → nova, tamanho e botões `Ver
detalhes`/`Depois`), `working` (rótulos por sub-etapa `Verificando
atualizações.`/`Baixando atualização.`/`Verificando a integridade.`/
`Preparando a nova versão.`, barra de progresso no download), `ready`
(`Atualização pronta` + `Reiniciar agora`), `hidden`. Erro emite toast
`Atualização falhou: ...`.

## 8. Onde vive o código

| Arquivo | Papel |
|---|---|
| `internal/platform/appupdater/version.go` | estado (`CurrentVersion`, `AppVersion`, `ReadyVersion`, `ReadyToApply`, `CurrentTheme`, `SetTheme`, `ErrInstallUnsupported`, `checksumAsset`) |
| `internal/platform/appupdater/config.go` | `Config{Repository, AssetPrefix, ChecksumAsset, WindowTitle, Theme}` |
| `internal/platform/appupdater/appupdater.go` | `//go:build !server` — `Init`, `StartupCheck`, `CheckNow`, `Restart`, matcher `prefixAssetMatcher`, `linuxUpdateAsset`/`runningFromAppImage`, `noAssetIsUpToDate` |
| `internal/platform/appupdater/appupdater_stub.go` | `//go:build server` — no-ops; `CheckNow`/`Restart` devolvem `errNoGUI` |
| `internal/platform/appupdater/window.html` | janela de update pt-BR (embed) |
| `internal/platform/appupdater/install_support_linux.go` | suporte a instalação Linux (AppImage/portátil; `.deb`/`.rpm` sem escrita → `ErrInstallUnsupported`) |
| `apps/ff13/main.go` | `currentVersion`/`appVersion` (ldflags) + `appupdater.Init` (AssetPrefix `pulse`) + `appupdater.StartupCheck` |
| `apps/ff13/backend/menu/help.go` | *Ajuda → Sobre* (diálogo nativo) e *Procurar atualizações…* → `appupdater.CheckNow()` |
| `apps/ff13/backend/service/update.go` | `UpdateService` (`CheckNow`, `Restart`, `CurrentVersion`, `AppVersion`) |
| `apps/ff13/frontend/src/components/update-banner.tsx` | banner de estado no frontend |
| `apps/ff13/frontend/src/lib/ffx/update-banner-state.ts` | reducer puro do banner (compartilhado em `@ff-resources/ui`) |
| `scripts/release.ps1` + `Taskfile.yml` + `apps/ff13/Taskfile.yml` | versão train/app, montagem de assets `pulse-*`, suíte Linux, `SHA256SUMS` e release |
| `VERSION` / `apps/ff13/VERSION` | versão do release train / versão do app (1.3.0) |

## 9. Limitações conhecidas (não são bugs)

- **Só o executável é trocado.** Tudo que é `go:embed` (`frontend/out`,
  tabelas) atualiza junto; arquivo solto em `data/`/`config/` **não** viaja na
  release (o zip tem só o executável) — mantenha o app autocontido.
- **Windows sem Authenticode** → SmartScreen no exe novo (é preciso
  certificado de assinatura).
- **Sem assinatura Ed25519**: `updater.Config.PublicKey` vazio = apenas
  SHA-256. Serviria de chave pública embutida + `PublicKey` no `Init`.
- **Sem CI**: release é manual pela task. Sem `CheckInterval` (só o check de
  startup de uma vez + menu).
- **`.deb`/`.rpm` não se auto-atualizam** (`ErrInstallUnsupported`); use o
  pacote/AppImage/portátil para atualizar. O launcher não é publicado solto
  e não faz auto-update; a suíte é instalada/atualizada à parte.
- **Modo servidor** não atualiza (stub) — sem janela nativa.
- **Tema da janela de update**: o FF13 não sincroniza o tema do frontend com
  o updater; a janela usa o tema escuro padrão.

## 10. Checklist antes de fechar uma mudança

- [ ] `task compile` e o build com `-tags server` passam.
- [ ] Testes Go relevantes verdes (`go test ./internal/platform/appupdater/...`).
- [ ] Trocou a versão? `VERSION` (train) e/ou `apps/ff13/VERSION` atualizados.
- [ ] Mexeu no `window.html`? `data-state`, `id`s e o JS intactos; só texto/CSS.
- [ ] Mexeu em evento? Constantes Go **e** uso no banner seguem o literal
      `wails:updater:*`.
- [ ] Publicou release? Zip do Pulse com **um** entry de topo (`pulse.exe`) +
      `SHA256SUMS` juntos, assets `pulse-<train>-*`, tag = `v` + `VERSION`.
- [ ] Assets Linux gerados por `task package:linux:ff13` antes do
      `task release:ff13`.
