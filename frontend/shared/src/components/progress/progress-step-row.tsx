import { AlertTriangle, CheckCircle2, CircleDashed, XCircle } from 'lucide-react';
import type { ProgressStep } from '../../app/progress-store';
import { Progress } from '../ui/progress';
import { stepCount, stepCountReserve } from './progress-model';

/** Uma ação da lista: nome, barra e contagem usam as MESMAS colunas em todas
 *  as linhas (grid do pai + subgrid aqui), então a barra não muda de largura
 *  conforme o texto/contagem de cada ação. */
export function ProgressStepRow({ step }: { step: ProgressStep }) {
  const dim = step.state === 'pending';
  const reserve = stepCountReserve(step);
  const showCount = step.state !== 'pending';
  const isDoneClean = step.state === 'done' && step.issueCount <= 0;
  const icon =
    step.state === 'done' ? (
      step.issueCount > 0 ? (
        <AlertTriangle className="size-4 text-warning" aria-label="Concluída com falhas" />
      ) : (
        <CheckCircle2 className="size-4 text-success" aria-label="Concluída" />
      )
    ) : step.state === 'error' ? (
      <XCircle className="size-4 text-destructive" aria-label="Falhou" />
    ) : step.state === 'pending' ? (
      <CircleDashed className="size-4" aria-label="Aguardando" />
    ) : null;
  return (
    <div
      className={`col-span-3 grid grid-cols-subgrid items-center gap-x-3 gap-y-0 ${dim ? 'opacity-50' : ''}`}
      role="status"
    >
      <span className="min-w-0 truncate text-sm" title={step.label}>
        {step.label}
      </span>
      {step.state === 'running' ? (
        <Progress
          indeterminate={step.total <= 0}
          value={step.total > 0 ? Math.min(100, (step.processed / step.total) * 100) : undefined}
          className="h-1.5 min-w-0"
        />
      ) : (
        <span aria-hidden="true" />
      )}
      <span className="flex items-center justify-end gap-1.5">
        {reserve || showCount ? (
          // Fantasma invisível com o MAIOR valor da contagem: o inline-grid
          // dá a largura ("000/000") e a contagem real fica sobreposta na
          // mesma célula, alinhada à direita. A coluna auto do grid do pai
          // assume a largura do maior step e não muda durante o run.
          <span className="inline-grid text-xs tabular-nums text-muted-foreground">
            <span
              aria-hidden="true"
              className="invisible col-start-1 row-start-1 whitespace-nowrap text-right"
            >
              {reserve}
            </span>
            {showCount ? (
              <span className="col-start-1 row-start-1 whitespace-nowrap text-right">
                {stepCount(step)}
              </span>
            ) : null}
          </span>
        ) : null}
        <span className="relative inline-flex size-4 shrink-0 items-center justify-center">
          {!isDoneClean ? (
            <CheckCircle2
              className="invisible size-4"
              aria-hidden
              aria-label="Concluída"
            />
          ) : null}
          {icon ? (
            <span className="absolute inset-0 flex items-center justify-center">{icon}</span>
          ) : null}
        </span>
      </span>
      {step.state === 'error' && step.error ? (
        <p className="col-span-3 mt-0.5 truncate text-xs text-destructive" title={step.error}>
          {step.error}
        </p>
      ) : null}
    </div>
  );
}
