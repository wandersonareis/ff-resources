'use client';

import { cn } from 'cn';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

/**
 * Lista LONGA de avisos/erros de uma operação, em modal próprio.
 *
 * O sumário do import pode gerar centenas de avisos (275 num caso real: cada
 * artefato cujo alvo não existe em data/ vira um aviso). Empilhar isso no
 * corpo do modal principal estoura a altura e esconde os botões. Aqui o
 * header/footer ficam fixos e SÓ a lista rola (`overflow-y-auto` de verdade —
 * `ScrollArea` com `max-h` não cria rolagem).
 */
export function IssueListDialog({
  open,
  onOpenChange,
  title,
  description,
  items,
  tone = 'warning',
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  items: readonly string[];
  tone?: 'warning' | 'destructive';
}) {
  // Avisos repetidos (mesmo motivo em caminhos iguais) não precisam de duas
  // linhas — dedupe também dá a key estável do <li>.
  const uniqueItems = [...new Set(items)];

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description ? <DialogDescription>{description}</DialogDescription> : null}
        </DialogHeader>

        <div
          className={cn(
            'min-h-0 flex-1 overflow-y-auto rounded-md border p-3 text-sm',
            tone === 'warning'
              ? 'border-warning/50 bg-warning/10 text-warning'
              : 'border-destructive/50 bg-destructive/10 text-destructive',
          )}
        >
          {uniqueItems.length === 0 ? (
            <p className="text-muted-foreground">Nada aqui.</p>
          ) : (
            <ul className="list-disc space-y-1 pl-5">
              {uniqueItems.map((item) => (
                <li key={item} className="break-all wrap-break-word">
                  {item}
                </li>
              ))}
            </ul>
          )}
        </div>

        <DialogFooter>
          <Button onClick={() => onOpenChange(false)}>Fechar</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
