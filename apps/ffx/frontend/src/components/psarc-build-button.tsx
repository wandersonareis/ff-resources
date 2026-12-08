'use client';

import { Package } from 'lucide-react';
import { HoverCard as HoverCardPrimitive } from 'radix-ui';
import { useEffect, useRef, useState } from 'react';
import { PsarcBuildDialog } from '@/components/dialogs/psarc-build-dialog';
import { Button } from '@/components/ui/button';
import { useAppConfig } from '@/lib/ffx/config-store';
import { isPsarcPlatform } from '@/lib/ffx/psarc-build';
import { cn } from '@/lib/utils';

/** Tempo padrão (ms) de hover antes de o popover explicativo abrir. */
export const PSARC_HINT_DELAY_MS = 450;
/** Fechamento ao sair: curto, mas dá margem para mirar de volta. */
const PSARC_HINT_CLOSE_DELAY_MS = 120;

/** Nome do arquivo de um caminho (Windows ou POSIX). */
function psarcName(path: string): string {
  return path.split(/[\\/]/).pop() ?? path;
}

/**
 * "Empacotar PSARC…" na linha do Exportar/Importar (não no header). Só
 * existe nas plataformas de console: o repack é o único caminho de escrita do
 * PSARC. O HoverCard explica a ação; `hoverDelayMs` segura a abertura para o
 * ponteiro não abrir o cartão só de passar por cima.
 */
export function PsarcBuildButton({
  hoverDelayMs = PSARC_HINT_DELAY_MS,
}: {
  hoverDelayMs?: number;
} = {}) {
  const config = useAppConfig();
  const visible = isPsarcPlatform(config.platform);
  const [hintOpen, setHintOpen] = useState(false);
  const [dialogOpen, setDialogOpen] = useState(false);
  // O HoverCard agenda a abertura (hover/focus); o timer não pode reabrir o
  // cartão por cima do diálogo já aberto.
  const dialogOpenRef = useRef(false);

  // Trocar para Steam com o cartão/diálogo aberto fecha os dois.
  useEffect(() => {
    if (!visible) {
      dialogOpenRef.current = false;
      setHintOpen(false);
      setDialogOpen(false);
    }
  }, [visible]);

  if (!visible) return null;

  const openDialog = (): void => {
    dialogOpenRef.current = true;
    setHintOpen(false);
    setDialogOpen(true);
  };

  const onDialogOpenChange = (open: boolean): void => {
    dialogOpenRef.current = open;
    setDialogOpen(open);
  };

  let status = 'Nenhum PSARC aberto — aponte a pasta do jogo em Configurações.';
  if (config.psarcActive) {
    let parts = '';
    if (config.psarcParts > 1) {
      parts = `, ${config.psarcParts} partes`;
    }
    status = `PSARC ativo: ${psarcName(config.psarcPath)} (${config.psarcEntries} entradas${parts}).`;
  }

  return (
    <>
      <HoverCardPrimitive.Root
        open={hintOpen}
        onOpenChange={(open) => setHintOpen(open && !dialogOpenRef.current)}
        openDelay={hoverDelayMs}
        closeDelay={PSARC_HINT_CLOSE_DELAY_MS}
      >
        <HoverCardPrimitive.Trigger asChild>
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="h-8 gap-1 px-2 text-sm whitespace-nowrap"
            onClick={openDialog}
          >
            <Package size={14} />
            Empacotar PSARC
          </Button>
        </HoverCardPrimitive.Trigger>
        <HoverCardPrimitive.Portal>
          <HoverCardPrimitive.Content
            align="end"
            sideOffset={6}
            className={cn(
              'z-50 flex w-80 flex-col gap-1.5 rounded-lg bg-popover p-3 text-sm text-popover-foreground shadow-md ring-1 ring-foreground/10 outline-hidden',
              'data-[state=open]:animate-in data-[state=open]:fade-in-0 data-[state=open]:zoom-in-95',
              'data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=closed]:zoom-out-95',
            )}
          >
            <div className="flex items-center gap-1.5 font-medium">
              <Package size={14} />
              Empacotar PSARC
            </div>
            <p className="text-muted-foreground">
              Gera um conjunto novo a partir do <code>mods/</code>. As entradas intocadas são
              copiadas <strong>verbatim</strong>; só as substituídas são recomprimidas.
            </p>
            <ul className="list-disc pl-4 text-xs text-muted-foreground">
              <li>A árvore do jogo não é tocada.</li>
              <li>
                Saída padrão: <code>&lt;mods&gt;/repack/{config.platform}</code>.
              </li>
              <li>PS4: conjunto completo ou só as partes alteradas.</li>
            </ul>
            <p className="text-xs">{status}</p>
            <p className="text-xs text-muted-foreground">Clique para escolher o destino.</p>
          </HoverCardPrimitive.Content>
        </HoverCardPrimitive.Portal>
      </HoverCardPrimitive.Root>
      <PsarcBuildDialog open={dialogOpen} onOpenChange={onDialogOpenChange} />
    </>
  );
}
