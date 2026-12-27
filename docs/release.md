# Release e auto-update (ff-resources)

O monorepo publica **um release por lote** no repositório
`wandersonareis/ff-resources` (público). Cada app se atualiza sozinho; um
release pode conter só os apps que mudaram.

## Duas versões

| Arquivo | O que é | Usado por |
|---|---|---|
| `VERSION` (raiz) | versão do **release train** (semver, monotônica) | tag do GitHub e comparação do updater |
| `apps/<app>/VERSION` | versão **do app** (semver própria) | exibição (`AppVersion`) |

O build injeta as duas:

```
-ldflags "-X main.currentVersion=<VERSION> -X main.appVersion=<apps/app/VERSION>"
```

- O updater compara a **tag** com `currentVersion` (train).
- `CurrentVersion()` devolve o train; `AppVersion()` devolve a versão do app.
- Um app que não entra no release mantém o train/versão anteriores; quando
  volta a entrar, pula direto para o train atual (ex.: 1.0.0 → 2.7.0 no
  train, 1.0.0 → 1.1.0 na versão do app).

## Artefatos de um release

Um zip por app incluído + a suite + os hashes:

```
spira-<train>-portable-windows-amd64.zip     # FFX (spira.exe)
pulse-<train>-portable-windows-amd64.zip     # FF13 (pulse.exe)
launcher-<train>-portable-windows-amd64.zip  # launcher
ff-resources-suite.zip                       # launcher + apps + manifest + assets

spira-<train>-linux-amd64.deb                # FFX (Docker, Linux x86_64)
spira-<train>-linux-amd64.rpm                # FFX
spira-<train>-linux-amd64.AppImage           # FFX (só ffx/ff13)
spira-<train>-portable-linux-amd64.zip       # FFX (binário único; auto-update)
pulse-<train>-...                            # FF13 (mesmos formatos Linux)
launcher-<train>-linux-amd64.deb/.rpm        # launcher (sem AppImage)
launcher-<train>-portable-linux-amd64.zip    # launcher

SHA256SUMS                                   # hash de todos os assets publicados
```

- O updater de cada app só aceita o próprio prefixo (`spira-`, `pulse-`,
  `launcher-`). A suite não tem prefixo e é ignorada pelo updater.
- Release sem o asset do app = “sem atualização” para aquele app.
- Os assets Linux são gerados por padrão no `scripts/release.ps1` (build
  Docker `package:linux:<app>`); `-SkipLinux` omite, `-SkipBuild` reaproveita
  os binários/pacotes já existentes em `apps/<app>/bin`.
- Link fixo para quem ainda não tem nada:
  `https://github.com/wandersonareis/ff-resources/releases/latest/download/ff-resources-suite.zip`

## Fluxo

1. Defina o lote (apps que mudaram).
2. Suba `VERSION` (train) para um semver **maior** que a última tag.
3. Suba `apps/<app>/VERSION` dos apps do lote.
4. Rode a task:

```powershell
task release:ff13      # só FF13
task release:ffx       # só FFX
task release:all       # FFX + FF13
task release:launcher  # launcher
task release:suite     # só a suite (sem zips de app)
task release:dry       # monta zips/hashes do FF13 sem publicar
```

A script (`scripts/release.ps1`) builda os apps do lote com as versões,
zipa cada um, builda os pacotes Linux (Docker), monta a suite, gera
`SHA256SUMS` e publica com `gh release create v<train>`. Use `-DryRun` para
não publicar, `-Draft` para publicar como rascunho (não aparece no
`/releases/latest` até publicar), `-SkipBuild` para reutilizar binários e
`-SkipLinux` para não incluir os pacotes Linux.

## Auto-update no Linux

O updater do Wails (mesmo fluxo do Windows) funciona no Linux conforme o
formato instalado:

- **AppImage** (`spira-<train>-linux-amd64.AppImage`): o alvo do swap é o
  próprio arquivo apontado por `$APPIMAGE`; funciona quando o AppImage está
  num diretório com escrita do usuário (o caso normal em `~/Downloads`,
  `~/Applications`, etc.). O matcher escolhe `.AppImage` quando `APPIMAGE` e
  `APPDIR` estão definidos.
- **Portátil** (`spira-<train>-portable-linux-amd64.zip`, zip de uma entrada
  de topo com o binário): atualiza um executável em diretório gravável do
  usuário. O matcher escolhe `.zip`/`.tar.gz`/`.tgz` quando não está rodando
  de AppImage.
- **`.deb`/`.rpm`**: **não** têm auto-update — o pacote instala em
  `/usr/local/bin` (root) e o helper do Wails cria o staging e troca o
  binário ao lado do alvo, o que exige escrita nesse diretório. Nesse caso o
  check de startup fica desligado e “Procurar atualizações” mostra um aviso
  orientando atualizar pelo gerenciador de pacotes. Os assets `.deb`/`.rpm`
  são ignorados pelo matcher do updater.

O app precisa ter sido buildado com a versão injetada (`-ldflags`
`main.currentVersion`/`main.appVersion`, que o `build:docker` já faz); sem
isso `currentVersion` fica `dev` e o check de startup não roda.

## Dependência entre apps

| Mudou | Build/release |
|---|---|
| `apps/ffx` / `internal/families/ffx` | só `release:ffx` |
| `apps/ff13` / `internal/families/white` | só `release:ff13` |
| `internal/shared` / `internal/platform` | os apps que precisam herdar a mudança |
| `frontend/shared` | os apps que usam a UI compartilhada |
| launcher/manifest/assets | launcher/bundle (ainda sem updater) |

Cada binário é autocontido: código compartilhado compilado no `spira.exe` não
chega ao `pulse.exe` sem rebuild. Não é obrigatório rebuildar tudo para um
release; só os apps que devem receber a mudança.

## Regras

- Tag/versão do train **monotônica**; pode pular (2.5.0 → 2.7.0), nunca
  diminuir.
- O train é global; os apps podem ficar em trains diferentes até serem
  incluídos num release.
- A suite precisa dos binários dos dois jogos e do launcher. Se algum não
  existir, a script builda (com o train atual) só para compor a suite; o zip
  de app fora do lote não é publicado.
- Pré-release: publique com `-Prerelease` para testar; o `/latest` do GitHub
  ignora prereleases.
- Rollback: publique uma versão **maior** com os binários anteriores; não
  rebaixe a tag.
- O repositório precisa ser **público** para o provider GitHub baixar releases
  sem token. (Foi tornado público.)
