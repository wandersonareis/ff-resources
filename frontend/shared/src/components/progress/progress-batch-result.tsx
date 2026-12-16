import type { OperationResult } from '../../app/operation-result-store';
import type { ProgressBatch } from '../../app/progress-store';
import { OperationResultContent } from '../dialogs/operation-result-dialog';
import { fmt } from './progress-model';

/** Traduz o estado final do batch para o resultado compartilhado. */
export function batchToOperationResult(batch: ProgressBatch): OperationResult {
  const withIssues = batch.issueCount > 0;
  const tone = batch.failed ? 'error' : withIssues ? 'warning' : 'success';
  const written = batch.written ?? 0;
  const summary = batch.failed
    ? 'Operação interrompida.'
    : withIssues
      ? `Concluído com ${batch.issueCount} falha(s)${written > 0 ? ` — ${fmt(written)} arquivo(s) gravado(s)` : ''}.`
      : written > 0
        ? `${fmt(written)} arquivo(s) gravado(s).`
        : 'Processamento concluído.';
  return {
    kind: 'progress',
    tone,
    title: batch.title,
    summary,
    destination: batch.destination,
  };
}

/** Estado final do batch: usa o corpo compartilhado de conclusão. */
export function ProgressBatchResult({
  batch,
  onReveal,
}: {
  batch: ProgressBatch;
  onReveal?: (path: string) => void;
}) {
  return <OperationResultContent result={batchToOperationResult(batch)} onReveal={onReveal} />;
}
