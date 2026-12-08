'use client';

import { Settings } from 'lucide-react';
import { ExportFormatMenu } from '@/components/header/export-format-menu';
import { LogWindowToggle } from '@/components/header/log-window-toggle';
import { PsarcBuildButton } from '@/components/header/psarc-build-button';
import { ThemeToggle } from '@/components/header/theme-toggle';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { SHORTCUTS, shortcutTip } from '@/lib/ffx/shortcuts';
import { ExportLangsMenu } from './export-langs-menu';

/**
 * Botões do header. `ml-auto`/`justify-end` mantêm o grupo no canto direito
 * no desktop e também quando o header quebra a linha no mobile.
 */
export function AppHeaderActions({ onOpenConfig }: { onOpenConfig: () => void }) {
  return (
    <div className="ml-auto flex flex-wrap items-center justify-end gap-0.5">
      <ThemeToggle />
      <Tooltip>
        <TooltipTrigger asChild>
          <Button variant="ghost" size="icon" onClick={onOpenConfig} aria-label="Configurações">
            <Settings size={22} />
          </Button>
        </TooltipTrigger>
        <TooltipContent>
          {shortcutTip(SHORTCUTS.config.label, SHORTCUTS.config.keys)}
        </TooltipContent>
      </Tooltip>
      <PsarcBuildButton />
      <ExportFormatMenu />
      <ExportLangsMenu />
      <LogWindowToggle />
    </div>
  );
}
