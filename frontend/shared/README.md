# @ff-resources/ui

Pacote local, **Wails-agnostic**, com os componentes/contratos React + TS
compartilhados entre os apps `ffx` e `ff13`.

Regra de ouro: este pacote **não importa** `bindings/*` gerados pelo Wails.
Cada app injeta um adapter (`GameApi`) e o pacote só conhece a interface.

**Fronteira:** entra aqui só o que os **dois** apps usam. Código de um app só
(`vbf`, `parts`, `kinds`, `game-version`, `config-store`, `export-langs`, o
stack de imagens específico...) fica no app; DTO/pacote de uma família Go fica
na família.

## O que vive aqui

| Módulo                                                                     | Conteúdo                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| -------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `src/components/ui/*`                                                      | primitivas shadcn (alert, badge, button, checkbox, collapsible, context-menu, dialog, dropdown-menu, input, label, popover, progress, resizable, scroll-area, separator, sheet, sonner, table, tabs, tooltip)                                                                                                                                                                                                                                                                                                                                                                                       |
| `src/editor/*`                                                             | editor de texto do jogo + helpers: `game-text-editor`, extensões do Tiptap, `game-text-parser`, `game-text-format`, `game-text-tags`, `tag-catalog`, `plain-text`, `protected-tags`, `find-in-text`, `leading-padding`, `blank-us`, `bytes`, `clipboard`                                                                                                                                                                                                                                                                                                                                            |
| `src/app/*`                                                                | stores e helpers de app (agnósticos de jogo): `statusbar-store`, `progress-store`, `operation-result-store`, `find-store`, `find-types`, `shortcuts`, `layout-storage`, `tab-storage`, `use-persisted-layout`, `use-wails-event`, `error-handler`, `hash-ref`, `display-names`, `tree-data`, `export-selection`, `edit-draft`, `save-all`, `prune-confirm-store`, `toast-logged`, `env`, `active-file-store`, `delete-orphan-store`, `image-info-store`, `image-export-selection`, `search-store`, `config-dialog-store`, `updater-types`, `update-banner-state`, `log-window-store`, `uilog-store` |
| `src/components/log-panel.tsx`, `log-panel-controls.tsx`, `log-drawer.tsx` | painel/controles/drawer de logs (host web e componente da janela)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `src/components/progress-notifier.tsx`                                     | notificações do progresso em lote                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `src/components/window/log-window.tsx`                                     | host da janela filha de logs                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `src/components/appmenu/*`                                                 | telas exclusivas do menu nativo (só appmenu usa): `image-extract-window`, `use-image-extract`, `image-extract-{list,preview-pane,format-selector,collision-dialog}` — janela `/w/#image-extract`, fluxo apontado independente do app                                                                                                                                                                                                                                                                                                                                                                |
| `src/components/header/*`                                                  | `log-window-toggle`, `export-format-menu`, `theme-toggle`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `src/components/dialogs/*`                                                 | `delete-orphan-dialog`, `mods-toggle-guard-dialog`, `image-duplicate-list`, `prune-orphans-dialog`, `operation-result-{dialog,host}` (conclusão de export/import/extração/build; caminho de destino clicável abre no gerenciador de arquivos via `GameApi.revealPath`), `translation/translation-cell-dialog`                                                                                                                                                                                                                                                                                       |
| `src/components/entry-view/**`                                             | `entry-table-{header,body,empty}`, `table-bar`, colunas puras, `content-tree/*`, `search-control`, `image-panel/{use-image-preview,image-preview,image-export-format-menu}`, `find/find-bar`                                                                                                                                                                                                                                                                                                                                                                                                        |
| `src/components/game-text-view.tsx`                                        | renderizador de texto do jogo (chips de tag)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `src/components/progress/progress-modal.tsx`                               | modal de progresso — INDETERMINADO por padrão (sem passos/totais); determinado só quando o chamador declara `Steps`/`StepsWithTotals`; estado final reusa o corpo de conclusão compartilhado                                                                                                                                                                                                                                                                                                                                                                                                        |
| `src/dto.ts`                                                               | tipos canônicos do DTO de texto (espelham `internal/shared/dto` no Go) + fábricas `textRow`/`fileEntry`/`metadata`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `src/lib/utils.ts`                                                         | `cn`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `src/theme.tsx`                                                            | `ThemeProvider`/`useTheme` (API compatível com `next-themes`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `src/api/GameApi.ts`                                                       | contrato de UI que cada app implementa (texto, imagens, log e plataforma: `openWindow`/`closeWindow`/`setTheme`/`getUILog`/`clearUILog`)                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `src/api/ApiProvider.tsx`                                                  | `ApiProvider` + `useApi()` — injeção do adapter                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `src/api/registry.ts`                                                      | `setCurrentApi`/`getCurrentApi` para os módulos fora do React (stores/loaders)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `src/api/appTypes.ts`                                                      | `PrunedRowView`, `TextSearchMatch/Result/Response`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `src/app/content-tree/model.ts`                                            | `SideNode` (contrato da árvore) + `entryNodeId`/`highlightedNodeId`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `vite-aliases.mjs`                                                         | mapa de aliases compartilhado entre Vite e Vitest dos apps                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |

## Como os apps consomem

FFX e FF13 são **Vite + React puro** (react@latest = 19.3.1); os dois usam o
mesmo mapa de aliases (`vite-aliases.mjs`):

```ts
import { sharedAliases } from '../../../frontend/shared/vite-aliases.mjs';

resolve: {
  dedupe: ['react', 'react-dom', 'cn', 'radix-ui', '@tiptap/core', ...],
  alias: {
    ...sharedAliases(here),
    '@/bindings': path.resolve(here, 'bindings'), // do app
  },
},
```

Assim os componentes continuam importando `@/components/ui/...`,
`@/components/editor/...` e `@/lib/ffx/<helper>` — mas a implementação vem
do pacote, sem duplicação.

> O `@ff-resources/ui` instalado em `apps/*/frontend/node_modules` é uma
> **cópia** (dependência `file:`), não um symlink. Depois de criar/renomear
> arquivo aqui, rode `bun install` no app (ou `task install`) para o
> `tsc`/`tsrs` enxergar o arquivo novo — o Vite dev resolve pelo alias e não
> precisa do reinstall.

O adapter de cada app fica em `src/api.ts` e é injetado no `main.tsx`:

```tsx
<Providers>
  <ApiProvider api={ffxApi /* ou ff13Api */}>
    <App />
  </ApiProvider>
</Providers>;
```

> **Tailwind:** o pacote fica fora da raiz do app, então o CSS de cada app
> declara `@source "../../../../../frontend/shared/src";` para o scanner do
> Tailwind v4 ver as classes dos componentes compartilhados.

> **Fontes são por app:** o FFX usa Malva + Geist Mono (`apps/ffx/frontend/src/app/fonts.css`);
> o FF13 usa NewRodin Pro DB (fonte do jogo) + Fira Code (`apps/ff13/frontend/src/app/fonts.css`).
> Os arquivos ficam em `public/fonts/` de cada app.

## Testes, lint e typecheck do pacote

O pacote tem suíte, Biome, Oxlint e tsrs próprios (mesmas regras dos apps):

```powershell
cd frontend/shared
bun install          # dependências do pacote (inclui vitest/jsdom/biome/oxlint/tsrs)
bun run test         # vitest run --coverage
bun run check:all    # Biome + Oxlint + tsrs
```

Na raiz: `task install:shared`, `task test:shared` e `task check:shared`.

Os testes ficam ao lado do código (`src/**/*.test.ts(x)`) e usam
`setCurrentApi()` para injetar um `GameApi` fake (é o ponto de injeção do
pacote — nada de mockar bindings Wails, que aqui não existem).

## Árvore (data-driven)

- `SideNode` carrega `type` (não traduzido): `folder`, `file`, `system`,
  `mission`, `event`, `zone`, `book`, `review`, `ac`, `text`…
- O backend manda só os dados + `type`; o frontend monta os nós
  (árvore de unidades no FF13; grupos de evento no FFX).
- Render: `TreeList` recebe `TreeGroup[]`; o app injeta `typeLabels`/
  `typeIcons` no `ContentTreeProvider` (i18n) e, se quiser controle total,
  um `renderItem(node, depth, defaultContent)`.
- Nenhum texto de exibição vem do backend: o backend permanece em inglês.

## O que fica por app (de propósito)

- `vbf.ts`, `vbf-selection.ts`, `vbf-path.ts`, `vbf-extract-dialog` (FFX).
- `lib/parts/*`, `kinds`, `game-version`, `language-labels`, `text-kind`,
  `image-quads`, `filelist*`, `export-output`, `export-langs`
  (`defaultLang` do FFX vs `DEFAULT_LANG` do FF13), `config-store`.
- `components/entry-view/{entry-view-store,use-entry-table-columns,use-entry-find,translated-column,content-tree/*}`:
  dependem do store local da view, que é diferente por app.
- `image-action-{dialogs,shared}`, `image-delete-*`, `image-extract-dialog`,
  `image-replicate-dialog`, `image-info-panel`: texto/comportamento de
  `.imgb` (FFX) vs tabela de container (FF13).
- `providers.tsx` (o `UpdateBanner` é diferente por app) e `update-banner.tsx`.
- `translation-dialog` e `use-entry-table-hotkeys`: dependem do `EntryView`
  do app.
