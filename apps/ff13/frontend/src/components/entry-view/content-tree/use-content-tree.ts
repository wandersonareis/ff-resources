import { useSelector } from '@tanstack/react-store';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { ImportNodeTarget } from '@/components/dialogs/import/filelist/filelist-import-dialog';
import type { ContentTreeValue } from '@/components/entry-view/content-tree/tree-context';
import type { TreeGroup } from '@/components/entry-view/content-tree/tree-list';
import { menuTargetOf, type TreeCtxNode } from '@/lib/ffx/content-tree/menu-target';
import { highlightedNodeId, type SideNode } from '@/lib/ffx/content-tree/model';
import type { EntryKind } from '@/lib/ffx/display-names';
import { useExportSelection } from '@/lib/ffx/export-selection';
import { ALL_FF13_KINDS, entryKindsFor, imageKindsFor } from '@/lib/ffx/kinds';
import { searchStoreFor } from '@/lib/ffx/search-store';
import { useVbfSelection } from '@/lib/ffx/vbf-selection';
import { partUi } from '@/lib/parts';
import type { EntryView } from '../entry-view-store';
import { useContentTreeActions } from './use-content-tree-actions';
import { useContentTreeHotkeys } from './use-content-tree-hotkeys';
import type { VbfExtractRequest } from './vbf-extract-dialog';

/**
 * Estado e projeções da árvore: roots/expansão/seleção da view, seleção de
 * exportação, menu de contexto, reveal e a requisição de extração VBF.
 */
export function useContentTree({ view }: { view: EntryView }) {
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

  return {
    version,
    actions,
    searchOpen,
    part,
    expanded,
    loading,
    treeRef,
    ctxNode,
    setCtxNode,
    ctxTarget,
    importTarget,
    setImportTarget,
    exportOpen,
    setExportOpen,
    selectedFilelistCount,
    extractRequest,
    setExtractRequest,
    closeExtractDialog,
    selectedImageIds,
    treeActions,
    treeValue,
    groups,
  };
}
