'use client';

import { ChevronDown } from 'lucide-react';
import type { ComponentProps } from 'react';
import { cn } from '../../lib/utils';
import { Button } from '../ui/button';
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../ui/dropdown-menu';

export interface ExportLanguageOption {
  code: string;
  name: string;
}

export interface ExportLangsMenuProps {
  /** Idiomas do backend (ordem do backend); vazio antes da hidratação. */
  available: ReadonlyArray<ExportLanguageOption>;
  /** Códigos dos extras marcados para exportação. */
  checked: ReadonlySet<string>;
  /** Idioma fonte/default da config (sempre incluído, sem checkbox). */
  defaultLang: string;
  /** Marca/desmarca um idioma extra. */
  onToggle: (code: string) => void;
  triggerVariant?: ComponentProps<typeof Button>['variant'];
  triggerClassName?: string;
}

/**
 * Seletor de idiomas de exportação (compartilhado entre apps e janelas). O
 * idioma default fica no topo SEM marcação — sai sempre nos artefatos; os
 * extras têm checkbox, marcados por padrão (= "Todos"). Sem estado próprio:
 * o app injeta o snapshot do seu store de idiomas.
 */
export function ExportLangsMenu({
  available,
  checked,
  defaultLang,
  onToggle,
  triggerVariant = 'ghost',
  triggerClassName,
}: ExportLangsMenuProps) {
  const extras = available.filter((lang) => lang.code !== defaultLang);
  const checkedCount = extras.filter((lang) => checked.has(lang.code)).length;
  // Rótulo = valor atual: "Todos" enquanto nada foi desmarcado (inclusive
  // antes de hidratar); "us" só com o default; "us + N" no meio do caminho.
  const summary =
    checkedCount === extras.length
      ? 'Todos'
      : checkedCount === 0
        ? defaultLang
        : `${defaultLang} + ${checkedCount}`;
  const defaultName = available.find((lang) => lang.code === defaultLang)?.name ?? defaultLang;

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant={triggerVariant}
          size="sm"
          className={cn('h-8 gap-1 px-2 text-sm', triggerClassName)}
          aria-label={`Idiomas: ${summary}`}
          title={`Idiomas da exportação — ${defaultName} (${defaultLang}) sai sempre nos artefatos; os extras marcados entram junto. A escolha fica salva e vale para todos os exports.`}
        >
          {summary}
          <ChevronDown size={14} aria-hidden />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="min-w-56">
        <DropdownMenuLabel className="text-muted-foreground">Idiomas</DropdownMenuLabel>
        <DropdownMenuItem disabled className="grid grid-cols-[5rem_auto_1fr]">
          <span className="truncate">{defaultName}</span>
          <span className="text-xs opacity-60">{defaultLang}</span>
          <span className="justify-self-end text-xs opacity-60">padrão</span>
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        {extras.map((lang) => (
          <DropdownMenuCheckboxItem
            key={lang.code}
            checked={checked.has(lang.code)}
            onCheckedChange={() => onToggle(lang.code)}
            onSelect={(event) => event.preventDefault()}
            className="grid grid-cols-[5rem_auto]"
          >
            <span className="truncate">{lang.name}</span>
            <span className="text-xs opacity-60">{lang.code}</span>
          </DropdownMenuCheckboxItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
