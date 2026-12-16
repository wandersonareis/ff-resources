'use client';

import { AlertTriangle } from 'lucide-react';
import { Button } from '../ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../ui/dialog';

/**
 * Confirmação ÚNICA de colisão da extração apontada (tudo ou nada): lista os
 * destinos que já existem ao lado do binário e pergunta uma vez. Confirmar
 * sobrescreve todos; cancelar não grava nada. Sem prefixo, sem escolha por
 * arquivo — o resultado por item continua no relatório da tela.
 */
export function ImageExtractCollisionDialog({
  targets,
  busy,
  onConfirm,
  onCancel,
}: {
  targets: string[] | null;
  busy: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  const open = targets !== null;
  const list = targets ?? [];
  const capped = list.slice(0, 8);
  const extra = list.length - capped.length;

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) onCancel();
      }}
    >
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Destinos já existem</DialogTitle>
          <DialogDescription>
            Os arquivos abaixo já existem ao lado do binário e serão <strong>sobrescritos</strong>.
            Nada é gravado se você cancelar.
          </DialogDescription>
        </DialogHeader>

        <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
          <p className="flex items-center gap-1.5 font-semibold">
            <AlertTriangle size={14} aria-hidden />
            {list.length} destino{list.length === 1 ? '' : 's'} será(ão) sobrescrito(s)
          </p>
          <ul className="mt-1 max-h-40 space-y-0.5 overflow-y-auto pr-1">
            {capped.map((t) => (
              <li key={t} className="font-mono text-[11px] break-all text-muted-foreground">
                {t}
              </li>
            ))}
            {extra > 0 ? (
              <li className="text-[11px] text-muted-foreground">… e mais {extra}</li>
            ) : null}
          </ul>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" disabled={busy} onClick={onCancel}>
            Cancelar
          </Button>
          <Button type="button" variant="destructive" disabled={busy} onClick={onConfirm}>
            Sobrescrever tudo ({list.length})
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
