'use client';

import { Loader2 } from 'lucide-react';
import {
  type ProgressBatch,
  progressEnded,
  progressStarted,
  progressUpdated,
  useProgressBatch,
} from '../../app/progress-store';
import { useWailsEvent } from '../../app/use-wails-event';
import { Progress } from '../ui/progress';
import { ProgressStepRow } from './progress-step-row';

/**
 * Tela de loading das operações multi-escopo (export e import): escuta os
 * eventos de progresso do Wails (ProgressStart/Update/End) e lista os passos
 * do batch compartilhado. Os listeners ficam sempre montados; `active` só
 * decide se o painel aparece — assim um ProgressStart emitido antes do
 * primeiro render do loading não se perde.
 */
// Só batches destinados a ESTA janela (o payload leva o destino porque o
// Wails entrega eventos a todas as webviews).
function isBatchForWindow(data: unknown, windowName: string): boolean {
  const payload = data as ProgressBatch | null;
  return payload?.window === windowName;
}

export function MultiScopeProgressPanel({
  active,
  windowName,
  ariaLabel,
  idleTitle = 'Preparando operação…',
}: {
  active: boolean;
  windowName: string;
  ariaLabel: string;
  idleTitle?: string;
}) {
  const batch = useProgressBatch();
  useWailsEvent('ProgressStart', (data) => {
    if (isBatchForWindow(data, windowName)) progressStarted(data as ProgressBatch);
  });
  useWailsEvent('ProgressUpdate', (data) => {
    if (isBatchForWindow(data, windowName)) progressUpdated(data as ProgressBatch);
  });
  useWailsEvent('ProgressEnd', (data) => {
    if (isBatchForWindow(data, windowName)) progressEnded(data as ProgressBatch);
  });

  if (!active) return null;

  return (
    <div
      className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto"
      role="status"
      aria-label={ariaLabel}
    >
      <p className="flex items-center gap-2 text-sm font-medium">
        <Loader2 className="size-4 animate-spin" aria-hidden />
        {batch?.title ?? idleTitle}
      </p>
      {batch && batch.steps.length > 0 ? (
        <div className="grid grid-cols-[minmax(0,auto)_minmax(0,1fr)_auto] gap-x-3 gap-y-2.5 py-1">
          {batch.steps.map((step) => (
            <ProgressStepRow key={step.label} step={step} />
          ))}
        </div>
      ) : (
        <Progress indeterminate className="h-1.5" />
      )}
      <p className="mt-auto text-xs text-muted-foreground">
        Aguarde — os arquivos estão sendo lidos e gravados.
      </p>
    </div>
  );
}

/** Painel do export multi-escopo (janela /w/#multi-export). */
export function MultiExportProgressPanel({ active }: { active: boolean }) {
  return (
    <MultiScopeProgressPanel
      active={active}
      windowName="multi-export"
      ariaLabel="Exportando textos multi-escopo"
      idleTitle="Preparando exportação…"
    />
  );
}
