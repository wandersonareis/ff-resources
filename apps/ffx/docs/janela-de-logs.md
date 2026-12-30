# Janela de logs

A janela de logs (`/w/#logs` no desktop) mostra a saída das operações do
app — importação, exportação, aplicação de edições, imagens — **em tempo
real**, com o mesmo conteúdo do console colorido e do arquivo JSON de log.
Este documento descreve o contrato da janela: o que cada tipo de linha
significa e o que um agente precisa saber para mexer nela.

## Arquitetura

| Camada | Arquivo | Papel |
|---|---|---|
| Buffer + evento | `internal/platform/uilog/uilog.go` | histórico da sessão (teto de 10 000 entradas), eventos `UILog` (append) e `UILogCleared` (limpar), *write-through* para o `loggingService` (console + arquivo) |
| Serviço exposto | `apps/ffx/backend/service/log.go` | `LogService.History()` (semente ao abrir a janela) e `LogService.ClearLog()` |
| Gravador de gravações | `internal/families/ffx/profile/common/write_record.go` | `RecordWrites(fn)` observa tudo que passa por `common.WriteBytesToFile` — o gargalo único de escrita de binários |
| Narração do import | `internal/families/ffx/service/import_log.go` | agrupa as gravações por binário (uma linha por binário, com o destino da localização padrão) e emite a linha do log |
| Log da ação | `internal/shared/logging/actionlog.go` | `ActionLogService`/`ActionLog`: arquivo JSON Lines próprio por ação em `logs/<prefixo><ação>-<timestamp>.log` |
| Render | `frontend/shared/src/components/log-panel.tsx`, `log-drawer.tsx`, `log-panel-controls.tsx` | lista monoespaçada: `hora [ação] path — status: detalhe` |
| Filtros e janela | `frontend/shared/src/app/log-filters.ts`, `log-window-store.ts`, `frontend/shared/src/components/window/log-window.tsx` | filtros por nível/ação e janela `logs` |

A escolha de desenho: **o apply não devolve os destinos** (devolve erro ou
nada) e a propagação por hash recompila *todos* os binários que carregam um
texto editado. Em vez de mudar a assinatura do motor (`builders`), a
operação liga o gravador em `common` no ponto em que os binários são
escritos — nenhum escritor de formato muda. A janela recebe as entradas
estruturadas de `uilog.Entry` (tempo, nível, ação, mensagem, caminho,
status e contadores opcionais de operação).

### Log de ação (`ActionLogService`)

Além do log de sessão, ações de menu como a exportação multi-escopo gravam
um arquivo próprio:

- `loggingService.NewActionLogService(action)` abre
  `logs/<prefixo><ação>-<timestamp>.log` em JSON Lines (zerolog), com o
  mesmo formato do log do app; `ActionLog(action, summary, details)` é o
  atalho que abre, grava e fecha devolvendo o caminho.
- O **resumo é gravado sempre** (`action.summary`); os **detalhes completos
  só com `VERBOSE_MODE=1`** (`action.details`). No modo normal o arquivo
  fica leve.
- A ação `export-multi` usa essa modalidade (prefixo `ffx-`, arquivo
  `ffx-export-multi-<timestamp>.log`). O resumo também aparece no log de
  sessão. A `import-multi` (`ffx-import-multi-<timestamp>.log`) grava o resumo
  do apply (`root`, `format`, `platforms`, `versions`, `scopes`, `applied`,
  `changed`, `warnings`/`errors`, `duration_ms`, `error` quando falha) e, em
  verbose, as listas de avisos/erros.

## Janela e foco

A janela de logs é uma janela **top-level não-modal** (o app segue usável
com ela aberta) e o fechar (X/Esc/Alt+F4) vira `Hide` com reuso — ver
`internal/platform/appwindows`.

Como a principal e a de logs são top-level independentes, clicar em uma
delas não levantava a outra (que podia ficar atrás de janelas de outros
apps, ou minimizada). O **grupo de foco**
(`internal/platform/appwindows/focusgroup.go`) corrige isso usando só a API
do Wails:

- toda janela do `appwindows` **sem `modal: true`** participa do grupo;
- o foco é **detectado** por janela (`events.Common.WindowFocus`) e
  **propagado** com `Restore()` (nas minimizadas) + `Focus()` nas demais,
  terminando com `Focus()` na janela clicada — o grupo inteiro vem para a
  frente, com a clicada ativa e por cima;
- **minimizar é sincronizado** (`minimisedGroup`): minimizar uma janela ativa
  a outra, e sem esse estado a propagação restauraria a que o usuário acabou
  de minimizar. Só restaura companheira minimizada quando a janela focada
  **também** estava minimizada — isto é, quando o grupo está voltando do
  taskbar. Minimizada por escolha do usuário fica minimizada;
- **maximizar não propaga**: `Focus()` não desmaximiza e só uma janela pode
  estar maximizada por vez na tela;
- foco é exclusivo e os eventos chegam de forma assíncrona, então a
  propagação usa uma janela de silêncio de 300 ms (`focusPropagationQuiet`)
  para não entrar em ping-pong com os `WindowFocus` que ela mesma gera;
- janelas ocultas (sidebar fechada no reuso) são ignoradas — não ressurgem;
- com modal aberta (config/about) a propagação não roda: a principal está
  desabilitada pelo `AttachModal`.

**Ao adicionar uma janela nova:** declare a spec sem `modal: true` e crie-a
pelo `Open` — o registro no grupo é automático. Modal (config/about) fica
fora: ela é owner real da principal via `AttachModal` e desabilita a
principal enquanto está aberta.

## Linhas

### Linha de ação (`Info`, `Success`, `Warn`, `Error`)

```
hh:mm:ss [Import] traduzido.json — aplicando 12 texto(s) em events (ffx2)
hh:mm:ss [Import] traduzido.json — 12 texto(s) em 3 binário(s) gravado(s) em mods/
```

Sem `Path`: é o fluxo da operação. Nível → cor: `info` azul, `success`
verde, `warn` laranja, `error` vermelho.

### Linha de arquivo (`File(action, path, status, detail)`)

```
hh:mm:ss [Import] <mods>/ps3/ffx_ps2/ffx2/master/new_uspc/event/obj_ps3/ev/ev001/ev001.bin — gravado: 8 localizações · 8.0 KB
hh:mm:ss [Import] <mods>/ps3/ffx_ps2/ffx2/master/new_uspc/menu/macrodic.dcp — falha: disco cheio
```

Com `Path`: o resultado de **um** arquivo. Contrato do renderizador:
`path — status: detalhe`, tudo na mesma linha.

- **Sucesso** → `status` `gravado` (verde) e o caminho é o destino real
  dentro de `mods/` (no layout por plataforma; NSW sob
  `mods/nsw/<TITLE_ID>/romfs/...`). O detalhe conta as localizações gravadas
  (`8 localizações`) — cada binário existe em uma linha por idioma, e a
  linha é **uma por binário** (o destino exibido é o do idioma padrão,
  `us`).
- **Falha** → `status` `falha` (vermelho) e o detalhe carrega o motivo com
  o **destino garantido**: o erro de permissão do Windows já nomeia o
  arquivo; quando a mensagem embrulhada não o tem, o destino entra antes do
  motivo. Se só parte das localizações falhou, o detalhe diz quantas
  (`1 de 8 localizações falhou: …`).
- Os status do contrato são `ok`, `falha`, `ignorado` e `já existe`
  (`uilog.StatusOk` etc.); `uilog.levelForStatus` deriva a cor
  (`gravado`/`sobrescrito` → sucesso, `falha`/`incompatível` → erro,
  `ignorado`/`já existe` → aviso).

## O que cada operação registra

| Fluxo | Onde | Linhas |
|---|---|---|
| Importar (toolbar, 1 artefato) | `MetadataService.ImportFile` | ação (azul) → uma linha por binário → resumo (verde) |
| Importar em lote (`mods/translated`) | `MetadataService.ImportTranslated` | ação (azul) por artefato → uma linha por binário → resumo do lote |
| Importar edição da entrada | `MetadataService.ImportEntry` | ação (azul) → uma linha por binário |
| Menu nativo ▸ Texto ▸ Importar (apontado) | `apps/ffx/backend/menu` + import apontado (`imported/`) | uma linha por binário apontado (`path — status: destino/motivo`) |
| Exportar texto / multi-escopo | `TextService`/`MetadataService.Export*` | linhas de ação + resumo; `export-multi` grava também o log de ação próprio |
| Importar multi-escopo (appmenu) | `MetadataService.ImportMultiTranslated` | resumo por escopo em `/w/#multi-import`; `import-multi` grava também o log de ação próprio |
| Imagens: extrair/importar por entrada ou lote | `MetadataService.ExtractImage*`, `ImportImage*`, `ImportImages` | ação em lote (azul) → 1 linha de arquivo por container diferente |
| Repack de PSARC | `MetadataService.BuildPsarc*` | ação + resultado por arquivo/parte copiada ou reconstruída |

**Estilo de imagem (diferente do texto):**

- **Sem `common.RecordWrites`**: o container `.dds.phyre` é gravado por
  `ddsphyre` com `os.WriteFile`; a narração é **explícita** (`uilog.Info` +
  `uilog.File` por container).
- **Uma linha de arquivo por container gravado** — o destino é o caminho
  **absoluto em `mods/`**, via `imageModsPath(env, version, id)` =
  `env.ModsPathFor(ddsphyre.RelPath(version, id))`, igual ao import de texto.
- **Detalhe = `importado de <caminho-da-fonte>`** — mostra a origem do `.dds`
  escolhido ou do `.dds.phyre` traduzido.
- **SEM linha de resumo** (`Success`/`Warn`): quem fecha a operação é o
  frontend (toast), igual ao Export/Extract de imagem.

**Helper `imageModsPath`** (`internal/families/ffx/service/image.service.go`):

```go
func imageModsPath(env *common.Env, version common.GameVersion, id string) string {
    return env.ModsPathFor(ddsphyre.RelPath(version, id))
}
```

`env.ModsPathFor` resolve o layout por plataforma via `internal/shared/modslayout`
(`<mods>/<plataforma>/...`, e `<mods>/nsw/<TITLE_ID>/romfs/...` no NSW), em
vez do antigo `<game>/mods/ffx-2_data/...`. O id da textura vira o caminho
real do container no store de mods.

## Regras ao mexer no assunto

1. **Nunca narrar antes da ação.** O log é escrito *depois*: `File` recebe o
   resultado em mãos (`import_log.go` só roda quando o apply voltou).
2. **Nada de `builders`/codecs importando `uilog`.** `uilog` depende do
   runtime do Wails e `builders` é importado por serviços — o gancho de
   gravação fica em `common` (dependência de baixo nível) e a narração, no
   serviço.
3. **O gravador é opt-in e sem custo.** Sem `RecordWrites` ativo,
   `recordWrite` só checa a pilha vazia. Ele nunca muda o comportamento da
   escrita.
4. **Status é rótulo, não número.** `uilog.levelForStatus` deriva a cor:
   `gravado`/`sobrescrito` → sucesso, `falha`/`incompatível` → erro,
   `ignorado`/`já existe` → aviso.
5. **Um binário = uma linha.** Agrupar por idioma detalharia demais: um
   import completo de FFX-2 recompila centenas de binários em 8
   localizações.

## Limitação conhecida

Erros da *fase de coleta* do apply (ex.: `string index out of range`)
chegam como **erro agregado** com os ids dos arquivos afetados
(`failed to update N event(s): [...]`) — a granularidade por binário aí
exige um gancho no motor (`internal/families/ffx/builders/tableapply.go`),
que não foi feito. As gravações em disco, inclusive as que falharam, são
sempre narradas uma a uma.
