import type { YkdItem, YkdText } from '@ff-resources/ui/dto';
import { bgraToCss } from './ykd-model';

export function YkdTextItem({
  item,
  zoom,
  selected,
  onSelect,
}: {
  item: YkdItem;
  zoom: number;
  selected: boolean;
  onSelect: () => void;
}) {
  const text = item.text as YkdText | null | undefined;
  if (!text) return null;

  // A posição vem do BLOCO; a cauda só define a CAIXA (largura/altura/fonte).
  // O pivô é o alinhamento da caixa em relação à posição do bloco.
  const width = Math.max(1, text.width) * zoom;
  const rawHeight =
    text.height > 0 ? text.height : Math.max(item.blockType === 6 ? 16 : text.fontSize, 18);
  const height = Math.max(8, rawHeight * zoom);
  const left = (item.x - item.pivotX) * zoom;
  const top = (item.y - item.pivotY) * zoom;
  const fontPx = item.blockType === 6 ? 16 : text.fontSize;
  const fontSize = Math.max(8, Math.min(52, fontPx * zoom));

  return (
    <button
      type="button"
      style={{
        position: 'absolute',
        left,
        top,
        width,
        height,
        fontSize,
        lineHeight: 1.1,
        color: bgraToCss(text.color1) ?? 'rgba(255,255,255,0.9)',
      }}
      className={`cursor-pointer overflow-hidden border border-dashed p-0 px-0.5 text-left ${
        selected ? 'border-primary bg-primary/10 ring-1 ring-primary' : 'border-violet-400/70'
      }`}
      title={`Texto (bloco ${item.blockIndex}) - caixa ${text.width}×${
        text.height > 0 ? text.height : 'auto'
      }, fonte ${text.fontSize}px, máx. ${text.maxWidth}px`}
      onClick={onSelect}
    >
      <span className="block truncate">texto</span>
      <span className="block truncate text-[9px] leading-3 opacity-60">
        {text.width}×{text.height > 0 ? text.height : 'auto'} · {text.fontSize}px
      </span>
    </button>
  );
}
