'use client';

import { Loader2 } from 'lucide-react';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '../ui/dialog';

/**
 * Bloqueio de IMPORT (preview, leitura de artefatos e gravação): o diálogo
 * principal fica coberto por este modal, sem fechar por fora/Esc, com o
 * título/detalhe do que está acontecendo. Nasceu no import em lote do FF13 e
 * é compartilhado com o FFX (mesmo comportamento e visual).
 */
export function ImportLoadingDialog({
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
