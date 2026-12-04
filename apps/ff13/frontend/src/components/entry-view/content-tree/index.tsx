'use client';

import { lazy, Suspense } from 'react';
import { ContentTreeProvider } from '@/components/entry-view/content-tree/tree-context';
import { TreeList } from '@/components/entry-view/content-tree/tree-list';
import { openSearchDialog } from '@/lib/ffx/search-store';
import { EntryActionsMenu } from '../entry-actions/entry-actions-menu';
import type { EntryView } from '../entry-view-store';
import { TreeHeader } from './tree-header';
import { useContentTree } from './use-content-tree';

/** Diálogos da árvore só entram no boot quando o fluxo é aberto. */
const FilelistImportDialog = lazy(() =>
  import('@/components/dialogs/import/filelist/filelist-import-dialog').then((module) => ({
    default: module.FilelistImportDialog,
  })),
);
const FilelistExportDialog = lazy(() =>
  import('@/components/dialogs/filelist-export-dialog').then((module) => ({
    default: module.FilelistExportDialog,
  })),
);
const VbfExtractDialog = lazy(() =>
  import('./vbf-extract-dialog').then((module) => ({ default: module.VbfExtractDialog })),
);
const SearchDialog = lazy(() =>
  import('../search/search-dialog').then((module) => ({ default: module.SearchDialog })),
);

/**
 * Sidebar da aba: árvore de kinds/grupos/arquivos com expandir, seleção de
 * exportação (checkbox tri-state), menu de contexto (Exportar / Abrir até o
 * arquivo / Deletar) e navegação por teclado. A busca vive no MODAL
 * (SearchControl é só o gatilho visual + Ctrl+K) e um resultado clicado
 * revela o arquivo aqui (revealNodePath + scroll).
 *
 * O estado da árvore vive no store da view; aqui ficam só o que é local
 * (nó do menu e requisição de extração) e a projeção desses dados para a
 * árvore. Operações => use-content-tree-actions, teclado =>
 * use-content-tree-hotkeys, render => tree-list.
 */
export function ContentTree({ view }: { view: EntryView }) {
  const tree = useContentTree({ view });
  const { ctxTarget } = tree;

  return (
    // A largura vem do ResizablePanel (o `defaultSize`/layout salvo fica no
    // grupo); o `border-r` saiu daqui porque a própria divisória é o handle.
    <aside className="h-full w-full p-2 flex flex-col min-h-0">
      <TreeHeader
        loading={tree.loading}
        onReload={() => void tree.actions.coldReload()}
        onOpenSearch={() => openSearchDialog(tree.version)}
      />
      <EntryActionsMenu
        view={view}
        target={ctxTarget}
        onOpenChange={(open) => {
          if (!open) tree.setCtxNode(null);
        }}
        onExport={() => void tree.treeActions.onCtxExport()}
        onFilelistImport={() => {
          if (!ctxTarget?.id) return;
          tree.setImportTarget({
            kind: ctxTarget.kind,
            id: ctxTarget.id,
            label: ctxTarget.label,
            variant: ctxTarget.variant,
            image: ctxTarget.kind === 'images',
          });
        }}
        onFilelistExport={() => {
          if (tree.treeActions.startFilelistExport()) tree.setExportOpen(true);
        }}
        selectedImageCount={tree.selectedImageIds.length}
        onExtractImageSelection={(source) => void tree.treeActions.onExtractSelectedImages(source)}
        onDeleteImageSelection={tree.treeActions.onDeleteSelectedImages}
        onVbfExtract={tree.treeActions.onVbfExtract}
        onVbfExtractImages={tree.treeActions.onVbfExtractImages}
        onVbfExport={tree.treeActions.onVbfExport}
      >
        {/* O filho direto do ContextMenuTrigger precisa ser ELEMENTO DOM: o
            `asChild` do Radix encaminha a ele o `onContextMenu` que grava a
            posição do clique e cancela o menu do navegador. ContentTreeProvider
            não é DOM e descarta essas props — sem este wrapper o menu abre em
            (0,0) e o menu nativo aparece por cima. */}
        {/* Fonte da árvore em 11px SÓ no FF13: os rótulos de grupo e os
            itens vêm de @ff-resources/ui com tamanhos fixos (text-xs e
            text-[0.675rem]), então o override precisa alcançar os
            descendentes. `data-node-button` é o hook do próprio TreeItem. */}
        <div className="flex min-h-0 flex-1 flex-col [&_small]:text-[11px] [&_[data-node-button]]:text-[11px]">
          <ContentTreeProvider value={tree.treeValue}>
            <TreeList
              treeRef={tree.treeRef}
              groups={tree.groups}
              onNodeContextMenu={tree.treeActions.onNodeContextMenu}
            />
          </ContentTreeProvider>
        </div>
      </EntryActionsMenu>
      {tree.importTarget !== null ? (
        <Suspense fallback={null}>
          <FilelistImportDialog
            open
            target={tree.importTarget}
            version={tree.version}
            onOpenChange={(openNow) => {
              if (!openNow) tree.setImportTarget(null);
            }}
            onDone={() => void view.actions.reload()}
          />
        </Suspense>
      ) : null}
      {tree.exportOpen ? (
        <Suspense fallback={null}>
          <FilelistExportDialog
            open
            count={tree.selectedFilelistCount}
            onOpenChange={tree.setExportOpen}
            onConfirm={() => {
              tree.setExportOpen(false);
              void tree.treeActions.runFilelistExport();
            }}
          />
        </Suspense>
      ) : null}
      {tree.extractRequest !== null ? (
        <Suspense fallback={null}>
          <VbfExtractDialog
            key={tree.extractRequest.requestId}
            request={tree.extractRequest}
            onClose={tree.closeExtractDialog}
            onDone={() => {
              tree.setExtractRequest(null);
              void tree.actions.coldReload();
            }}
          />
        </Suspense>
      ) : null}
      {tree.searchOpen ? (
        <Suspense fallback={null}>
          <SearchDialog view={view} />
        </Suspense>
      ) : null}
    </aside>
  );
}
