'use client';

import { AlertTriangle, Copy } from 'lucide-react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { copyTextToClipboard } from '@/lib/ffx/clipboard';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

/**
 * Quadro de avisos/erros do "Empacotar PSARC" com rolagem e botão de copiar.
 * Listas longas (muitos caminhos/avisos) não podem empurrar o destino e os
 * botões para fora do modal; o scroller fica no corpo da mensagem.
 */
export function PsarcBuildMessages({
  title,
  messages,
  tone,
  description,
}: {
  title: string;
  messages: readonly string[];
  tone: 'warning' | 'destructive';
  description?: string;
}) {
  const items = [...new Set(messages)];
  if (items.length === 0) return null;

  const copyMessages = (): void => {
    void copyTextToClipboard(items.join('\n')).then((copied) => {
      if (copied) toast.success(`${items.length} linha(s) copiadas como texto.`);
      else toast.error('Não foi possível copiar as linhas.');
    });
  };

  return (
    <Alert variant={tone}>
      <AlertTriangle />
      <div className="flex items-start justify-between gap-2">
        <AlertTitle>{title}</AlertTitle>
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="h-6 shrink-0 gap-1 px-1.5 text-[11px] text-foreground"
          title="Copiar as linhas como texto"
          aria-label={`Copiar ${title}`}
          onClick={copyMessages}
        >
          <Copy size={12} />
          Copiar
        </Button>
      </div>
      {description ? <p className="text-xs text-muted-foreground">{description}</p> : null}
      <div className="max-h-40 overflow-y-auto pr-1">
        <AlertDescription>
          {items.map((message) => (
            <p key={message} className="break-words">
              {message}
            </p>
          ))}
        </AlertDescription>
      </div>
    </Alert>
  );
}
