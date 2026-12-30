# Janela de logs

A janela de logs (`/w/#logs` no desktop) mostra a saída das operações do
Pulse — importação/exportação de texto, aplicação de edições, imagens,
filelist, YKD, populate — **em tempo real**, com o mesmo conteúdo do console
colorido e do arquivo JSON de log. Este documento descreve o contrato da
janela e do sistema de logs do FF13.

## Arquitetura

| Camada | Arquivo | Papel |
|---|---|---|
| Sistema de logs | `internal/shared/logging/` | zerolog: console colorido + arquivo JSON por execução; sessão, operações, eventos estruturados, `FromFrontend`, `ActionLogService`, redação |
| Observabilidade do domínio | `internal/families/white/service/core/observability.go` | `TextOperationFields` (part, kind, format, mode, languages) e `Counts*` a partir dos resultados dos serviços |
| Operações instrumentadas | `service/{text,images,filelist,export}` | `logging.StartLongOperation(name, fields)` + `op.Finish(err, counts)` nos fluxos de domínio |
| Log de ação | `internal/shared/logging/actionlog.go` | `ActionLogService`: um `.log` JSON Lines próprio por ação pesada (`export-multi`, `import-multi`) |
| Buffer + eventos | `internal/platform/uilog/uilog.go` | histórico da sessão (teto de 10 000 entradas), eventos `UILog`/`UILogCleared`, write-through via sink do `logging` |
| Serviço exposto | `apps/ff13/backend/service/log.go` | `LogService.History()`, `LogService.ClearLog()`, `LogService.WriteLog(level,message,fields)` |
| Configuração | `apps/ff13/main.go` | `logging.Configure(Options{App:"ff13", Version: appVersion, EntryPoint:"backend"})` → prefixo `ff13-` |
| Render | `frontend/shared/src/components/log-panel.tsx`, `log-panel-controls.tsx`, `log-drawer.tsx`, `window/log-window.tsx` | lista monoespaçada, controles (contador + Limpar), host web (drawer) e conteúdo da janela desktop |
| Store/filtros | `frontend/shared/src/app/uilog-store.ts`, `log-filters.ts`, `log-window-store.ts` | buffer espelho (10 000 linhas) por webview, filtros por texto/evento/nível, estado aberto/fechado |
| Host da janela | `apps/ff13/frontend/src/components/window/window-host.tsx` + `internal/platform/appwindows` | spec `logs` (sidebar à direita), título `Logs`, `LogPanelControls` na titlebar |

### O que o FF13 registra (diferença em relação ao FFX)

No FF13 a narração é **por operação estruturada**, não por arquivo:

- os fluxos de domínio abrem uma operação longa
  (`logging.StartLongOperation`), que emite `operation.started` e, ao final,
  `operation.finished` com `operation_id`, `operation`, `result`
  (`success`/`partial`/`failure`/`cancelled`), `duration_ms`, `error_code` e
  contagens (`total`, `processed`, `written`, `failed`, `skipped`,
  `changed_texts`);
- **não existe** o equivalente ao `common.RecordWrites`/`uilog.File` do FFX:
  o FF13 não narra uma linha por binário/arquivo gravado; o resultado de cada
  lote aparece nas contagens da operação (e nos avisos/erros registrados);
- entradas `uilog.Info/Success/Warn/Error/File` continuam existindo no pacote
  `uilog` e o renderer entende linhas de arquivo (`path - status: detalhe`),
  mas os fluxos atuais do FF13 emitem eventos via `logging`/`op.Finish` e
  toasts do frontend (`loggedToast` → `WriteLog`);
- o `acceptLogEvent` (sink do `logging` registrado pelo `uilog`) transforma
  **qualquer** evento emitido — `session.start`/`session.end`,
  `operation.started`/`operation.finished`, `app.log`, `diagnostic`,
  `frontend.log`/`ui.toast`/`frontend.error` — em uma linha do buffer, com
  `event`, `action` (o nome da operação quando não há `action`), nível, campos
  e contagens.

As operações instrumentadas incluem (exemplos):

| Evento (`operation`) | Onde |
|---|---|
| `text.export` | `ExportArtifactBatch` (lote), `ExportEntry` (par JSON+Strings) |
| `text.apply` | `ApplyTextCollection` (salvar rascunhos da tabela) |
| `text.import.preview` / `text.import.apply` | import de um artefato (`Importar de…`) |
| `text.import.node.preview` / `text.import.node.apply` | import por nó do filelist |
| `text.import.batch.preview` / `text.import.batch.apply` | lote de `translated/text` |
| `text.import.multi.preview` / `text.import.multi.apply` | import multi-escopo pelo appmenu (janela `/w/#multi-import`) |
| `bulk.import.preview` / `bulk.import.apply` | import em lote (texto/imagem/binário) |
| `text.search` | busca de conteúdo (`Ctrl+K`) |
| `filelist.extract` | extração de entradas/binários do filelist |
| `filelist.populate` | popular dados (`/w/#populate`) |
| `image.export`, `image.extract`, `image.delete`, `image.import` | imagens (DDS/PNG, extração, exclusão, import) |
| `image.ykd.apply` | YKD: recorte de sprite, vínculo de ref, Now Loading |
| `image.quads.apply` | edição de caixa de texto do YKD (`ApplyYkdText`) e gravação de quads XFV (o nome é o evento que o backend emite) |

Campos comuns das operações de texto vêm de `core.TextOperationFields(part,
kind, format, mode, langs)` (`part`/`version`, `kind`, `format`, `mode`,
`languages`); os `Counts*` convertem os resultados dos serviços em contagens.

## Arquivo de log e sessão

`logging.Configure` roda no `main` antes de `logging.Init()`:

- prefixo de arquivo `ff13-` (override do prefixo por app);
- **um arquivo por início de app**, em `logs/` **ao lado do executável** (nunca
  relativo ao CWD): `logs/ff13-<AAAA-MM-DD_HH-MM-SS>-<8 primeiros do session>.log`;
- se o diretório ao lado do executável não existir/for gravável, cai para o
  cache do usuário (`<UserCacheDir>/ff-resources/logs/ff13`); sem nenhum
  diretório, só console;
- `FF_RESOURCES_LOG_DIR` sobrescreve o diretório de logs;
- retenção de 30 dias: o `Init` apaga arquivos `ff13-*` antigos (inclusive
  backups de rotação); rotação do lumberjack a cada 5 MB, 10 backups, idade de
  30 dias, comprimidos;
- console colorido (`[INFO] | msg |`) e arquivo JSON (linhas zerolog com
  `time` RFC3339Nano, `level`, `message`, `event`, `entry_point`,
  `session_id`, `app="ff13"`, `app_version`, campos estruturados);
- `LOG_LEVEL` (env ou `Options.Level`): `debug`, `info` (default), `warn`,
  `error` (ou número zerolog); `VERBOSE_MODE=1` liga debug/verbose e os
  detalhes do log de ação.

Eventos de sessão: `session.start` (banner com app/versão, OS/arch/pid e
`session_id`) e `session.end` (duração e totais de operações/contagens da
sessão). `main.go` chama `logging.StartSession()` no boot e `EndSession()` no
defer/erro de saída (e o `FF13Service.ServiceShutdown()` também encerra a
sessão).

### `ActionLogService` (log por ação)

Ações pesadas do appmenu gravam um arquivo próprio, separado do log de sessão,
no mesmo diretório `logs/`:

- `logging.NewActionLogService(action)` abre
  `logs/<prefixo><ação>-<timestamp>.log` (`ff13-export-multi-<timestamp>.log`)
  em JSON Lines (zerolog), com `session_id`, `app`, `app_version`, `action`
  e `entry_point` no evento;
- `Record(summary, details)` grava **sempre** `action.summary` e grava
  `action.details` **somente com `VERBOSE_MODE=1`**;
- o `export-multi` (`internal/families/white/service/export/multiexport.go`)
  grava o resumo com `files`, `rows`, `common`, `specific`, `content_only`,
  `divergences`, `skipped`, `scopes` (por part/plataforma/variante, contagens,
  `reason`/`error`) e `warnings` (contagem); no modo verbose, `details` traz
  as listas `files` e `warnings`;
- o `import-multi` (`internal/families/white/service/text/importmulti.go`)
  grava o resumo do apply (`root`, `format`, `platforms`, `versions`, `scopes`,
  `applied`, `changed`, `warnings`/`errors` em contagem, `duration_ms` e
  `error` quando falha) e, em verbose, as listas `warnings` e `errors`;
- se não for possível abrir/gravar o log de ação, a operação continua e apenas
  registra `logging.Warn` no log da sessão.

## Eventos do sistema (`internal/shared/logging`)

- `StartOperation(name, fields)` / `StartLongOperation(name, fields)`:
  `StartLongOperation` emite `operation.started` (com `operation_id`,
  `operation`, `result:"started"`, `entry_point`); `Finish(err, counts)` emite
  `operation.finished` e atualiza as estatísticas da sessão;
  `classifyResult`: erro cancelado → `cancelled` (warn); `written>0 &&
  failed>0` → `partial` (warn); outro erro → `failure` (error); senão
  `success` (info);
- `Info`/`Warn`/`Error`/`Debug`/`Verbose` emitem `event:"app.log"` (mensagem
  formatada, redigida); `Verbose` só sai com `VERBOSE_MODE=1`;
- `DiagInfo`/`DiagWarn` emitem `event:"diagnostic"` com `key` e detalhes
  estruturados (sanitizados) **somente no arquivo JSON**; o console recebe a
  linha curta;
- `Record`/`RecordLevel`/`RecordError` emitem eventos nomeados;
- `FromFrontend(level, message, fields)` (chamado pelo `LogService.WriteLog`):
  valida o nível (`debug/info/warn/error`), trunca a mensagem (4000 runas),
  sanitiza o nome do evento (`[a-z0-9_.-]{1,64}`; default `frontend.log`),
  aplica allowlist/limite aos campos (até 16 campos, chaves ≤ 32, valores ≤
  1000), marca `entry_point:"ui"`, `source:"frontend"` e redige textos com
  path. Para `frontend.error` a mensagem vira `Erro não tratado no frontend`;
  para `ui.toast`, `Erro exibido na interface`/`Aviso exibido na interface`.
  O `loggedToast.error`/`warning` do frontend chama `WriteLog` com
  `event:"ui.toast", kind:"toast.error"/"toast.warning", stage:"toast"`.

## Buffer de UI (`internal/platform/uilog`)

- `init()` registra `acceptLogEvent` como sink do `logging`; o sink converte o
  evento em `uilog.Entry` e adiciona ao buffer (cap **10 000**; os mais antigos
  caem), emitindo `UILog` no bus do app se houver `application.Get()`;
- campos do `Entry`: `time` (ms), `level`, `action`, `message`, `path`,
  `status`, `event`, `operation_id`, `result`, `duration_ms`, `error_code`,
  `total`, `processed`, `written`, `failed`, `skipped`, `changed_texts`;
  `level` usa `ui_level` quando veio de `uilog.Info/...`, senão o nível zerolog
  (`info`/`warn`/`error`/`debug`);
- `Clear()` zera o buffer e emite `UILogCleared` — **não** afeta arquivo nem
  console; `History()` devolve uma cópia (semente da janela ao abrir);
- `uilog.Info/Success/Warn/Error/File` emitem via `logging.RecordLevel` com
  `ui_level`, `source:"ui"`, `action`, `path`, `status`, `detail` — passam pelo
  sink e aparecem na janela e no arquivo. (Os fluxos atuais do FF13 não os
  chamam; ficam para instrumentação pontual/narrativa de arquivo.)
- `LogService` do FF13 expõe `History()` (lista), `ClearLog()` (limpa o
  buffer) e `WriteLog(level, message, fields)` (loga do frontend);
- o `uilog-store` do frontend mantém o espelho de 10 000 linhas por webview,
  hidratado por `History()` no mount e alimentado pelos eventos `UILog`/
  `UILogCleared`.

## Janela e foco

No desktop a janela de logs é uma janela **filha top-level não-modal**
(`spec "logs"` no `appwindows`: título `Logs`, largura 480, mínimo 360×280,
`sidebar: true`). Ela nasce posicionada à **direita da janela principal**, com
a altura da principal (`positionRightOfMain`); o app segue usável com ela
aberta.

- **Reuso**: fechar (X/Esc/Alt+F4) vira `Hide`, não destruição — o webview
  (scroll, tema, assinaturas de `UILog`) e a geometria sobrevivem ao toggle; a
  destruição real acontece só na saída do app. Ao reabrir, o `Open` valida a
  posição salva contra os monitores e mostra/foca o webview existente;
- **checkbox do header**: marcar chama `OpenWindow("logs")` (desktop) ou abre
  o drawer (web); desmarcar chama `CloseWindow("logs")`; o fechamento pelo X
  emite `LogWindowClosed`, que desmarca o checkbox;
- **grupo de foco** (`internal/platform/appwindows/focusgroup.go`): toda
  janela não-modal participa — clicar em qualquer uma do grupo (principal ou
  logs) traz as outras para a frente e propaga o foco; minimizar é
  sincronizado e o retorno do taskbar restaura as minimizadas juntas; janela
  oculta (sidebar fechada) não ressuscita; com modal aberta (config) a
  propagação não roda. Há janela de silêncio de 300 ms para não entrar em
  ping-pong com os eventos de foco que a própria propagação gera;
- **no modo web/server** (ou browser) o host é o `LogDrawer`: `Sheet` lateral
  direito **não-modal** (420 px, sem overlay e sem foco preso), com a mesma
  barra de contador + `Limpar` no header; fecha por X, Esc ou checkbox e não
  fecha por clique fora;
- **conteúdo** (`window/log-window.tsx`): só o `LogPanel`; o título `Logs` e
  os controles (`LogPanelControls`) vêm do `WindowChrome` (`titleExtra`), numa
  barra só. A janela escuta `app:theme` para acompanhar o tema claro/escuro
  da principal ao vivo.

## Linhas e filtros

O `LogPanel` renderiza cada `Entry` como uma linha monoespaçada:

```
hh:mm:ss [ação] mensagem
hh:mm:ss [ação] caminho - status: detalhe
```

- `action` entre colchetes quando presente; `path` + `status` (linha de
  arquivo) quando há `path`; cores por nível: `info` azul (`sky-400`),
  `success` verde, `warn` laranja, `error` vermelho;
- a linha de detalhes (abaixo, recuada, `10px`, cinza) é montada por
  `formatLogDetails`: `evento · op=<id> · resultado=<...> · N ms ·
  erro=<code> · total=N · processados=N · gravados=N · falhas=N · pulados=N ·
  textos=N` (só os presentes). No FF13 é onde as contagens da operação
  aparecem;
- **filtros** no topo (sticky): input de texto (`Filtrar por operação, evento
  ou ID`), input de evento (`Evento`, contém, case-insensitive) e select de
  nível (`Todos os níveis`, `Info`, `Sucesso`, `Aviso`, `Erro`); o texto casa
  com ação, mensagem, path, status, evento, `operation_id`, resultado e
  `error_code`;
- **auto-scroll**: segue o fim enquanto o usuário está colado no rodapé; rolar
  para cima pausa; voltar ao fim retoma;
- estados vazios: `Nada registrado ainda - as operações do app (import,
  export, binários compilados) aparecem aqui em tempo real.` e `Nenhuma
  entrada corresponde aos filtros.`;
- **controles** na barra (`LogPanelControls`): contador `N linha(s)` e botão
  `Limpar` (tooltip `Limpar o histórico da janela - o arquivo de log continua
  íntegro`) — limpa só o buffer da sessão (`ClearLog`) e todas as exibições
  via `UILogCleared`.

## Regras ao mexer no assunto

1. **Nunca narrar antes da ação.** O log é escrito depois; operações chamam
   `op.Finish(err, counts)` no defer com o resultado real.
2. **Nada de `uilog` em codecs/domínio.** `uilog` depende do Wails; o domínio
   fala com `internal/shared/logging` (que não importa Wails) e o sink do
   `uilog` traduz os eventos para a janela.
3. **Campos estruturados, nunca texto livre com caminho absoluto.** Use
   `core.TextOperationFields`/`logging.Fields`; os campos passam pela
   allowlist (`redact.go`) e `path` é reduzido ao basename.
4. **Privacidade**: `RedactText` troca caminhos absolutos (`C:\...`, UNC,
   `https?://...`, caminhos Unix) por `<path>` em mensagens e detalhes
   diagnósticos; stacks são sanitizados (`SanitizeStack`); chaves reservadas
   (`time`, `level`, `message`, `event`, `session_id`, ...) não podem ser
   sobrescritas; campos desconhecidos são descartados; texto do frontend é
   truncado e o nome do evento sanitizado.
5. **Frontend fala pelo `loggedToast`/cliente**: erros e avisos vão ao backend
   via `WriteLog` com `event:"ui.toast"`; não chame `Notify` para logar (evita
   loop com o `ProgressNotifier`).
6. **Nível/status é rótulo**: `uilog.levelForStatus` deriva a cor de
   `gravado`/`sobrescrito` (sucesso), `falha`/`incompatível` (erro),
   `ignorado`/`já existe` (aviso).

## Testes

- `internal/shared/logging/*_test.go`: arquivo JSON, sessão, operações,
  `FromFrontend` (validação/truncamento/redação), `ActionLogService`
  (resumo sempre, detalhes só verbose), redação de paths;
- `internal/platform/uilog/uilog_test.go`: buffer/cap, `History`, `Clear`,
  eventos `UILog`/`UILogCleared`, entrada de `operation.finished` com
  contagens;
- `apps/ff13/backend/service/log_test.go`: `LogService` (History/Clear/
  WriteLog);
- `frontend/shared/src/app/uilog-store.test.ts` e
  `log-window-store.test.ts`: hidratação/cap, append/clear, abrir/fechar;
- `internal/families/white/service/observability_test.go`: eventos
  `operation.finished` com campos/contagens.
