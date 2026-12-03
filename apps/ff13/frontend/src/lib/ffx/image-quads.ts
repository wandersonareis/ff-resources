/**
 * Geometria pura dos retângulos vanm/veff. Sem React, sem DOM: é a camada
 * testável usada pelo diálogo de edição de quads.
 *
 * Coordenadas UV são normalizadas 0..1 (u horizontal, v vertical a partir do
 * topo da textura exportada). As caixas `pos` usam o mesmo esquema de cantos.
 */

export type UVRect = { u0: number; v0: number; u1: number; v1: number };
export type PosBox = { x0: number; y0: number; x1: number; y1: number };

/** Normaliza um retângulo cujos cantos podem ter sido arrastados cruzados. */
export function normalizeRect(r: UVRect): UVRect {
  return {
    u0: Math.min(r.u0, r.u1),
    v0: Math.min(r.v0, r.v1),
    u1: Math.max(r.u0, r.u1),
    v1: Math.max(r.v0, r.v1),
  };
}

/** Trava o retângulo dentro da textura e preserva um tamanho mínimo. */
export function clampRect(r: UVRect, min = 1 / 512): UVRect {
  const n = normalizeRect(r);
  const u0 = Math.max(0, Math.min(n.u0, 1 - min));
  const v0 = Math.max(0, Math.min(n.v0, 1 - min));
  return {
    u0,
    v0,
    u1: Math.max(u0 + min, Math.min(n.u1, 1)),
    v1: Math.max(v0 + min, Math.min(n.v1, 1)),
  };
}

/** Interseção de retângulos com borda inclusa (encostados contam como colisão). */
export function overlaps(a: UVRect, b: UVRect): boolean {
  return a.u0 < b.u1 && b.u0 < a.u1 && a.v0 < b.v1 && b.v0 < a.v1;
}

/** Índices dos retângulos que colidem com a proposta, ignorando `ignore`. */
export function conflicts(rects: UVRect[], ignore: number, proposed: UVRect): number[] {
  const out: number[] = [];
  rects.forEach((r, i) => {
    if (i !== ignore && overlaps(r, proposed)) out.push(i);
  });
  return out;
}

/**
 * Ao aumentar a largura/altura do texto, a caixa `pos` cresce na mesma
 * proporção para não distorcer o glifo. O centro da caixa é preservado.
 */
export function rescalePos(before: UVRect, after: UVRect, box: PosBox): PosBox {
  const bw = Math.max(1e-6, before.u1 - before.u0);
  const bh = Math.max(1e-6, before.v1 - before.v0);
  const sx = (after.u1 - after.u0) / bw;
  const sy = (after.v1 - after.v0) / bh;
  const cx = (box.x0 + box.x1) / 2;
  const cy = (box.y0 + box.y1) / 2;
  const hw = ((box.x1 - box.x0) / 2) * sx;
  const hh = ((box.y1 - box.y0) / 2) * sy;
  return { x0: cx - hw, y0: cy - hh, x1: cx + hw, y1: cy + hh };
}

/** Campos gravados no .xfv por quad. */
export type QuadValues = {
  u0: number;
  v0: number;
  u1: number;
  v1: number;
  x0: number;
  y0: number;
  x1: number;
  y1: number;
};

/** Diz se `draft` difere de `baseline` nos campos que a ferramenta grava. */
export function quadsDirty(a: QuadValues[], b: QuadValues[]): boolean {
  if (a.length !== b.length) return true;
  return a.some((q, i) => {
    const o = b[i];
    return (
      q.u0 !== o.u0 ||
      q.v0 !== o.v0 ||
      q.u1 !== o.u1 ||
      q.v1 !== o.v1 ||
      q.x0 !== o.x0 ||
      q.y0 !== o.y0 ||
      q.x1 !== o.x1 ||
      q.y1 !== o.y1
    );
  });
}

/** Converte pixels da textura em UV. */
export function pxToUV(x: number, y: number, w: number, h: number) {
  return { u: Math.max(0, Math.min(1, x / w)), v: Math.max(0, Math.min(1, y / h)) };
}
