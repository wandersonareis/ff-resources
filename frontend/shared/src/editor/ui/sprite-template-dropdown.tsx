'use client';

import { ChevronDown } from 'lucide-react';
import { memo } from 'react';
import { Button } from '../../components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';
import { Tooltip, TooltipContent, TooltipTrigger } from '../../components/ui/tooltip';
import type { TemplateItem } from '../editor-templates';

/**
 * Menu só-ícone de controles (Botões / Direcionais): trigger com glifo da
 * sprite e itens ícone + nome do buttonMap.
 */
export const SpriteTemplateDropdown = memo(function SpriteTemplateDropdown({
  ariaLabel,
  tooltip,
  items,
  triggerCls,
  onSelect,
}: {
  ariaLabel: string;
  tooltip: string;
  items: TemplateItem[];
  triggerCls: string[];
  onSelect: (template: TemplateItem) => void;
}) {
  return (
    <Tooltip>
      <DropdownMenu>
        <TooltipTrigger asChild>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="sm" aria-label={ariaLabel}>
              {triggerCls.map((cls) => (
                <span key={cls} className={`gb-sprite gb-trigger-ico ${cls}`} aria-hidden="true" />
              ))}
              <ChevronDown size={14} />
            </Button>
          </DropdownMenuTrigger>
        </TooltipTrigger>
        <DropdownMenuContent align="start" className="max-h-85 overflow-y-auto">
          {items.map((item) => (
            <DropdownMenuItem key={item.value} onSelect={() => onSelect(item)}>
              {item.cls.map((cls) => (
                <span key={cls} className={`gb-sprite gb-menu-item ${cls}`} />
              ))}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>
      <TooltipContent>{tooltip}</TooltipContent>
    </Tooltip>
  );
});
