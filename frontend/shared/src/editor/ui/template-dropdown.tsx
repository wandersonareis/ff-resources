'use client';

import { ChevronDown } from 'lucide-react';
import { memo, type ReactNode } from 'react';
import { Button } from '../../components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';
import { Tooltip, TooltipContent, TooltipTrigger } from '../../components/ui/tooltip';
import type { IconTemplate } from '../editor-templates';

/**
 * Menu de templates textuais (Ícones — gates não têm tile na sprite).
 */
export const TemplateDropdown = memo(function TemplateDropdown({
  ariaLabel,
  icon,
  templates,
  tooltip,
  onSelect,
}: {
  ariaLabel: string;
  icon: ReactNode;
  templates: IconTemplate[];
  tooltip: string;
  onSelect: (template: IconTemplate) => void;
}) {
  return (
    <Tooltip>
      <DropdownMenu>
        <TooltipTrigger asChild>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="sm" aria-label={ariaLabel}>
              {icon}
              <ChevronDown size={14} />
            </Button>
          </DropdownMenuTrigger>
        </TooltipTrigger>
        <DropdownMenuContent>
          {templates.map((template) => (
            <DropdownMenuItem key={template.value} onSelect={() => onSelect(template)}>
              {template.label}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>
      <TooltipContent>{tooltip}</TooltipContent>
    </Tooltip>
  );
});
