import type { EntryKind } from '@/lib/ffx/display-names';

/**
 * Pure model of the content-tree context menu: what the DOM delivers on
 * right-click and what the menu understands.
 */

export interface TreeCtxNode {
  id: string;
  kind?: EntryKind;
  label: string;
  /** Árvore do clique (data/ ou filelist) — o export só enxerga os marcados dela. */
  source?: 'data' | 'filelist';
  /** Entry id (unit/ref) of the leaf, when present. */
  entryId?: string;
  /** Index root when the node belongs to the filelist browser. */
  filelistRoot?: string;
  /** Real audio sigla of the filelist (u/c/a/v), when known. */
  variant?: string;
  /** Node path inside the index. */
  filelistPath?: string;
  /** Destructive operation unavailable (filelist is read-only). */
  readOnly?: boolean;
}

/** Node under the cursor: leaf has id (file); group/root does not. */
export interface EntryMenuTarget {
  kind?: EntryKind;
  id?: string | null;
  label: string;
  /** Árvore do nó clicado (data/ ou filelist); painel de imagem não tem (undefined = data/). */
  source?: 'data' | 'filelist';
  /** Filelist origin (filelist browser node). */
  filelistRoot?: string;
  /** Real audio sigla of the filelist (u/c/a/v), when known. */
  variant?: string;
  filelistPath?: string;
  /** Destructive operation unavailable (filelist). */
  readOnly?: boolean;
}

/** Tree node -> menu target (leaf carries the id, group does not). */
export function menuTargetOf(node: TreeCtxNode | null): EntryMenuTarget | null {
  if (!node) return null;
  if (node.id.startsWith('imagecontainer:')) {
    return {
      kind: 'images',
      id: node.id.slice('imagecontainer:'.length),
      label: node.label,
      source: node.source,
      // Image containers also belong to the filelist: preserving the origin
      // keeps Import/Export available in the early return.
      filelistRoot: node.filelistRoot,
      variant: node.variant,
      filelistPath: node.filelistPath,
      readOnly: node.readOnly,
    };
  }
  // Filelist leaves do not derive the id from the node (the id is
  // `filelist:<root>|<path>`); the image target comes from
  // `imagecontainer:<ref>`.
  const prefix = node.kind ? `leaf:${node.kind}:` : null;
  // Filelist leaves have id `filelist:<root>|<path>` and carry the entry in the
  // DOM (`data-node-entry-id`): that is where the unit/ref id comes from.
  // O DOM entrega o entry.id real (unidade/ref) em data-node-entry-id. Para
  // ztrs/atalhos o id do nó tem sufixo próprio, então o entryId tem prioridade
  // sobre o recorte do id.
  const id =
    node.entryId ?? (prefix && node.id.startsWith(prefix) ? node.id.slice(prefix.length) : null);
  return {
    kind: node.kind,
    id,
    // The displayed label is the NODE label (file/unit name). Never derive from
    // `id`: for images the id is an opaque base64 reference.
    label: node.label,
    source: node.source,
    filelistRoot: node.filelistRoot,
    variant: node.variant,
    filelistPath: node.filelistPath,
    readOnly: node.readOnly,
  };
}
