import type { YkdScreen } from '@ff-resources/ui/dto';
import { ykdTypeLabel } from './ykd-model';

export function YkdBlocksList({
  blocks,
  selectedBlock,
  hiddenBlocks,
  onToggleSelect,
  onToggleHidden,
  onShowAll,
}: {
  blocks: NonNullable<YkdScreen['blocks']>;
  selectedBlock: number | null;
  hiddenBlocks: Set<number>;
  onToggleSelect: (index: number) => void;
  onToggleHidden: (index: number) => void;
  onShowAll: () => void;
}) {
  return (
    <section className="min-h-0">
      <div className="mb-1 flex items-center justify-between">
        <h3 className="font-medium">Blocos</h3>
        {hiddenBlocks.size > 0 ? (
          <button
            type="button"
            className="text-primary text-[11px] hover:underline"
            onClick={onShowAll}
          >
            Mostrar tudo
          </button>
        ) : (
          <span className="text-muted-foreground text-[11px]">checkbox oculta</span>
        )}
      </div>
      <div className="flex flex-col gap-0.5">
        {blocks.map((block, index) => {
          const active = selectedBlock === index;
          const visible = !hiddenBlocks.has(index);
          return (
            <div key={`${block.type}:${block.index}`} className="flex items-start gap-1">
              <input
                type="checkbox"
                className="mt-1 shrink-0"
                checked={visible}
                aria-label={`Mostrar camada ${index} (${ykdTypeLabel(block.type)} ${block.index})`}
                title="Mostrar/ocultar esta camada no preview"
                onChange={() => onToggleHidden(index)}
              />
              <button
                type="button"
                onClick={() => onToggleSelect(index)}
                className={`min-w-0 flex-1 rounded px-1.5 py-0.5 text-left transition-colors hover:bg-primary/10 ${
                  active ? 'bg-primary/15 text-primary' : ''
                } ${visible ? '' : 'opacity-40'}`}
              >
                <span className="tabular-nums opacity-60">#{index}</span>{' '}
                <span className="font-medium">{ykdTypeLabel(block.type)}</span>{' '}
                <span className="opacity-70">idx {block.index}</span>
                {block.parentIndex !== 0xffffffff ? (
                  <span className="opacity-50"> · pai {block.parentIndex}</span>
                ) : null}
                {block.resourceIndexes && block.resourceIndexes.length > 0 ? (
                  <span className="opacity-50"> · rec {block.resourceIndexes.join(',')}</span>
                ) : null}
                {block.text ? (
                  <span className="opacity-50">
                    {' '}
                    · texto {block.text.width}×{block.text.height > 0 ? block.text.height : 'auto'}{' '}
                    · {block.text.fontSize}px
                  </span>
                ) : null}
              </button>
            </div>
          );
        })}
      </div>
    </section>
  );
}
