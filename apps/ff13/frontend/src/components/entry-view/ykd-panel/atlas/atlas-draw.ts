import { ATLAS_COLORS, handlePoints, type SourceRect } from './ykd-atlas-model';

export interface AtlasDrawEntry {
  index: number;
  rect: SourceRect;
}

export interface AtlasDrawOptions {
  width: number;
  height: number;
  image: HTMLImageElement | null;
  entries: AtlasDrawEntry[];
  selected: number | null;
  hovered: number | null;
  /** Escala do canvas na tela (px CSS / px da textura): mantém traços legíveis no encaixe. */
  pixelScale: number;
}

export function drawAtlasCanvas(ctx: CanvasRenderingContext2D, options: AtlasDrawOptions): void {
  const { width, height, image, entries, selected, hovered } = options;
  const scale = Math.max(0.05, options.pixelScale);
  const ui = 1 / scale;
  ctx.clearRect(0, 0, width, height);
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
  ctx.strokeStyle = '#6b83a6';
  ctx.lineWidth = ui;
  ctx.strokeRect(0, 0, width, height);

  entries.forEach((entry, pos) => {
    const { x, y, w, h } = entry.rect;
    const col = ATLAS_COLORS[pos % ATLAS_COLORS.length];
    const active = entry.index === selected;
    const hot = entry.index === hovered;
    ctx.strokeStyle = col;
    ctx.lineWidth = (active ? 2 : 1.5) * ui;
    ctx.strokeRect(x, y, Math.max(1, w), Math.max(1, h));
    if (active || hot) {
      ctx.fillStyle = `${col}33`;
      ctx.fillRect(x, y, Math.max(1, w), Math.max(1, h));
      ctx.fillStyle = col;
      ctx.font = `bold ${10 * ui}px ui-monospace,monospace`;
      ctx.fillText(`R${pos + 1}`, x + 3 * ui, y + 12 * ui);
    }
    if (active) {
      const half = 4 * ui;
      for (const point of handlePoints(entry.rect)) {
        ctx.fillStyle = '#fff';
        ctx.fillRect(point.x - half, point.y - half, half * 2, half * 2);
        ctx.strokeStyle = col;
        ctx.lineWidth = ui;
        ctx.strokeRect(point.x - half, point.y - half, half * 2, half * 2);
      }
    }
  });
}
