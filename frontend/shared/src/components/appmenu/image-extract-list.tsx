'use client';

import { cn } from 'cn';
import { Search } from 'lucide-react';
import { useMemo, useState } from 'react';
import type { PointedImageItem } from '../../api/GameApi';
import { Checkbox } from '../ui/checkbox';
import { Input } from '../ui/input';

/**
 * Lista marcável das imagens do arquivo apontado: cabeçalho com checkbox de
 * 3 estados (todas/nenhuma/parcial), checkbox por item, busca por nome
 * (container grande não vira parede de linhas) e clique na linha para ativar
 * a prévia. Só entram itens de imagem — o backend nunca devolve registro
 * não-imagem aqui.
 */
export function ImageExtractList({
  items,
  selected,
  activeId,
  disabled,
  onToggle,
  onActivate,
  onSelectAll,
  onSelectNone,
}: {
  items: PointedImageItem[];
  selected: ReadonlySet<string>;
  activeId: string | null;
  disabled: boolean;
  onToggle: (id: string) => void;
  onActivate: (id: string) => void;
  onSelectAll: () => void;
  onSelectNone: () => void;
}) {
  const [query, setQuery] = useState('');
  const allSelected = items.length > 0 && items.every((i) => selected.has(i.id));
  const someSelected = !allSelected && items.some((i) => selected.has(i.id));
  const filtered = useMemo(() => {
    const q = query.trim().toLocaleLowerCase('pt-BR');
    if (!q) return items;
    return items.filter((i) => i.name.toLocaleLowerCase('pt-BR').includes(q));
  }, [items, query]);

  return (
    <div className="flex min-h-0 min-w-0 flex-col rounded-md border border-border">
      <div className="flex items-center gap-2 border-b border-border p-2">
        <div className="relative min-w-0 flex-1">
          <Search
            size={14}
            aria-hidden
            className="pointer-events-none absolute top-1/2 left-2 -translate-y-1/2 opacity-50"
          />
          <Input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Buscar imagem…"
            aria-label="Buscar imagem na lista"
            className="h-8 pl-7 text-xs"
            disabled={disabled}
          />
        </div>
      </div>

      <div className="flex items-center gap-2 border-b border-border px-2 py-1.5">
        <span className="relative inline-flex">
          <Checkbox
            checked={allSelected ? true : someSelected ? 'indeterminate' : false}
            disabled={disabled || items.length === 0}
            aria-label="Selecionar todas as imagens"
            className={cn(
              someSelected &&
                /* O Radix emite só `data-state` (não `data-checked`): o meio-termo
                   precisa das próprias variantes de estado. Em dark, o
                   `bg-primary` sem variante perde para o `dark:bg-input/30` da
                   base (maior especificidade), então o fundo primário entra pela
                   variante `dark:` + estado — mesmo padrão do `data-checked` do
                   componente base. */
                'border-primary bg-primary text-primary-foreground dark:data-[state=indeterminate]:bg-primary [&_[data-slot=checkbox-indicator]]:opacity-0',
            )}
            onCheckedChange={() => (allSelected ? onSelectNone() : onSelectAll())}
          />
          {someSelected ? (
            <span
              aria-hidden="true"
              className="pointer-events-none absolute inset-0 grid place-content-center text-primary-foreground"
            >
              <span className="h-0.5 w-2 rounded bg-current" />
            </span>
          ) : null}
        </span>
        <span className="text-xs font-medium text-muted-foreground">Imagem</span>
      </div>

      {filtered.length === 0 ? (
        <p className="min-h-0 flex-1 p-3 text-xs opacity-70">
          {items.length === 0
            ? 'Nenhuma imagem neste arquivo.'
            : 'Nenhuma imagem casa com a busca.'}
        </p>
      ) : (
        <ul className="min-h-0 flex-1 overflow-y-auto" aria-label="Imagens extraíveis">
          {filtered.map((item) => {
            const isActive = item.id === activeId;
            return (
              <li
                key={item.id}
                className={cn(
                  'flex items-center gap-2 px-2 py-1.5 text-xs hover:bg-muted/60',
                  isActive && 'bg-muted',
                )}
              >
                <Checkbox
                  checked={selected.has(item.id)}
                  disabled={disabled}
                  aria-label={`Extrair ${item.name}`}
                  onCheckedChange={() => onToggle(item.id)}
                />
                <button
                  type="button"
                  className="min-w-0 flex-1 text-left"
                  title={item.name}
                  onClick={() => onActivate(item.id)}
                >
                  <span className="block truncate font-mono">{item.name}</span>
                  <span className="block truncate text-[11px] opacity-60">
                    {[
                      item.format,
                      item.width && item.height ? `${item.width}×${item.height}` : null,
                    ]
                      .filter(Boolean)
                      .join(' · ') || ' '}
                  </span>
                </button>
              </li>
            );
          })}
        </ul>
      )}

      <p className="border-t border-border px-2 py-1.5 text-[11px] opacity-70">
        {selected.size} de {items.length} selecionadas
      </p>
    </div>
  );
}
