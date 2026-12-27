'use client';

import { cn } from '../../lib/utils';

export type ChipToggleOption = {
  id: string;
  label: string;
  /** Desativa só este chip (ex.: plataforma sem jogo/dados válidos). */
  disabled?: boolean;
  /** Texto nativo de ajuda exibido no hover (ex.: motivo de indisponível). */
  title?: string;
};

/**
 * Grupo de chips alternáveis (seleção múltipla). Cada chip é um botão com
 * `aria-pressed`; o estado marcado usa o mesmo azul da checkbox marcada
 * (primary preenchido com texto de contraste). Títulos/legendas ficam no
 * `fieldset`/`legend`, então leitores de tela anunciam o grupo.
 */
export function ChipToggleGroup({
  legend,
  items,
  selected,
  disabled = false,
  hint,
  onToggle,
}: {
  legend: string;
  items: ReadonlyArray<ChipToggleOption>;
  selected: ReadonlySet<string>;
  disabled?: boolean;
  hint?: string;
  onToggle: (id: string) => void;
}) {
  return (
    <fieldset className="space-y-1.5">
      <legend className="text-xs font-semibold text-muted-foreground">{legend}</legend>
      <div className="flex flex-wrap gap-1.5">
        {items.map((item) => {
          const active = selected.has(item.id);
          const itemDisabled = disabled || Boolean(item.disabled);
          return (
            <button
              key={item.id}
              type="button"
              aria-pressed={active}
              disabled={itemDisabled}
              title={item.title}
              onClick={() => onToggle(item.id)}
              className={cn(
                'inline-flex cursor-pointer items-center rounded-full border px-2.5 py-0.5 text-xs font-medium transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50',
                active
                  ? 'border-primary bg-primary text-primary-foreground hover:bg-primary/90'
                  : 'border-border bg-background hover:bg-muted',
              )}
            >
              {item.label}
            </button>
          );
        })}
      </div>
      {hint ? <p className="text-xs text-muted-foreground">{hint}</p> : null}
    </fieldset>
  );
}
