'use client';

import { CircleHelp } from 'lucide-react';
import type { ReactNode } from 'react';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';

/**
 * Ícone de ajuda de um grupo de opções (Converter/Inserir).
 *
 * A explicação detalhada de cada opção mora aqui — os rótulos ficam compactos
 * e a descrição curta de cada um é um tooltip (`title`). Popover (e não
 * tooltip) porque o texto é longo e precisa ser lido com calma.
 */
export function OptionHelp({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Popover>
      <PopoverTrigger asChild>
        <button
          type="button"
          className="inline-flex size-4 shrink-0 items-center justify-center rounded-full text-muted-foreground hover:text-foreground"
          aria-label={label}
        >
          <CircleHelp size={13} />
        </button>
      </PopoverTrigger>
      <PopoverContent className="w-72 text-xs" align="start">
        {children}
      </PopoverContent>
    </Popover>
  );
}
