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

Builds soltos apenas para os apps (FFX e FF13); o **launcher só existe nos
pacotes de suíte** (que trazem todos os apps). O AppImage não tem launcher nem
pacote de suíte: só os AppImages por app.

```
spira-<train>-portable-windows-amd64.zip     # FFX (spira.exe)
pulse-<train>-portable-windows-amd64.zip     # FF13 (pulse.exe)
ff-resources-suite.zip                       # suíte Windows: launcher + apps + manifest + assets

spira-<train>-linux-amd64.deb                # FFX (Docker, Linux x86_64)
spira-<train>-linux-amd64.rpm                # FFX
spira-<train>-linux-amd64.AppImage           # FFX (sem launcher/suíte)
spira-<train>-portable-linux-amd64.zip       # FFX (binário único; auto-update)
pulse-<train>-...                            # FF13 (mesmos formatos Linux)

ff-resources-suite-linux-amd64.zip           # suíte Linux portátil: launcher + ffx/spira + ff13/pulse + manifest
ff-resources-suite-<train>-linux-amd64.deb   # suíte Linux (.deb): launcher + spira + pulse + manifest/desktop/ícones
ff-resources-suite-<train>-linux-amd64.rpm   # suíte Linux (.rpm): idem

SHA256SUMS                                   # hash de todos os assets publicados
```

- O updater de cada app só aceita o próprio prefixo (`spira-`, `pulse-`).
  A suíte (e o launcher dentro dela) não tem prefixo e é ignorada pelo updater.
- Release sem o asset do app = “sem atualização” para aquele app.
- **Limitação**: o launcher **não é publicado solto** em nenhum formato
  (Windows ou Linux). Ele só vai nos pacotes de suíte
  (`ff-resources-suite.zip`, `ff-resources-suite-linux-amd64.zip`,
  `ff-resources-suite-<train>-linux-amd64.deb`/`.rpm`), que trazem todos os
  apps. Os pacotes soltos (`.deb`, `.rpm`, `AppImage`, portáteis e zips
  Windows) são apenas `spira`/`pulse`; o AppImage não tem launcher nem pacote
  de suíte. `-Apps launcher` é rejeitado pelo `release.ps1`.
- Os assets Linux são gerados por padrão no `scripts/release.ps1` (build
  Docker `package:linux:<app>` + `package:linux:suite:pack`); `-SkipLinux`
  omite todos os assets Linux (apps e suíte), `-SkipBuild` reaproveita
  binários/pacotes existentes.
- **Gate funcional obrigatório**: todo release roda `task test:release` antes
  de buildar/publicar (inclusive `-DryRun`/`-SkipBuild`), executando os testes
  `TestReleaseGate*` com a build tag `release`: round-trip de export/import
  multi-escopo nos cinco formatos para FF13 e FFX. Falha no gate aborta o
  release. O `scripts/release-linux.sh` repete o mesmo gate antes do build
  Linux.
- Link fixo para quem ainda não tem nada:
  `https://github.com/wandersonareis/ff-resources/releases/latest/download/ff-resources-suite.zip`

## Fluxo

1. Defina o lote (apps que mudaram).
2. Suba `VERSION` (train) para um semver **maior** que a última tag.
3. Suba `apps/<app>/VERSION` dos apps do lote.
4. Rode a task:

```powershell
task release:ff13      # só FF13 (os pacotes soltos) + suítes com todos os apps
task release:ffx       # só FFX (os pacotes soltos) + suítes com todos os apps
task release:all       # FFX + FF13 + suítes
task release:suite     # só as suítes (Windows/Linux), sem builds soltos de app
task release:dry       # monta zips/hashes do FF13 sem publicar
```

A script (`scripts/release.ps1`) roda primeiro o gate funcional
(`task test:release`), builda os apps do lote com as versões, zipa cada um,
builda os pacotes Linux (Docker), monta as suítes (Windows e Linux), gera
`SHA256SUMS` e publica com `gh release create v<train>`. Use
`-DryRun` para não publicar, `-Draft` para publicar como rascunho (não
aparece no `/releases/latest` até publicar), `-SkipBuild` para reutilizar
binários e `-SkipLinux` para não incluir os pacotes Linux.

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
| launcher/manifest/assets | suítes (Windows/Linux, todos os apps); o launcher não é publicado solto |

Cada binário é autocontido: código compartilhado compilado no `spira.exe` não
chega ao `pulse.exe` sem rebuild. Não é obrigatório rebuildar tudo para um
release; só os apps que devem receber a mudança.

## Regras

- Tag/versão do train **monotônica**; pode pular (2.5.0 → 2.7.0), nunca
  diminuir.
- O train é global; os apps podem ficar em trains diferentes até serem
  incluídos num release.
- As suítes precisam dos binários dos dois jogos e do launcher. Se algum não
  existir, a script builda (com o train atual) só para compor as suítes; o
  asset de app fora do lote não é publicado.
- Pré-release: publique com `-Prerelease` para testar; o `/latest` do GitHub
  ignora prereleases.
- Rollback: publique uma versão **maior** com os binários anteriores; não
  rebaixe a tag.
- O repositório precisa ser **público** para o provider GitHub baixar releases
  sem token. (Foi tornado público.)
