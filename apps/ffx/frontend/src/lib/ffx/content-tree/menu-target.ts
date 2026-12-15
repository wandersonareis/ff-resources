import { type EntryKind, resolveEntryLabel } from '@/lib/ffx/display-names';

/**
 * Modelo PURO do menu de contexto da árvore: o que o DOM entrega quando o
 * usuário clique com o botão direito e o que o menu entende.
 */

/**
 * Nó capturado pelo clique direito na árvore. Os atributos `data-node-*` do
 * DOM viram campos; `selectedVbfPaths` congela a seleção de extração do
 * container NAQUELE clique (o menu não lê o store de novo depois de abrir).
 */
export interface TreeCtxNode {
  id: string;
  kind?: EntryKind;
  label: string;
  /** Entry id da folha (data-node-entry-id), quando o nó tem entry. */
  entryId?: string;
  /** Árvore do clique: a de data/ do FFX é a única do exportSelection. */
  source?: 'data';
  vbfRoot?: string;
  vbfPath?: string;
  selectedVbfPaths?: string[];
}

/** O nó sob o cursor: folha tem id (arquivo); grupo/raiz, não. */
export interface EntryMenuTarget {
  kind?: EntryKind;
  id?: string | null;
  label: string;
  /** Árvore do nó clicado (data/); painel de imagem não tem (undefined = data/). */
  source?: 'data';
  /** Presente para nó do navegador .vbf. */
  vbfRoot?: string;
  vbfPath?: string;
}

/** Nó da árvore → alvo do menu (folha carrega o id, grupo não). */
export function menuTargetOf(node: TreeCtxNode | null): EntryMenuTarget | null {
  if (!node) return null;
  if (node.vbfRoot) {
    return {
      label: node.label,
      vbfRoot: node.vbfRoot,
      vbfPath: node.vbfPath ?? '',
    };
  }
  // Nó de data/ SEM kind (wrapper/pasta) também abre menu: o Exportar age
  // sobre os marcados da árvore, não sobre o nó clicado.
  const prefix = node.kind ? `leaf:${node.kind}:` : null;
  const isLeaf = prefix ? node.id.startsWith(prefix) : false;
  const id = node.entryId ?? (isLeaf && prefix ? node.id.slice(prefix.length) : null);
  return {
    kind: node.kind,
    id,
    label: id && node.kind ? resolveEntryLabel(node.kind, id) : node.label,
    source: node.source,
  };
}
