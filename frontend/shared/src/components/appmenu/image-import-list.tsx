'use client';

import { cn } from 'cn';
import { CheckCircle2, Search } from 'lucide-react';
import { useMemo, useState } from 'react';
import type { PointedImageItem } from '../../api/GameApi';
import { Input } from '../ui/input';

/**
 * Lista das imagens do binário apontado para a tela "Importar imagens":
 * busca por nome (container grande não vira parede de linhas) e clique na
 * linha SELECIONA a imagem (prévia do binário à esquerda; o DDS se escolhe no
 * box de preview). A lista NÃO tem botão de importar — o importar é só o botão
 * do rodapé. Quando há PAR com a imagem válida que deve ser inserida (DDS
 * avulso preso à imagem ou em lote emparelhado), o item fica AZUL
 * selecionado — o usuário vê de relance o que será importado.
 */
export function ImageImportList({
  items,
  activeId,
  matchedItemIds,
  pairedNameOf,
  disabled,
  onActivate,
}: {
  items: PointedImageItem[];
  activeId: string | null;
  matchedItemIds: ReadonlySet<string>;
  /** Nome do .dds emparelhado (tooltip do destaque azul); null = nenhum. */
  pairedNameOf: (itemId: string) => string | null;
  disabled: boolean;
  onActivate: (id: string) => void;
}) {
  const [query, setQuery] = useState('');
  const filtered = useMemo(() => {
    const q = query.trim().toLocaleLowerCase('pt-BR');
    if (!q) return items;
    return items.filter((i) => i.name.toLocaleLowerCase('pt-BR').includes(q));
  }, [items, query]);

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col rounded-md border border-border">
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

      {filtered.length === 0 ? (
        <p className="min-h-0 flex-1 p-3 text-xs opacity-70">
          {items.length === 0
            ? 'Nenhuma imagem neste arquivo.'
            : 'Nenhuma imagem casa com a busca.'}
        </p>
      ) : (
        <ul className="min-h-0 flex-1 overflow-y-auto" aria-label="Imagens do binário">
          {filtered.map((item) => {
            const isActive = item.id === activeId;
            const isMatched = matchedItemIds.has(item.id);
            const pairedName = isMatched ? pairedNameOf(item.id) : null;
            return (
              <li
                key={item.id}
                className={cn(
                  'flex items-center gap-2 px-2 py-1.5 text-xs hover:bg-muted/60',
                  isActive && !isMatched && 'bg-muted',
                  // Par válido pronto para inserir: azul selecionado.
                  isMatched && 'bg-primary/20 text-primary',
                )}
              >
                <button
                  type="button"
                  disabled={disabled}
                  aria-label={`Selecionar ${item.name}`}
                  className="min-w-0 flex-1 text-left disabled:opacity-60"
                  title={
                    pairedName
                      ? `Par pronto: ${pairedName}`
                      : isActive
                        ? 'Selecionada — prévia à esquerda'
                        : item.name
                  }
                  onClick={() => onActivate(item.id)}
                >
                  <span className="block truncate font-mono">{item.name}</span>
                  <span
                    className={cn(
                      'block truncate text-[11px] opacity-60',
                      isMatched && 'text-primary opacity-80',
                    )}
                  >
                    {[
                      item.format,
                      item.width && item.height ? `${item.width}×${item.height}` : null,
                    ]
                      .filter(Boolean)
                      .join(' · ') || ' '}
                  </span>
                </button>
                {isMatched ? (
                  <CheckCircle2 size={14} aria-hidden className="shrink-0 text-primary" />
                ) : null}
              </li>
            );
          })}
        </ul>
      )}

      <p className="border-t border-border px-2 py-1.5 text-[11px] opacity-70">
        {matchedItemIds.size} de {items.length} com par
      </p>
    </div>
  );
}
