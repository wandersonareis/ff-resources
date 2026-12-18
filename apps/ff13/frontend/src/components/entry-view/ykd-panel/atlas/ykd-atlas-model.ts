import type { YkdResource, YkdTexture } from '@ff-resources/ui/dto';

/** Retângulo de corte na atlas, em pixels inteiros da textura. */
export interface SourceRect {
  x: number;
  y: number;
  w: number;
  h: number;
}

export type AtlasHandle = 'move' | 'n' | 's' | 'e' | 'w' | 'nw' | 'ne' | 'sw' | 'se';

export interface YkdAtlasGroup {
  name: string;
  texture: YkdTexture;
  resources: YkdResource[];
}

export function isEditableResource(resource: YkdResource): boolean {
  return (resource.type === 0 || resource.type === 5) && Boolean(resource.texture);
}

export function resourceRect(resource: YkdResource): SourceRect {
  return {
    x: resource.sourceX,
    y: resource.sourceY,
    w: resource.sourceWidth,
    h: resource.sourceHeight,
  };
}

export function sameRect(a: SourceRect, b: SourceRect): boolean {
  return a.x === b.x && a.y === b.y && a.w === b.w && a.h === b.h;
}

/** Ordem visual: topo → base, esquerda → direita; índice só desempata. */
export function sortResourcesByCoords(resources: YkdResource[]): YkdResource[] {
  return [...resources].sort(
    (a, b) => a.sourceY - b.sourceY || a.sourceX - b.sourceX || a.index - b.index,
  );
}

/** Agrupa os recursos editáveis (Fragment/Extra) pela atlas resolvida. */
export function atlasGroups(
  resources: YkdResource[],
  textures: Record<string, YkdTexture>,
): YkdAtlasGroup[] {
  const grouped = new Map<string, YkdResource[]>();
  for (const resource of resources) {
    if (!isEditableResource(resource)) continue;
    const key = resource.texture ?? '';
    const texture = textures[key];
    if (!texture) continue;
    const list = grouped.get(key) ?? [];
    list.push(resource);
    grouped.set(key, list);
  }
  return [...grouped.entries()]
    .map(([name, list]) => ({
      name,
      texture: textures[name],
      resources: sortResourcesByCoords(list),
    }))
    .sort((a, b) => a.name.localeCompare(b.name));
}

function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value));
}

/** Normaliza e trava o retângulo dentro da textura com tamanho mínimo de 1px. */
export function clampSourceRect(rect: SourceRect, texW: number, texH: number): SourceRect {
  const ax = Math.round(rect.x);
  const bx = Math.round(rect.x + rect.w);
  const ay = Math.round(rect.y);
  const by = Math.round(rect.y + rect.h);
  const x0 = clamp(Math.min(ax, bx), 0, Math.max(0, texW - 1));
  const y0 = clamp(Math.min(ay, by), 0, Math.max(0, texH - 1));
  const x1 = clamp(Math.max(ax, bx), x0 + 1, texW);
  const y1 = clamp(Math.max(ay, by), y0 + 1, texH);
  return { x: x0, y: y0, w: Math.max(1, x1 - x0), h: Math.max(1, y1 - y0) };
}

export function proposeSourceRect(
  start: SourceRect,
  handle: AtlasHandle,
  dx: number,
  dy: number,
): SourceRect {
  if (handle === 'move') return { ...start, x: start.x + dx, y: start.y + dy };
  let x0 = start.x;
  let y0 = start.y;
  let x1 = start.x + start.w;
  let y1 = start.y + start.h;
  if (handle.includes('w')) x0 = start.x + dx;
  if (handle.includes('e')) x1 = start.x + start.w + dx;
  if (handle.includes('n')) y0 = start.y + dy;
  if (handle.includes('s')) y1 = start.y + start.h + dy;
  return { x: Math.min(x0, x1), y: Math.min(y0, y1), w: Math.abs(x1 - x0), h: Math.abs(y1 - y0) };
}

export const ATLAS_COLORS = [
  '#ff5b5b',
  '#59c8ff',
  '#ffd257',
  '#7dff9b',
  '#d68aff',
  '#ff9d5c',
  '#5affd5',
  '#ff7ab8',
];

export function handlePoints(
  rect: SourceRect,
): Array<{ handle: AtlasHandle; x: number; y: number }> {
  const { x, y, w, h } = rect;
  return [
    { handle: 'nw', x, y },
    { handle: 'n', x: x + w / 2, y },
    { handle: 'ne', x: x + w, y },
    { handle: 'e', x: x + w, y: y + h / 2 },
    { handle: 'se', x: x + w, y: y + h },
    { handle: 's', x: x + w / 2, y: y + h },
    { handle: 'sw', x, y: y + h },
    { handle: 'w', x, y: y + h / 2 },
  ];
}

export function hitHandle(
  px: number,
  py: number,
  rect: SourceRect,
  tol: number,
): AtlasHandle | null {
  for (const point of handlePoints(rect)) {
    if (Math.abs(px - point.x) <= tol && Math.abs(py - point.y) <= tol) return point.handle;
  }
  return null;
}

export function hitTestRect(
  entries: Array<{ index: number; rect: SourceRect }>,
  px: number,
  py: number,
): number | null {
  let best: { index: number; area: number } | null = null;
  for (const { index, rect } of entries) {
    if (px < rect.x || py < rect.y || px >= rect.x + rect.w || py >= rect.y + rect.h) continue;
    const area = rect.w * rect.h;
    if (!best || area < best.area) best = { index, area };
  }
  return best?.index ?? null;
}
