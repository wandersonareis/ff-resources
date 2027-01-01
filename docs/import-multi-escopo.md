# Import multi-escopo (appmenu)

Contraparte do **Exportar multi-escopo**: aplica um artefato multi-escopo (v4,
chave `gtk1`) a várias plataformas/versões numa passada, gravando o overlay de
cada plataforma no seu próprio destino. Existe **somente pelo appmenu**
(`Texto ▸ Importar multi-escopo (translated/text)…`, janela `/w/#multi-import`) e é
**independente da aba/plataforma/versão ativa** do app.

## Onde ficam os artefatos

- **FF13**: `<mods>/translated/text` — raiz compartilhada, neutra de
  plataforma/part/variante (`core.MultiTranslatedTextRoot`). O import normal do
  app continua usando as pastas de plataforma
  (`mods/<steam|ps3|x360>/translated/text/<part>_<sigla>`).
- **FFX**: `<TranslateLocation>/text` — padrão `<mods>/translated/text`
  (`MultiTranslatedTextRoot`). A mesma pasta é lida pelo import normal do app
  (lote/arquivo), que filtra só a plataforma/versão ativas; o import multi
  aplica as plataformas/versões selecionadas.

A pasta é **criada ao abrir a tela de import multi** (a detecção inicial faz
`MkdirAll` na raiz). Nenhum fluxo comum de import cria essa pasta por conta
própria.

## Disponibilidade no menu e erros de fonte

- Os itens de menu **Exportar multi-escopo** e **Importar multi-escopo** só
  ficam habilitados quando a **plataforma ativa** tem fonte de texto válida:
  pasta do jogo validada **ou** árvore `data/` utilizável. No FF13 a pasta do
  jogo passa pela validação real do par filelist/white bin (e não basta um
  marcador de disco); `data/<plataforma>/partN` (ou `data/common/partN`) só
  conta com unidade de texto legível. No FFX vale a árvore `ffx_ps2/` não vazia
  ou containers VBF/PSARC cujos headers abrem; a pasta do `FFX.exe` detectado
  entra como fallback quando `data/steam` ainda está vazia.
- Por isso um app limpo com **Steam detectada** mantém os itens ativos, mas
  trocar para um console sem pasta/data válida os **desativa** (motivo no
  tooltip). O estado é recalculado no `Build` e nos ecos de config/fonte
  (`AppConfigChanged`/`GameRootChanged` no FF13, `AppConfigChanged` no FFX).
  Uma pasta só conta como árvore extraída quando tem raiz de localização com
  arquivos (`ffx_ps2/<versão>/master/new_uspc/...`); o `USRDIR` do PS3 com só
  `ffx_encoding` é tratado como container e materializado dos `.psarc`.
- A janela `/w/#multi-export` também mantém **Exportar** desabilitado enquanto
  a disponibilidade carrega ou quando falta versão/plataforma selecionada; os
  chips de plataforma continuam desativados com o motivo real da validação.
- **Erros de fonte/leitura são específicos** (nunca só `0 itens`/“unidades sem
  linhas de texto”): falha de leitura/validação de filelist, white bin, ZTR,
  unidade de `data/` ou container VBF/PSARC aparece no motivo/erro do escopo e
  na mensagem final (`nenhuma combinação válida na seleção: ...`). No FF13 o
  import multi também pré-valida a fonte do combo e reporta o motivo real; no
  FFX o preparo do container/plataforma devolve o erro de abertura/leitura em
  vez de esconder arquivos ilegíveis.

## Regras de formato e descoberta

- **Um formato por vez**: só o formato escolhido é lido (nunca há merge de
  formatos). A detecção lista os formatos (`json`, `strings`, `csv`, `xlsx`,
  `po`) com arquivos + `newest_unix`; com mais de um na pasta o **mais recente
  (mtime)** vem carregado por padrão e o seletor (`ImportFormatSelector`) deixa
  o usuário trocar.
- A detecção varre o topo da pasta (rasa) e coleta, das chaves `gtk1`, o que
  existe por **plataforma × versão** - no FF13 a “versão” é a part
  (`part1..part3`) e as variantes de áudio vêm da chave `gtk1.variant`; no FFX é
  a versão do jogo (`ffx/eternalcalm/ffx2/lastmiss`). Linhas legadas (sem
  `gtk1`) são ignoradas com aviso.
- **Multi-part/multi-plataforma no mesmo arquivo**: no `.strings` cada bloco
  `/*key=partN_v/path*/` é uma entrada própria — o parser agrupa por
  (`metadata.key`, id da linha), funde blocos do mesmo `metadata.key` (linhas
  `common` + específicas de plataforma) e separa parts/variantes que repetem o
  path da unidade. PO agrupa por (`metadata.key`, id) e CSV/XLSX v4 por
  (`part`, `variant`, `path`); a identidade da row v4 inclui
  plataforma/part/variante/order, então linhas específicas divergentes da mesma
  raw em plataformas diferentes não colapsam.

## Janela `/w/#multi-import`

- **Carregamento**: enquanto a detecção inicial lê os artefatos (os `.strings`
  multi-escopo podem somar centenas de MB), a janela mostra “Lendo artefatos
  multi-escopo…” e mantém `Importar` desabilitado; ao trocar o formato ou a
  seleção, mostra “Atualizando prévia…”. As leituras de um mesmo `run` são
  reaproveitadas entre a descoberta e os escopos (o artefato é parseado uma vez
  por execução).
- **Chips** de Plataformas e Versões/parts: as detectadas nos artefatos vêm
  ativadas; as ausentes (opções do app) ficam desativadas. O usuário pode
  desligar o que não quer sobrescrever.
- **Aviso vermelho**: “Os binários das plataformas selecionadas serão
  sobrescritos sem aviso.” Aparece **somente quando já há artefatos válidos
  carregados** (plataforma/versão detectadas com linhas `gtk1`); pasta vazia,
  artefato legado ou leitura ainda em andamento não mostra o aviso. Não há
  diálogo de confirmação.
- `Importar` aplica todas as combinações selecionadas numa passada e mostra o
  resultado por escopo (aplicados/alterados/conflitos/pulados/erro).
- O apply grava o **log de ação próprio** `logs/<prefixo>import-multi-<timestamp>.log`
  (ver “Log de ação” abaixo).

## Aplicação

- **FF13**: para cada plataforma × part × variante presente na seleção, roda o
  plano normal do import com o `Env` daquela plataforma (`WithPlatform`) e
  `TextImportOptions{WriteMods, MultiScope}`. O `MultiScope` aceita um artefato
  com várias parts (mesmo title/version) e filtra a part/variante/plataforma da
  execução; o destino é `mods/<plataforma>/partN_<sigla>/...`. Unidades só são
  criadas quando há ao menos uma linha aplicável àquela plataforma/part/variante
  (linhas de outra plataforma não geram unidades vazias nem erros de resolução);
  linha `common` aplicável que não muda o texto não dispara o erro de “nenhuma
  linha aplicável”.
- **FFX**: para cada plataforma × versão selecionada, prepara a raiz da
  plataforma (mesma resolução do export multi: árvore extraída ou
  materialização de VBF/PSARC/dump, `multiPlatformConfiguredRoot` +
  `prepareMultiPlatformRoot`), filtra em memória a versão pedida (re-chaveando
  por `Metadata.ID`; entradas irmãs por plataforma com o mesmo `Metadata.ID` —
  saída do dedupe do export multi — têm as rows somadas, não sobrescritas), roda
  `prepareImport`/`applyTextCollection` com o `Env` da plataforma e grava em
  `<ModsRoot>/<segmento da plataforma>/...` (incluindo
  `nsw/<TITLE_ID>/romfs`). A base do plano (store mods-first) é completada com
  as rows do pristine (`data/`) que o binário em `mods/` não tem mais — o
  import grava por cima do binário existente e a poda do apply não aborta por
  linhas ausentes no rascunho.
- **Regra de plataforma v4 em cada execução**: só as linhas daquela plataforma
  e as `common` aplicáveis (identidade + mesmo `xxh64` no pristine da
  plataforma) entram; linha de outra plataforma é pulada e plataforma sem
  fonte/pristine reporta erro no escopo dela sem contaminar as demais. Nunca se
  escolhe outra plataforma por ausência de linhas. Linha `common` presente no
  artefato mas com identidade ausente (ou hash divergente) no pristine da
  plataforma é **ignorada com aviso/pulada** — é seguro não aplicá-la: não se
  escreve chave inexistente nem se toma o texto de outra plataforma; só o erro
  de escopo “nenhuma linha da ativa nem common algum” (artefato realmente sem
  linhas para essa plataforma) continua bloqueando. Quando a **unidade inteira**
  não resolve no pristine da plataforma (`não encontrado no filelist ... nem em
  data/partN`), o mesmo vale apenas se a unidade tiver **só rows `common`**, o
  id da unidade for válido (`core.UnitScope`) e a plataforma ativa tiver
  **fonte/pristine utilizável** (índice de baseline/filelist com fontes ou
  alguma raiz de `data/<plataforma|common>/partN` existente e não vazia). Nesse
  caso ela é contada como pulo em `coverage.common.skipped`, listada em
  `summary.Skipped` e em `summary.Entries` com `IndexCount`/`SkippedRows` (sem
  `Error`), não entra em `EntryCount`/`TotalIndices` e vira **um aviso agregado
  por combo** com até 5 IDs de amostra e o restante resumido em `(+K)` (`N
  linha(s) common de U unidade(s) sem unidade no pristine de ... ignorada(s) no
  import multi: id1, id2, ... (+K)`), sem erro de escopo. Plataforma sem
  fonte/pristine, id inválido, unidade com row específica da plataforma ativa
  (ou legado) e o import normal continuam gerando erro de resolução.
- Destino fixo: gravar em `mods/` (**WriteMods**). “Inserir no filelist” fica
  fora deste fluxo.

## Log de ação (`import-multi`)

O apply do import multi grava um `.log` próprio em `logs/` separado do log de
sessão, como o `export-multi`:

- `logs/<prefixo>import-multi-<timestamp>.log` (JSON Lines, mesmo formato do
  app; `action: "import-multi"`);
- `action.summary` sempre: `root`, `format`, `platforms`, `versions`, `scopes`
  (plataforma/versão/linhas/unidades/aplicados/alterados/conflitos/pulados/erro/motivo),
  `applied`, `changed`, `warnings`/`errors` (contagens), `duration_ms` e
  `error` (quando o apply falha);
- `action.details` só com `VERBOSE_MODE=1`: listas completas de `warnings` e
  `errors`;
- falha ao abrir/gravar o log apenas registra aviso no log de sessão e não
  interrompe o import.

## Import normal (inalterado)

O import normal do app (lote de `translated/text` no FF13; lote/arquivo no FFX)
continua lendo das suas fontes atuais e filtrando **somente a plataforma e a
versão/part ativas** (+ `common`), como nos artefatos que não são multi. Os
submenus `Importar ▸ part/kind/formato` e o lote por part do menu FF13 saíram
com a tela unificada `Importar texto…` (`/w/#text-import`); o import avulso de
binário + texto descrito em `docs/architecture.md` não substitui o fluxo do
header.

## Implementação

| Área | Arquivos |
|---|---|
| DTOs compartilhados | `internal/shared/dto/multiimport.go` |
| Parser multi-bloco (formats) | `internal/shared/artifact/strings/parse.go`, `internal/shared/artifact/po/po.go`, `internal/shared/artifact/tabular/parse_v4.go` |
| FF13 (raiz + serviço) | `internal/families/white/service/core/textimport_baseroot.go`, `internal/families/white/service/text/importmulti.go` |
| FF13 (multi-part no plano) | `internal/families/white/service/text/textimport_rest.go` (`MultiScope`), `platformimport.go` |
| FFX (raiz + serviço) | `internal/families/ffx/service/import_multi.go` |
| Bindings do app | `apps/ffx/backend/service/text.go`, `apps/ff13/backend/service` (método promovido) |
| Janela compartilhada | `frontend/shared/src/components/appmenu/multi-import-window.tsx`, `frontend/shared/src/api/multiImport.ts` |
| Menu/janela nativos | `apps/<app>/backend/menu`, `internal/platform/appwindows` (`multi-import`) |
| Script de diagnóstico (preview) | `scripts/importmulti` (`go run ./scripts/importmulti -app ff13|ffx`) |
| Gate funcional de release | `internal/families/white/service/export/release_gate_test.go`, `internal/families/ffx/service/release_gate_test.go` (tag `release`) |
| Task/scripts do gate | `Taskfile.yml` (`test:release`), `scripts/release.ps1`, `scripts/release-linux.sh` |

## Verificação

- Go: `go test ./internal/families/white/service/text -run TestImportMulti`
  e `go test ./internal/families/ffx/service -run TestImportMultiFFX`; parser
  multi-bloco em `go test ./internal/shared/artifact/strings ./internal/shared/artifact/tabular ./internal/shared/artifact/po`.
  A regra de unidade `common`-only ausente tem testes próprios
  (`TestImportMultiCommonOnlyMissingUnitSkippedNotError`,
  `TestImportMultiCommonOnlyMissingUnitWithSourceSkipsPlatform`,
  `TestImportMultiCommonOnlyMissingWithoutPristineStillErrors`,
  `TestImportMultiCommonOnlyMissingWarningSampleLimit`,
  `TestImportMultiCommonOnlyInvalidIDStillErrors`,
  `TestImportMultiActiveMissingUnitWithSourceStillErrors`,
  `TestImportMultiActiveMissingUnitStillErrors` e
  `TestPlatformImportCommonOnlyMissingUnitStillErrors`).
- Gate funcional de release: `task test:release` (equivalente a
  `go test -tags release -count=1 -run '^TestReleaseGate' ./internal/families/white/service/export ./internal/families/ffx/service`).
  Roda automaticamente em todo `release:*`/`scripts/release.ps1` (inclusive
  dry-run) e em `scripts/release-linux.sh`; cobre os cinco formatos, FF13
  (win32/ps3/x360 × part1..part3 × en/ja) e FFX (ffx/eternalcalm/ffx2/lastmiss
  × steam/ps3/ps4/nsw), com o mesmo path de unidade entre parts/plataformas e
  rows `common` + específicas, conferindo os binários gravados em `mods/`.
- Preview sem aplicar (útil no `run:server`, onde o appmenu não abre):
  `go run ./scripts/importmulti -app ff13` / `-app ffx` imprime formatos,
  plataformas/versões detectadas, escopos, avisos e erros (flags `-format`,
  `-platforms`, `-versions`, `-json`).
- Frontend: `task test:shared` (inclui `multi-import-window.test.tsx`), além de
  `task check:shared` / `check:ffx` / `check:ff13`.
- Visual: `task run:server:ffx` (ou `run:server:ff13`) e abrir
  `/w/#multi-import` no navegador; `task build:ffx` / `task build:ff13` depois
  da última alteração.
