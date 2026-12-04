import type { DisplayHotkey } from '@tanstack/react-hotkeys';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { hotkeyLabel, SHORTCUTS, shortcutTip } from '@/lib/ffx/shortcuts';
import { NAV_HINTS } from './status-format';

/**
 * Tecla de navegação como DICA visual (não como botão): ↑/↓ movem
 * entre nós na árvore e entre linhas na tabela, → expande/segue e ←
 * volta — o sentido depende do FOCO, então um clique aqui seria
 * ambíguo.
 */
function ArrowHint({ hotkey, label }: { hotkey: DisplayHotkey; label: string }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <kbd className="inline-flex h-5 min-w-5 items-center justify-center rounded border bg-muted px-1 text-[11px] leading-none font-medium text-muted-foreground">
          {hotkeyLabel(hotkey)}
        </kbd>
      </TooltipTrigger>
      <TooltipContent>{shortcutTip(label, hotkey)}</TooltipContent>
    </Tooltip>
  );
}

export function StatusHints() {
  return (
    <fieldset
      className="m-0 hidden min-w-0 flex-1 items-center gap-1 border-0 p-0 pl-3 sm:flex"
      aria-label={SHORTCUTS.navigation.label}
    >
      {NAV_HINTS.map((hint) => (
        <ArrowHint key={hint.key} hotkey={hint.key} label={hint.label} />
      ))}
    </fieldset>
  );
}
