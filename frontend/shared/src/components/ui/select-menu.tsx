'use client';

import { ChevronDown } from 'lucide-react';
import { cn } from '../../lib/utils';
import { Button } from './button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from './dropdown-menu';

export interface SelectMenuOption {
  id: string;
  label: string;
}

/**
 * Seletor de valor único com o MESMO visual do ExportLangsMenu (DropdownMenu
 * Radix no tema do app). Substitui o `<select>` nativo nos pontos onde o popup
 * do sistema fica fora do tema — no Linux/WebKitGTK o popup nativo ignora o
 * color-scheme e abre branco no tema escuro. Controlado: o chamador guarda o
 * valor selecionado.
 */
export function SelectMenu({
  id,
  label,
  value,
  options,
  onChange,
  disabled = false,
  placeholder,
  triggerClassName,
  contentClassName,
}: {
  id?: string;
  label: string;
  value: string;
  options: ReadonlyArray<SelectMenuOption>;
  onChange: (id: string) => void;
  disabled?: boolean;
  placeholder?: string;
  triggerClassName?: string;
  contentClassName?: string;
}) {
  const selected = options.find((option) => option.id === value);
  const selectedLabel = selected?.label ?? placeholder ?? value;
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          id={id}
          type="button"
          variant="outline"
          size="sm"
          disabled={disabled}
          aria-label={`${label}: ${selectedLabel}`}
          className={cn('h-8 w-full justify-between px-2 text-sm font-normal', triggerClassName)}
        >
          <span className="truncate">{selectedLabel}</span>
          <ChevronDown size={14} aria-hidden />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className={cn('min-w-40', contentClassName)}>
        <DropdownMenuLabel className="text-muted-foreground">{label}</DropdownMenuLabel>
        <DropdownMenuRadioGroup value={value} onValueChange={onChange}>
          {options.map((option) => (
            <DropdownMenuRadioItem key={option.id} value={option.id}>
              {option.label}
            </DropdownMenuRadioItem>
          ))}
        </DropdownMenuRadioGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
