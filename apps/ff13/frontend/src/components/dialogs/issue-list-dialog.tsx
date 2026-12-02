'use client';

import { cn } from 'cn';
import { Copy } from 'lucide-react';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { copyTextToClipboard } from '@/lib/ffx/clipboard';
import { loggedToast } from '@/lib/ffx/toast-logged';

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
  // linhas — dedupe também dá a key estável do <li> e é o que vai ao clipboard.
  const uniqueItems = [...new Set(items)];

  // Copia o que está EXIBIDO: uma linha por item, sem <ul>, sem marcadores e
  // sem título/descrição. Mesmo padrão das referências no editor.
  const copyList = (): void => {
    if (uniqueItems.length === 0) return;
    void copyTextToClipboard(uniqueItems.join('\n')).then((copied) => {
      if (copied) loggedToast.success(`${uniqueItems.length} linha(s) copiadas como texto.`);
      else loggedToast.error('Não foi possível copiar as linhas.');
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description ? <DialogDescription>{description}</DialogDescription> : null}
        </DialogHeader>

        <div
          className={cn(
            'group/lines relative min-h-0 flex-1 overflow-y-auto rounded-md border p-3 text-sm',
            tone === 'warning'
              ? 'border-warning/50 bg-warning/10 text-warning'
              : 'border-destructive/50 bg-destructive/10 text-destructive',
          )}
        >
          {/* Botão irmão do scroller: a lista rola por baixo dele. Só aparece
              no hover/focus, como o "copiar referências" do editor. */}
          {uniqueItems.length > 0 ? (
            <div className="pointer-events-none absolute right-2 top-2 z-10 flex justify-end opacity-0 transition-opacity duration-150 ease-out group-hover/lines:opacity-100 group-focus-within/lines:opacity-100 motion-reduce:transition-none">
              <Button
                variant="ghost"
                size="icon-xs"
                className="pointer-events-auto rounded-md border bg-background/85 shadow-sm backdrop-blur hover:bg-muted"
                title="Copiar como texto (sem formatação)"
                aria-label={`Copiar ${title} como texto`}
                onClick={copyList}
              >
                <Copy size={14} />
              </Button>
            </div>
          ) : null}

          {uniqueItems.length === 0 ? (
            <p className="text-muted-foreground">Nada aqui.</p>
          ) : (
            <ul className="list-disc space-y-1 pl-5 pr-8">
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
