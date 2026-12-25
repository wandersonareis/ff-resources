'use client';

import { useEffect, useState } from 'react';
import { getCurrentApi, hasCurrentApi } from '../../api/registry';
import { parseError } from '../../app/error-handler';
import {
  clearProgressBatch,
  type ProgressBatch,
  progressEnded,
  progressStarted,
  progressUpdated,
  useProgressBatch,
} from '../../app/progress-store';
import { loggedToast as toast } from '../../app/toast-logged';
import { useWailsEvent } from '../../app/use-wails-event';
import { Button } from '../ui/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '../ui/dialog';
import { Progress } from '../ui/progress';
import { ProgressBatchResult } from './progress-batch-result';
import { ProgressStepRow } from './progress-step-row';

// Eventos Wails chegam a todas as janelas: batches destinados a uma janela
// filha (ex.: multi-export) são renderizados lá dentro; abrir o modal na
// janela principal o deixaria escondido atrás da janela modal filha.
function isChildWindowBatch(data: unknown): boolean {
  const batch = data as ProgressBatch | null;
  return Boolean(batch?.window);
}

/**
 * O modal de progresso: escuta os eventos do wails (ProgressStart abre,
 * ProgressUpdate ticka, ProgressEnd congela no resultado) e renderiza o
 * snapshot da store. Um batch agrupado = título + "Ação k/N" + um step por
 * ação com a própria barra (p.ex. "Eventos 0→301/301").
 */
export function ProgressModal() {
  const batch = useProgressBatch();
  // Fechamento é do usuário: a caixa fica aberta no estado de resultado
  // até o Fechar (ou o clique fora, liberado só quando concluído).
  const [dismissed, setDismissed] = useState(false);
  useWailsEvent('ProgressStart', (data) => {
    if (isChildWindowBatch(data)) return;
    setDismissed(false);
    progressStarted(data as ProgressBatch);
  });
  useWailsEvent('ProgressUpdate', (data) => {
    if (!isChildWindowBatch(data)) progressUpdated(data as ProgressBatch);
  });
  useWailsEvent('ProgressEnd', (data) => {
    if (!isChildWindowBatch(data)) progressEnded(data as ProgressBatch);
  });

  // Batch novo (start) reseta o fechado; store limpa quando fecha.
  useEffect(() => {
    if (batch && !batch.done) setDismissed(false);
  }, [batch]);

  const open = batch !== null && !dismissed;
  const done = batch?.done ?? false;
  const action = batch
    ? `${Math.min(batch.current + 1, batch.steps.length)} de ${batch.steps.length}`
    : '';
  const anyIssue = (batch?.issueCount ?? 0) > 0 || (batch?.failed ?? false);
  const close = () => {
    setDismissed(true);
    clearProgressBatch();
  };
  const reveal = (path: string): void => {
    if (!hasCurrentApi()) return;
    const api = getCurrentApi();
    if (!api.revealPath) {
      toast.error('Abrir no gerenciador de arquivos não está disponível neste app.');
      return;
    }
    void api.revealPath(path).catch((error) => toast.error(parseError(error)));
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(nextOpen) => {
        if (!nextOpen && done) close();
      }}
    >
      <DialogContent
        className="sm:max-w-md"
        onInteractOutside={(event) => event.preventDefault()}
        showCloseButton={done}
        onEscapeKeyDown={(event) => {
          if (!done) event.preventDefault();
        }}
      >
        <DialogHeader>
          <DialogTitle>{batch?.title ?? 'Processando…'}</DialogTitle>
          <DialogDescription>
            {done
              ? anyIssue
                ? 'Concluído com falhas — confira as ações marcadas.'
                : 'Todas as ações concluídas.'
              : `Ação ${action} em andamento.`}
          </DialogDescription>
        </DialogHeader>
        {batch ? (
          done ? (
            <ProgressBatchResult
              batch={batch}
              onReveal={hasCurrentApi() && getCurrentApi().revealPath ? reveal : undefined}
            />
          ) : batch.steps.length === 0 ? (
            // Operação sem passos/totais declarados: o padrão é indeterminado.
            <div className="space-y-2 py-1" role="status" aria-label="Operação em andamento">
              <Progress indeterminate className="h-1.5" />
              <p className="text-center text-xs text-muted-foreground">
                Aguardando a operação concluir…
              </p>
            </div>
          ) : (
            <div className="grid grid-cols-[minmax(0,auto)_minmax(0,1fr)_auto] gap-x-3 gap-y-2.5 py-1">
              {batch.steps.map((step) => (
                <ProgressStepRow key={step.label} step={step} />
              ))}
            </div>
          )
        ) : null}
        {done ? (
          <div className="flex justify-end">
            <Button onClick={close}>Fechar</Button>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}
