import type { PosBox, UVRect } from '@/lib/ffx/image-quads';

export type QuadDTO = {
  index: number;
  vanm: string;
  quadOff: number;
  u0: number;
  v0: number;
  u1: number;
  v1: number;
  x0: number;
  y0: number;
  x1: number;
  y1: number;
  width: number;
  height: number;
  outside: boolean;
};

export type TextureGroupDTO = {
  name: string;
  width: number;
  height: number;
  pngData: string;
  quads: QuadDTO[];
  indices: number[];
};

export type Doc = {
  ref: string;
  records: Array<{ index: number; name: string; ext: string; offset: number; size: number }>;
  quads: QuadDTO[];
  textures?: TextureGroupDTO[];
  width: number;
  height: number;
  modded: boolean;
};

export type Handle = 'move' | 'u0' | 'u1' | 'v0' | 'v1' | 'u0v0' | 'u1v0' | 'u0v1' | 'u1v1';

export type Drag = {
  index: number;
  handle: Handle;
  start: UVRect;
  startPos: PosBox;
  origin: { u: number; v: number };
};

export const COLORS = [
  '#ff5b5b',
  '#59c8ff',
  '#ffd257',
  '#7dff9b',
  '#d68aff',
  '#ff9d5c',
  '#5affd5',
  '#ff7ab8',
];

export const rectOf = (q: QuadDTO): UVRect => ({ u0: q.u0, v0: q.v0, u1: q.u1, v1: q.v1 });
export const posOf = (q: QuadDTO): PosBox => ({ x0: q.x0, y0: q.y0, x1: q.x1, y1: q.y1 });

export const handlePoints = (x: number, y: number, w: number, h: number) =>
  [
    [x, y],
    [x + w / 2, y],
    [x + w, y],
    [x, y + h / 2],
    [x + w, y + h / 2],
    [x, y + h],
    [x + w / 2, y + h],
    [x + w, y + h],
  ] as Array<[number, number]>;

/** Rótulo visual Q1..Qn na ordem de exibição (não no índice do backend). */
export function labelFor(displayOrder: number[], index: number): string {
  return `Q${displayOrder.indexOf(index) + 1}`;
}

/**
 * Agrupa os quads pela textura (vtex) que cada vanm referencia. Sem texturas
 * no backend, cai numa única textura virtual com o PNG do ImageEntry.
 */
export function textureGroups(
  doc: Doc | null,
  draft: QuadDTO[],
  pngData: string,
): TextureGroupDTO[] {
  if (doc?.textures?.length) return doc.textures;
  return [
    {
      name: 'vtex',
      width: doc?.width ?? 512,
      height: doc?.height ?? 256,
      pngData,
      quads: draft,
      indices: draft.map((q) => q.index),
    },
  ];
}

/** Converte o ponteiro para u/v normalizados (0..1) + tolerância em px da textura. */
export function pointerUV(
  event: { clientX: number; clientY: number; currentTarget: HTMLCanvasElement },
  doc: Doc | null,
): { u: number; v: number; tol: number } {
  const rect = event.currentTarget.getBoundingClientRect();
  if (!doc) return { u: 0, v: 0, tol: 0 };
  return {
    u: Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width)),
    v: Math.max(0, Math.min(1, (event.clientY - rect.top) / rect.height)),
    tol: (8 * doc.width) / rect.width, // 8 px de tela em pixels da textura
  };
}

export function hitHandle(u: number, v: number, tol: number, q: QuadDTO, doc: Doc | null): Handle {
  const W = doc?.width ?? 512;
  const H = doc?.height ?? 256;
  const x0 = q.u0 * W;
  const x1 = q.u1 * W;
  const y0 = q.v0 * H;
  const y1 = q.v1 * H;
  const px = u * W;
  const py = v * H;
  const near = (a: number, b: number) => Math.abs(a - b) <= tol;
  const left = near(px, x0),
    right = near(px, x1),
    top = near(py, y0),
    bottom = near(py, y1);
  if (left && top) return 'u0v0';
  if (right && top) return 'u1v0';
  if (left && bottom) return 'u0v1';
  if (right && bottom) return 'u1v1';
  if (left) return 'u0';
  if (right) return 'u1';
  if (top) return 'v0';
  if (bottom) return 'v1';
  return 'move';
}

/** Proposta de UV para o arraste atual, antes de clamp/normalização/colisão. */
export function proposeUV(drag: Drag, u: number, v: number): UVRect {
  const du = u - drag.origin.u;
  const dv = v - drag.origin.v;
  const s = drag.start;
  switch (drag.handle) {
    case 'move':
      return { u0: s.u0 + du, v0: s.v0 + dv, u1: s.u1 + du, v1: s.v1 + dv };
    case 'u0':
      return { ...s, u0: s.u0 + du };
    case 'u1':
      return { ...s, u1: s.u1 + du };
    case 'v0':
      return { ...s, v0: s.v0 + dv };
    case 'v1':
      return { ...s, v1: s.v1 + dv };
    case 'u0v0':
      return { u0: s.u0 + du, v0: s.v0 + dv, u1: s.u1, v1: s.v1 };
    case 'u1v0':
      return { u0: s.u0, v0: s.v0 + dv, u1: s.u1 + du, v1: s.v1 };
    case 'u0v1':
      return { u0: s.u0 + du, v0: s.v0, u1: s.u1, v1: s.v1 + dv };
    default:
      return { u0: s.u0, v0: s.v0, u1: s.u1 + du, v1: s.v1 + dv };
  }
}

/** Aplica UV/pos já validados a um quad existente, preservando identidade. */
export function quadPatch(
  q: QuadDTO,
  rect: UVRect,
  pos: PosBox,
  doc: Doc | null,
  group: TextureGroupDTO | undefined,
): QuadDTO {
  return {
    ...q,
    u0: rect.u0,
    v0: rect.v0,
    u1: rect.u1,
    v1: rect.v1,
    x0: pos.x0,
    y0: pos.y0,
    x1: pos.x1,
    y1: pos.y1,
    width: Math.round((rect.u1 - rect.u0) * (group?.width ?? doc?.width ?? 512)),
    height: Math.round((rect.v1 - rect.v0) * (group?.height ?? doc?.height ?? 256)),
    outside: false,
  };
}
