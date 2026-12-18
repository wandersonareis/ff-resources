import type { YkdItem, YkdResource, YkdScreen } from '@ff-resources/ui/dto';
import { ykdResourceLabel } from './ykd-model';
import { YkdSpriteItem } from './ykd-sprite-item';
import { YkdTextItem } from './ykd-text-item';

export function YkdDrawItem({
  item,
  screen,
  resources,
  zoom,
  usePivot,
  showId,
  wireframe,
  selected,
  hidden,
  onSelect,
}: {
  item: YkdItem;
  screen: YkdScreen;
  resources: Map<number, YkdResource>;
  zoom: number;
  usePivot: boolean;
  showId: boolean;
  wireframe: boolean;
  selected: boolean;
  hidden: boolean;
  onSelect: (blockIndex: number) => void;
}) {
  if (hidden) return null;
  if (item.kind === 'text') {
    return (
      <YkdTextItem
        item={item}
        zoom={zoom}
        selected={selected}
        onSelect={() => onSelect(item.blockIndex)}
      />
    );
  }

  const resource = resources.get(item.resourceIndex);
  const texture = item.texture ? screen.textures?.[item.texture] : undefined;
  const label = ykdResourceLabel(resource, item.resourceIndex);

  if (!texture) {
    // Placeholder do recurso sem textura: mantém o tamanho nominal para o
    // usuário enxergar onde a peça entraria.
    const width = Math.max(8, (item.viewWidth || 96) * Math.abs(item.scaleX) * zoom);
    const height = Math.max(8, (item.viewHeight || 32) * Math.abs(item.scaleY) * zoom);
    const left = (usePivot ? item.x - item.pivotX : item.x) * zoom;
    const top = (usePivot ? item.y - item.pivotY : item.y) * zoom;
    return (
      <button
        type="button"
        style={{ left, top, width, height }}
        className={`absolute flex cursor-pointer items-center justify-center overflow-hidden rounded-sm border border-dashed border-amber-500/70 bg-amber-500/10 p-0 text-[9px] text-amber-400 ${
          selected ? 'ring-1 ring-primary' : ''
        }`}
        title={`${label} (bloco ${item.blockIndex} @ ${Math.round(item.x)},${Math.round(item.y)})`}
        onClick={() => onSelect(item.blockIndex)}
      >
        <span className="truncate px-1">{label}</span>
      </button>
    );
  }

  return (
    <YkdSpriteItem
      item={item}
      texture={texture}
      label={label}
      zoom={zoom}
      usePivot={usePivot}
      showId={showId}
      wireframe={wireframe}
      selected={selected}
      onSelect={() => onSelect(item.blockIndex)}
    />
  );
}
