import path from 'node:path';

/**
 * Aliases do pacote local @ff-resources/ui, compartilhados pelo Vite e pelo
 * Vitest dos apps ffx e ff13.
 *
 * `appDir` = diretório do frontend do app (apps/<app>/frontend).
 * Os aliases do pacote vêm ANTES do alias genérico '@', porque o alias é
 * prefixo: '@' sozinho capturaria '@/components/ui' e quebraria o import.
 */
export function sharedAliases(appDir) {
  const shared = path.resolve(appDir, '../../../frontend/shared/src');
  return {
    'next-themes': path.resolve(shared, 'theme.tsx'),
    '@ff-resources/ui': shared,
    '@/components/ui': path.resolve(shared, 'components/ui'),
    '@/components/editor': path.resolve(shared, 'editor'),
    '@/lib/utils': path.resolve(shared, 'lib/utils.ts'),
    '@/lib/ffx/game-text-parser': path.resolve(shared, 'editor/game-text-parser.ts'),
    '@/lib/ffx/game-text-format': path.resolve(shared, 'editor/game-text-format.ts'),
    '@/lib/ffx/game-text-tags': path.resolve(shared, 'editor/game-text-tags.ts'),
    '@/lib/ffx/plain-text': path.resolve(shared, 'editor/plain-text.ts'),
    '@/lib/ffx/find-in-text': path.resolve(shared, 'editor/find-in-text.ts'),
    '@/lib/ffx/protected-tags': path.resolve(shared, 'editor/protected-tags.ts'),
    '@/lib/ffx/leading-padding': path.resolve(shared, 'editor/leading-padding.ts'),
    '@/lib/ffx/blank-us': path.resolve(shared, 'editor/blank-us.ts'),
    '@/lib/ffx/bytes': path.resolve(shared, 'editor/bytes.ts'),
    '@/lib/ffx/clipboard': path.resolve(shared, 'editor/clipboard.ts'),
    '@/lib/ffx/tag-catalog': path.resolve(shared, 'editor/tag-catalog.ts'),
    '@/lib/ffx/statusbar-store': path.resolve(shared, 'app/statusbar-store.ts'),
    '@/lib/ffx/progress-store': path.resolve(shared, 'app/progress-store.ts'),
    '@/lib/ffx/use-wails-event': path.resolve(shared, 'app/use-wails-event.ts'),
    '@/lib/ffx/shortcuts': path.resolve(shared, 'app/shortcuts.ts'),
    '@/lib/ffx/layout-storage': path.resolve(shared, 'app/layout-storage.ts'),
    '@/lib/ffx/tab-storage': path.resolve(shared, 'app/tab-storage.ts'),
    '@/lib/ffx/use-persisted-layout': path.resolve(shared, 'app/use-persisted-layout.ts'),
    '@/lib/ffx/error-handler': path.resolve(shared, 'app/error-handler.ts'),
    '@/lib/ffx/hash-ref': path.resolve(shared, 'app/hash-ref.ts'),
    '@/lib/ffx/find-store': path.resolve(shared, 'app/find-store.ts'),
    '@/lib/ffx/display-names': path.resolve(shared, 'app/display-names.ts'),
    '@/lib/ffx/content-tree/model': path.resolve(shared, 'app/content-tree/model.ts'),
    '@/lib/ffx/tree-data': path.resolve(shared, 'app/tree-data.ts'),
    '@/lib/ffx/export-selection': path.resolve(shared, 'app/export-selection.ts'),
    '@/lib/ffx/toast-logged': path.resolve(shared, 'app/toast-logged.ts'),
    '@/lib/ffx/prune-confirm-store': path.resolve(shared, 'app/prune-confirm-store.ts'),
    '@/lib/ffx/edit-draft': path.resolve(shared, 'app/edit-draft.ts'),
    '@/lib/ffx/save-all': path.resolve(shared, 'app/save-all.ts'),
    '@/lib/ffx/active-file-store': path.resolve(shared, 'app/active-file-store.ts'),
    '@/lib/ffx/delete-orphan-store': path.resolve(shared, 'app/delete-orphan-store.ts'),
    '@/lib/ffx/image-export-selection': path.resolve(shared, 'app/image-export-selection.ts'),
    '@/lib/ffx/image-info-store': path.resolve(shared, 'app/image-info-store.ts'),
    '@/lib/ffx/update-banner-state': path.resolve(shared, 'app/update-banner-state.ts'),
    '@/lib/ffx/updater-types': path.resolve(shared, 'app/updater-types.ts'),
    '@/lib/ffx/search-store': path.resolve(shared, 'app/search-store.ts'),
    '@/lib/ffx/config-dialog-store': path.resolve(shared, 'app/config-dialog-store.ts'),
    '@/lib/ffx/find-types': path.resolve(shared, 'app/find-types.ts'),
    '@/lib/ffx/env': path.resolve(shared, 'app/env.ts'),
    '@/lib/ffx/log-window-store': path.resolve(shared, 'app/log-window-store.ts'),
    '@/lib/ffx/uilog-store': path.resolve(shared, 'app/uilog-store.ts'),
    '@/components/log-panel': path.resolve(shared, 'components/log-panel.tsx'),
    '@/components/log-panel-controls': path.resolve(shared, 'components/log-panel-controls.tsx'),
    '@/components/log-drawer': path.resolve(shared, 'components/log-drawer.tsx'),
    '@/components/progress-notifier': path.resolve(shared, 'components/progress-notifier.tsx'),
    '@/components/window/log-window': path.resolve(shared, 'components/window/log-window.tsx'),
    '@/components/window/convert-window': path.resolve(
      shared,
      'components/window/convert-window.tsx',
    ),
    '@/components/window/populate-window': path.resolve(
      shared,
      'components/window/populate-window.tsx',
    ),
    '@/components/window/splitjoin-window': path.resolve(
      shared,
      'components/window/splitjoin-window.tsx',
    ),
    '@/components/appmenu/image-extract-window': path.resolve(
      shared,
      'components/appmenu/image-extract-window.tsx',
    ),
    '@/components/appmenu/image-import-window': path.resolve(
      shared,
      'components/appmenu/image-import-window.tsx',
    ),
    '@/components/appmenu/text-export-window': path.resolve(
      shared,
      'components/appmenu/text-export-window.tsx',
    ),
    '@/components/appmenu/text-import-window': path.resolve(
      shared,
      'components/appmenu/text-import-window.tsx',
    ),
    '@/components/appmenu/multi-import-window': path.resolve(
      shared,
      'components/appmenu/multi-import-window.tsx',
    ),
    '@/components/header/log-window-toggle': path.resolve(
      shared,
      'components/header/log-window-toggle.tsx',
    ),
    '@/components/header/export-format-menu': path.resolve(
      shared,
      'components/header/export-format-menu.tsx',
    ),
    '@/components/header/theme-toggle': path.resolve(shared, 'components/header/theme-toggle.tsx'),
    '@/components/dialogs/delete-orphan-dialog': path.resolve(
      shared,
      'components/dialogs/delete-orphan-dialog.tsx',
    ),
    '@/components/dialogs/mods-toggle-guard-dialog': path.resolve(
      shared,
      'components/dialogs/mods-toggle-guard-dialog.tsx',
    ),
    '@/components/dialogs/image-duplicate-list': path.resolve(
      shared,
      'components/dialogs/image-duplicate-list.tsx',
    ),
    '@/components/dialogs/prune-orphans-dialog': path.resolve(
      shared,
      'components/dialogs/prune-orphans-dialog.tsx',
    ),
    '@/components/entry-view/image-panel/image-export-format-menu': path.resolve(
      shared,
      'components/entry-view/image-panel/image-export-format-menu.tsx',
    ),
    '@/components/entry-view/find/find-bar': path.resolve(
      shared,
      'components/entry-view/find/find-bar.tsx',
    ),
    '@/components/game-text-view': path.resolve(shared, 'components/game-text-view.tsx'),
    '@/components/progress/progress-modal': path.resolve(
      shared,
      'components/progress/progress-modal.tsx',
    ),
    '@/components/entry-view/entry-table/entry-table-empty': path.resolve(
      shared,
      'components/entry-view/entry-table/entry-table-empty.tsx',
    ),
    '@/components/entry-view/content-tree/search-control': path.resolve(
      shared,
      'components/entry-view/content-tree/search-control.tsx',
    ),
    '@/components/entry-view/content-tree/tree-context': path.resolve(
      shared,
      'components/entry-view/content-tree/tree-context.tsx',
    ),
    '@/components/entry-view/content-tree/tree-item': path.resolve(
      shared,
      'components/entry-view/content-tree/tree-item.tsx',
    ),
    '@/components/entry-view/content-tree/tree-list': path.resolve(
      shared,
      'components/entry-view/content-tree/tree-list.tsx',
    ),
    '@/lib/ffx/entry-progress': path.resolve(shared, 'app/entry-progress.ts'),
    '@/components/entry-view/entry-table/table-types': path.resolve(
      shared,
      'components/entry-view/entry-table/table-types.ts',
    ),
    '@/components/entry-view/entry-table/entry-table-header': path.resolve(
      shared,
      'components/entry-view/entry-table/entry-table-header.tsx',
    ),
    '@/components/entry-view/entry-table/entry-table-body': path.resolve(
      shared,
      'components/entry-view/entry-table/entry-table-body.tsx',
    ),
    '@/components/entry-view/entry-table/table-bar': path.resolve(
      shared,
      'components/entry-view/entry-table/table-bar.tsx',
    ),
    '@/components/entry-view/entry-table/columns/editable-cell': path.resolve(
      shared,
      'components/entry-view/entry-table/columns/editable-cell.tsx',
    ),
    '@/components/entry-view/entry-table/columns/index-column': path.resolve(
      shared,
      'components/entry-view/entry-table/columns/index-column.tsx',
    ),
    '@/components/entry-view/entry-table/columns/linked-cell': path.resolve(
      shared,
      'components/entry-view/entry-table/columns/linked-cell.tsx',
    ),
    '@/components/entry-view/entry-table/columns/name-column': path.resolve(
      shared,
      'components/entry-view/entry-table/columns/name-column.tsx',
    ),
    '@/components/entry-view/entry-table/columns/original-column': path.resolve(
      shared,
      'components/entry-view/entry-table/columns/original-column.tsx',
    ),
    '@/components/entry-view/image-panel/use-image-preview': path.resolve(
      shared,
      'components/entry-view/image-panel/use-image-preview.ts',
    ),
    '@/components/entry-view/image-panel/image-preview': path.resolve(
      shared,
      'components/entry-view/image-panel/image-preview.tsx',
    ),
  };
}
