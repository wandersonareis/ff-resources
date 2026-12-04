'use client';

import { useSelector } from '@tanstack/react-store';
import { RefreshCw } from 'lucide-react';
import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { ImportNodeTarget } from '@/components/dialogs/import/filelist/filelist-import-dialog';
import { SearchControl } from '@/components/entry-view/content-tree/search-control';
import {
  ContentTreeProvider,
  type ContentTreeValue,
} from '@/components/entry-view/content-tree/tree-context';
import { type TreeGroup, TreeList } from '@/components/entry-view/content-tree/tree-list';
import { Button } from '@/components/ui/button';
import { menuTargetOf, type TreeCtxNode } from '@/lib/ffx/content-tree/menu-target';
import { highlightedNodeId, type SideNode } from '@/lib/ffx/content-tree/model';
import type { EntryKind } from '@/lib/ffx/display-names';
import { useExportSelection } from '@/lib/ffx/export-selection';
import { ALL_FF13_KINDS, entryKindsFor, imageKindsFor } from '@/lib/ffx/kinds';
import { openSearchDialog, searchStoreFor } from '@/lib/ffx/search-store';
import { useVbfSelection } from '@/lib/ffx/vbf-selection';
import { partUi } from '@/lib/parts';
import { EntryActionsMenu } from '../entry-actions/entry-actions-menu';
import type { EntryView } from '../entry-view-store';
import { useContentTreeActions } from './use-content-tree-actions';
import { useContentTreeHotkeys } from './use-content-tree-hotkeys';
import type { VbfExtractRequest } from './vbf-extract-dialog';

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
  const { version, store, actions } = view;
  const searchOpen = useSelector(searchStoreFor(version), (state) => state.open);
  // Particularidades de UI do jogo (rótulos, agrupamento de /data).
  const part = partUi(version);
  const roots = useSelector(store, (s) => s.roots);
  const filelistRoots = useSelector(store, (s) => s.filelistRoots);
  const expanded = useSelector(store, (s) => s.expanded);
  const selectedEntry = useSelector(store, (s) => s.selectedEntry);
  const image = useSelector(store, (s) => s.image);
  const loading = useSelector(store, (s) => s.loading);
  const revealedNodeId = useSelector(store, (s) => s.revealedNodeId);
  // Projeção PURA das raízes: sem filtro de busca — a árvore é estável e o
  // reveal do modal só mexe no `expanded`.
  //
  // O FF13 tem UMA raiz por família de texto (`kind:ac`, `kind:resident`…):
  // cada uma já se chama "Residentes (N)", então não usamos o wrapper
  // "Texto" do FFX (ele agrupavários kinds). O N é o número de UNIDADES de
  // texto daquela família (não de arquivos).
  const contentRoots = useMemo(() => roots, [roots]);

  const [ctxNode, setCtxNode] = useState<TreeCtxNode | null>(null);
  const [extractRequest, setExtractRequest] = useState<VbfExtractRequest | null>(null);
  const closeExtractDialog = useCallback(() => setExtractRequest(null), []);
  // Container da árvore: consulta os nós visíveis para o foco por setas e é o
  // ALVO dos hotkeys — o listener só vê eventos que borbulham por aqui (foco
  // dentro da árvore), sem gate por `enabled` que ficaria obsoleto no foco.
  const treeRef = useRef<HTMLDivElement>(null);

  const selection = useExportSelection();
  const vbfSelectionSnapshot = useVbfSelection();
  // Seleção de exportação por kind (checkbox tri-state + menu de contexto).
  // Depende de `byKind`, não do snapshot inteiro: o store preserva a
  // identidade do mapa quando só o formato muda, então trocar JSON/Strings
  // não reconstrói os Set por kind nem a lista de imagens marcadas.
  const selectedByKind = useMemo(() => {
    const out = new Map<EntryKind, ReadonlySet<string>>();
    // Todos os kinds que a árvore pode representar: os da part + os do
    // filelist (que deriva o kind do caminho da unidade e cai em `ztr` no
    // fallback). Sem a lista completa, uma folha de filelist com kind fora
    // do escopo da part marcaria no store sem o checkbox refletir.
    //
    // `ykd` entra pelo mesmo motivo: as telas são folhas dos containers de
    // imagem e, sem a chave, o tri-state as lia como "nunca marcadas" — o
    // container e a pasta ficavam `indeterminate` para sempre depois de
    // marcar (as .txbh apareciam marcadas e as .ykd não).
    const kinds = new Set<EntryKind>([
      ...entryKindsFor(version),
      ...imageKindsFor(version),
      ...ALL_FF13_KINDS,
      'ztr',
      'ykd',
    ]);
    for (const kind of kinds) {
      out.set(kind, new Set(selection.byKind.get(`${version}|${kind}`) ?? []));
    }
    return out;
  }, [selection.byKind, version]);
  const selectedImageIds = useMemo(
    () => [...(selection.byKind.get(`${version}|images`) ?? [])],
    [selection.byKind, version],
  );
  // Alvo do menu: o nó clicado (folha leva o id; grupo/raiz, não).
  const ctxTarget = useMemo(() => menuTargetOf(ctxNode), [ctxNode]);
  const [importTarget, setImportTarget] = useState<ImportNodeTarget | null>(null);
  const [exportOpen, setExportOpen] = useState(false);
  const selectedFilelistCount = useMemo(() => {
    let n = 0;
    for (const [key, ids] of selection.byKind) {
      if (key.startsWith(`${version}|`)) n += ids.length;
    }
    return Math.max(1, n);
  }, [selection, version]);
  const selectedId = useMemo(() => highlightedNodeId(selectedEntry, image), [selectedEntry, image]);

  const treeActions = useContentTreeActions({
    view,
    ctxNode,
    selectedEntry,
    selectedImageIds,
    setCtxNode,
    openExtractRequest: setExtractRequest,
  });

  useContentTreeHotkeys({
    view,
    treeRef,
    selectedImageIds,
    deleteSelectedImages: treeActions.onDeleteSelectedImages,
  });

  const onSelect = useCallback((node: SideNode) => void actions.selectNode(node), [actions]);
  // O valor do contexto é MEMOIZADO: sem isso todo item da árvore re-renderiza
  // a cada tecla de estado da view (o provider antigo era remontado a cada
  // render — known issue registrada no tree-context).
  const treeValue: ContentTreeValue = useMemo(
    () => ({
      expanded,
      selectedId,
      selectedByKind,
      vbfSelectionByRoot: vbfSelectionSnapshot.byRoot,
      typeLabels: part.typeLabels,
      onToggle: actions.toggleNode,
      onSelect,
      onCheck: treeActions.checkNode,
    }),
    [
      expanded,
      selectedId,
      selectedByKind,
      vbfSelectionSnapshot.byRoot,
      actions,
      onSelect,
      treeActions.checkNode,
      part.typeLabels,
    ],
  );

  // Reveal do modal: o caminho já entrou no `expanded` no mesmo patch, então
  // o nó está no DOM — só rolar até ele e limpar o pedido.
  useEffect(() => {
    if (!revealedNodeId) return;
    const attribute = `[data-node-id="${revealedNodeId.replace(/["\\]/g, '\\$&')}"]`;
    treeRef.current?.querySelector<HTMLElement>(attribute)?.scrollIntoView({ block: 'nearest' });
    actions.consumeRevealedNode();
  }, [revealedNodeId, actions]);

  // A árvore do FF13 combina duas fontes: o índice dos filelists (game root /
  // árvore extraída) e os arquivos .ztr de data/partN. O grupo de filelists
  // vem PRIMEIRO (é o mapa do jogo); cada grupo só aparece quando tem nó —
  // nada de seção vazia.
  const groups: TreeGroup[] = [
    ...(filelistRoots.length > 0
      ? [{ id: 'filelist', label: part.filelistGroupLabel, nodes: filelistRoots }]
      : []),
    { id: 'data', label: part.dataGroupLabel, nodes: contentRoots },
  ];

  return (
    // A largura vem do ResizablePanel (o `defaultSize`/layout salvo fica no
    // grupo); o `border-r` saiu daqui porque a própria divisória é o handle.
    <aside className="h-full w-full p-2 flex flex-col min-h-0">
      <div className="flex items-center justify-between font-semibold px-2">
        <span className="text-primary text-lg font-malva-medium">Conteúdo</span>
        <Button
          variant="ghost"
          size="icon"
          disabled={loading}
          onClick={() => void actions.coldReload()}
          aria-label="Recarregar"
        >
          <RefreshCw size={20} className={loading ? 'animate-spin' : undefined} />
        </Button>
      </div>
      <SearchControl onOpen={() => openSearchDialog(version)} />
      <EntryActionsMenu
        view={view}
        target={ctxTarget}
        onOpenChange={(open) => {
          if (!open) setCtxNode(null);
        }}
        onExport={() => void treeActions.onCtxExport()}
        onFilelistImport={() => {
          if (!ctxTarget?.id) return;
          setImportTarget({
            kind: ctxTarget.kind,
            id: ctxTarget.id,
            label: ctxTarget.label,
            variant: ctxTarget.variant,
            image: ctxTarget.kind === 'images',
          });
        }}
        onFilelistExport={() => {
          if (treeActions.startFilelistExport()) setExportOpen(true);
        }}
        selectedImageCount={selectedImageIds.length}
        onExtractImageSelection={(source) => void treeActions.onExtractSelectedImages(source)}
        onDeleteImageSelection={treeActions.onDeleteSelectedImages}
        onVbfExtract={treeActions.onVbfExtract}
        onVbfExtractImages={treeActions.onVbfExtractImages}
        onVbfExport={treeActions.onVbfExport}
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
          <ContentTreeProvider value={treeValue}>
            <TreeList
              treeRef={treeRef}
              groups={groups}
              onNodeContextMenu={treeActions.onNodeContextMenu}
            />
          </ContentTreeProvider>
        </div>
      </EntryActionsMenu>
      {importTarget !== null ? (
        <Suspense fallback={null}>
          <FilelistImportDialog
            open
            target={importTarget}
            version={version}
            onOpenChange={(openNow) => {
              if (!openNow) setImportTarget(null);
            }}
            onDone={() => void view.actions.reload()}
          />
        </Suspense>
      ) : null}
      {exportOpen ? (
        <Suspense fallback={null}>
          <FilelistExportDialog
            open
            count={selectedFilelistCount}
            onOpenChange={setExportOpen}
            onConfirm={() => {
              setExportOpen(false);
              void treeActions.runFilelistExport();
            }}
          />
        </Suspense>
      ) : null}
      {extractRequest !== null ? (
        <Suspense fallback={null}>
          <VbfExtractDialog
            key={extractRequest.requestId}
            request={extractRequest}
            onClose={closeExtractDialog}
            onDone={() => {
              setExtractRequest(null);
              void actions.coldReload();
            }}
          />
        </Suspense>
      ) : null}
      {searchOpen ? (
        <Suspense fallback={null}>
          <SearchDialog view={view} />
        </Suspense>
      ) : null}
    </aside>
  );
}
