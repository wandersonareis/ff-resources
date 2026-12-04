'use client';

import { Loader2 } from 'lucide-react';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';

/**
 * Bloqueio do import em lote: enquanto o preview lê o lote ou o apply grava,
 * o modal principal fica coberto por este diálogo (sem fechar por fora/Esc).
 * O ícone e a mensagem dizem o que está acontecendo — antes era só um "lendo…"
 * discreto no canto.
 */
export function BulkImportLoadingDialog({
  open,
  title,
  detail,
}: {
  open: boolean;
  title: string;
  detail?: string;
}) {
  return (
    <Dialog open={open}>
      <DialogContent
        className="sm:max-w-sm"
        showCloseButton={false}
        onInteractOutside={(event) => event.preventDefault()}
        onEscapeKeyDown={(event) => event.preventDefault()}
      >
        <div
          className="flex flex-col items-center gap-3 py-6 text-center"
          role="status"
          aria-live="polite"
          aria-busy="true"
        >
          <Loader2 className="size-10 animate-spin text-primary" aria-hidden="true" />
          <DialogTitle>{title}</DialogTitle>
          {detail ? <DialogDescription>{detail}</DialogDescription> : null}
        </div>
      </DialogContent>
    </Dialog>
  );
}
