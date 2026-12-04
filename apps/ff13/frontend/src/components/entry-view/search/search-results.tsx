import { CornerDownLeft, FileText } from 'lucide-react';
import type { RefObject } from 'react';
import { Badge } from '@/components/ui/badge';
import type { SearchListItem } from '@/lib/ffx/content-tree/search';
import { KIND_LABELS } from '@/lib/ffx/display-names';
import { SearchSnippet } from './search-snippet';

export function SearchResults({
  items,
  activeIndex,
  setActiveIndex,
  activate,
  listRef,
}: {
  items: SearchListItem[];
  activeIndex: number;
  setActiveIndex: (index: number) => void;
  activate: (item: SearchListItem) => void;
  listRef: RefObject<HTMLDivElement | null>;
}) {
  return (
    <div
      id="search-results"
      ref={listRef}
      role="listbox"
      aria-label="Resultados da busca"
      className="max-h-[55vh] min-h-0 overflow-y-auto px-1 pb-2"
    >
      {items.map((item, index) => (
        <div
          key={item.key}
          role="option"
          aria-selected={index === activeIndex}
          tabIndex={-1}
          data-search-index={index}
          onMouseEnter={() => setActiveIndex(index)}
          onClick={() => activate(item)}
          onKeyDown={(event) => {
            if (event.key === 'Enter' || event.key === ' ') {
              event.preventDefault();
              activate(item);
            }
          }}
          className={`flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-left ${
            item.fileHeader ? 'mt-1 font-medium' : 'pl-8'
          } ${index === activeIndex ? 'bg-accent' : 'hover:bg-accent/50'}`}
        >
          {item.fileHeader ? (
            <>
              <FileText size={16} className="shrink-0 opacity-70" />
              <Badge variant="outline" className="shrink-0">
                {item.kindLabel ?? KIND_LABELS[item.kind]}
              </Badge>
              <span className="min-w-0 flex-1 truncate">{item.label}</span>
              {item.rowCount > 0 ? (
                <span className="shrink-0 text-xs text-muted-foreground">
                  {item.rowCount} row(s)
                </span>
              ) : null}
            </>
          ) : (
            <>
              <span className="shrink-0 text-xs text-muted-foreground">#{item.match?.index}</span>
              <span className="min-w-0 flex-1 truncate text-sm">
                {item.match ? <SearchSnippet match={item.match} /> : null}
              </span>
              {item.match?.data ? (
                <Badge variant="secondary" className="shrink-0 text-[10px]">
                  Original
                </Badge>
              ) : null}
              {item.match?.mods ? (
                <Badge variant="secondary" className="shrink-0 text-[10px]">
                  Traduzido
                </Badge>
              ) : null}
            </>
          )}
          {index === activeIndex ? (
            <CornerDownLeft size={14} className="shrink-0 text-muted-foreground" />
          ) : null}
        </div>
      ))}
    </div>
  );
}
