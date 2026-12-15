'use client';

import { type MouseEvent, useCallback, useMemo, useRef } from 'react';
import type { TreeCtxNode } from '@/lib/ffx/content-tree/menu-target';
import { entryIdsInNode, isKindRootNode, type SideNode } from '@/lib/ffx/content-tree/model';
import { parseError } from '@/lib/ffx/error-handler';
import { exportLangs } from '@/lib/ffx/export-langs';
import { exportSelection } from '@/lib/ffx/export-selection';
import { entryKindsFor } from '@/lib/ffx/kinds';
import { progressWasShown } from '@/lib/ffx/progress-store';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import type { EntryRow } from '@/lib/ffx/tree-data';
import { exportArtifactBatch, extractImageSelection } from '@/lib/ffx/tree-data';
import {
  exportVbfSelection,
  extractVbfImagesSelection,
  invalidateVbfImage,
  selectVbfImageExtractDir,
} from '@/lib/ffx/vbf';
import { vbfSelection } from '@/lib/ffx/vbf-selection';
import type { EntryView } from '../entry-view-store';
import type { VbfExtractRequest } from './vbf-extract-dialog';

/**
 * Operações da árvore: marcar (checkbox), exportar, extrair e apagar.
 *
 * Saiu do componente porque nada disso é UI — tudo escreve em store, chama o
 * backend ou monta toast. Lê o estado de que precisa por parâmetro, então o
 * ContentTree continua sendo o único dono das assinaturas.
 */
export function useContentTreeActions({
  view,
  ctxNode,
  selectedEntry,
  selectedImageIds,
  setCtxNode,
  openExtractRequest,
}: {
  view: EntryView;
  ctxNode: TreeCtxNode | null;
  selectedEntry: EntryRow | null;
  selectedImageIds: string[];
  setCtxNode: (node: TreeCtxNode | null) => void;
  openExtractRequest: (request: VbfExtractRequest) => void;
}) {
  const { version, actions } = view;
  const extractRequestCounter = useRef(0);

  // O menu do .vbf opera somente sobre os caminhos marcados no container
  // clicado — o nó sob o cursor apenas determina qual container recebe o
  // menu, não troca a seleção por esse nó.
  const vbfPathsForContext = useMemo(
    () =>
      ctxNode?.vbfRoot ? (ctxNode.selectedVbfPaths ?? vbfSelection.pathsOf(ctxNode.vbfRoot)) : [],
    [ctxNode],
  );

  // Checkbox de data/: folha = 1 id; grupo = todos os filhos; raiz do kind
  // = o kind INTEIRO (`whole`), que deduplica a exportação para o artefato
  // bulk único.
  // Checkbox do .vbf: guarda o caminho (diretório = subárvore, expandida
  // pelo backend); inclui imagens e formatos fora do escopo de texto para
  // permitir a extração dos binários originais.
  const checkNode = useCallback(
    (node: SideNode, checked: boolean) => {
      if (node.vbf) {
        const root = node.vbfRoot ?? node.entry?.vbf?.root;
        const path = node.vbfPath ?? node.entry?.vbf?.path ?? '';
        if (root) vbfSelection.set(root, path, checked);
        return;
      }
      if (!node.kind) return;
      // A raiz do kind (kind:<kind>) cobre tudo que a árvore serve dele:
      // marcar ela é marcar o kind inteiro — daí o `whole`.
      const whole = isKindRootNode(node) && checked;
      exportSelection.setMany(version, 'data', node.kind, entryIdsInNode(node), checked, whole);
    },
    [version],
  );

  const onDeleteSelectedImages = useCallback(() => {
    if (selectedImageIds.length === 0) return;
    actions.openImageAction({
      type: 'delete-selection',
      id: selectedImageIds[0],
      ids: selectedImageIds,
      label: `${selectedImageIds.length} imagens selecionadas`,
      duplicates: null,
      source: 'data',
    });
  }, [actions, selectedImageIds]);

  // Exporta TODOS os marcados da árvore de data/ no FORMATO SELECIONADO no
  // topo (JSON | Strings | CSV | XLSX) — textos agrupados por kind e
  // imagens em lote, de QUALQUER nó (pasta, raiz, folha marcada ou não, de
  // qualquer kind). Sem marcados, o nó clicado é o alvo. Exportar nunca
  // desmarca (quem desmarca é o checkbox manual ou o Recarregar).
  //
  // Seleção marcada pela RAIZ do kind (`complete`) deduplica para o
  // artefato bulk único (prefixo tree_ no backend): um arquivo em vez de N.
  const onCtxExport = useCallback(async () => {
    if (!ctxNode || ctxNode.vbfRoot) return;
    const items = entryKindsFor(version).flatMap((kind) => {
      const ids = exportSelection.idsOf(version, 'data', kind);
      return ids.length > 0
        ? [{ kind, ids, complete: exportSelection.completeOf(version, 'data', kind) }]
        : [];
    });
    let imageIds = exportSelection.idsOf(version, 'data', 'images');
    if (items.length === 0 && imageIds.length === 0) {
      // Sem marcados: o nó clicado é o alvo.
      if (ctxNode.entryId && ctxNode.kind === 'images') imageIds = [ctxNode.entryId];
      else if (ctxNode.entryId && ctxNode.kind) {
        items.push({ kind: ctxNode.kind, ids: [ctxNode.entryId], complete: false });
      }
    }
    if (items.length === 0 && imageIds.length === 0) {
      toast.message('Nenhum arquivo marcado para exportar.');
      return;
    }
    try {
      if (items.length > 0) {
        const paths = await exportArtifactBatch(
          items,
          version,
          exportLangs.langsOf(),
          exportSelection.formatOf(),
        );
        if ((paths ?? []).length === 0) {
          toast.info('Nada para exportar.');
        }
        // Modal de progresso mostrou o resumo — sem toast de sucesso.
      }
      if (imageIds.length > 0) {
        const result = await extractImageSelection(imageIds, version);
        const failed = result.failed ?? [];
        const done = result.done ?? [];
        if (failed.length > 0) {
          toast.warning(`Extraídas ${done.length} de ${result.total} imagens.`, {
            description: failed.slice(0, 3).join('; '),
          });
        } else if (done.length > 0) {
          toast.success(`Extraídas ${done.length} imagens selecionadas.`);
        }
      }
    } catch (error) {
      if (!progressWasShown()) toast.error(parseError(error));
    }
  }, [ctxNode, version]);

  const onVbfExtract = useCallback(
    (mode: 'data' | 'choose') => {
      if (!ctxNode?.vbfRoot || vbfPathsForContext.length === 0) return;
      openExtractRequest({
        requestId: ++extractRequestCounter.current,
        root: ctxNode.vbfRoot,
        paths: [...vbfPathsForContext],
        mode,
      });
      setCtxNode(null);
    },
    [ctxNode, openExtractRequest, setCtxNode, vbfPathsForContext],
  );

  const onVbfExtractImages = useCallback(
    (mode: 'default' | 'choose') => {
      if (!ctxNode?.vbfRoot || vbfPathsForContext.length === 0) return;
      const root = ctxNode.vbfRoot;
      const paths = [...vbfPathsForContext];
      setCtxNode(null);
      void (async () => {
        let destRoot = '';
        if (mode === 'choose') {
          destRoot = await selectVbfImageExtractDir();
          if (!destRoot) return;
        }
        try {
          const result = await extractVbfImagesSelection(root, paths, destRoot);
          const failed = result.failed ?? [];
          const done = result.done ?? [];
          if (result.total === 0) {
            toast.info('A seleção não contém imagens compatíveis para extrair.');
          } else if (failed.length > 0) {
            toast.warning(`Extraídas ${done.length} de ${result.total} imagens.`, {
              description: failed.slice(0, 3).join('; '),
            });
          } else {
            toast.success(`Extraídas ${done.length} imagens do .vbf.`);
          }
          if (selectedEntry?.vbf && done.includes(selectedEntry.vbf.path)) {
            invalidateVbfImage(selectedEntry.vbf.root, selectedEntry.vbf.path);
            await actions.selectEntry(selectedEntry);
          }
        } catch (error) {
          toast.error(parseError(error));
        }
      })();
    },
    [actions, ctxNode, selectedEntry, setCtxNode, vbfPathsForContext],
  );

  const onVbfExport = useCallback(() => {
    if (!ctxNode?.vbfRoot || vbfPathsForContext.length === 0) return;
    const root = ctxNode.vbfRoot;
    const paths = [...vbfPathsForContext];
    setCtxNode(null);
    void (async () => {
      const format = exportSelection.formatOf();
      try {
        const exported = await exportVbfSelection(root, format, paths, exportLangs.langsOf());
        if (exported.length === 0) {
          toast.info('A seleção não contém textos compatíveis para extrair.');
          return;
        }
        // O backend agrupa por tipo com um modal de progresso por ação —
        // o resumo (arquivos + destino) aparece lá, sem toast paralelo.
      } catch (error) {
        if (!progressWasShown()) toast.error(parseError(error));
      }
    })();
  }, [ctxNode, setCtxNode, vbfPathsForContext]);

  /**
   * Clique direito na árvore → estado do menu. O atributo `data-node-id`
   * decide o alvo; no .vbf a seleção congelada no clique tem prioridade
   * sobre a marcação atual, e sem marcação o menu opera só no arquivo
   * clicado (uma pasta precisa ser marcada para expandir sua subárvore).
   */
  const onNodeContextMenu = useCallback(
    (event: MouseEvent) => {
      const row = (event.target as HTMLElement).closest('[data-node-id]');
      if (!(row instanceof HTMLElement)) {
        setCtxNode(null);
        return;
      }
      const kind = row.getAttribute('data-node-kind') as TreeCtxNode['kind'] | null;
      const isVbf = row.getAttribute('data-node-vbf') === 'true';
      const id = row.getAttribute('data-node-id') ?? '';
      const label = row.getAttribute('data-node-label') ?? '';
      if (isVbf) {
        const vbfRoot = row.getAttribute('data-node-vbf-root') ?? '';
        const selectedVbfPaths = vbfSelection.pathsOf(vbfRoot);
        const clickedPath = row.getAttribute('data-node-vbf-path') ?? '';
        const isFile = row.getAttribute('data-node-vbf-file') === 'true';
        const paths =
          vbfSelection.countOf(vbfRoot) > 0
            ? selectedVbfPaths
            : isFile && clickedPath
              ? [clickedPath]
              : [];
        setCtxNode(
          vbfRoot && paths.length > 0
            ? { id, label, vbfRoot, vbfPath: clickedPath, selectedVbfPaths: paths }
            : null,
        );
        return;
      }
      // data/: o menu abre em QUALQUER nó (wrapper/pasta inclusos) — o
      // Exportar age sobre os marcados da árvore, não sobre o nó clicado.
      const entryId = row.getAttribute('data-node-entry-id') ?? undefined;
      setCtxNode({ id, kind: kind ?? undefined, label, entryId, source: 'data' });
    },
    [setCtxNode],
  );

  return {
    checkNode,
    onCtxExport,
    onDeleteSelectedImages,
    onVbfExtract,
    onVbfExtractImages,
    onVbfExport,
    onNodeContextMenu,
  };
}
