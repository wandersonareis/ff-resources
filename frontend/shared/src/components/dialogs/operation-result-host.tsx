'use client';

import { useEffect } from 'react';
import { getCurrentApi, hasCurrentApi } from '../../api/registry';
import { parseError } from '../../app/error-handler';
import {
  dismissOperationResult,
  type OperationResult,
  showOperationResult,
  useOperationResult,
} from '../../app/operation-result-store';
import { clearProgressBatch } from '../../app/progress-store';
import { loggedToast as toast } from '../../app/toast-logged';
import { useWailsEvent } from '../../app/use-wails-event';
import { OperationResultDialog } from './operation-result-dialog';

/**
 * Escuta o evento Wails "OperationResult" (publicado pelo appmenu nativo) e
 * abre o modal compartilhado. Montado só na janela principal para não
 * duplicar o modal quando há janelas filhas abertas.
 */
function OperationResultEventListener() {
  useWailsEvent('OperationResult', (data) => {
    if (!data) return;
    clearProgressBatch();
    showOperationResult(data as OperationResult);
  });
  return null;
}

/**
 * Host do modal de conclusão compartilhado: lê o store módulo e renderiza o
 * OperationResultDialog; o clique no caminho de destino abre no gerenciador
 * de arquivos via GameApi.revealPath. Use listenEvent na janela principal;
 * janelas filhas usam sem listener para os fluxos locais.
 */
export function OperationResultHost({ listenEvent = false }: { listenEvent?: boolean }) {
  const result = useOperationResult();

  useEffect(() => {
    // Um resultado standalone não deve empilhar sobre o modal de progresso
    // já encerrado (o progresso ao vivo continua quando ainda não acabou).
    if (result) clearProgressBatch();
  }, [result]);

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
    <>
      {listenEvent ? <OperationResultEventListener /> : null}
      <OperationResultDialog
        open={result !== null}
        result={result}
        onOpenChange={(open) => {
          if (!open) dismissOperationResult();
        }}
        onReveal={hasCurrentApi() && getCurrentApi().revealPath ? reveal : undefined}
      />
    </>
  );
}
