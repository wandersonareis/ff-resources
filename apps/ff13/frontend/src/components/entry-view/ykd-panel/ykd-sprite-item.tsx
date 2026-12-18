import type { YkdItem, YkdTexture } from '@ff-resources/ui/dto';

export function YkdSpriteItem({
  item,
  texture,
  label,
  zoom,
  usePivot,
  showId,
  wireframe,
  selected,
  onSelect,
}: {
  item: YkdItem;
  texture: YkdTexture;
  label: string;
  zoom: number;
  usePivot: boolean;
  showId: boolean;
  wireframe: boolean;
  selected: boolean;
  onSelect: () => void;
}) {
  const viewWidth = item.viewWidth || texture.width;
  const viewHeight = item.viewHeight || texture.height;
  const sourceWidth = item.sourceWidth || texture.width;
  const sourceHeight = item.sourceHeight || texture.height;
  const scaleX = item.scaleX;
  const scaleY = item.scaleY;
  if (viewWidth <= 0 || viewHeight <= 0 || sourceWidth <= 0 || sourceHeight <= 0) return null;
  if (scaleX === 0 || scaleY === 0) return null;

  // Quantos pixels de TELA cada pixel da FONTE ocupa. A imagem inteira é
  // posicionada para que o recorte (sourceX/Y/W/H) caia no box.
  const pixelX = (viewWidth * Math.abs(scaleX)) / sourceWidth;
  const pixelY = (viewHeight * Math.abs(scaleY)) / sourceHeight;

  const flipX = item.flipX || scaleX < 0;
  const flipY = item.flipY || scaleY < 0;
  const width = viewWidth * Math.abs(scaleX) * zoom;
  const height = viewHeight * Math.abs(scaleY) * zoom;
  const left = (usePivot ? item.x - item.pivotX : item.x) * zoom;
  const top = (usePivot ? item.y - item.pivotY : item.y) * zoom;

  if (wireframe) {
    return (
      <button
        type="button"
        style={{ position: 'absolute', left, top, width, height }}
        className={`flex cursor-pointer flex-col justify-center overflow-hidden rounded-sm border border-dashed border-sky-500/60 bg-sky-500/5 px-1 text-left text-[9px] leading-3 text-sky-300 ${
          selected ? 'ring-1 ring-primary' : ''
        }`}
        title={`${label} (bloco ${item.blockIndex}, ${viewWidth}×${viewHeight} @ ${Math.round(item.x)},${Math.round(item.y)})`}
        onClick={onSelect}
      >
        <span className="truncate">{label}</span>
        <span className="opacity-70">
          {viewWidth}×{viewHeight}
        </span>
      </button>
    );
  }

  return (
    <button
      type="button"
      className="border-0 bg-transparent p-0"
      style={{
        position: 'absolute',
        left,
        top,
        width,
        height,
        overflow: 'hidden',
        transform: `rotate(${item.rotation}rad) scale(${flipX ? -1 : 1}, ${flipY ? -1 : 1})`,
        transformOrigin: `${item.pivotX * zoom}px ${item.pivotY * zoom}px`,
        outline: selected ? '1px solid var(--primary)' : undefined,
        imageRendering: 'pixelated',
      }}
      title={`${label} (bloco ${item.blockIndex}, recurso ${item.resourceIndex} @ ${Math.round(item.x)},${Math.round(item.y)})`}
      onClick={onSelect}
    >
      {/* biome-ignore lint/performance/noImgElement: data URL gerado pelo Go */}
      <img
        src={texture.pngData}
        alt={label}
        draggable={false}
        style={{
          position: 'absolute',
          left: -item.sourceX * pixelX * zoom,
          top: -item.sourceY * pixelY * zoom,
          width: texture.width * pixelX * zoom,
          height: texture.height * pixelY * zoom,
          maxWidth: 'none',
          imageRendering: 'pixelated',
        }}
      />
      {showId ? (
        <span className="pointer-events-none absolute left-0 top-0 bg-black/70 px-1 text-[9px] leading-3 text-white">
          #{item.blockIndex} t{item.blockType}
        </span>
      ) : null}
    </button>
  );
}
