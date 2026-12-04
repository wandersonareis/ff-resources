import { COLORS, handlePoints, type QuadDTO } from './quads-model';

export function drawQuadsCanvas(
  ctx: CanvasRenderingContext2D,
  {
    width,
    height,
    image,
    displayOrder,
    draft,
    selected,
  }: {
    width: number;
    height: number;
    image: HTMLImageElement | null;
    displayOrder: number[];
    draft: QuadDTO[];
    selected: number;
  },
): void {
  ctx.clearRect(0, 0, width, height);
  // Área da IMAGEM: cor própria + xadrez fraco mostra onde a textura
  // existe (transparência) e onde é só fundo — fora dela não se pode ir.
  ctx.fillStyle = '#1b2634';
  ctx.fillRect(0, 0, width, height);
  const cell = 16;
  ctx.fillStyle = '#212e3f';
  for (let cy = 0; cy < height; cy += cell) {
    for (let cx = 0; cx < width; cx += cell) {
      if ((cx / cell + cy / cell) % 2 === 0) ctx.fillRect(cx, cy, cell, cell);
    }
  }
  if (image?.complete && image.naturalWidth) ctx.drawImage(image, 0, 0, width, height);
  // moldura delimitando exatamente a textura
  ctx.strokeStyle = '#6b83a6';
  ctx.lineWidth = 1;
  ctx.strokeRect(0.5, 0.5, width - 1, height - 1);

  displayOrder.forEach((idx, pos) => {
    const q = draft[idx];
    const x = q.u0 * width;
    const y = q.v0 * height;
    const w = (q.u1 - q.u0) * width;
    const h = (q.v1 - q.v0) * height;
    const col = COLORS[pos % COLORS.length];
    ctx.strokeStyle = col;
    ctx.lineWidth = idx === selected ? 2 : 1;
    ctx.setLineDash(q.outside ? [5, 3] : []);
    ctx.strokeRect(x + 0.5, y + 0.5, Math.max(1, w), Math.max(1, h));
    ctx.setLineDash([]);
    ctx.fillStyle = col;
    ctx.font = 'bold 12px ui-monospace,monospace';
    ctx.fillText(`Q${pos + 1}`, x + 3, Math.max(11, y + 12));
    if (idx === selected) {
      ctx.fillStyle = `${col}22`;
      ctx.fillRect(x, y, Math.max(1, w), Math.max(1, h));
      for (const [hx, hy] of handlePoints(x, y, w, h)) {
        ctx.fillStyle = '#fff';
        ctx.fillRect(hx - 3, hy - 3, 6, 6);
        ctx.strokeStyle = col;
        ctx.strokeRect(hx - 3, hy - 3, 6, 6);
      }
    }
  });
}

export function drawSceneCanvas(
  ctx: CanvasRenderingContext2D,
  {
    width,
    height,
    displayOrder,
    draft,
    selected,
  }: {
    width: number;
    height: number;
    displayOrder: number[];
    draft: QuadDTO[];
    selected: number;
  },
): void {
  ctx.fillStyle = '#0a0d12';
  ctx.fillRect(0, 0, width, height);
  if (!draft.length) return;
  const pad = 22;
  const minX = Math.min(...draft.map((q) => Math.min(q.x0, q.x1)));
  const maxX = Math.max(...draft.map((q) => Math.max(q.x0, q.x1)));
  const minY = Math.min(...draft.map((q) => Math.min(q.y0, q.y1)));
  const maxY = Math.max(...draft.map((q) => Math.max(q.y0, q.y1)));
  const s = Math.min(
    (width - 2 * pad) / Math.max(0.001, maxX - minX),
    (height - 2 * pad) / Math.max(0.001, maxY - minY),
  );
  const ox = pad + (width - 2 * pad - (maxX - minX) * s) / 2;
  const oy = pad + (height - 2 * pad - (maxY - minY) * s) / 2;
  const px = (x: number) => ox + (x - minX) * s;
  const py = (y: number) => oy + (y - minY) * s;
  displayOrder.forEach((idx, pos) => {
    const q = draft[idx];
    const col = COLORS[pos % COLORS.length];
    const x = px(Math.min(q.x0, q.x1));
    const y = py(Math.max(q.y0, q.y1));
    const w = Math.max(1, Math.abs(q.x1 - q.x0) * s);
    const h = Math.max(1, Math.abs(q.y1 - q.y0) * s);
    ctx.strokeStyle = col;
    ctx.lineWidth = idx === selected ? 3 : 1;
    ctx.strokeRect(x, y, w, h);
    ctx.fillStyle = `${col}22`;
    ctx.fillRect(x, y, w, h);
    ctx.fillStyle = col;
    ctx.font = 'bold 11px ui-monospace,monospace';
    ctx.fillText(`Q${pos + 1}`, x + 4, y + 13);
  });
}
