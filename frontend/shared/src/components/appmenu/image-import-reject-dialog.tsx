'use client';

import { XCircle } from 'lucide-react';
import { Button } from '../ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../ui/dialog';
import type { ImageImportRejection } from './use-image-import';

/**
 * Rejeição do fluxo AVULSO: o .dds escolhido não serve na imagem visualizada
 * (formato/dimensões não encaixam). O modal nomeia as divergências e o DDS é
 * descartado — nada fica pendente até o usuário escolher outro.
 */
export function ImageImportRejectDialog({
  rejection,
  onClose,
}: {
  rejection: ImageImportRejection | null;
  onClose: () => void;
}) {
  const open = rejection !== null;
  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) onClose();
      }}
    >
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <XCircle size={16} aria-hidden className="text-destructive" />
            DDS rejeitado
          </DialogTitle>
          <DialogDescription>
            <span className="font-mono break-all">{rejection?.name}</span> não serve na imagem em
            visualização — o arquivo foi descartado.
          </DialogDescription>
        </DialogHeader>

        <ul className="max-h-48 space-y-1 overflow-y-auto rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          {(rejection?.reasons ?? []).map((reason) => (
            <li key={reason}>{reason}</li>
          ))}
        </ul>

        <DialogFooter>
          <Button type="button" onClick={onClose}>
            Entendi
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
