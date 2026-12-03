'use client';

import type * as dto from '@ff-resources/ui/dto';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

interface FilelistConflictDialogProps {
  open: boolean;
  conflict: dto.FilelistConflict | null | undefined;
  onOpenChange: (open: boolean) => void;
  onRebase: () => void;
  onAbort: () => void;
}

/**
 * Alvos do import mudaram fora do app. Rebase adota o estado atual como nova
 * base; abort não escreve nada. Reverter NÃO aparece aqui: alteração externa
 * nunca é descartada automaticamente.
 */
export function FilelistConflictDialog({
  open,
  conflict,
  onOpenChange,
  onRebase,
  onAbort,
}: FilelistConflictDialogProps) {
  const targets = conflict?.targets ?? [];
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>Filelist alterado fora do app</DialogTitle>
          <DialogDescription>
            {conflict?.message ??
              'Um ou mais alvos deste import mudaram fora do app. Escolha como continuar.'}
          </DialogDescription>
        </DialogHeader>

        <div className="max-h-56 overflow-y-auto rounded-md border p-2 text-xs">
          <p className="mb-1 font-semibold">Alvos afetados ({targets.length})</p>
          <ul className="list-disc space-y-0.5 pl-5">
            {targets.map((target) => (
              <li key={target.rel_path} className="break-all">
                <span className="font-mono">{target.rel_path}</span>
                {target.reason ? (
                  <span className="text-muted-foreground"> — {target.reason}</span>
                ) : null}
              </li>
            ))}
          </ul>
        </div>

        <div className="space-y-2 text-sm">
          <p className="rounded-md border border-warning/50 bg-warning/10 p-2 text-warning">
            <strong>Rebasear</strong> adota o estado atual (incluindo mods externos) como nova base.
            As inserções anteriores passam a fazer parte dela; o Reverter passa a desfazer apenas as
            inserções posteriores.
          </p>
          <p className="rounded-md border p-2 text-muted-foreground">
            <strong>Abortar</strong> não escreve nada. O Reverter normal continua disponível apenas
            quando backup e filelist estão compatíveis.
          </p>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={onAbort}>
            Abortar
          </Button>
          <Button onClick={onRebase}>Rebasear e continuar</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
