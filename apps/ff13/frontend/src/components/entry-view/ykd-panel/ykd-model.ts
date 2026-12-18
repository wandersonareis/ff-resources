import type { YkdBlock, YkdResource } from '@ff-resources/ui/dto';

export function ykdTypeLabel(type: number): string {
  switch (type) {
    case 0:
      return 'sprite';
    case 1:
      return 'grupo';
    case 2:
      return 'tipo 2';
    case 3:
      return 'tipo 3';
    case 4:
      return 'lista';
    case 5:
      return 'texto';
    case 6:
      return 'texto+';
    case 2000:
    case 2001:
      return 'tela';
    default:
      return `tipo ${type}`;
  }
}

/** BGRA (uint32 do jogo) → CSS rgba. */
export function bgraToCss(value: number | undefined): string | null {
  if (value === undefined) return null;
  const b = value & 0xff;
  const g = (value >>> 8) & 0xff;
  const r = (value >>> 16) & 0xff;
  const a = (value >>> 24) & 0xff;
  if (a === 0) return null;
  return `rgba(${r},${g},${b},${(a / 255).toFixed(3)})`;
}

/** Rascunho da caixa de texto: Width/Height (0=auto) e FontSize (type 5). */
export interface YkdTextDraft {
  width: number;
  height: number;
  fontSize: number;
}

/** Rascunho do retângulo de corte (SourceX/Y/W/H) de um sprite .ykd. */
export interface YkdSourceRectDraft {
  sourceX: number;
  sourceY: number;
  sourceWidth: number;
  sourceHeight: number;
}

/**
 * Modo do "isolar": off (nada), subtree (esconde tudo fora da subárvore da
 * seleção) e only (esconde tudo menos a própria seleção). Ação em lote sobre
 * o mesmo conjunto dos checkboxes por item (marcado exibe, desmarcado some).
 */
export type YkdIsolateMode = 'off' | 'subtree' | 'only';

/**
 * Rótulo estável de um recorte, derivado dos dados: nome (textura) + retângulo
 * + dimensões — ex.: `title_sel01us · (0,0) 314×24`. O .ykd não traz o
 * conteúdo dos textos nem nomes semânticos, então este é o identificador
 * legível que o arquivo oferece.
 */
export function ykdResourceLabel(
  resource: YkdResource | null | undefined,
  fallbackIndex: number,
): string {
  if (!resource) return `recurso ${fallbackIndex}`;
  const name = resource.name || resource.texture || `recurso ${resource.index}`;
  return `${name} · (${resource.sourceX},${resource.sourceY}) ${resource.sourceWidth}×${resource.sourceHeight}`;
}

/** Rótulo legível de um bloco na sidebar (sprite usa o recorte; texto, a caixa). */
export function ykdBlockLabel(
  block: YkdBlock,
  resources: Map<number, YkdResource>,
  pos?: { x: number; y: number } | null,
): string {
  let base: string;
  if (block.text) {
    const font = block.type === 6 ? `estilo ${block.text.fontSize}` : `${block.text.fontSize}px`;
    base = `texto ${block.text.width}×${block.text.height > 0 ? block.text.height : 'auto'} · ${font}`;
  } else {
    const indexes = block.resourceIndexes ?? [];
    if (indexes.length > 0) {
      base = indexes.map((index) => ykdResourceLabel(resources.get(index), index)).join(' + ');
    } else {
      base = ykdTypeLabel(block.type);
    }
  }
  if (pos) base += ` · @ (${Math.round(pos.x)},${Math.round(pos.y)})`;
  return base;
}

/** Nó da sidebar: bloco + filhos pela cadeia parent (Index do nó). */
export interface YkdBlockNode {
  ordinal: number;
  block: YkdBlock;
  children: YkdBlockNode[];
}

/** Agrupa os blocos por ancestral; raiz = pai ausente ou 0xFFFFFFFF. */
export function ykdBlockTree(blocks: YkdBlock[]): YkdBlockNode[] {
  const nodes: YkdBlockNode[] = blocks.map((block, ordinal) => ({
    ordinal,
    block,
    children: [],
  }));
  const byIndex = new Map<number, YkdBlockNode>();
  for (const node of nodes) byIndex.set(node.block.index, node);
  const roots: YkdBlockNode[] = [];
  for (const node of nodes) {
    const parent =
      node.block.parentIndex === 0xffffffff ? undefined : byIndex.get(node.block.parentIndex);
    if (parent) parent.children.push(node);
    else roots.push(node);
  }
  return roots;
}

/** O próprio bloco + todos os descendentes (usado pelo "isolar seleção"). */
export function ykdSubtreeOrdinals(blocks: YkdBlock[], ordinal: number): Set<number> {
  const childrenOf = new Map<number, number[]>();
  blocks.forEach((block, index) => {
    const list = childrenOf.get(block.parentIndex) ?? [];
    list.push(index);
    childrenOf.set(block.parentIndex, list);
  });
  const out = new Set<number>([ordinal]);
  const stack = [ordinal];
  while (stack.length > 0) {
    const current = stack.pop();
    if (current === undefined) continue;
    for (const child of childrenOf.get(blocks[current].index) ?? []) {
      if (!out.has(child)) {
        out.add(child);
        stack.push(child);
      }
    }
  }
  return out;
}
