'use client';

import { type MouseEvent, useCallback, useRef, useState } from 'react';
import type { TreeCtxNode } from '@/lib/ffx/content-tree/menu-target';
import {
  buildNodeIndex,
  isKindRootNode,
  nodeEntries,
  type SideNode,
  unloadedImageContainers,
} from '@/lib/ffx/content-tree/model';
import type { EntryKind } from '@/lib/ffx/display-names';
import { parseError } from '@/lib/ffx/error-handler';
import { exportLangs } from '@/lib/ffx/export-langs';
import { exportOptionsOf, exportOutput } from '@/lib/ffx/export-output';
import { exportSelection, type SelectionSource } from '@/lib/ffx/export-selection';
import { ALL_FF13_KINDS, entryKindsFor } from '@/lib/ffx/kinds';
import { progressWasShown } from '@/lib/ffx/progress-store';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import { exportArtifactBatch, extractImageFiles, extractImageSelection } from '@/lib/ffx/tree-data';
import type { EntryView } from '../entry-view-store';

/** Um item de texto do plano de export (um por kind, com o `complete` dele). */
interface ExportTextItem {
  kind: EntryKind;
  ids: string[];
  complete: boolean;
}

/** Plano congelado do Exportar: textos por kind + imagens, tudo de UMA fonte. */
interface ExportPlan {
  items: ExportTextItem[];
  imageIds: string[];
}

const planIsEmpty = (plan: ExportPlan): boolean =>
  plan.items.length === 0 && plan.imageIds.length === 0;

const planCount = (plan: ExportPlan): number =>
  plan.imageIds.length + plan.items.reduce((n, it) => n + it.ids.length, 0);

/** Fonte (árvore) de um nó: filelist explícito no nó/entry; o resto é data/. */
function sourceOf(node: SideNode): SelectionSource {
  return node.filelist || node.entry?.source === 'filelist' ? 'filelist' : 'data';
}

/**
 * Operações da árvore: marcar (checkbox), exportar, extrair e apagar.
 *
 * Saiu do componente porque nada disso é UI — tudo escreve em store, chama o
 * backend ou monta toast. Lê o estado de que precisa por parâmetro, então o
 * ContentTree continua sendo o único dono das assinaturas.
 *
 * A marcação vive no `exportSelection` compartilhado, separada POR FONTE
 * (data/ e filelist não compartilham bucket): o Exportar de qualquer nó
 * exporta TODOS os marcados da árvore daquele nó — nunca os da outra, nunca
 * só os do kind clicado. Sem nenhum marcado na fonte, o nó clicado é o alvo.
 * Exportar nunca desmarca; quem desmarca é o checkbox manual ou o botão
 * Recarregar (coldReload limpa a seleção da versão).
 */
export function useContentTreeActions({
  view,
  ctxNode,
  selectedDataImageIds,
  selectedFilelistImageIds,
  setCtxNode,
}: {
  view: EntryView;
  ctxNode: TreeCtxNode | null;
  selectedDataImageIds: string[];
  selectedFilelistImageIds: string[];
  setCtxNode: (node: TreeCtxNode | null) => void;
}) {
  const { version, actions } = view;
  // O menu de contexto fecha quando o diálogo abre e o ctxNode vira null;
  // o plano do export do filelist é congelado AQUI para o confirmar do
  // diálogo não depender do estado do menu.
  const filelistExportPlan = useRef<ExportPlan | null>(null);
  const [filelistExportCount, setFilelistExportCount] = useState(0);

  /**
   * Checkbox da árvore. Folha = as entradas do próprio nó; grupo = todas as
   * folhas abaixo (o kind de cada uma, porque um diretório do filelist pode
   * misturar texto e imagem). A raiz de kind de data/ marca o kind INTEIRO
   * (`whole`), que deduplica a exportação para o artefato bulk único.
   *
   * Grupo ainda NÃO CARREGADO (diretório, container de imagem/texto, índice
   * de filelist aninhado) busca as folhas antes de marcar — só os formatos
   * compatíveis entram (folhas sem `entry` ficam de fora). Containers de
   * imagem fechados vão num LOTE ÚNICO antes de marcar, senão marcar uma
   * pasta deixaria de fora tudo o que está dentro dos WPD/TRB.
   */
  const checkNode = useCallback(
    async (node: SideNode, checked: boolean): Promise<void> => {
      const whole = isKindRootNode(node) && checked;
      const nodeIndex = () =>
        buildNodeIndex(view.store.state.roots, [], view.store.state.filelistRoots);
      if (checked) {
        const containers = unloadedImageContainers(node);
        if (containers.length > 0) await actions.loadImageContainers(containers);
        // Grupo não-imagem sem folhas listadas (índice de filelist):
        // busca o próprio nó antes de marcar.
        const current = nodeIndex().get(node.id) ?? node;
        if (!current.imageContainer && current.expandable && nodeEntries(current).length === 0) {
          await actions.loadNodeChildren(current);
        }
      }
      const resolved = nodeIndex().get(node.id) ?? node;
      const entries = nodeEntries(resolved);
      if (entries.length === 0) return;
      exportSelection.setManyByKind(version, sourceOf(resolved), entries, checked, whole);
    },
    [actions, version, view],
  );

  const onDeleteSelectedImages = useCallback(
    (source: SelectionSource = 'data') => {
      const ids = source === 'filelist' ? selectedFilelistImageIds : selectedDataImageIds;
      if (ids.length === 0) return;
      actions.openImageAction({
        type: 'delete-selection',
        id: ids[0],
        ids,
        label: `${ids.length} imagens selecionadas`,
        duplicates: null,
        source,
      });
    },
    [actions, selectedDataImageIds, selectedFilelistImageIds],
  );

  /**
   * Plano do Exportar para o nó sob o cursor: TODOS os marcados da fonte
   * dele (textos agrupados por kind + imagens), de qualquer nó da árvore —
   * pasta, raiz, folha marcada ou não, de qualquer kind. Sem marcados na
   * fonte, o nó clicado é o alvo (folha = a entrada; container de imagem =
   * o ref do container).
   */
  const planForContext = useCallback((): ExportPlan => {
    const source = ctxNode?.source ?? 'data';
    const textKinds = [
      ...new Set<EntryKind>([...entryKindsFor(version), ...ALL_FF13_KINDS, 'ztr']),
    ].filter((k) => k !== 'images' && k !== 'ykd');
    const items: ExportTextItem[] = [];
    for (const kind of textKinds) {
      const ids = exportSelection.idsOf(version, source, kind);
      if (ids.length > 0) {
        items.push({ kind, ids, complete: exportSelection.completeOf(version, source, kind) });
      }
    }
    const imageIds = exportSelection.idsOf(version, source, 'images');
    const plan: ExportPlan = { items, imageIds };
    if (!planIsEmpty(plan)) return plan;
    // Sem marcados na fonte: o nó clicado é o alvo.
    if (ctxNode?.entryId && ctxNode.kind) {
      if (ctxNode.kind === 'images') plan.imageIds = [ctxNode.entryId];
      else if (ctxNode.kind !== 'ykd') {
        plan.items = [{ kind: ctxNode.kind, ids: [ctxNode.entryId], complete: false }];
      }
      return plan;
    }
    if (ctxNode?.kind === 'images' && ctxNode.id.startsWith('imagecontainer:')) {
      plan.imageIds = [ctxNode.id.slice('imagecontainer:'.length)];
    }
    return plan;
  }, [ctxNode, version]);

  /**
   * Congela o plano do export do filelist ANTES de o menu de contexto fechar
   * (o ctxNode vira null no onOpenChange). Devolve false quando não há o que
   * exportar - aí o diálogo nem abre.
   */
  const startFilelistExport = useCallback((): boolean => {
    if (ctxNode?.source !== 'filelist') return false;
    const plan = planForContext();
    if (planIsEmpty(plan)) {
      toast.message('Nenhum arquivo marcado para exportar no filelist.');
      return false;
    }
    filelistExportPlan.current = plan;
    setFilelistExportCount(planCount(plan));
    return true;
  }, [ctxNode, planForContext]);

  /** Executa o plano congelado; lê Converter no momento do confirmar. */
  const runFilelistExport = useCallback(async () => {
    const plan = filelistExportPlan.current;
    filelistExportPlan.current = null;
    if (!plan) return;
    const convert = exportOutput.convertOf();
    try {
      if (plan.imageIds.length > 0) {
        // Imagem do filelist segue o Converter (marcado = mods; desmarcado =
        // binário real para data/, sobrescrevendo).
        if (convert) {
          const result = await extractImageSelection(plan.imageIds, version);
          if (result.total === 0) {
            toast.info('A seleção não contém imagens compatíveis.');
          } else if (result.failed.length > 0) {
            toast.warning(`Extraídas ${result.done.length} de ${result.total} imagens.`, {
              description: result.failed.slice(0, 3).join('; '),
            });
          }
        } else {
          const result = await extractImageFiles(version, plan.imageIds, '', true);
          if (result.failed.length > 0) {
            toast.warning(`Extraído ${result.done.length} binário(s) para data/.`, {
              description: result.failed.slice(0, 3).join('; '),
            });
          } else if (result.done.length > 0) {
            toast.success(`Extraído ${result.done.length} binário(s) para data/.`);
          }
        }
      }
      if (plan.items.length > 0) {
        const paths = await exportArtifactBatch(
          plan.items.map((it) => ({ ...it, source: 'filelist' })),
          version,
          exportLangs.langsOf(),
          exportSelection.formatOf(),
          exportOptionsOf(convert),
        );
        if ((paths ?? []).length === 0) toast.info('Nada para exportar.');
        // Modal de progresso mostrou o resumo — sem toast de sucesso.
      }
    } catch (error) {
      if (!progressWasShown()) toast.error(parseError(error));
    }
  }, [version]);

  /**
   * Export do menu de contexto de /data: NUNCA extrai binário (não existe
   * pristine de filelist ali), então imagens sempre convertem e textos saem
   * com Converter ligado. O filelist passa pelo diálogo
   * (startFilelistExport/runFilelistExport). Exportar nunca desmarca.
   */
  const onCtxExport = useCallback(async () => {
    if (!ctxNode || ctxNode.source === 'filelist') return;
    const plan = planForContext();
    if (planIsEmpty(plan)) {
      toast.message('Nenhum arquivo marcado para exportar.');
      return;
    }
    try {
      if (plan.imageIds.length > 0) {
        const result = await extractImageSelection(plan.imageIds, version);
        if (result.total === 0) {
          toast.info('A seleção não contém imagens compatíveis.');
        } else if (result.failed.length > 0) {
          toast.warning(`Extraídas ${result.done.length} de ${result.total} imagens.`, {
            description: result.failed.slice(0, 3).join('; '),
          });
        }
      }
      if (plan.items.length > 0) {
        const paths = await exportArtifactBatch(
          plan.items.map((it) => ({ ...it, source: 'data' })),
          version,
          exportLangs.langsOf(),
          exportSelection.formatOf(),
          exportOptionsOf(true),
        );
        if ((paths ?? []).length === 0) toast.info('Nada para exportar.');
        // Modal de progresso mostrou o resumo — sem toast de sucesso.
      }
    } catch (error) {
      if (!progressWasShown()) toast.error(parseError(error));
    }
  }, [ctxNode, planForContext, version]);

  /**
   * Clique direito na árvore → estado do menu. O atributo `data-node-id`
   * decide o alvo; o grupo (`data-tree-group`) decide a FONTE (data/filelist)
   * — o menu abre em QUALQUER nó das duas árvores (pasta e raiz inclusas):
   * o Exportar age sobre os marcados da fonte, não sobre o nó clicado.
   */
  const onNodeContextMenu = useCallback(
    (event: MouseEvent) => {
      const row = (event.target as HTMLElement).closest('[data-node-id]');
      if (!(row instanceof HTMLElement)) {
        setCtxNode(null);
        return;
      }
      const kind = row.getAttribute('data-node-kind') as TreeCtxNode['kind'] | null;
      const id = row.getAttribute('data-node-id') ?? '';
      const label = row.getAttribute('data-node-label') ?? '';
      const readOnly = row.getAttribute('data-node-readonly') === 'true';
      const entryId = row.getAttribute('data-node-entry-id') ?? undefined;
      const filelistRoot = row.getAttribute('data-node-filelist-root') ?? undefined;
      const filelistPath = row.getAttribute('data-node-filelist-path') ?? undefined;
      const group = row.closest('[data-tree-group]')?.getAttribute('data-tree-group');
      const source: SelectionSource = group === 'filelist' || filelistRoot ? 'filelist' : 'data';
      setCtxNode({
        id,
        kind: kind ?? undefined,
        label,
        readOnly,
        entryId,
        filelistRoot,
        filelistPath,
        source,
      });
    },
    [setCtxNode],
  );

  return {
    checkNode,
    startFilelistExport,
    runFilelistExport,
    filelistExportCount,
    onCtxExport,
    onDeleteSelectedImages,
    onNodeContextMenu,
  };
}
